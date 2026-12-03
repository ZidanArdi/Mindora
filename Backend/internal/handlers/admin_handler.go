package handlers

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"mindora/backend/internal/repositories"
	"mindora/backend/pkg/response"
)

type AdminHandler struct {
	userRepo repositories.UserRepository
	db       *gorm.DB
}

func NewAdminHandler(userRepo repositories.UserRepository, db *gorm.DB) *AdminHandler {
	return &AdminHandler{
		userRepo: userRepo,
		db:       db,
	}
}

// GetOverview returns verified administrative overview metrics and real PostgreSQL connectivity status.
func (h *AdminHandler) GetOverview(c *fiber.Ctx) error {
	now := time.Now().UTC()

	// Real database ping check (2s timeout)
	if h.db == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(response.Response{
			Success: false,
			Message: "Database connection not configured",
			Data: fiber.Map{
				"system_status":   "degraded",
				"database_status": "unreachable",
				"timestamp":       now,
			},
		})
	}

	sqlDB, err := h.db.DB()
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(response.Response{
			Success: false,
			Message: "Database pool unavailable",
			Data: fiber.Map{
				"system_status":   "degraded",
				"database_status": "unreachable",
				"timestamp":       now,
			},
		})
	}

	pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(response.Response{
			Success: false,
			Message: "PostgreSQL database unreachable",
			Data: fiber.Map{
				"system_status":   "degraded",
				"database_status": "unreachable",
				"timestamp":       now,
			},
		})
	}

	metrics, err := h.userRepo.GetOverviewMetrics(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Response{
			Success: false,
			Message: "Failed to query system overview metrics",
			Data: fiber.Map{
				"system_status":   "degraded",
				"database_status": "error",
				"timestamp":       now,
			},
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Success: true,
		Message: "Admin system overview retrieved successfully",
		Data: fiber.Map{
			"total_users":     metrics.TotalUsers,
			"active_users":    metrics.ActiveUsers,
			"active_sessions": metrics.ActiveSessions,
			"system_status":   "operational",
			"database_status": "healthy",
			"timestamp":       now,
		},
	})
}

// ListUsers returns paginated, searchable user accounts without private productivity data.
func (h *AdminHandler) ListUsers(c *fiber.Ctx) error {
	limitStr := c.Query("limit", "20")
	offsetStr := c.Query("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	filter := repositories.UserListFilter{
		Search: c.Query("search"),
		Status: c.Query("status"),
		Role:   c.Query("role"),
	}

	users, total, err := h.userRepo.ListFiltered(c.Context(), limit, offset, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Response{
			Success: false,
			Message: "Failed to list users: " + err.Error(),
		})
	}

	userSummaries := make([]fiber.Map, 0, len(users))
	for _, u := range users {
		userSummaries = append(userSummaries, fiber.Map{
			"id":         u.ID,
			"name":       u.Name,
			"email":      u.Email,
			"role":       u.Role.Name,
			"status":     u.Status,
			"created_at": u.CreatedAt,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Success: true,
		Message: "Users retrieved successfully",
		Data: fiber.Map{
			"total":  total,
			"limit":  limit,
			"offset": offset,
			"users":  userSummaries,
		},
	})
}
