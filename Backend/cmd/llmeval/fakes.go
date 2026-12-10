package main

// In-memory repositories that reproduce the SQL semantics of internal/repositories/*.go
// for the methods AIService and PredictionService actually call. Line refs point at the
// production query each fake mirrors.
//
// Unimplemented interface methods come from the embedded nil interface and panic when
// called. That is deliberate: the services swallow repository errors (e.g. `tasks, _, _ :=`
// in GenerateStudyPlan), so returning an error would hide an unexpected call; a panic
// fails the run loudly instead.

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"mindora/backend/internal/models"
	"mindora/backend/internal/repositories"
)

// fakeDB holds every fake repo so the harness can reset/seed them per item.
type fakeDB struct {
	Tasks       *fakeTaskRepo
	Study       *fakeStudyRepo
	Focus       *fakeFocusRepo
	Lifestyle   *fakeLifestyleRepo
	Predictions *fakePredictionRepo
}

func newFakeDB() *fakeDB {
	return &fakeDB{
		Tasks:       &fakeTaskRepo{},
		Study:       &fakeStudyRepo{},
		Focus:       &fakeFocusRepo{},
		Lifestyle:   &fakeLifestyleRepo{},
		Predictions: &fakePredictionRepo{},
	}
}

// Reset empties every table (used between items and for NO_CONTEXT).
func (db *fakeDB) Reset() {
	db.Tasks.Rows = nil
	db.Study.Rows = nil
	db.Focus.Rows = nil
	db.Lifestyle.Rows = nil
	db.Predictions.Rows = nil
}

// ---- tasks: repositories/task_repository.go:74-134 ----

type fakeTaskRepo struct {
	repositories.TaskRepository
	Rows []models.Task
}

func priorityRank(p string, desc bool) int {
	// CASE priority WHEN 'high' THEN 1 WHEN 'medium' THEN 2 WHEN 'low' THEN 3 ELSE 4 (desc); asc swaps high/low.
	switch p {
	case models.TaskPriorityHigh:
		if desc {
			return 1
		}
		return 3
	case models.TaskPriorityMedium:
		return 2
	case models.TaskPriorityLow:
		if desc {
			return 3
		}
		return 1
	}
	return 4
}

func (r *fakeTaskRepo) FindAll(_ context.Context, userID uuid.UUID, f repositories.TaskFilter) ([]models.Task, int64, error) {
	var out []models.Task
	for _, t := range r.Rows {
		if t.UserID != userID || t.DeletedAt.Valid { // GORM default scope excludes soft-deleted rows
			continue
		}
		if f.Status != "" && t.Status != f.Status {
			continue
		}
		if f.Priority != "" && t.Priority != f.Priority {
			continue
		}
		if f.Category != "" && strings.ToLower(t.Category) != strings.ToLower(f.Category) {
			continue
		}
		if f.Search != "" {
			s := strings.ToLower(f.Search)
			// LOWER(description) LIKE on NULL is NULL (no match).
			if !strings.Contains(strings.ToLower(t.Title), s) &&
				(t.Description == nil || !strings.Contains(strings.ToLower(*t.Description), s)) {
				continue
			}
		}
		out = append(out, t)
	}
	total := int64(len(out)) // Count runs before Order/Limit

	desc := strings.ToLower(f.SortOrder) != "asc"
	createdDesc := func(a, b models.Task) bool { return a.CreatedAt.After(b.CreatedAt) }
	var less func(a, b models.Task) bool
	switch f.SortBy {
	case "deadline": // deadline <dir> NULLS LAST, created_at DESC
		less = func(a, b models.Task) bool {
			switch {
			case a.Deadline == nil && b.Deadline == nil:
				return createdDesc(a, b)
			case a.Deadline == nil:
				return false
			case b.Deadline == nil:
				return true
			case !a.Deadline.Equal(*b.Deadline):
				if desc {
					return a.Deadline.After(*b.Deadline)
				}
				return a.Deadline.Before(*b.Deadline)
			}
			return createdDesc(a, b)
		}
	case "priority":
		less = func(a, b models.Task) bool {
			ra, rb := priorityRank(a.Priority, desc), priorityRank(b.Priority, desc)
			if ra != rb {
				return ra < rb
			}
			return createdDesc(a, b)
		}
	case "title":
		less = func(a, b models.Task) bool {
			if desc {
				return a.Title > b.Title
			}
			return a.Title < b.Title
		}
	case "created_at":
		less = func(a, b models.Task) bool {
			if desc {
				return a.CreatedAt.After(b.CreatedAt)
			}
			return a.CreatedAt.Before(b.CreatedAt)
		}
	default:
		less = createdDesc
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })

	if f.Offset > 0 {
		if f.Offset >= len(out) {
			out = nil
		} else {
			out = out[f.Offset:]
		}
	}
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out, total, nil
}

// ---- predictions: repositories/prediction_repository.go ----

type fakePredictionRepo struct {
	repositories.PredictionRepository
	Rows []models.ProductivityPrediction
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func round2p(x *float64) *float64 {
	if x == nil {
		return nil
	}
	v := round2(*x)
	return &v
}

// Create mirrors prediction_repository.go:33-41 and stores only DB columns, rounded to
// numeric(5,2)/numeric(4,2) like Postgres would (half away from zero, as math.Round).
func (r *fakePredictionRepo) Create(_ context.Context, p *models.ProductivityPrediction) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	var stress *int
	if p.StressLevel != nil {
		v := *p.StressLevel
		stress = &v
	}
	r.Rows = append(r.Rows, models.ProductivityPrediction{
		ID:               p.ID,
		UserID:           p.UserID,
		PredictedScore:   round2(p.PredictedScore),
		ModelVersion:     p.ModelVersion,
		StudyHours:       round2(p.StudyHours),
		SleepHours:       round2p(p.SleepHours),
		PhoneUsageHours:  round2p(p.PhoneUsageHours),
		StressLevel:      stress,
		FeaturesSnapshot: p.FeaturesSnapshot,
		PredictionDate:   p.PredictionDate,
		CreatedAt:        p.CreatedAt,
	})
	return nil
}

// loaded returns a copy with GORM's AfterFind hook applied (models/productivity_prediction.go:43-88).
func loaded(p models.ProductivityPrediction) *models.ProductivityPrediction {
	_ = p.AfterFind(nil) // hook ignores tx and never returns an error
	return &p
}

// FindByID: WHERE id = ? AND user_id = ? (prediction_repository.go:43-55).
func (r *fakePredictionRepo) FindByID(_ context.Context, id, userID uuid.UUID) (*models.ProductivityPrediction, error) {
	for _, p := range r.Rows {
		if p.ID == id && p.UserID == userID {
			return loaded(p), nil
		}
	}
	return nil, repositories.ErrPredictionNotFound
}

// FindLatest: WHERE user_id = ? ORDER BY created_at DESC, none -> nil, nil (prediction_repository.go:81-94).
func (r *fakePredictionRepo) FindLatest(_ context.Context, userID uuid.UUID) (*models.ProductivityPrediction, error) {
	var best *models.ProductivityPrediction
	for i := range r.Rows {
		p := &r.Rows[i]
		if p.UserID == userID && (best == nil || p.CreatedAt.After(best.CreatedAt)) {
			best = p
		}
	}
	if best == nil {
		return nil, nil
	}
	return loaded(*best), nil
}

// ---- lifestyle: repositories/lifestyle_repository.go:33-46 ----

type fakeLifestyleRepo struct {
	repositories.LifestyleRepository
	Rows []models.LifestyleRecord
}

func (r *fakeLifestyleRepo) FindByDate(_ context.Context, userID uuid.UUID, date time.Time) (*models.LifestyleRecord, error) {
	day := date.Format("2006-01-02") // formatted in the caller's location, as production does
	for _, rec := range r.Rows {
		if rec.UserID == userID && !rec.DeletedAt.Valid && rec.RecordDate.Format("2006-01-02") == day {
			c := rec
			return &c, nil
		}
	}
	return nil, repositories.ErrLifestyleRecordNotFound
}

// ---- study: repositories/study_repository.go:147-164 ----

type fakeStudyRepo struct {
	repositories.StudyRepository
	Rows []models.StudySession
}

func inRange(t, start, end time.Time) bool { return !t.Before(start) && !t.After(end) }

func (r *fakeStudyRepo) GetDailyStatistics(_ context.Context, userID uuid.UUID, start, end time.Time) (*repositories.StudyDailyStats, error) {
	st := &repositories.StudyDailyStats{}
	for _, s := range r.Rows {
		if s.UserID == userID && s.Status == models.StudyStatusCompleted && inRange(s.StartedAt, start, end) {
			st.TotalCompletedSeconds += int64(s.DurationSeconds)
			st.CompletedSessionsCount++
		}
	}
	return st, nil
}

// ---- focus: repositories/focus_repository.go:134-164 ----

type fakeFocusRepo struct {
	repositories.FocusRepository
	Rows []models.FocusSession
}

func (r *fakeFocusRepo) GetDailyStatistics(_ context.Context, userID uuid.UUID, start, end time.Time) (*repositories.FocusDailyStats, error) {
	st := &repositories.FocusDailyStats{}
	for _, s := range r.Rows {
		if s.UserID != userID || s.Status != models.FocusStatusCompleted || !inRange(s.StartedAt, start, end) {
			continue
		}
		switch s.SessionType {
		case models.FocusTypeWork:
			st.CompletedFocusMinutes += int64(s.DurationMinutes)
			st.CompletedFocusCount++
			st.TotalInterruptions += int64(s.InterruptionCount)
		case models.FocusTypeBreak:
			st.CompletedBreakMinutes += int64(s.DurationMinutes)
			st.CompletedBreaksCount++
			st.TotalInterruptions += int64(s.InterruptionCount)
		}
	}
	return st, nil
}
