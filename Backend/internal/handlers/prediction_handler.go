package handlers

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"mindora/backend/internal/middleware"
	"mindora/backend/internal/services"
	"mindora/backend/pkg/response"
)

type PredictionHandler struct {
	predictionService services.PredictionService
	aiService         services.AIService
}

func NewPredictionHandler(predictionService services.PredictionService, aiService ...services.AIService) *PredictionHandler {
	var aiSvc services.AIService
	if len(aiService) > 0 {
		aiSvc = aiService[0]
	}
	return &PredictionHandler{
		predictionService: predictionService,
		aiService:         aiSvc,
	}
}

// Create triggers a new productivity score prediction for the authenticated student.
// POST /api/v1/predictions or /api/predictions
func (h *PredictionHandler) Create(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	var req services.PredictionRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(response.Error("Malformed request body JSON"))
		}
	}

	pred, err := h.predictionService.Predict(c.Context(), userID, req)
	if err != nil {
		if errors.Is(err, services.ErrInvalidPredictionInput) {
			return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid input parameter range for prediction features"))
		}
		log.Printf("[ERROR] [PredictionHandler.Create] user_id=%s failed to compute productivity prediction: %v", userID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to compute productivity prediction"))
	}

	if h.aiService != nil {
		llmCtx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
		updated, llmErr := h.aiService.GenerateAndSavePredictionInterpretation(llmCtx, userID, pred.ID)
		cancel()
		if llmErr != nil {
			log.Printf("[WARN] [PredictionHandler.Create] user_id=%s pred_id=%s LLM interpretation failed (ML prediction preserved): %v", userID, pred.ID, llmErr)
		}
		if updated != nil {
			pred.LLMStatus = updated.LLMStatus
			pred.LLMInterpretation = updated.LLMInterpretation
			pred.LLMRecommendations = updated.LLMRecommendations
			pred.LLMModel = updated.LLMModel
			pred.LLMError = updated.LLMError
			pred.LLMGeneratedAt = updated.LLMGeneratedAt
			pred.LLMAttempts = updated.LLMAttempts
			pred.LinkedRecommendations = updated.LinkedRecommendations
		}
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Productivity prediction generated successfully", pred))
}

// List retrieves paginated prediction history for the authenticated student.
// GET /api/v1/predictions or /api/predictions
func (h *PredictionHandler) List(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	history, total, err := h.predictionService.GetHistory(c.Context(), userID, page, limit)
	if err != nil {
		log.Printf("[ERROR] [PredictionHandler.List] user_id=%s failed to fetch prediction history: %v", userID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to fetch prediction history"))
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return c.Status(fiber.StatusOK).JSON(response.Success("Prediction history retrieved successfully", fiber.Map{
		"items":         history,
		"total":         total,
		"page":          page,
		"limit":         limit,
		"total_pages":   totalPages,
		"model_version": services.ModelVersionCurrent,
		"disclaimer":    services.ModelDisclaimerText,
	}))
}

// GetByID retrieves a specific prediction by UUID, enforcing strict user ownership.
// GET /api/v1/predictions/:id or /api/predictions/:id
func (h *PredictionHandler) GetByID(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	idParam := c.Params("id")
	predID, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid prediction ID UUID format"))
	}

	record, err := h.predictionService.GetByID(c.Context(), predID, userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Prediction not found or access unauthorized"))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success("Prediction retrieved successfully", record))
}

// RetryLLM retries generating and saving the LLM interpretation and recommendations for an existing ML prediction.
// POST /api/v1/predictions/:id/retry-llm or /api/predictions/:id/retry-llm
func (h *PredictionHandler) RetryLLM(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	if h.aiService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(response.Error("Layanan AI belum dikonfigurasi"))
	}

	predID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid prediction ID UUID format"))
	}

	llmCtx, cancel := context.WithTimeout(c.Context(), 25*time.Second)
	defer cancel()

	updated, llmErr := h.aiService.GenerateAndSavePredictionInterpretation(llmCtx, userID, predID)
	if llmErr != nil {
		if errors.Is(llmErr, services.ErrAIPredictionNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(response.Error("Prediction not found or access unauthorized"))
		}
		return c.Status(fiber.StatusBadGateway).JSON(response.Response{
			Success: false,
			Message: "Gagal membuat interpretasi AI. Hasil prediksi ML tetap tersimpan.",
			Data:    updated,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Success("Interpretasi dan rekomendasi AI berhasil diperbarui", updated))
}
