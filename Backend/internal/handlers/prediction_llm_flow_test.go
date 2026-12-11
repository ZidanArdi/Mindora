package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"mindora/backend/internal/config"
	"mindora/backend/internal/database"
	"mindora/backend/internal/handlers"
	"mindora/backend/internal/middleware"
	"mindora/backend/internal/models"
	"mindora/backend/internal/repositories"
	"mindora/backend/internal/services"
	"mindora/backend/pkg/groq"
	"mindora/backend/pkg/jwt"
)

type toggleableGroqClient struct {
	fail bool
	err  error
	call int
}

func (c *toggleableGroqClient) CreateChatCompletion(ctx context.Context, req groq.ChatCompletionRequest) (*groq.ChatCompletionResponse, error) {
	c.call++
	if c.fail {
		if c.err != nil {
			return nil, c.err
		}
		return nil, groq.ErrServiceUnavailable
	}
	content := fmt.Sprintf(`{
		"interpretation": "Analisis ke-%d menunjukkan ritme belajar kamu cukup terjaga, namun perlu menjaga waktu tidur agar skor semakin stabil.",
		"recommendations": [
			{
				"title": "Blok Belajar Terjadwal #%d",
				"message": "Sisihkan 45 menit belajar fokus di pagi hari.",
				"explanation": "Belajar saat kondisi segar membantu retensi materi.",
				"category": "Konsistensi Belajar",
				"priority": "high"
			}
		]
	}`, c.call, c.call)

	return &groq.ChatCompletionResponse{
		Model: "openai/gpt-oss-20b",
		Choices: []groq.ChatChoice{
			{
				Message:      groq.ChatMessage{Role: "assistant", Content: content},
				FinishReason: "stop",
			},
		},
		Usage: groq.UsageStats{TotalTokens: 120},
	}, nil
}

func (c *toggleableGroqClient) GetModel() string {
	return "openai/gpt-oss-20b"
}

func TestPredictionLLMStorage_SuccessFailureRetryHistoryAndCalendarIsolation(t *testing.T) {
	cfg := config.LoadConfig()
	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("database connect failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	_ = database.SeedRBAC(ctx, db.DB)

	userRepo := repositories.NewUserRepository(db.DB)
	taskRepo := repositories.NewTaskRepository(db.DB)
	studyRepo := repositories.NewStudyRepository(db.DB)
	focusRepo := repositories.NewFocusRepository(db.DB)
	lifestyleRepo := repositories.NewLifestyleRepository(db.DB)
	predRepo := repositories.NewPredictionRepository(db.DB)
	recRepo := repositories.NewRecommendationRepository(db.DB)
	calRepo := repositories.NewCalendarRepository(db.DB)

	studentRole, err := userRepo.GetRoleByName(ctx, "user")
	if err != nil {
		t.Fatalf("failed to get user role: %v", err)
	}

	pw := "hashed_pw"
	userA := &models.User{
		ID:           uuid.New(),
		Email:        fmt.Sprintf("ml_llm_a_%s@mindora.app", uuid.New().String()[:8]),
		PasswordHash: &pw,
		Name:         "ML LLM Student A",
		RoleID:       studentRole.ID,
		Status:       "active",
		CreatedAt:    time.Now().UTC().AddDate(0, 0, -10),
	}
	userB := &models.User{
		ID:           uuid.New(),
		Email:        fmt.Sprintf("ml_llm_b_%s@mindora.app", uuid.New().String()[:8]),
		PasswordHash: &pw,
		Name:         "ML LLM Student B",
		RoleID:       studentRole.ID,
		Status:       "active",
		CreatedAt:    time.Now().UTC().AddDate(0, 0, -10),
	}
	for _, u := range []*models.User{userA, userB} {
		if err := userRepo.Create(ctx, u); err != nil {
			t.Fatalf("failed to create test user: %v", err)
		}
	}

	defer func() {
		_ = db.DB.Unscoped().Exec("DELETE FROM calendar_events WHERE user_id IN (?, ?)", userA.ID, userB.ID)
		_ = db.DB.Exec("DELETE FROM recommendations WHERE user_id IN (?, ?)", userA.ID, userB.ID)
		_ = db.DB.Exec("DELETE FROM productivity_predictions WHERE user_id IN (?, ?)", userA.ID, userB.ID)
		_ = db.DB.Exec("DELETE FROM users WHERE id IN (?, ?)", userA.ID, userB.ID)
	}()

	groqClient := &toggleableGroqClient{fail: false}
	predSvc := services.NewPredictionService(predRepo, studyRepo, lifestyleRepo)
	predSvc.SetRecommendationRepo(recRepo)
	recSvc := services.NewRecommendationService(recRepo, taskRepo, studyRepo, focusRepo, lifestyleRepo, predRepo, userRepo)
	aiSvc := services.NewAIService(groqClient, taskRepo, studyRepo, focusRepo, lifestyleRepo, predRepo, recRepo)
	calSvc := services.NewCalendarService(calRepo)

	predHandler := handlers.NewPredictionHandler(predSvc, aiSvc)
	recHandler := handlers.NewRecommendationHandler(recSvc, calSvc)
	calHandler := handlers.NewCalendarHandler(calSvc)

	tokenMgr := jwt.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry, cfg.JWT.RefreshExpiry)
	tokenA1, _, _ := tokenMgr.GenerateAccessToken(userA.ID, userA.Email, "user")
	tokenA2, _, _ := tokenMgr.GenerateAccessToken(userA.ID, userA.Email, "user") // simulates re-login session
	tokenB, _, _ := tokenMgr.GenerateAccessToken(userB.ID, userB.Email, "user")

	app := fiber.New()
	v1 := app.Group("/api/v1", middleware.JWTAuthMiddleware(tokenMgr), middleware.RequireRole("user"))
	v1.Post("/predictions", predHandler.Create)
	v1.Get("/predictions", predHandler.List)
	v1.Get("/predictions/:id", predHandler.GetByID)
	v1.Post("/predictions/:id/retry-llm", predHandler.RetryLLM)
	v1.Get("/recommendations", recHandler.GetRecommendations)
	v1.Get("/calendar/events", calHandler.List)

	// -------------------------------------------------------------------------
	// 1. ML succeeds AND LLM succeeds -> persisted with linked recommendations
	// -------------------------------------------------------------------------
	req1Body, _ := json.Marshal(map[string]interface{}{
		"study_hours":       4.0,
		"sleep_hours":       7.5,
		"phone_usage_hours": 2.0,
		"stress_level":      3,
	})
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/predictions", bytes.NewReader(req1Body))
	req1.Header.Set("Authorization", "Bearer "+tokenA1)
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := app.Test(req1, 5000)
	if err != nil || resp1.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created for prediction 1, got %d (err=%v)", resp1.StatusCode, err)
	}

	var p1Env struct {
		Success bool                        `json:"success"`
		Data    services.PredictionResponse `json:"data"`
	}
	_ = json.NewDecoder(resp1.Body).Decode(&p1Env)
	if p1Env.Data.UserID != userA.ID {
		t.Fatalf("expected user_id %s on prediction response, got %s", userA.ID, p1Env.Data.UserID)
	}
	if _, hasRawScore := p1Env.Data.FeaturesSnapshot["raw_score"]; hasRawScore {
		t.Fatalf("expected features_snapshot not to persist intermediate raw_score")
	}
	if p1Env.Data.LLMStatus != models.LLMStatusCompleted {
		t.Fatalf("expected llm_status 'completed', got %q", p1Env.Data.LLMStatus)
	}
	if p1Env.Data.LLMInterpretation == nil || *p1Env.Data.LLMInterpretation == "" {
		t.Fatalf("expected non-empty llm_interpretation")
	}
	if p1Env.Data.ProductivityCategory == "" {
		t.Fatalf("expected non-empty productivity_category")
	}
	if len(p1Env.Data.LinkedRecommendations) != 1 {
		t.Fatalf("expected 1 linked recommendation for prediction 1, got %d", len(p1Env.Data.LinkedRecommendations))
	}

	// -------------------------------------------------------------------------
	// 2. ML succeeds BUT LLM fails -> ML prediction preserved as 'failed', retry works
	// -------------------------------------------------------------------------
	groqClient.fail = true
	req2Body, _ := json.Marshal(map[string]interface{}{
		"study_hours":       1.0,
		"sleep_hours":       5.0,
		"phone_usage_hours": 8.0,
		"stress_level":      8,
	})
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/predictions", bytes.NewReader(req2Body))
	req2.Header.Set("Authorization", "Bearer "+tokenA1)
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := app.Test(req2, 5000)
	if err != nil || resp2.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created even when LLM fails, got %d (err=%v)", resp2.StatusCode, err)
	}

	var p2Env struct {
		Success bool                        `json:"success"`
		Data    services.PredictionResponse `json:"data"`
	}
	_ = json.NewDecoder(resp2.Body).Decode(&p2Env)
	if p2Env.Data.LLMStatus != models.LLMStatusFailed {
		t.Fatalf("expected llm_status 'failed', got %q", p2Env.Data.LLMStatus)
	}
	if p2Env.Data.LLMError == nil || *p2Env.Data.LLMError == "" {
		t.Fatalf("expected llm_error message when LLM fails")
	}
	if p2Env.Data.PredictedScore == p1Env.Data.PredictedScore {
		t.Fatalf("expected distinct scores between prediction 1 and 2")
	}

	// Retry LLM when Groq recovers -> updates prediction 2 to 'completed'
	groqClient.fail = false
	reqRetry := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/predictions/%s/retry-llm", p2Env.Data.ID), nil)
	reqRetry.Header.Set("Authorization", "Bearer "+tokenA1)
	respRetry, err := app.Test(reqRetry, 5000)
	if err != nil || respRetry.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on retry-llm, got %d (err=%v)", respRetry.StatusCode, err)
	}
	var retryEnv struct {
		Success bool                          `json:"success"`
		Data    models.ProductivityPrediction `json:"data"`
	}
	_ = json.NewDecoder(respRetry.Body).Decode(&retryEnv)
	if retryEnv.Data.LLMStatus != models.LLMStatusCompleted || retryEnv.Data.LLMAttempts != 2 {
		t.Fatalf("expected completed with 2 attempts after retry, got status=%s attempts=%d", retryEnv.Data.LLMStatus, retryEnv.Data.LLMAttempts)
	}

	// Retry when already completed fails transiently -> preserves completed status & interpretation without duplicating predictions
	groqClient.fail = true
	reqRetryFail := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/predictions/%s/retry-llm", p2Env.Data.ID), nil)
	reqRetryFail.Header.Set("Authorization", "Bearer "+tokenA1)
	respRetryFail, _ := app.Test(reqRetryFail, 5000)
	if respRetryFail.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected 502 BadGateway on transient retry failure, got %d", respRetryFail.StatusCode)
	}
	var retryFailEnv struct {
		Data models.ProductivityPrediction `json:"data"`
	}
	_ = json.NewDecoder(respRetryFail.Body).Decode(&retryFailEnv)
	if retryFailEnv.Data.LLMStatus != models.LLMStatusCompleted || retryFailEnv.Data.LLMInterpretation == nil || *retryFailEnv.Data.LLMInterpretation == "" {
		t.Fatalf("expected completed LLM output preserved on transient retry error, got status=%s", retryFailEnv.Data.LLMStatus)
	}
	groqClient.fail = false

	var predRowCount int64
	if err := db.DB.Model(&models.ProductivityPrediction{}).Where("user_id = ?", userA.ID).Count(&predRowCount).Error; err != nil {
		t.Fatalf("failed to count prediction rows: %v", err)
	}
	if predRowCount != 2 {
		t.Fatalf("expected exactly 2 prediction rows (no duplicate on retry), got %d", predRowCount)
	}

	// -------------------------------------------------------------------------
	// 3. & 6. Non-overlapping history preserved across re-login (new JWT tokenA2)
	// -------------------------------------------------------------------------
	reqRecs := httptest.NewRequest(http.MethodGet, "/api/v1/recommendations", nil)
	reqRecs.Header.Set("Authorization", "Bearer "+tokenA2)
	respRecs, _ := app.Test(reqRecs, 5000)
	if respRecs.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on /recommendations after re-login, got %d", respRecs.StatusCode)
	}
	var recEnv struct {
		Success bool `json:"success"`
		Data    struct {
			AnalysisHistory []models.ProductivityPrediction `json:"analysis_history"`
		} `json:"data"`
	}
	_ = json.NewDecoder(respRecs.Body).Decode(&recEnv)
	if len(recEnv.Data.AnalysisHistory) != 2 {
		t.Fatalf("expected 2 distinct analysis records preserved in history, got %d", len(recEnv.Data.AnalysisHistory))
	}
	if recEnv.Data.AnalysisHistory[0].ID == recEnv.Data.AnalysisHistory[1].ID {
		t.Fatalf("expected distinct prediction IDs in analysis history")
	}

	// -------------------------------------------------------------------------
	// 4. User Isolation (User B sees 0 analysis records, gets 404 on User A's ID)
	// -------------------------------------------------------------------------
	reqBRecs := httptest.NewRequest(http.MethodGet, "/api/v1/recommendations", nil)
	reqBRecs.Header.Set("Authorization", "Bearer "+tokenB)
	respBRecs, _ := app.Test(reqBRecs, 5000)
	var recBEnv struct {
		Data struct {
			AnalysisHistory []models.ProductivityPrediction `json:"analysis_history"`
		} `json:"data"`
	}
	_ = json.NewDecoder(respBRecs.Body).Decode(&recBEnv)
	if len(recBEnv.Data.AnalysisHistory) != 0 {
		t.Errorf("expected 0 analysis history for isolated User B, got %d", len(recBEnv.Data.AnalysisHistory))
	}

	reqBRetry := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/predictions/%s/retry-llm", p2Env.Data.ID), nil)
	reqBRetry.Header.Set("Authorization", "Bearer "+tokenB)
	respBRetry, _ := app.Test(reqBRetry, 5000)
	if respBRetry.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 for cross-user retry-llm, got %d", respBRetry.StatusCode)
	}

	// -------------------------------------------------------------------------
	// 5. Calendar must remain completely free of auto-created ML/LLM items
	// -------------------------------------------------------------------------
	reqCal := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?start_date=2020-01-01&end_date=2030-12-31&tz=Asia/Jakarta", nil)
	reqCal.Header.Set("Authorization", "Bearer "+tokenA2)
	respCal, _ := app.Test(reqCal, 5000)
	var calEnv struct {
		Data struct {
			Total int `json:"total"`
		} `json:"data"`
	}
	_ = json.NewDecoder(respCal.Body).Decode(&calEnv)
	if calEnv.Data.Total != 0 {
		t.Errorf("expected 0 calendar events created automatically from ML/LLM analysis, got %d", calEnv.Data.Total)
	}
}
