package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
	"mindora/backend/internal/models"
	"mindora/backend/internal/repositories"
)

const DefaultCalendarTimezone = "Asia/Jakarta"

var (
	ErrCalendarTitleRequired = errors.New("judul agenda wajib diisi")
	ErrInvalidCalendarType   = errors.New("kategori agenda tidak valid")
	ErrInvalidCalendarDate   = errors.New("format tanggal agenda tidak valid, gunakan YYYY-MM-DD")
	ErrInvalidCalendarTime   = errors.New("format waktu tidak valid, gunakan HH:MM")
	ErrInvalidTimeRange      = errors.New("jam selesai harus lebih akhir daripada jam mulai")
	ErrInvalidTimezone       = errors.New("zona waktu tidak valid")
)

type CalendarEventView struct {
	ID               uuid.UUID  `json:"id"`
	UserID           uuid.UUID  `json:"user_id"`
	RecommendationID *uuid.UUID `json:"recommendation_id,omitempty"`
	Title            string     `json:"title"`
	Description      *string    `json:"description,omitempty"`
	EventType        string     `json:"event_type"`
	Date             string     `json:"date"`
	StartTime        string     `json:"start_time"`
	EndTime          string     `json:"end_time"`
	TimeRange        string     `json:"time_range"`
	StartAt          time.Time  `json:"start_at"`
	EndAt            time.Time  `json:"end_at"`
	Timezone         string     `json:"timezone"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type CreateCalendarEventInput struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	EventType   string  `json:"event_type"`
	Date        string  `json:"date"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Timezone    string  `json:"timezone,omitempty"`
}

type UpdateCalendarEventInput struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	EventType   string  `json:"event_type"`
	Date        string  `json:"date"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Timezone    string  `json:"timezone,omitempty"`
}

type ScheduleRecommendationInput struct {
	Title       string  `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	EventType   string  `json:"event_type,omitempty"`
	Date        string  `json:"date"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Timezone    string  `json:"timezone,omitempty"`
}

type ScheduleRecommendationResult struct {
	Event          *CalendarEventView     `json:"event"`
	Recommendation *models.Recommendation `json:"recommendation"`
}

type CalendarService interface {
	ListEvents(ctx context.Context, userID uuid.UUID, dateStr, startDateStr, endDateStr, eventType, tzName string) ([]CalendarEventView, error)
	CreateEvent(ctx context.Context, userID uuid.UUID, input CreateCalendarEventInput) (*CalendarEventView, error)
	UpdateEvent(ctx context.Context, id, userID uuid.UUID, input UpdateCalendarEventInput) (*CalendarEventView, error)
	DeleteEvent(ctx context.Context, id, userID uuid.UUID) error
	ScheduleRecommendation(ctx context.Context, userID, recID uuid.UUID, input ScheduleRecommendationInput) (*ScheduleRecommendationResult, error)
}

type calendarService struct {
	calendarRepo repositories.CalendarRepository
}

func NewCalendarService(calendarRepo repositories.CalendarRepository) CalendarService {
	return &calendarService{calendarRepo: calendarRepo}
}

func resolveCalendarLocation(tzName string) (*time.Location, string, error) {
	trimmed := strings.TrimSpace(tzName)
	if trimmed == "" {
		trimmed = DefaultCalendarTimezone
	}
	if strings.EqualFold(trimmed, "Asia/Jakarta") || strings.EqualFold(trimmed, "WIB") {
		loc, err := time.LoadLocation("Asia/Jakarta")
		if err != nil {
			loc = time.FixedZone("Asia/Jakarta", 7*3600)
		}
		return loc, DefaultCalendarTimezone, nil
	}
	loc, err := time.LoadLocation(trimmed)
	if err != nil {
		return nil, "", ErrInvalidTimezone
	}
	return loc, trimmed, nil
}

func normalizeEventType(eventType string, defaultType string) (string, error) {
	t := strings.ToLower(strings.TrimSpace(eventType))
	if t == "" {
		return defaultType, nil
	}
	switch t {
	case models.CalendarEventTypeLecture,
		models.CalendarEventTypeStudy,
		models.CalendarEventTypeDeadline,
		models.CalendarEventTypeMeeting,
		models.CalendarEventTypeRecommendation:
		return t, nil
	default:
		return "", ErrInvalidCalendarType
	}
}

func parseEventDateAndRange(dateStr, startTimeStr, endTimeStr string, loc *time.Location) (time.Time, time.Time, error) {
	d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), loc)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidCalendarDate
	}

	st, err := time.Parse("15:04", strings.TrimSpace(startTimeStr))
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidCalendarTime
	}

	et, err := time.Parse("15:04", strings.TrimSpace(endTimeStr))
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidCalendarTime
	}

	startAt := time.Date(d.Year(), d.Month(), d.Day(), st.Hour(), st.Minute(), 0, 0, loc)
	endAt := time.Date(d.Year(), d.Month(), d.Day(), et.Hour(), et.Minute(), 0, 0, loc)

	if !endAt.After(startAt) {
		return time.Time{}, time.Time{}, ErrInvalidTimeRange
	}

	return startAt.UTC(), endAt.UTC(), nil
}

func toCalendarEventView(e *models.CalendarEvent, loc *time.Location, tzName string) *CalendarEventView {
	startLocal := e.StartAt.In(loc)
	endLocal := e.EndAt.In(loc)
	startStr := startLocal.Format("15:04")
	endStr := endLocal.Format("15:04")
	zoneLabel := startLocal.Format("MST")
	if tzName == DefaultCalendarTimezone {
		zoneLabel = "WIB"
	}

	return &CalendarEventView{
		ID:               e.ID,
		UserID:           e.UserID,
		RecommendationID: e.RecommendationID,
		Title:            e.Title,
		Description:      e.Description,
		EventType:        e.EventType,
		Date:             startLocal.Format("2006-01-02"),
		StartTime:        startStr,
		EndTime:          endStr,
		TimeRange:        fmt.Sprintf("%s - %s %s", startStr, endStr, zoneLabel),
		StartAt:          e.StartAt.UTC(),
		EndAt:            e.EndAt.UTC(),
		Timezone:         tzName,
		CreatedAt:        e.CreatedAt.UTC(),
		UpdatedAt:        e.UpdatedAt.UTC(),
	}
}

func (s *calendarService) ListEvents(ctx context.Context, userID uuid.UUID, dateStr, startDateStr, endDateStr, eventType, tzName string) ([]CalendarEventView, error) {
	loc, resolvedTz, err := resolveCalendarLocation(tzName)
	if err != nil {
		return nil, err
	}

	var rangeStartLocal time.Time
	var rangeEndLocal time.Time

	if strings.TrimSpace(dateStr) != "" {
		parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), loc)
		if err != nil {
			return nil, ErrInvalidCalendarDate
		}
		rangeStartLocal = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, loc)
		rangeEndLocal = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 999999999, loc)
	} else if strings.TrimSpace(startDateStr) != "" && strings.TrimSpace(endDateStr) != "" {
		startParsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(startDateStr), loc)
		if err != nil {
			return nil, ErrInvalidCalendarDate
		}
		endParsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(endDateStr), loc)
		if err != nil {
			return nil, ErrInvalidCalendarDate
		}
		if endParsed.Before(startParsed) {
			return nil, ErrInvalidCalendarDate
		}
		rangeStartLocal = time.Date(startParsed.Year(), startParsed.Month(), startParsed.Day(), 0, 0, 0, 0, loc)
		rangeEndLocal = time.Date(endParsed.Year(), endParsed.Month(), endParsed.Day(), 23, 59, 59, 999999999, loc)
	} else {
		nowLocal := time.Now().In(loc)
		firstOfMonth := time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, loc)
		lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
		rangeStartLocal = firstOfMonth
		rangeEndLocal = time.Date(lastOfMonth.Year(), lastOfMonth.Month(), lastOfMonth.Day(), 23, 59, 59, 999999999, loc)
	}

	events, err := s.calendarRepo.FindByRange(ctx, userID, rangeStartLocal.UTC(), rangeEndLocal.UTC(), eventType)
	if err != nil {
		return nil, err
	}

	views := make([]CalendarEventView, 0, len(events))
	for i := range events {
		views = append(views, *toCalendarEventView(&events[i], loc, resolvedTz))
	}
	return views, nil
}

func (s *calendarService) CreateEvent(ctx context.Context, userID uuid.UUID, input CreateCalendarEventInput) (*CalendarEventView, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, ErrCalendarTitleRequired
	}

	loc, resolvedTz, err := resolveCalendarLocation(input.Timezone)
	if err != nil {
		return nil, err
	}

	eventType, err := normalizeEventType(input.EventType, models.CalendarEventTypeStudy)
	if err != nil {
		return nil, err
	}

	startUTC, endUTC, err := parseEventDateAndRange(input.Date, input.StartTime, input.EndTime, loc)
	if err != nil {
		return nil, err
	}

	var desc *string
	if input.Description != nil {
		trimmed := strings.TrimSpace(*input.Description)
		if trimmed != "" {
			desc = &trimmed
		}
	}

	event := &models.CalendarEvent{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       title,
		Description: desc,
		EventType:   eventType,
		StartAt:     startUTC,
		EndAt:       endUTC,
		Timezone:    resolvedTz,
	}

	if err := s.calendarRepo.Create(ctx, event); err != nil {
		return nil, err
	}

	return toCalendarEventView(event, loc, resolvedTz), nil
}

func (s *calendarService) UpdateEvent(ctx context.Context, id, userID uuid.UUID, input UpdateCalendarEventInput) (*CalendarEventView, error) {
	existing, err := s.calendarRepo.FindByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, ErrCalendarTitleRequired
	}

	tzToUse := input.Timezone
	if strings.TrimSpace(tzToUse) == "" {
		tzToUse = existing.Timezone
	}
	loc, resolvedTz, err := resolveCalendarLocation(tzToUse)
	if err != nil {
		return nil, err
	}

	eventType, err := normalizeEventType(input.EventType, existing.EventType)
	if err != nil {
		return nil, err
	}

	startUTC, endUTC, err := parseEventDateAndRange(input.Date, input.StartTime, input.EndTime, loc)
	if err != nil {
		return nil, err
	}

	var desc *string
	if input.Description != nil {
		trimmed := strings.TrimSpace(*input.Description)
		if trimmed != "" {
			desc = &trimmed
		}
	}

	existing.Title = title
	existing.Description = desc
	existing.EventType = eventType
	existing.StartAt = startUTC
	existing.EndAt = endUTC
	existing.Timezone = resolvedTz

	if err := s.calendarRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return toCalendarEventView(existing, loc, resolvedTz), nil
}

func (s *calendarService) DeleteEvent(ctx context.Context, id, userID uuid.UUID) error {
	return s.calendarRepo.SoftDelete(ctx, id, userID)
}

func (s *calendarService) ScheduleRecommendation(ctx context.Context, userID, recID uuid.UUID, input ScheduleRecommendationInput) (*ScheduleRecommendationResult, error) {
	loc, resolvedTz, err := resolveCalendarLocation(input.Timezone)
	if err != nil {
		return nil, err
	}

	eventType, err := normalizeEventType(input.EventType, models.CalendarEventTypeRecommendation)
	if err != nil {
		return nil, err
	}

	startUTC, endUTC, err := parseEventDateAndRange(input.Date, input.StartTime, input.EndTime, loc)
	if err != nil {
		return nil, err
	}

	var desc *string
	if input.Description != nil {
		trimmed := strings.TrimSpace(*input.Description)
		if trimmed != "" {
			desc = &trimmed
		}
	}

	event := &models.CalendarEvent{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       strings.TrimSpace(input.Title),
		Description: desc,
		EventType:   eventType,
		StartAt:     startUTC,
		EndAt:       endUTC,
		Timezone:    resolvedTz,
	}

	created, updatedRec, err := s.calendarRepo.ScheduleFromRecommendation(ctx, userID, recID, event)
	if err != nil {
		return nil, err
	}

	return &ScheduleRecommendationResult{
		Event:          toCalendarEventView(created, loc, resolvedTz),
		Recommendation: updatedRec,
	}, nil
}
