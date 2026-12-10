package main

// Expectations below are derived from the SQL in internal/repositories/*.go, not from the fakes.

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mindora/backend/internal/models"
	"mindora/backend/internal/repositories"
)

var (
	ctx   = context.Background()
	userA = uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	userB = uuid.MustParse("00000000-0000-0000-0000-00000000000b")
	t0    = time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
)

func task(title, status, prio string, createdMin int, user uuid.UUID) models.Task {
	return models.Task{ID: uuid.New(), UserID: user, Title: title, Status: status, Priority: prio,
		Category: "Study", CreatedAt: t0.Add(time.Duration(createdMin) * time.Minute)}
}

func titles(ts []models.Task) []string {
	var out []string
	for _, t := range ts {
		out = append(out, t.Title)
	}
	return out
}

// Chat context query: FindAll{Status: pending, Limit: 3}, default ORDER BY created_at DESC.
func TestTaskFindAll_ChatPendingLimit3(t *testing.T) {
	deleted := task("deleted-newest", "pending", "high", 100, userA)
	deleted.DeletedAt = gorm.DeletedAt{Time: t0, Valid: true}
	r := &fakeTaskRepo{Rows: []models.Task{
		task("p1", "pending", "low", 1, userA),
		task("p2", "pending", "high", 2, userA),
		task("done", "completed", "high", 50, userA),
		task("p3", "pending", "medium", 3, userA),
		task("p4", "pending", "low", 4, userA),
		task("other-user", "pending", "high", 99, userB),
		deleted,
	}}
	got, total, err := r.FindAll(ctx, userA, repositories.TaskFilter{Status: models.TaskStatusPending, Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"p4", "p3", "p2"}; !reflect.DeepEqual(titles(got), want) {
		t.Fatalf("got %v want %v", titles(got), want)
	}
	if total != 4 { // COUNT runs before LIMIT
		t.Fatalf("total=%d want 4", total)
	}
}

// StudyPlan query: FindAll{Limit:10, SortBy:priority, SortOrder:desc}, no status filter.
func TestTaskFindAll_StudyPlanPriorityDescLimit10(t *testing.T) {
	var rows []models.Task
	prios := []string{"low", "high", "medium", "urgent", "high", "low", "medium", "high", "low", "medium", "high", "low"}
	statuses := []string{"pending", "completed", "in_progress", "cancelled"}
	for i, p := range prios {
		rows = append(rows, task(string(rune('a'+i)), statuses[i%4], p, i, userA))
	}
	r := &fakeTaskRepo{Rows: rows}
	got, total, _ := r.FindAll(ctx, userA, repositories.TaskFilter{Limit: 10, SortBy: "priority", SortOrder: "desc"})
	// high (created desc): k,h,e,b ; medium: j,g,c ; low: l,i,f (a cut by limit) ; urgent (ELSE 4) cut.
	want := []string{"k", "h", "e", "b", "j", "g", "c", "l", "i", "f"}
	if !reflect.DeepEqual(titles(got), want) {
		t.Fatalf("got %v want %v", titles(got), want)
	}
	if total != 12 {
		t.Fatalf("total=%d", total)
	}
	// asc swaps high/low, ELSE stays last.
	got, _, _ = r.FindAll(ctx, userA, repositories.TaskFilter{SortBy: "priority", SortOrder: "asc"})
	if got[0].Title != "l" || got[len(got)-1].Title != "d" {
		t.Fatalf("asc order wrong: %v", titles(got))
	}
}

func TestTaskFindAll_DeadlineNullsLastAndSearch(t *testing.T) {
	d1, d2 := t0.Add(24*time.Hour), t0.Add(48*time.Hour)
	desc := "Bab 3 Kalkulus"
	a := task("A", "pending", "low", 1, userA)
	a.Deadline = &d2
	b := task("B", "pending", "low", 2, userA)
	c := task("C", "pending", "low", 3, userA)
	c.Deadline = &d1
	c.Description = &desc
	r := &fakeTaskRepo{Rows: []models.Task{a, b, c}}
	got, _, _ := r.FindAll(ctx, userA, repositories.TaskFilter{SortBy: "deadline", SortOrder: "desc"})
	if want := []string{"A", "C", "B"}; !reflect.DeepEqual(titles(got), want) {
		t.Fatalf("desc: %v", titles(got))
	}
	got, _, _ = r.FindAll(ctx, userA, repositories.TaskFilter{SortBy: "deadline"}) // SortOrder "" -> DESC
	if got[2].Title != "B" {
		t.Fatalf("NULLS LAST violated: %v", titles(got))
	}
	got, _, _ = r.FindAll(ctx, userA, repositories.TaskFilter{SortBy: "deadline", SortOrder: "asc"})
	if want := []string{"C", "A", "B"}; !reflect.DeepEqual(titles(got), want) {
		t.Fatalf("asc: %v", titles(got))
	}
	got, total, _ := r.FindAll(ctx, userA, repositories.TaskFilter{Search: "KALKULUS"})
	if total != 1 || got[0].Title != "C" {
		t.Fatalf("search: %v", titles(got))
	}
	got, _, _ = r.FindAll(ctx, userA, repositories.TaskFilter{Limit: 1, Offset: 1})
	if want := []string{"B"}; !reflect.DeepEqual(titles(got), want) {
		t.Fatalf("offset: %v", titles(got))
	}
}

func snapshot(label string, baseline bool) string {
	if baseline {
		return `{"prediction_state":"baseline","state_label":"` + label + `","is_baseline":true}`
	}
	return `{"prediction_state":"personalized","state_label":"` + label + `","is_baseline":false}`
}

func TestPrediction_FindByIDRejectsOtherUser(t *testing.T) {
	r := &fakePredictionRepo{}
	p := &models.ProductivityPrediction{UserID: userB, PredictedScore: 61.234, FeaturesSnapshot: snapshot("Personalized Estimate", false)}
	_ = r.Create(ctx, p)
	if _, err := r.FindByID(ctx, p.ID, userA); !errors.Is(err, repositories.ErrPredictionNotFound) {
		t.Fatalf("expected ErrPredictionNotFound, got %v", err)
	}
	got, err := r.FindByID(ctx, p.ID, userB)
	if err != nil || got.PredictedScore != 61.23 {
		t.Fatalf("owner read failed: %v %+v", err, got)
	}
}

func TestPrediction_FindLatestOrderAndAfterFind(t *testing.T) {
	r := &fakePredictionRepo{}
	if p, err := r.FindLatest(ctx, userA); p != nil || err != nil {
		t.Fatalf("empty repo must return nil,nil; got %v %v", p, err)
	}
	sleep := 7.0
	_ = r.Create(ctx, &models.ProductivityPrediction{UserID: userA, PredictedScore: 40, CreatedAt: t0,
		FeaturesSnapshot: snapshot("Personalized Estimate", false), StateLabel: "virtual-must-not-persist"})
	_ = r.Create(ctx, &models.ProductivityPrediction{UserID: userA, PredictedScore: 55, CreatedAt: t0.Add(time.Hour),
		SleepHours: &sleep, FeaturesSnapshot: snapshot("Baseline Estimate", true)})
	_ = r.Create(ctx, &models.ProductivityPrediction{UserID: userB, PredictedScore: 99, CreatedAt: t0.Add(2 * time.Hour),
		FeaturesSnapshot: snapshot("Personalized Estimate", false)})
	if r.Rows[0].StateLabel != "" {
		t.Fatal("virtual fields must not be stored")
	}
	got, _ := r.FindLatest(ctx, userA)
	if got.PredictedScore != 55 || got.StateLabel != "Baseline Estimate" || !got.IsBaseline || got.Interpretation == nil {
		t.Fatalf("FindLatest/AfterFind wrong: %+v", got)
	}
	// Legacy row without snapshot: AfterFind fallback derives baseline from NULL columns.
	r2 := &fakePredictionRepo{}
	_ = r2.Create(ctx, &models.ProductivityPrediction{UserID: userA, PredictedScore: 50})
	got, _ = r2.FindLatest(ctx, userA)
	if got.StateLabel != "Baseline Estimate" || !got.IsBaseline {
		t.Fatalf("legacy fallback wrong: %+v", got)
	}
}

func TestLifestyle_FindByDateUTCAndIsolation(t *testing.T) {
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	s := 7.5
	del := models.LifestyleRecord{UserID: userA, RecordDate: day.AddDate(0, 0, 1), SleepHours: &s,
		DeletedAt: gorm.DeletedAt{Time: t0, Valid: true}}
	r := &fakeLifestyleRepo{Rows: []models.LifestyleRecord{
		{UserID: userB, RecordDate: day, SleepHours: &s},
		{UserID: userA, RecordDate: day, SleepHours: &s},
		del,
	}}
	got, err := r.FindByDate(ctx, userA, time.Date(2026, 12, 10, 23, 59, 0, 0, time.UTC))
	if err != nil || got.UserID != userA {
		t.Fatalf("lookup by UTC date failed: %v", err)
	}
	if _, err := r.FindByDate(ctx, userA, day.AddDate(0, 0, 1)); !errors.Is(err, repositories.ErrLifestyleRecordNotFound) {
		t.Fatalf("soft-deleted row must be invisible, got %v", err)
	}
	// 2026-12-11 01:00 in UTC+7 is still 2026-12-10 in UTC, but production formats in the caller's location.
	jkt := time.FixedZone("WIB", 7*3600)
	if _, err := r.FindByDate(ctx, userA, time.Date(2026, 12, 11, 1, 0, 0, 0, jkt)); err == nil {
		t.Fatal("date must be formatted in the caller's location")
	}
}

func TestStudyAndFocus_DailyStatisticsRange(t *testing.T) {
	start := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 10, 23, 59, 59, 999999999, time.UTC)
	st := &fakeStudyRepo{Rows: []models.StudySession{
		{UserID: userA, Status: "completed", DurationSeconds: 1800, StartedAt: start}, // inclusive start
		{UserID: userA, Status: "completed", DurationSeconds: 600, StartedAt: end},    // inclusive end
		{UserID: userA, Status: "completed", DurationSeconds: 999, StartedAt: end.Add(time.Nanosecond)},
		{UserID: userA, Status: "active", DurationSeconds: 999, StartedAt: start.Add(time.Hour)},
		{UserID: userB, Status: "completed", DurationSeconds: 999, StartedAt: start.Add(time.Hour)},
	}}
	s, _ := st.GetDailyStatistics(ctx, userA, start, end)
	if s.TotalCompletedSeconds != 2400 || s.CompletedSessionsCount != 2 {
		t.Fatalf("study stats %+v", s)
	}
	if s, _ := st.GetDailyStatistics(ctx, uuid.New(), start, end); s == nil || s.CompletedSessionsCount != 0 {
		t.Fatal("empty result must be non-nil zero stats (COUNT/COALESCE)")
	}
	fr := &fakeFocusRepo{Rows: []models.FocusSession{
		{UserID: userA, SessionType: "focus", Status: "completed", DurationMinutes: 25, InterruptionCount: 2, StartedAt: start.Add(time.Hour)},
		{UserID: userA, SessionType: "focus", Status: "completed", DurationMinutes: 25, InterruptionCount: 1, StartedAt: start.Add(2 * time.Hour)},
		{UserID: userA, SessionType: "break", Status: "completed", DurationMinutes: 5, InterruptionCount: 1, StartedAt: start.Add(3 * time.Hour)},
		{UserID: userA, SessionType: "focus", Status: "abandoned", DurationMinutes: 25, InterruptionCount: 9, StartedAt: start.Add(time.Hour)},
		{UserID: userA, SessionType: "focus", Status: "completed", DurationMinutes: 25, StartedAt: start.Add(-time.Second)},
		{UserID: userB, SessionType: "focus", Status: "completed", DurationMinutes: 25, StartedAt: start.Add(time.Hour)},
	}}
	f, _ := fr.GetDailyStatistics(ctx, userA, start, end)
	want := &repositories.FocusDailyStats{CompletedFocusMinutes: 50, CompletedFocusCount: 2,
		CompletedBreakMinutes: 5, CompletedBreaksCount: 1, TotalInterruptions: 4}
	if !reflect.DeepEqual(f, want) {
		t.Fatalf("focus stats %+v want %+v", f, want)
	}
}
