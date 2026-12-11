package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mindora/backend/internal/models"
)

var (
	ErrCalendarEventNotFound         = errors.New("calendar event not found or unauthorized")
	ErrRecommendationAlreadyScheduled = errors.New("recommendation has already been scheduled")
)

type CalendarRepository interface {
	Create(ctx context.Context, event *models.CalendarEvent) error
	FindByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.CalendarEvent, error)
	FindByRange(ctx context.Context, userID uuid.UUID, startUTC, endUTC time.Time, eventType string) ([]models.CalendarEvent, error)
	Update(ctx context.Context, event *models.CalendarEvent) error
	SoftDelete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ScheduleFromRecommendation(ctx context.Context, userID, recID uuid.UUID, event *models.CalendarEvent) (*models.CalendarEvent, *models.Recommendation, error)
}

type calendarRepository struct {
	db *gorm.DB
}

func NewCalendarRepository(db *gorm.DB) CalendarRepository {
	return &calendarRepository{db: db}
}

func (r *calendarRepository) Create(ctx context.Context, event *models.CalendarEvent) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	now := time.Now().UTC()
	event.CreatedAt = now
	event.UpdatedAt = now
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *calendarRepository) FindByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.CalendarEvent, error) {
	var event models.CalendarEvent
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&event).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCalendarEventNotFound
		}
		return nil, err
	}
	return &event, nil
}

func (r *calendarRepository) FindByRange(ctx context.Context, userID uuid.UUID, startUTC, endUTC time.Time, eventType string) ([]models.CalendarEvent, error) {
	query := r.db.WithContext(ctx).
		Model(&models.CalendarEvent{}).
		Where("user_id = ? AND start_at >= ? AND start_at <= ?", userID, startUTC, endUTC)

	if trimmedType := strings.ToLower(strings.TrimSpace(eventType)); trimmedType != "" && trimmedType != "all" {
		query = query.Where("event_type = ?", trimmedType)
	}

	var events []models.CalendarEvent
	if err := query.Order("start_at ASC, created_at ASC").Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}

func (r *calendarRepository) Update(ctx context.Context, event *models.CalendarEvent) error {
	event.UpdatedAt = time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&models.CalendarEvent{}).
		Where("id = ? AND user_id = ?", event.ID, event.UserID).
		Updates(map[string]interface{}{
			"title":       event.Title,
			"description": event.Description,
			"event_type":  event.EventType,
			"start_at":    event.StartAt,
			"end_at":      event.EndAt,
			"timezone":    event.Timezone,
			"updated_at":  event.UpdatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrCalendarEventNotFound
	}
	return nil
}

func (r *calendarRepository) SoftDelete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.CalendarEvent{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrCalendarEventNotFound
	}
	return nil
}

// ScheduleFromRecommendation atomically converts a recommendation into a linked calendar event
// and marks the recommendation as scheduled, preventing duplicates under concurrency.
func (r *calendarRepository) ScheduleFromRecommendation(ctx context.Context, userID, recID uuid.UUID, event *models.CalendarEvent) (*models.CalendarEvent, *models.Recommendation, error) {
	var createdEvent models.CalendarEvent
	var updatedRec models.Recommendation

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rec models.Recommendation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", recID, userID).
			First(&rec).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRecommendationNotFound
			}
			return err
		}

		if rec.Status == models.RecStatusScheduled {
			return ErrRecommendationAlreadyScheduled
		}

		var existingCount int64
		if err := tx.Model(&models.CalendarEvent{}).
			Where("user_id = ? AND recommendation_id = ?", userID, recID).
			Count(&existingCount).Error; err != nil {
			return err
		}
		if existingCount > 0 {
			return ErrRecommendationAlreadyScheduled
		}

		now := time.Now().UTC()
		if event.ID == uuid.Nil {
			event.ID = uuid.New()
		}
		event.UserID = userID
		event.RecommendationID = &recID
		if strings.TrimSpace(event.Title) == "" {
			event.Title = rec.Title
		}
		if event.Description == nil {
			msg := rec.Message
			event.Description = &msg
		}
		event.CreatedAt = now
		event.UpdatedAt = now

		if err := tx.Create(event).Error; err != nil {
			if strings.Contains(err.Error(), "uq_calendar_events_user_recommendation") {
				return ErrRecommendationAlreadyScheduled
			}
			return err
		}

		if err := tx.Model(&models.Recommendation{}).
			Where("id = ? AND user_id = ?", recID, userID).
			Updates(map[string]interface{}{
				"status":          models.RecStatusScheduled,
				"dismissed_until": nil,
				"updated_at":      now,
			}).Error; err != nil {
			return err
		}

		if err := tx.Where("id = ? AND user_id = ?", recID, userID).First(&updatedRec).Error; err != nil {
			return err
		}

		createdEvent = *event
		return nil
	})

	if err != nil {
		return nil, nil, err
	}
	return &createdEvent, &updatedRec, nil
}
