package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	CalendarEventTypeLecture        = "lecture"
	CalendarEventTypeStudy          = "study"
	CalendarEventTypeDeadline       = "deadline"
	CalendarEventTypeMeeting        = "meeting"
	CalendarEventTypeRecommendation = "recommendation"
)

// CalendarEvent represents a user-scheduled academic agenda item stored in UTC.
type CalendarEvent struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID           uuid.UUID      `gorm:"type:uuid;not null;index:idx_calendar_events_user_start,priority:1" json:"user_id"`
	RecommendationID *uuid.UUID     `gorm:"type:uuid" json:"recommendation_id,omitempty"`
	Title            string         `gorm:"type:varchar(255);not null" json:"title"`
	Description      *string        `gorm:"type:text" json:"description,omitempty"`
	EventType        string         `gorm:"type:varchar(30);not null;default:'study'" json:"event_type"`
	StartAt          time.Time      `gorm:"type:timestamptz;not null;index:idx_calendar_events_user_start,priority:2" json:"start_at"`
	EndAt            time.Time      `gorm:"type:timestamptz;not null" json:"end_at"`
	Timezone         string         `gorm:"type:varchar(64);not null;default:'Asia/Jakarta'" json:"timezone"`
	CreatedAt        time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"type:timestamptz;index" json:"-"`

	User           User            `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	Recommendation *Recommendation `gorm:"foreignKey:RecommendationID;references:ID;constraint:OnDelete:SET NULL" json:"-"`
}

func (CalendarEvent) TableName() string {
	return "calendar_events"
}
