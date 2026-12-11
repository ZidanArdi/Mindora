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
	"mindora/backend/internal/models"
	"mindora/backend/internal/repositories"
	"mindora/backend/internal/routes"
	"mindora/backend/internal/services"
	"mindora/backend/pkg/jwt"
)

func TestCalendarAndRecommendationIntegration(t *testing.T) {
	cfg := config.LoadConfig()
	cfg.Turnstile.Enabled = false

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("database connect failed: %v", err)
	}
	defer db.Close()

	app := fiber.New()
	routes.SetupRoutes(app, db, cfg)

	ctx := context.Background()
	_ = database.SeedRBAC(ctx, db.DB)

	userRepo := repositories.NewUserRepository(db.DB)
	recRepo := repositories.NewRecommendationRepository(db.DB)
	taskRepo := repositories.NewTaskRepository(db.DB)

	studentRole, err := userRepo.GetRoleByName(ctx, "user")
	if err != nil {
		t.Fatalf("failed to get user role: %v", err)
	}
	adminRole, err := userRepo.GetRoleByName(ctx, "admin")
	if err != nil {
		t.Fatalf("failed to get admin role: %v", err)
	}

	pw := "hashed_pw"
	userA := &models.User{
		ID:           uuid.New(),
		Email:        fmt.Sprintf("cal_flow_a_%s@mindora.app", uuid.New().String()[:8]),
		PasswordHash: &pw,
		Name:         "Calendar Student A",
		RoleID:       studentRole.ID,
		Status:       "active",
		CreatedAt:    time.Now().UTC().AddDate(0, 0, -10),
	}
	userB := &models.User{
		ID:           uuid.New(),
		Email:        fmt.Sprintf("cal_flow_b_%s@mindora.app", uuid.New().String()[:8]),
		PasswordHash: &pw,
		Name:         "Calendar Student B",
		RoleID:       studentRole.ID,
		Status:       "active",
		CreatedAt:    time.Now().UTC().AddDate(0, 0, -10),
	}
	adminUser := &models.User{
		ID:           uuid.New(),
		Email:        fmt.Sprintf("cal_flow_admin_%s@mindora.app", uuid.New().String()[:8]),
		PasswordHash: &pw,
		Name:         "Calendar Admin",
		RoleID:       adminRole.ID,
		Status:       "active",
		CreatedAt:    time.Now().UTC().AddDate(0, 0, -30),
	}

	for _, u := range []*models.User{userA, userB, adminUser} {
		if err := userRepo.Create(ctx, u); err != nil {
			t.Fatalf("failed to create user %s: %v", u.Email, err)
		}
	}

	defer func() {
		_ = db.DB.Unscoped().Exec("DELETE FROM calendar_events WHERE user_id IN (?, ?, ?)", userA.ID, userB.ID, adminUser.ID)
		_ = db.DB.Unscoped().Exec("DELETE FROM tasks WHERE user_id IN (?, ?, ?)", userA.ID, userB.ID, adminUser.ID)
		_ = db.DB.Exec("DELETE FROM recommendations WHERE user_id IN (?, ?, ?)", userA.ID, userB.ID, adminUser.ID)
		_ = db.DB.Exec("DELETE FROM users WHERE id IN (?, ?, ?)", userA.ID, userB.ID, adminUser.ID)
	}()

	tokenManager := jwt.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry, cfg.JWT.RefreshExpiry)
	tokenA, _, _ := tokenManager.GenerateAccessToken(userA.ID, userA.Email, "user")
	tokenB, _, _ := tokenManager.GenerateAccessToken(userB.ID, userB.Email, "user")
	tokenAdmin, _, _ := tokenManager.GenerateAccessToken(adminUser.ID, adminUser.Email, "admin")

	// 1. Empty calendar: brand-new user must have 0 events (no auto-created/dummy agendas)
	reqEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?date=2026-12-05&tz=Asia/Jakarta", nil)
	reqEmpty.Header.Set("Authorization", "Bearer "+tokenA)
	respEmpty, err := app.Test(reqEmpty)
	if err != nil {
		t.Fatalf("GET empty calendar failed: %v", err)
	}
	if respEmpty.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for empty calendar, got %d", respEmpty.StatusCode)
	}
	var listEnv struct {
		Success bool `json:"success"`
		Data    struct {
			Events []services.CalendarEventView `json:"events"`
			Total  int                          `json:"total"`
		} `json:"data"`
	}
	_ = json.NewDecoder(respEmpty.Body).Decode(&listEnv)
	if listEnv.Data.Total != 0 || len(listEnv.Data.Events) != 0 {
		t.Fatalf("expected 0 auto-created events for fresh user, got %d", listEnv.Data.Total)
	}

	// 2. Auth & RBAC: unauthenticated -> 401, admin -> 403
	reqNoAuth := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events", nil)
	respNoAuth, _ := app.Test(reqNoAuth)
	if respNoAuth.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 for unauthenticated calendar request, got %d", respNoAuth.StatusCode)
	}

	reqAdmin := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events", nil)
	reqAdmin.Header.Set("Authorization", "Bearer "+tokenAdmin)
	respAdmin, _ := app.Test(reqAdmin)
	if respAdmin.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 for admin accessing student calendar, got %d", respAdmin.StatusCode)
	}

	// 3. Timezone boundary check (UTC vs Asia/Jakarta):
	// 2026-12-06 00:30 - 02:00 WIB == 2026-12-05T17:30:00Z - 19:00:00Z in UTC!
	// Must belong strictly to 2026-12-06 in Asia/Jakarta and NOT leak onto 2026-12-05.
	tzPayload, _ := json.Marshal(map[string]interface{}{
		"title":      "Review Kalkulus Tengah Malam",
		"event_type": "study",
		"date":       "2026-12-06",
		"start_time": "00:30",
		"end_time":   "02:00",
		"timezone":   "Asia/Jakarta",
	})
	reqCreateTZ := httptest.NewRequest(http.MethodPost, "/api/v1/calendar/events", bytes.NewReader(tzPayload))
	reqCreateTZ.Header.Set("Authorization", "Bearer "+tokenA)
	reqCreateTZ.Header.Set("Content-Type", "application/json")
	respCreateTZ, _ := app.Test(reqCreateTZ)
	if respCreateTZ.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", respCreateTZ.StatusCode)
	}

	var singleEnv struct {
		Success bool                       `json:"success"`
		Data    services.CalendarEventView `json:"data"`
	}
	_ = json.NewDecoder(respCreateTZ.Body).Decode(&singleEnv)
	createdID := singleEnv.Data.ID.String()
	if singleEnv.Data.Date != "2026-12-06" || singleEnv.Data.StartTime != "00:30" || singleEnv.Data.EndTime != "02:00" {
		t.Fatalf("unexpected Jakarta view after create: %+v", singleEnv.Data)
	}
	if singleEnv.Data.StartAt.UTC().Format("2006-01-02T15:04:05Z") != "2026-12-05T17:30:00Z" {
		t.Fatalf("expected UTC storage 2026-12-05T17:30:00Z, got %s", singleEnv.Data.StartAt.UTC().Format(time.RFC3339))
	}

	// Verify 2026-12-05 WIB has 0 events, 2026-12-06 WIB has 1 event
	reqDec5 := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?date=2026-12-05&tz=Asia/Jakarta", nil)
	reqDec5.Header.Set("Authorization", "Bearer "+tokenA)
	respDec5, _ := app.Test(reqDec5)
	_ = json.NewDecoder(respDec5.Body).Decode(&listEnv)
	if listEnv.Data.Total != 0 {
		t.Errorf("expected 0 events on 2026-12-05 WIB, got %d", listEnv.Data.Total)
	}

	reqDec6 := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?date=2026-12-06&tz=Asia/Jakarta", nil)
	reqDec6.Header.Set("Authorization", "Bearer "+tokenA)
	respDec6, _ := app.Test(reqDec6)
	_ = json.NewDecoder(respDec6.Body).Decode(&listEnv)
	if listEnv.Data.Total != 1 {
		t.Errorf("expected 1 event on 2026-12-06 WIB, got %d", listEnv.Data.Total)
	}

	// 4. Multiple events & month range query
	secondPayload, _ := json.Marshal(map[string]interface{}{
		"title":      "Kuliah Sistem Operasi",
		"event_type": "lecture",
		"date":       "2026-12-06",
		"start_time": "08:00",
		"end_time":   "10:00",
		"timezone":   "Asia/Jakarta",
	})
	reqCreate2 := httptest.NewRequest(http.MethodPost, "/api/v1/calendar/events", bytes.NewReader(secondPayload))
	reqCreate2.Header.Set("Authorization", "Bearer "+tokenA)
	reqCreate2.Header.Set("Content-Type", "application/json")
	respCreate2, _ := app.Test(reqCreate2)
	if respCreate2.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created for second event, got %d", respCreate2.StatusCode)
	}

	reqMonth := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?start_date=2026-12-01&end_date=2026-12-31&tz=Asia/Jakarta", nil)
	reqMonth.Header.Set("Authorization", "Bearer "+tokenA)
	respMonth, _ := app.Test(reqMonth)
	_ = json.NewDecoder(respMonth.Body).Decode(&listEnv)
	if listEnv.Data.Total != 2 {
		t.Errorf("expected 2 events in Dec 2026, got %d", listEnv.Data.Total)
	}

	// 5. User isolation (IDOR) & Update / Delete
	reqBList := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?start_date=2026-12-01&end_date=2026-12-31&tz=Asia/Jakarta", nil)
	reqBList.Header.Set("Authorization", "Bearer "+tokenB)
	respBList, _ := app.Test(reqBList)
	_ = json.NewDecoder(respBList.Body).Decode(&listEnv)
	if listEnv.Data.Total != 0 {
		t.Errorf("expected 0 events for isolated User B, got %d", listEnv.Data.Total)
	}

	updatePayload, _ := json.Marshal(map[string]interface{}{
		"title":      "Review Kalkulus Diperbarui",
		"event_type": "study",
		"date":       "2026-12-07",
		"start_time": "14:00",
		"end_time":   "15:30",
		"timezone":   "Asia/Jakarta",
	})
	reqIDORPut := httptest.NewRequest(http.MethodPut, "/api/v1/calendar/events/"+createdID, bytes.NewReader(updatePayload))
	reqIDORPut.Header.Set("Authorization", "Bearer "+tokenB)
	reqIDORPut.Header.Set("Content-Type", "application/json")
	respIDORPut, _ := app.Test(reqIDORPut)
	if respIDORPut.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 for cross-user PUT, got %d", respIDORPut.StatusCode)
	}

	reqUpdateA := httptest.NewRequest(http.MethodPut, "/api/v1/calendar/events/"+createdID, bytes.NewReader(updatePayload))
	reqUpdateA.Header.Set("Authorization", "Bearer "+tokenA)
	reqUpdateA.Header.Set("Content-Type", "application/json")
	respUpdateA, _ := app.Test(reqUpdateA)
	if respUpdateA.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for owner PUT, got %d", respUpdateA.StatusCode)
	}

	reqIDORDel := httptest.NewRequest(http.MethodDelete, "/api/v1/calendar/events/"+createdID, nil)
	reqIDORDel.Header.Set("Authorization", "Bearer "+tokenB)
	respIDORDel, _ := app.Test(reqIDORDel)
	if respIDORDel.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 for cross-user DELETE, got %d", respIDORDel.StatusCode)
	}

	reqDelA := httptest.NewRequest(http.MethodDelete, "/api/v1/calendar/events/"+createdID, nil)
	reqDelA.Header.Set("Authorization", "Bearer "+tokenA)
	respDelA, _ := app.Test(reqDelA)
	if respDelA.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for owner DELETE, got %d", respDelA.StatusCode)
	}

	// 6. Recommendation -> Calendar conversion & duplicate prevention
	now := time.Now().UTC()
	overdueTime := now.Add(-2 * time.Hour)
	taskA := &models.Task{
		ID:       uuid.New(),
		UserID:   userA.ID,
		Title:    "Laporan Proyek Akhir",
		Category: "Study",
		Priority: models.TaskPriorityHigh,
		Status:   models.TaskStatusPending,
		Deadline: &overdueTime,
	}
	if err := taskRepo.Create(ctx, taskA); err != nil {
		t.Fatalf("failed to create overdue task: %v", err)
	}

	evalKey := fmt.Sprintf("REC-TASK-001:%s:%s", userA.ID.String(), taskA.ID.String())
	recA := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userA.ID,
		RuleID:                "REC-TASK-001",
		Category:              "Tugas & Tenggat",
		Priority:              models.RecPriorityCritical,
		Title:                 "Segera Selesaikan Tugas Prioritas Tinggi",
		Message:               "Jadwalkan waktu khusus untuk menyelesaikan Laporan Proyek Akhir.",
		Explanation:           "Menjadwalkan waktu belajar terstruktur mengurangi penundaan.",
		Evidence:              models.JSONB([]byte(`{"jumlah_tugas_terlewat": 1}`)),
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: now,
		EvaluationPeriodEnd:   now.Add(24 * time.Hour),
		EvaluationKey:         evalKey,
		ValidUntil:            now.Add(24 * time.Hour),
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	if err := recRepo.UpsertPending(ctx, recA); err != nil {
		t.Fatalf("failed to upsert recommendation: %v", err)
	}

	// Verify recommendation alone did NOT auto-create a calendar event
	reqCheckBefore := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?date=2026-12-10&tz=Asia/Jakarta", nil)
	reqCheckBefore.Header.Set("Authorization", "Bearer "+tokenA)
	respCheckBefore, _ := app.Test(reqCheckBefore)
	_ = json.NewDecoder(respCheckBefore.Body).Decode(&listEnv)
	if listEnv.Data.Total != 0 {
		t.Fatalf("expected 0 events before explicit user scheduling, got %d", listEnv.Data.Total)
	}

	schedulePayload, _ := json.Marshal(map[string]interface{}{
		"title":      "Kerjakan Laporan Proyek Akhir",
		"event_type": "recommendation",
		"date":       "2026-12-10",
		"start_time": "19:00",
		"end_time":   "21:00",
		"timezone":   "Asia/Jakarta",
	})

	// User B cannot schedule User A's recommendation -> 404
	reqSchedIDOR := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/recommendations/%s/schedule", recA.ID.String()), bytes.NewReader(schedulePayload))
	reqSchedIDOR.Header.Set("Authorization", "Bearer "+tokenB)
	reqSchedIDOR.Header.Set("Content-Type", "application/json")
	respSchedIDOR, _ := app.Test(reqSchedIDOR)
	if respSchedIDOR.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 for cross-user recommendation schedule, got %d", respSchedIDOR.StatusCode)
	}

	// User A schedules recommendation -> 201
	reqSchedA := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/recommendations/%s/schedule", recA.ID.String()), bytes.NewReader(schedulePayload))
	reqSchedA.Header.Set("Authorization", "Bearer "+tokenA)
	reqSchedA.Header.Set("Content-Type", "application/json")
	respSchedA, _ := app.Test(reqSchedA)
	if respSchedA.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created when scheduling recommendation, got %d", respSchedA.StatusCode)
	}

	var schedEnv struct {
		Success bool                                 `json:"success"`
		Data    services.ScheduleRecommendationResult `json:"data"`
	}
	_ = json.NewDecoder(respSchedA.Body).Decode(&schedEnv)
	if schedEnv.Data.Event == nil || schedEnv.Data.Event.RecommendationID == nil || *schedEnv.Data.Event.RecommendationID != recA.ID {
		t.Fatalf("expected linked calendar event with recommendation_id=%s, got %+v", recA.ID, schedEnv.Data.Event)
	}
	if schedEnv.Data.Recommendation == nil || schedEnv.Data.Recommendation.Status != models.RecStatusScheduled {
		t.Fatalf("expected recommendation status 'scheduled', got %+v", schedEnv.Data.Recommendation)
	}

	// Duplicate schedule attempt -> 409 Conflict
	reqSchedDup := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/recommendations/%s/schedule", recA.ID.String()), bytes.NewReader(schedulePayload))
	reqSchedDup.Header.Set("Authorization", "Bearer "+tokenA)
	reqSchedDup.Header.Set("Content-Type", "application/json")
	respSchedDup, _ := app.Test(reqSchedDup)
	if respSchedDup.StatusCode != http.StatusConflict {
		t.Errorf("expected 409 Conflict for duplicate recommendation scheduling, got %d", respSchedDup.StatusCode)
	}

	// Calendar now shows the scheduled recommendation on 2026-12-10
	reqCheckAfter := httptest.NewRequest(http.MethodGet, "/api/v1/calendar/events?date=2026-12-10&tz=Asia/Jakarta", nil)
	reqCheckAfter.Header.Set("Authorization", "Bearer "+tokenA)
	respCheckAfter, _ := app.Test(reqCheckAfter)
	_ = json.NewDecoder(respCheckAfter.Body).Decode(&listEnv)
	if listEnv.Data.Total != 1 || listEnv.Data.Events[0].RecommendationID == nil {
		t.Errorf("expected 1 linked event on 2026-12-10, got %+v", listEnv.Data.Events)
	}

	// Re-evaluating recommendations must NOT create a duplicate pending recommendation for the same evalKey
	reqRecsEval := httptest.NewRequest(http.MethodGet, "/api/v1/recommendations?evaluate=true", nil)
	reqRecsEval.Header.Set("Authorization", "Bearer "+tokenA)
	respRecsEval, _ := app.Test(reqRecsEval)
	if respRecsEval.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on recommendation re-evaluation, got %d", respRecsEval.StatusCode)
	}
	var recListEnv struct {
		Success bool `json:"success"`
		Data    struct {
			Items   []models.Recommendation             `json:"items"`
			History []models.Recommendation             `json:"history"`
			Summary *repositories.RecommendationSummary `json:"summary"`
		} `json:"data"`
	}
	_ = json.NewDecoder(respRecsEval.Body).Decode(&recListEnv)
	for _, item := range recListEnv.Data.Items {
		if item.EvaluationKey == evalKey {
			t.Errorf("scheduled recommendation with evalKey %s must not reappear as duplicate pending item", evalKey)
		}
	}
	if recListEnv.Data.Summary == nil || recListEnv.Data.Summary.ScheduledCount < 1 {
		t.Errorf("expected summary.scheduled_count >= 1, got %+v", recListEnv.Data.Summary)
	}
}
