package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	LLMStatusPending   = "pending"
	LLMStatusCompleted = "completed"
	LLMStatusFailed    = "failed"
)

// LLMRecommendationItem represents a structured recommendation produced by the LLM for a specific prediction.
type LLMRecommendationItem struct {
	Title       string `json:"title"`
	Message     string `json:"message"`
	Explanation string `json:"explanation"`
	Category    string `json:"category"`
	Priority    string `json:"priority"`
}

// ProductivityPrediction stores historical ML-generated productivity score estimates.
// Predictions represent probabilistic regression estimates based on habit indicators,
// and are strictly distinct from measured activity metrics.
type ProductivityPrediction struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID               uuid.UUID  `gorm:"type:uuid;not null;index:idx_productivity_predictions_user_date,priority:1;index:idx_productivity_predictions_user_created,priority:1" json:"user_id"`
	PredictedScore       float64    `gorm:"type:numeric(5,2);not null" json:"predicted_score"`
	ProductivityCategory string     `gorm:"type:varchar(50)" json:"productivity_category"`
	ModelVersion         string     `gorm:"type:varchar(50);not null" json:"model_version"`
	StudyHours           float64    `gorm:"type:numeric(4,2);not null" json:"study_hours"`
	SleepHours           *float64   `gorm:"type:numeric(4,2)" json:"sleep_hours,omitempty"`
	PhoneUsageHours      *float64   `gorm:"type:numeric(4,2)" json:"phone_usage_hours,omitempty"`
	StressLevel          *int       `gorm:"type:integer" json:"stress_level,omitempty"`
	FeaturesSnapshot     string     `gorm:"type:jsonb;not null;default:'{}'" json:"features_snapshot"`
	PredictionDate       time.Time  `gorm:"type:date;not null;index:idx_productivity_predictions_user_date,priority:2" json:"prediction_date"`
	LLMStatus            string     `gorm:"type:varchar(20);not null;default:'pending'" json:"llm_status"`
	LLMInterpretation    *string    `gorm:"type:text" json:"llm_interpretation,omitempty"`
	LLMRecommendations   JSONB      `gorm:"type:jsonb;not null;default:'[]'" json:"llm_recommendations"`
	LLMModel             *string    `gorm:"type:varchar(100)" json:"llm_model,omitempty"`
	LLMError             *string    `gorm:"type:text" json:"llm_error,omitempty"`
	LLMGeneratedAt       *time.Time `gorm:"type:timestamptz" json:"llm_generated_at,omitempty"`
	LLMAttempts          int        `gorm:"type:integer;not null;default:0" json:"llm_attempts"`
	CreatedAt            time.Time  `gorm:"type:timestamptz;not null" json:"created_at"`

	// Virtual fields (not database columns) populated from FeaturesSnapshot & linked queries
	Algorithm             string               `gorm:"-" json:"algorithm,omitempty"`
	PredictionState       string               `gorm:"-" json:"prediction_state"`
	StateLabel            string               `gorm:"-" json:"state_label"`
	StateDescription      string               `gorm:"-" json:"state_description"`
	IsBaseline            bool                 `gorm:"-" json:"is_baseline"`
	UnrecordedFeatures    []string             `gorm:"-" json:"unrecorded_features,omitempty"`
	Interpretation        *ScoreInterpretation `gorm:"-" json:"interpretation,omitempty"`
	LinkedRecommendations []Recommendation     `gorm:"-" json:"linked_recommendations,omitempty"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
}

func (ProductivityPrediction) TableName() string {
	return "productivity_predictions"
}

// AfterFind unmarshals metadata from FeaturesSnapshot into virtual fields for API consumers.
func (p *ProductivityPrediction) AfterFind(tx *gorm.DB) error {
	var snap map[string]interface{}
	if p.FeaturesSnapshot != "" && p.FeaturesSnapshot != "{}" {
		if err := json.Unmarshal([]byte(p.FeaturesSnapshot), &snap); err == nil {
			if state, ok := snap["prediction_state"].(string); ok && state != "" {
				p.PredictionState = state
			}
			if label, ok := snap["state_label"].(string); ok && label != "" {
				p.StateLabel = label
			}
			if desc, ok := snap["state_description"].(string); ok && desc != "" {
				p.StateDescription = desc
			}
			if isBase, ok := snap["is_baseline"].(bool); ok {
				p.IsBaseline = isBase
			}
			if unrec, ok := snap["unrecorded_features"].([]interface{}); ok {
				var list []string
				for _, item := range unrec {
					if str, sOk := item.(string); sOk {
						list = append(list, str)
					}
				}
				p.UnrecordedFeatures = list
			}
		}
	}

	// Fallback for legacy records without explicit state metadata
	if p.PredictionState == "" {
		if p.SleepHours == nil || p.PhoneUsageHours == nil || p.StressLevel == nil {
			p.PredictionState = "baseline"
			p.StateLabel = "Baseline Estimate"
			p.StateDescription = "This estimate uses reference values for one or more unrecorded habits. Record your daily habits to obtain a more personalized estimate."
			p.IsBaseline = true
		} else {
			p.PredictionState = "personalized"
			p.StateLabel = "Personalized Estimate"
			p.StateDescription = "This estimate is calculated using your recorded study duration, sleep, phone usage, and stress level."
			p.IsBaseline = false
		}
	}

	p.Interpretation = p.computeInterpretation(snap)
	if p.ProductivityCategory == "" && p.Interpretation != nil {
		p.ProductivityCategory = p.Interpretation.Category
	}
	if p.LLMStatus == "" {
		p.LLMStatus = LLMStatusPending
	}
	if len(p.LLMRecommendations) == 0 {
		p.LLMRecommendations = JSONB([]byte("[]"))
	}
	if alg, ok := snap["algorithm"].(string); ok && alg != "" {
		p.Algorithm = alg
	}
	return nil
}

func (p *ProductivityPrediction) computeInterpretation(snap map[string]interface{}) *ScoreInterpretation {
	studyVal := p.StudyHours
	studyImputed := false
	sleepVal := SleepHoursMean
	sleepImputed := p.SleepHours == nil
	if p.SleepHours != nil {
		sleepVal = *p.SleepHours
	}
	phoneVal := PhoneHoursMean
	phoneImputed := p.PhoneUsageHours == nil
	if p.PhoneUsageHours != nil {
		phoneVal = *p.PhoneUsageHours
	}
	stressVal := StressLevelMean
	stressImputed := p.StressLevel == nil
	if p.StressLevel != nil {
		stressVal = float64(*p.StressLevel)
	}

	if snap != nil {
		if v, ok := snap["study_hours_supplied"].(float64); ok {
			studyVal = v
		}
		if b, ok := snap["study_hours_imputed"].(bool); ok {
			studyImputed = b
		}
		if v, ok := snap["sleep_hours_supplied"].(float64); ok {
			sleepVal = v
		}
		if b, ok := snap["sleep_hours_imputed"].(bool); ok {
			sleepImputed = b
		}
		if v, ok := snap["phone_usage_hours_supplied"].(float64); ok {
			phoneVal = v
		}
		if b, ok := snap["phone_usage_hours_imputed"].(bool); ok {
			phoneImputed = b
		}
		if v, ok := snap["stress_level_supplied"].(float64); ok {
			stressVal = v
		}
		if b, ok := snap["stress_level_imputed"].(bool); ok {
			stressImputed = b
		}
	}

	return BuildScoreInterpretation(
		p.PredictedScore,
		studyVal,
		sleepVal,
		phoneVal,
		stressVal,
		studyImputed,
		sleepImputed,
		phoneImputed,
		stressImputed,
	)
}
