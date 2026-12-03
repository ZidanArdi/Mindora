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
	"mindora/backend/internal/routes"
	"mindora/backend/pkg/hash"
)

func TestAdminEndpoints_RealDataAndRBAC(t *testing.T) {
	cfg := config.LoadConfig()
	cfg.Turnstile.Enabled = false

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("database connect failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := database.SeedRBAC(ctx, db.DB); err != nil {
		t.Fatalf("failed to seed RBAC: %v", err)
	}

	app := fiber.New()
	routes.SetupRoutes(app, db, cfg)

	prefix := fmt.Sprintf("admintst.%d", time.Now().UnixNano()%1000000)
	defer func() {
		_ = db.DB.Unscoped().Exec("DELETE FROM auth_sessions WHERE user_id IN (SELECT id FROM users WHERE email LIKE ?)", prefix+"%")
		_ = db.DB.Unscoped().Exec("DELETE FROM users WHERE email LIKE ?", prefix+"%")
	}()

	// Provision test admin
	hasher := hash.NewBcryptHasher(cfg.BcryptCost)
	adminEmail := prefix + ".admin@mindora.app"
	adminPass := "AdminPass123!"
	t.Setenv("ADMIN_EMAIL", adminEmail)
	t.Setenv("ADMIN_PASSWORD", adminPass)
	t.Setenv("ADMIN_NAME", "Admin Tester")
	if err := database.BootstrapAdmin(ctx, db.DB, hasher, cfg); err != nil {
		t.Fatalf("bootstrap admin failed: %v", err)
	}

	// Register active student user
	studentEmail := prefix + ".student@mindora.app"
	regBody, _ := json.Marshal(map[string]string{
		"name":     "Student Active",
		"email":    studentEmail,
		"password": "StudentPass123!",
	})
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regResp, err := app.Test(regReq, 5000)
	if err != nil || regResp.StatusCode != fiber.StatusCreated {
		t.Fatalf("register student failed: %v status=%d", err, regResp.StatusCode)
	}
	var regEnv APIEnvelope
	_ = json.NewDecoder(regResp.Body).Decode(&regEnv)
	studentToken := regEnv.Data.AccessToken

	// Login admin through admin portal
	loginBody, _ := json.Marshal(map[string]string{
		"email":    adminEmail,
		"password": adminPass,
		"portal":   "admin",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, err := app.Test(loginReq, 5000)
	if err != nil || loginResp.StatusCode != fiber.StatusOK {
		t.Fatalf("admin login failed: %v status=%d", err, loginResp.StatusCode)
	}
	var adminEnv APIEnvelope
	_ = json.NewDecoder(loginResp.Body).Decode(&adminEnv)
	adminToken := adminEnv.Data.AccessToken

	// Baseline overview before adding a soft-deleted user
	fetchOverview := func() (int, map[string]interface{}) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/overview", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := app.Test(req, 5000)
		if err != nil {
			t.Fatalf("overview request failed: %v", err)
		}
		var body struct {
			Success bool                   `json:"success"`
			Data    map[string]interface{} `json:"data"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return resp.StatusCode, body.Data
	}

	status, baseData := fetchOverview()
	if status != fiber.StatusOK {
		t.Fatalf("expected 200 on overview, got %d", status)
	}
	if baseData["database_status"] != "healthy" || baseData["system_status"] != "operational" {
		t.Errorf("unexpected health statuses: %+v", baseData)
	}
	baseTotal := int64(baseData["total_users"].(float64))
	baseActive := int64(baseData["active_users"].(float64))
	if int64(baseData["active_sessions"].(float64)) < 2 {
		t.Errorf("expected at least 2 active sessions (admin + student), got %v", baseData["active_sessions"])
	}

	// Insert a soft-deleted user directly; overview and listing must exclude it
	var userRole models.Role
	if err := db.DB.Where("name = ?", "user").First(&userRole).Error; err != nil {
		t.Fatalf("failed to load user role: %v", err)
	}
	deletedUser := models.User{
		ID:        uuid.New(),
		RoleID:    userRole.ID,
		Name:      "Deleted Student",
		Email:     prefix + ".deleted@mindora.app",
		Status:    models.UserStatusActive,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := db.DB.Create(&deletedUser).Error; err != nil {
		t.Fatalf("failed to create user for soft delete test: %v", err)
	}
	if err := db.DB.Delete(&deletedUser).Error; err != nil {
		t.Fatalf("failed to soft delete user: %v", err)
	}

	_, afterDeleteData := fetchOverview()
	if int64(afterDeleteData["total_users"].(float64)) != baseTotal {
		t.Errorf("soft-deleted user leaked into total_users: before=%d after=%v", baseTotal, afterDeleteData["total_users"])
	}
	if int64(afterDeleteData["active_users"].(float64)) != baseActive {
		t.Errorf("soft-deleted user leaked into active_users: before=%d after=%v", baseActive, afterDeleteData["active_users"])
	}

	// Verify ListUsers search, role filter, status filter, and exclusion of soft-deleted user
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users?search="+prefix+"&status=active&role=user&limit=5&offset=0", nil)
	listReq.Header.Set("Authorization", "Bearer "+adminToken)
	listResp, err := app.Test(listReq, 5000)
	if err != nil {
		t.Fatalf("list users request failed: %v", err)
	}
	if listResp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 on admin users list, got %d", listResp.StatusCode)
	}
	var listBody struct {
		Success bool `json:"success"`
		Data    struct {
			Total  int64 `json:"total"`
			Limit  int   `json:"limit"`
			Offset int   `json:"offset"`
			Users  []struct {
				Email string `json:"email"`
				Role  string `json:"role"`
			} `json:"users"`
		} `json:"data"`
	}
	_ = json.NewDecoder(listResp.Body).Decode(&listBody)
	if listBody.Data.Total != 1 || len(listBody.Data.Users) != 1 || listBody.Data.Users[0].Email != studentEmail {
		t.Errorf("unexpected filtered users result: %+v", listBody.Data)
	}

	// Admin accessing own profile must succeed (200 OK)
	profReq := httptest.NewRequest(http.MethodGet, "/api/v1/user/profile", nil)
	profReq.Header.Set("Authorization", "Bearer "+adminToken)
	profResp, _ := app.Test(profReq, 5000)
	if profResp.StatusCode != fiber.StatusOK {
		t.Errorf("expected 200 OK for admin accessing own /api/v1/user/profile, got %d", profResp.StatusCode)
	}

	// Regular user cannot access admin overview or users
	for _, path := range []string{"/api/v1/admin/overview", "/api/v1/admin/users"} {
		uReq := httptest.NewRequest(http.MethodGet, path, nil)
		uReq.Header.Set("Authorization", "Bearer "+studentToken)
		uResp, _ := app.Test(uReq, 5000)
		if uResp.StatusCode != fiber.StatusForbidden {
			t.Errorf("expected 403 Forbidden for student accessing %s, got %d", path, uResp.StatusCode)
		}
	}
}
