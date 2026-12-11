package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"mindora/backend/internal/middleware"
	"mindora/backend/internal/repositories"
	"mindora/backend/internal/services"
	"mindora/backend/pkg/response"
)

type CalendarHandler struct {
	calendarService services.CalendarService
}

func NewCalendarHandler(calendarService services.CalendarService) *CalendarHandler {
	return &CalendarHandler{calendarService: calendarService}
}

func isCalendarValidationErr(err error) bool {
	return errors.Is(err, services.ErrCalendarTitleRequired) ||
		errors.Is(err, services.ErrInvalidCalendarType) ||
		errors.Is(err, services.ErrInvalidCalendarDate) ||
		errors.Is(err, services.ErrInvalidCalendarTime) ||
		errors.Is(err, services.ErrInvalidTimeRange) ||
		errors.Is(err, services.ErrInvalidTimezone)
}

// List handles GET /api/v1/calendar/events
func (h *CalendarHandler) List(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	dateStr := c.Query("date")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")
	eventType := c.Query("type")
	tz := c.Query("tz", c.Query("timezone", services.DefaultCalendarTimezone))

	events, err := h.calendarService.ListEvents(c.Context(), userID, dateStr, startDateStr, endDateStr, eventType, tz)
	if err != nil {
		if isCalendarValidationErr(err) {
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to retrieve calendar events"))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success("Calendar events retrieved successfully", fiber.Map{
		"events":   events,
		"total":    len(events),
		"timezone": tz,
	}))
}

// Create handles POST /api/v1/calendar/events
func (h *CalendarHandler) Create(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	var req services.CreateCalendarEventInput
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body"))
	}

	event, err := h.calendarService.CreateEvent(c.Context(), userID, req)
	if err != nil {
		if isCalendarValidationErr(err) {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(response.Error(err.Error()))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to create calendar event"))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success("Calendar event created successfully", event))
}

// Update handles PUT /api/v1/calendar/events/:id
func (h *CalendarHandler) Update(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	eventID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid calendar event UUID format"))
	}

	var req services.UpdateCalendarEventInput
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body"))
	}

	event, err := h.calendarService.UpdateEvent(c.Context(), eventID, userID, req)
	if err != nil {
		if errors.Is(err, repositories.ErrCalendarEventNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(response.Error("Calendar event not found"))
		}
		if isCalendarValidationErr(err) {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(response.Error(err.Error()))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update calendar event"))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success("Calendar event updated successfully", event))
}

// Delete handles DELETE /api/v1/calendar/events/:id
func (h *CalendarHandler) Delete(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Authentication required"))
	}

	eventID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid calendar event UUID format"))
	}

	if err := h.calendarService.DeleteEvent(c.Context(), eventID, userID); err != nil {
		if errors.Is(err, repositories.ErrCalendarEventNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(response.Error("Calendar event not found"))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete calendar event"))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success("Calendar event deleted successfully", fiber.Map{
		"deleted_id": eventID,
	}))
}
