package handlers

import (
	"errors"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"mindora/backend/internal/middleware"
	"mindora/backend/internal/models"
	"mindora/backend/internal/repositories"
	"mindora/backend/internal/services"
	"mindora/backend/pkg/response"
)

type RecommendationHandler struct {
	recService      services.RecommendationService
	calendarService services.CalendarService
}

func NewRecommendationHandler(recService services.RecommendationService, calendarService ...services.CalendarService) *RecommendationHandler {
	var calSvc services.CalendarService
	if len(calendarService) > 0 {
		calSvc = calendarService[0]
	}
	return &RecommendationHandler{recService: recService, calendarService: calSvc}
}

// GetRecommendations handles GET /api/v1/recommendations
func (h *RecommendationHandler) GetRecommendations(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Response{
			Success: false,
			Message: "Authentication required",
		})
	}

	userRole := middleware.GetUserRole(c)
	if !strings.EqualFold(userRole, "user") {
		return c.Status(fiber.StatusForbidden).JSON(response.Response{
			Success: false,
			Message: "Access forbidden: student recommendation streams are private",
		})
	}

	evaluateParam := strings.ToLower(c.Query("evaluate", "false"))
	evaluate := evaluateParam == "true" || evaluateParam == "1"

	overview, err := h.recService.GetRecommendationsOverview(c.Context(), userID, evaluate)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch recommendations for user %s: %v", userID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(response.Response{
			Success: false,
			Message: "Failed to retrieve recommendations",
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Success: true,
		Message: "Recommendations retrieved successfully",
		Data: fiber.Map{
			"items":             overview.Items,
			"history":           overview.History,
			"summary":           overview.Summary,
			"total":             overview.Total,
			"user_data_tier":    overview.UserDataTier,
			"latest_prediction": overview.LatestPrediction,
			"analysis_history":  overview.AnalysisHistory,
			"generated_at":      time.Now().UTC().Format(time.RFC3339),
		},
	})
}

type UpdateRecommendationStatusPayload struct {
	Status string `json:"status"`
}

// UpdateStatus handles PATCH /api/v1/recommendations/:id/status
func (h *RecommendationHandler) UpdateStatus(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Response{
			Success: false,
			Message: "Authentication required",
		})
	}

	userRole := middleware.GetUserRole(c)
	if !strings.EqualFold(userRole, "user") {
		return c.Status(fiber.StatusForbidden).JSON(response.Response{
			Success: false,
			Message: "Access forbidden: student recommendation streams are private",
		})
	}

	idParam := c.Params("id")
	recID, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Response{
			Success: false,
			Message: "Invalid recommendation identifier format",
		})
	}

	var payload UpdateRecommendationStatusPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Response{
			Success: false,
			Message: "Invalid request payload format",
		})
	}

	status := strings.ToLower(strings.TrimSpace(payload.Status))
	if status != models.RecStatusDismissed && status != models.RecStatusCompleted {
		return c.Status(fiber.StatusBadRequest).JSON(response.Response{
			Success: false,
			Message: "Invalid status: only 'dismissed' and 'completed' are permitted",
		})
	}

	updatedRec, err := h.recService.UpdateStatus(c.Context(), recID, userID, status)
	if err != nil {
		if errors.Is(err, repositories.ErrRecommendationNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(response.Response{
				Success: false,
				Message: "Recommendation not found",
			})
		}
		log.Printf("[ERROR] Failed to update recommendation %s for user %s: %v", recID, userID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(response.Response{
			Success: false,
			Message: "Failed to update recommendation status",
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Success: true,
		Message: "Recommendation status updated successfully",
		Data:    updatedRec,
	})
}

// Schedule handles POST /api/v1/recommendations/:id/schedule
func (h *RecommendationHandler) Schedule(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Response{
			Success: false,
			Message: "Authentication required",
		})
	}

	userRole := middleware.GetUserRole(c)
	if !strings.EqualFold(userRole, "user") {
		return c.Status(fiber.StatusForbidden).JSON(response.Response{
			Success: false,
			Message: "Access forbidden: student recommendation streams are private",
		})
	}

	if h.calendarService == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Response{
			Success: false,
			Message: "Calendar service is not configured",
		})
	}

	recID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Response{
			Success: false,
			Message: "Invalid recommendation identifier format",
		})
	}

	var payload services.ScheduleRecommendationInput
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Response{
			Success: false,
			Message: "Invalid request payload format",
		})
	}

	result, err := h.calendarService.ScheduleRecommendation(c.Context(), userID, recID, payload)
	if err != nil {
		if errors.Is(err, repositories.ErrRecommendationNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(response.Response{
				Success: false,
				Message: "Recommendation not found",
			})
		}
		if errors.Is(err, repositories.ErrRecommendationAlreadyScheduled) {
			return c.Status(fiber.StatusConflict).JSON(response.Response{
				Success: false,
				Message: "Rekomendasi ini sudah dijadwalkan ke kalender",
			})
		}
		if isCalendarValidationErr(err) {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(response.Response{
				Success: false,
				Message: err.Error(),
			})
		}
		log.Printf("[ERROR] Failed to schedule recommendation %s for user %s: %v", recID, userID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(response.Response{
			Success: false,
			Message: "Gagal menjadwalkan rekomendasi ke kalender",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(response.Response{
		Success: true,
		Message: "Rekomendasi berhasil dijadwalkan ke kalender",
		Data:    result,
	})
}
