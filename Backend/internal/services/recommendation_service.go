package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"mindora/backend/internal/models"
	"mindora/backend/internal/repositories"
)

type RecommendationOverview struct {
	Items            []models.Recommendation             `json:"items"`
	History          []models.Recommendation             `json:"history"`
	Summary          *repositories.RecommendationSummary `json:"summary"`
	Total            int                                 `json:"total"`
	UserDataTier     string                              `json:"user_data_tier"`
	LatestPrediction *models.ProductivityPrediction      `json:"latest_prediction,omitempty"`
	AnalysisHistory  []models.ProductivityPrediction     `json:"analysis_history"`
}

type RecommendationService interface {
	GetRecommendations(ctx context.Context, userID uuid.UUID, evaluate bool) ([]models.Recommendation, string, error)
	GetRecommendationsOverview(ctx context.Context, userID uuid.UUID, evaluate bool) (*RecommendationOverview, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, userID uuid.UUID, status string) (*models.Recommendation, error)
}

type recommendationService struct {
	recRepo        repositories.RecommendationRepository
	taskRepo       repositories.TaskRepository
	studyRepo      repositories.StudyRepository
	focusRepo      repositories.FocusRepository
	lifestyleRepo  repositories.LifestyleRepository
	predictionRepo repositories.PredictionRepository
	userRepo       repositories.UserRepository
}

func NewRecommendationService(
	recRepo repositories.RecommendationRepository,
	taskRepo repositories.TaskRepository,
	studyRepo repositories.StudyRepository,
	focusRepo repositories.FocusRepository,
	lifestyleRepo repositories.LifestyleRepository,
	predictionRepo repositories.PredictionRepository,
	userRepo repositories.UserRepository,
) RecommendationService {
	return &recommendationService{
		recRepo:        recRepo,
		taskRepo:       taskRepo,
		studyRepo:      studyRepo,
		focusRepo:      focusRepo,
		lifestyleRepo:  lifestyleRepo,
		predictionRepo: predictionRepo,
		userRepo:       userRepo,
	}
}

func (s *recommendationService) GetRecommendations(ctx context.Context, userID uuid.UUID, evaluate bool) ([]models.Recommendation, string, error) {
	overview, err := s.GetRecommendationsOverview(ctx, userID, evaluate)
	if err != nil {
		return nil, "", err
	}
	return overview.Items, overview.UserDataTier, nil
}

func (s *recommendationService) GetRecommendationsOverview(ctx context.Context, userID uuid.UUID, evaluate bool) (*RecommendationOverview, error) {
	now := time.Now().UTC()

	// 1. Expire past valid recommendations
	if err := s.recRepo.ExpirePastValid(ctx, userID, now); err != nil {
		return nil, fmt.Errorf("failed to clean expired recommendations: %w", err)
	}

	// 2. Query user metadata for tier resolution
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user context: %w", err)
	}

	userCreatedAt := user.CreatedAt
	if userCreatedAt.IsZero() {
		userCreatedAt = now
	}

	// 3. Resolve user data tier
	tier, err := s.resolveUserDataTier(ctx, userID, userCreatedAt, now)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve user tier: %w", err)
	}

	// 4. If evaluate is requested, execute rule evaluation pipeline
	if evaluate {
		if err := s.evaluateRules(ctx, userID, userCreatedAt, tier, now); err != nil {
			return nil, fmt.Errorf("failed to evaluate recommendation rules: %w", err)
		}
	}

	// 5. Query active recommendations (status = 'pending' AND valid_until > now)
	activeRecs, err := s.recRepo.FindActive(ctx, userID, now)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve active recommendations: %w", err)
	}

	// 6. Real-time task verification for REC-TASK-001
	var verifiedRecs []models.Recommendation
	for _, rec := range activeRecs {
		if rec.RuleID == "REC-TASK-001" {
			hasOverdue, checkErr := s.hasOverdueHighPriorityTasks(ctx, userID, now)
			if checkErr == nil && !hasOverdue {
				_ = s.recRepo.InvalidatePendingByID(ctx, rec.ID, userID)
				continue
			}
		}
		verifiedRecs = append(verifiedRecs, rec)
	}

	// 7. Enforce cognitive load cap: at most 3 active recommendations shown at once
	if len(verifiedRecs) > 3 {
		verifiedRecs = verifiedRecs[:3]
	}
	if verifiedRecs == nil {
		verifiedRecs = []models.Recommendation{}
	}

	// 8. Query persisted recommendation history & summary counts strictly for this user
	historyRecs, err := s.recRepo.FindHistory(ctx, userID, 30)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve recommendation history: %w", err)
	}
	if historyRecs == nil {
		historyRecs = []models.Recommendation{}
	}

	summary, err := s.recRepo.GetSummaryCounts(ctx, userID, now)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve recommendation summary: %w", err)
	}

	latestPred, _ := s.predictionRepo.FindLatest(ctx, userID)
	analysisHistory, _, predHistErr := s.predictionRepo.FindHistory(ctx, userID, 30, 0)
	if predHistErr != nil || analysisHistory == nil {
		analysisHistory = []models.ProductivityPrediction{}
	}

	predIDs := make([]uuid.UUID, 0, len(analysisHistory)+1)
	seenPred := make(map[uuid.UUID]struct{})
	for i := range analysisHistory {
		seenPred[analysisHistory[i].ID] = struct{}{}
		predIDs = append(predIDs, analysisHistory[i].ID)
	}
	if latestPred != nil {
		if _, exists := seenPred[latestPred.ID]; !exists {
			predIDs = append(predIDs, latestPred.ID)
		}
	}

	if len(predIDs) > 0 {
		if linkedRecs, linkErr := s.recRepo.FindByPredictionIDs(ctx, userID, predIDs); linkErr == nil && len(linkedRecs) > 0 {
			byPred := make(map[uuid.UUID][]models.Recommendation)
			for _, rec := range linkedRecs {
				if rec.PredictionID != nil {
					byPred[*rec.PredictionID] = append(byPred[*rec.PredictionID], rec)
				}
			}
			for i := range analysisHistory {
				if linked, ok := byPred[analysisHistory[i].ID]; ok {
					analysisHistory[i].LinkedRecommendations = linked
				}
			}
			if latestPred != nil {
				if linked, ok := byPred[latestPred.ID]; ok {
					latestPred.LinkedRecommendations = linked
				}
			}
		}
	}

	return &RecommendationOverview{
		Items:            verifiedRecs,
		History:          historyRecs,
		Summary:          summary,
		Total:            len(verifiedRecs),
		UserDataTier:     tier,
		LatestPrediction: latestPred,
		AnalysisHistory:  analysisHistory,
	}, nil
}

func (s *recommendationService) UpdateStatus(ctx context.Context, id uuid.UUID, userID uuid.UUID, status string) (*models.Recommendation, error) {
	now := time.Now().UTC()
	var dismissedUntil *time.Time

	switch status {
	case models.RecStatusDismissed:
		cooldown := now.Add(48 * time.Hour)
		dismissedUntil = &cooldown
	case models.RecStatusCompleted:
		dismissedUntil = nil
	default:
		return nil, fmt.Errorf("invalid recommendation status update: %s", status)
	}

	return s.recRepo.UpdateStatus(ctx, id, userID, status, dismissedUntil)
}

func (s *recommendationService) isRecommendationResolved(ctx context.Context, userID uuid.UUID, evalKey string) (bool, error) {
	if completed, err := s.recRepo.FindByEvaluationKeyAndStatus(ctx, userID, evalKey, models.RecStatusCompleted); err != nil {
		return false, err
	} else if completed != nil {
		return true, nil
	}
	if scheduled, err := s.recRepo.FindByEvaluationKeyAndStatus(ctx, userID, evalKey, models.RecStatusScheduled); err != nil {
		return false, err
	} else if scheduled != nil {
		return true, nil
	}
	return false, nil
}

// =========================================================================
// Deterministic Tier Resolution (Waterfall Specification)
// =========================================================================

func (s *recommendationService) resolveUserDataTier(ctx context.Context, userID uuid.UUID, userCreatedAt, now time.Time) (string, error) {
	accountAgeDays := int(math.Floor(now.Sub(userCreatedAt).Hours() / 24.0))

	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	sevenDaysAgo := todayStart.AddDate(0, 0, -6)

	studySessions, err := s.studyRepo.FindCompletedSessions(ctx, userID, sevenDaysAgo, now)
	if err != nil {
		return "", err
	}
	activeStudyDates := make(map[string]struct{})
	hasActivityToday := false
	for _, sess := range studySessions {
		if sess.DurationSeconds >= 600 {
			dateKey := sess.StartedAt.UTC().Format("2006-01-02")
			activeStudyDates[dateKey] = struct{}{}
		}
		if sess.StartedAt.UTC().After(todayStart) {
			hasActivityToday = true
		}
	}
	activeStudyDaysPast7 := len(activeStudyDates)

	lifestyleRecords, err := s.lifestyleRepo.FindByDateRange(ctx, userID, sevenDaysAgo, now)
	if err != nil {
		return "", err
	}
	recordedLifestyleDaysPast7 := len(lifestyleRecords)
	for _, lr := range lifestyleRecords {
		if lr.RecordDate.UTC().Equal(todayStart) || lr.RecordDate.UTC().After(todayStart) {
			hasActivityToday = true
		}
	}

	focusIntervals, err := s.focusRepo.FindCompletedIntervals(ctx, userID, todayStart, now)
	if err == nil && len(focusIntervals) > 0 {
		hasActivityToday = true
	}

	fourteenDaysAgo := todayStart.AddDate(0, 0, -14)
	yesterdayEnd := todayStart.Add(-time.Nanosecond)
	predictionHistory, _, predErr := s.predictionRepo.FindHistory(ctx, userID, 30, 0)
	personalizedDaysPast14 := 0
	if predErr == nil {
		distinctPersonalizedDates := make(map[string]struct{})
		for _, pred := range predictionHistory {
			if pred.PredictionDate.After(fourteenDaysAgo.AddDate(0, 0, -1)) && pred.PredictionDate.Before(yesterdayEnd.Add(time.Second)) {
				if !pred.IsBaseline && len(pred.UnrecordedFeatures) == 0 {
					dateKey := pred.PredictionDate.Format("2006-01-02")
					distinctPersonalizedDates[dateKey] = struct{}{}
				}
			}
		}
		personalizedDaysPast14 = len(distinctPersonalizedDates)
	}

	if accountAgeDays >= 14 && personalizedDaysPast14 >= 3 {
		return "longitudinal", nil
	}

	if activeStudyDaysPast7 >= 4 || recordedLifestyleDaysPast7 >= 4 {
		return "calibrated", nil
	}

	if hasActivityToday || (activeStudyDaysPast7 >= 1 && activeStudyDaysPast7 < 4) {
		return "nascent", nil
	}

	if accountAgeDays <= 2 {
		return "cold_start", nil
	}
	return "dormant", nil
}

// =========================================================================
// Rule Evaluation Pipeline
// =========================================================================

func (s *recommendationService) evaluateRules(ctx context.Context, userID uuid.UUID, userCreatedAt time.Time, tier string, now time.Time) error {
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	todayEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, time.UTC)

	// Rule 1: REC-TASK-001 — Overdue High-Priority Deadlines
	if err := s.evaluateRecTask001(ctx, userID, now); err != nil {
		return err
	}

	// Rule 2: REC-SLEEP-001 — Multi-Day Sleep Deficit (< 6.0h over >= 3 recorded days)
	if tier == "calibrated" || tier == "longitudinal" {
		if err := s.evaluateRecSleep001(ctx, userID, todayStart, todayEnd, now); err != nil {
			return err
		}
	}

	// Rule 3: REC-COLD-001 — Daily Habit Calibration Prompt (active when today's habits are unrecorded or latest prediction is baseline)
	if tier == "cold_start" || tier == "nascent" || tier == "calibrated" || tier == "dormant" {
		if err := s.evaluateRecCold001(ctx, userID, todayStart, todayEnd, now); err != nil {
			return err
		}
	}

	// Rule 4: REC-BREAK-001 — Focus-to-Break Ratio Imbalance
	if tier == "nascent" || tier == "calibrated" || tier == "longitudinal" {
		if err := s.evaluateRecBreak001(ctx, userID, todayStart, todayEnd, now); err != nil {
			return err
		}
	}

	// Rule 5: REC-STUDY-001 — Study Consistency & Habit Cadence
	if tier == "calibrated" || tier == "longitudinal" {
		if err := s.evaluateRecStudy001(ctx, userID, userCreatedAt, todayStart, todayEnd, now); err != nil {
			return err
		}
	}

	// Rule 6: REC-SCORE-001 — Productivity Score Driver Intervention (linked to actual latest ML prediction)
	if err := s.evaluateRecScore001(ctx, userID, todayStart, todayEnd, now); err != nil {
		return err
	}

	// Rule 7: REC-PHONE-001 — High Smartphone Screen Time (>= 5.0h across recorded days in past 7d)
	if err := s.evaluateRecPhone001(ctx, userID, todayStart, todayEnd, now); err != nil {
		return err
	}

	// Rule 8: REC-STRESS-001 — Elevated Self-Reported Stress (>= 7/10 in recent lifestyle log)
	if err := s.evaluateRecStress001(ctx, userID, todayStart, todayEnd, now); err != nil {
		return err
	}

	return nil
}

// -----------------------------------------------------------------------------
// Rule 1 Implementation: REC-TASK-001
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecTask001(ctx context.Context, userID uuid.UUID, now time.Time) error {
	ruleID := "REC-TASK-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	tasks, _, err := s.taskRepo.FindAll(ctx, userID, repositories.TaskFilter{
		Priority: models.TaskPriorityHigh,
		Limit:    100,
	})
	if err != nil {
		return err
	}

	var overdueTasks []models.Task
	for _, t := range tasks {
		if (t.Status == models.TaskStatusPending || t.Status == models.TaskStatusInProgress) &&
			t.Deadline != nil && t.Deadline.Before(now) {
			overdueTasks = append(overdueTasks, t)
		}
	}

	if len(overdueTasks) == 0 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	topTask := overdueTasks[0]
	for _, t := range overdueTasks {
		if t.Deadline.Before(*topTask.Deadline) {
			topTask = t
		}
	}

	evalKey := fmt.Sprintf("REC-TASK-001:%s:%s", userID.String(), topTask.ID.String())

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	deadlineFormatted := topTask.Deadline.In(time.FixedZone("WIB", 7*3600)).Format("02 Jan 2006, 15:04 WIB")

	evidenceMap := map[string]interface{}{
		"jumlah_tugas_terlewat": len(overdueTasks),
		"tugas_paling_mendesak": topTask.Title,
		"kategori_tugas":        topTask.Category,
		"tenggat_waktu":         deadlineFormatted,
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	actionRoute := "/tasks"
	actionLabel := "Tinjau Tugas"
	validUntil := now.Add(24 * time.Hour)

	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		RuleID:                ruleID,
		Category:              "Tugas & Tenggat",
		Priority:              models.RecPriorityCritical,
		Title:                 "Segera Selesaikan Tugas Prioritas Tinggi yang Terlewat",
		Message:               fmt.Sprintf("Anda memiliki %d tugas prioritas tinggi yang melewati tenggat, termasuk \"%s\" (Tenggat: %s).", len(overdueTasks), topTask.Title, deadlineFormatted),
		Explanation:           "Tugas mendesak yang menumpuk mudah memicu beban pikiran saat belajar materi lain. Menyelesaikan atau menjadwalkan ulang tugas paling mendesak membantu fokus Anda kembali tenang.",
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &actionRoute,
		ActionLabel:           &actionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: now,
		EvaluationPeriodEnd:   now.Add(24 * time.Hour),
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}

func (s *recommendationService) hasOverdueHighPriorityTasks(ctx context.Context, userID uuid.UUID, now time.Time) (bool, error) {
	tasks, _, err := s.taskRepo.FindAll(ctx, userID, repositories.TaskFilter{
		Priority: models.TaskPriorityHigh,
		Limit:    100,
	})
	if err != nil {
		return false, err
	}
	for _, t := range tasks {
		if (t.Status == models.TaskStatusPending || t.Status == models.TaskStatusInProgress) &&
			t.Deadline != nil && t.Deadline.Before(now) {
			return true, nil
		}
	}
	return false, nil
}

// -----------------------------------------------------------------------------
// Rule 2 Implementation: REC-SLEEP-001
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecSleep001(ctx context.Context, userID uuid.UUID, todayStart, todayEnd, now time.Time) error {
	ruleID := "REC-SLEEP-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	startDate := todayStart.AddDate(0, 0, -6)
	records, err := s.lifestyleRepo.FindByDateRange(ctx, userID, startDate, todayEnd)
	if err != nil {
		return err
	}

	recordedDays := 0
	totalSleepHours := 0.0

	for _, r := range records {
		if r.SleepHours != nil {
			recordedDays++
			totalSleepHours += *r.SleepHours
		}
	}

	if recordedDays < 3 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	avgSleep := totalSleepHours / float64(recordedDays)
	if avgSleep >= 6.00 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	dateStartStr := startDate.Format("2006-01-02")
	dateEndStr := todayStart.Format("2006-01-02")
	evalKey := fmt.Sprintf("REC-SLEEP-001:%s:%s:%s", userID.String(), dateStartStr, dateEndStr)

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	evidenceMap := map[string]interface{}{
		"rata_rata_tidur_jam":    math.Round(avgSleep*100) / 100,
		"jumlah_hari_tercatat":   recordedDays,
		"periode_evaluasi_hari":  7,
		"target_referensi_sehat": "7.0 – 8.5 jam per malam",
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	actionRoute := "/lifestyle"
	actionLabel := "Catat Pola Tidur"
	validUntil := now.Add(48 * time.Hour)

	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		RuleID:                ruleID,
		Category:              "Tidur & Istirahat",
		Priority:              models.RecPriorityCritical,
		Title:                 "Rata-rata Durasi Tidur Masih di Bawah Kebutuhan Ideal",
		Message:               fmt.Sprintf("Durasi tidur Anda rata-rata %.1f jam dalam %d hari terakhir yang tercatat.", avgSleep, recordedDays),
		Explanation:           "Tidur di bawah 6 jam secara berturut-turut menurunkan daya ingat kerja, memperlambat pemahaman materi, dan membuat aktivitas belajar terasa jauh lebih berat.",
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &actionRoute,
		ActionLabel:           &actionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: startDate,
		EvaluationPeriodEnd:   todayEnd,
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}

// -----------------------------------------------------------------------------
// Rule 3 Implementation: REC-COLD-001
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecCold001(ctx context.Context, userID uuid.UUID, todayStart, todayEnd, now time.Time) error {
	ruleID := "REC-COLD-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	todayLifestyle, err := s.lifestyleRepo.FindByDate(ctx, userID, todayStart)
	if err != nil && !errorsIsLifestyleNotFound(err) {
		return err
	}

	latestPred, err := s.predictionRepo.FindLatest(ctx, userID)
	if err != nil {
		return err
	}

	var unrecordedFeatures []string
	var unrecordedLabels []string
	if todayLifestyle == nil {
		unrecordedFeatures = []string{"sleep_hours", "phone_usage_hours", "stress_level"}
		unrecordedLabels = []string{"durasi tidur", "waktu layar ponsel", "tingkat stres"}
	} else {
		if todayLifestyle.SleepHours == nil {
			unrecordedFeatures = append(unrecordedFeatures, "sleep_hours")
			unrecordedLabels = append(unrecordedLabels, "durasi tidur")
		}
		if todayLifestyle.PhoneUsageHours == nil {
			unrecordedFeatures = append(unrecordedFeatures, "phone_usage_hours")
			unrecordedLabels = append(unrecordedLabels, "waktu layar ponsel")
		}
		if todayLifestyle.StressLevel == nil {
			unrecordedFeatures = append(unrecordedFeatures, "stress_level")
			unrecordedLabels = append(unrecordedLabels, "tingkat stres")
		}
	}

	isTriggered := false
	if len(unrecordedFeatures) > 0 {
		isTriggered = true
	} else if latestPred == nil || latestPred.IsBaseline {
		isTriggered = true
	}

	if !isTriggered {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	todayStr := todayStart.Format("2006-01-02")
	evalKey := fmt.Sprintf("REC-COLD-001:%s:%s:calibration", userID.String(), todayStr)

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	unrecordedFormatted := "kebiasaan harian (tidur, waktu layar ponsel, tingkat stres)"
	if len(unrecordedLabels) > 0 {
		unrecordedFormatted = strings.Join(unrecordedLabels, ", ")
	}

	evidenceMap := map[string]interface{}{
		"data_belum_tercatat": unrecordedLabels,
		"tanggal_evaluasi":    todayStr,
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	actionRoute := "/lifestyle"
	actionLabel := "Lengkapi Kebiasaan"
	validUntil := now.Add(48 * time.Hour)

	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		RuleID:                ruleID,
		Category:              "Gaya Hidup",
		Priority:              models.RecPriorityMedium,
		Title:                 "Lengkapi Catatan Kebiasaan Hari Ini",
		Message:               fmt.Sprintf("Catatan %s hari ini belum lengkap sehingga estimasi skor produktivitas masih memakai nilai acuan.", unrecordedFormatted),
		Explanation:           "Dengan mencatat durasi tidur, waktu layar ponsel, dan tingkat stres setiap hari, Mindora dapat menghitung estimasi produktivitas yang lebih akurat dan memberi saran yang benar-benar sesuai kondisi Anda.",
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &actionRoute,
		ActionLabel:           &actionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: todayStart,
		EvaluationPeriodEnd:   todayEnd,
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}

func errorsIsLifestyleNotFound(err error) bool {
	return err != nil && (err == repositories.ErrLifestyleRecordNotFound || strings.Contains(err.Error(), "not found"))
}

// -----------------------------------------------------------------------------
// Rule 4 Implementation: REC-BREAK-001
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecBreak001(ctx context.Context, userID uuid.UUID, todayStart, todayEnd, now time.Time) error {
	ruleID := "REC-BREAK-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	dailyStats, err := s.focusRepo.GetDailyStatistics(ctx, userID, todayStart, todayEnd)
	if err != nil {
		return err
	}

	focusMinutes := dailyStats.CompletedFocusMinutes
	breakMinutes := dailyStats.CompletedBreakMinutes

	if focusMinutes < 100 || breakMinutes >= 10 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	dateStr := todayStart.Format("2006-01-02")
	evalKey := fmt.Sprintf("REC-BREAK-001:%s:%s", userID.String(), dateStr)

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	breakRatioPct := 0.0
	if focusMinutes > 0 {
		breakRatioPct = math.Round((float64(breakMinutes)/float64(focusMinutes))*1000) / 10
	}

	evidenceMap := map[string]interface{}{
		"durasi_fokus_hari_ini_menit":     focusMinutes,
		"durasi_istirahat_hari_ini_menit": breakMinutes,
		"rasio_istirahat_persen":          breakRatioPct,
		"saran_minimal_jeda":              "Minimal 10 menit istirahat per 100 menit fokus",
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	actionRoute := "/focus"
	actionLabel := "Ambil Jeda Istirahat"
	validUntil := todayEnd

	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		RuleID:                ruleID,
		Category:              "Jeda & Pemulihan",
		Priority:              models.RecPriorityMedium,
		Title:                 "Sisipkan Jeda Istirahat di Antara Sesi Fokus",
		Message:               fmt.Sprintf("Hari ini Anda sudah fokus selama %d menit, namun waktu istirahat yang tercatat baru %d menit.", focusMinutes, breakMinutes),
		Explanation:           "Memberi jeda singkat (seperti pola 25 menit fokus dan 5 menit istirahat) menjaga ketajaman perhatian dan mencegah kelelahan mental saat belajar berjam-jam.",
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &actionRoute,
		ActionLabel:           &actionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: todayStart,
		EvaluationPeriodEnd:   todayEnd,
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}

// -----------------------------------------------------------------------------
// Rule 5 Implementation: REC-STUDY-001
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecStudy001(ctx context.Context, userID uuid.UUID, userCreatedAt, todayStart, todayEnd, now time.Time) error {
	ruleID := "REC-STUDY-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	accountAgeDays := int(math.Floor(now.Sub(userCreatedAt).Hours() / 24.0))
	if accountAgeDays < 7 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	sevenDaysAgo := todayStart.AddDate(0, 0, -6)
	studySessions, err := s.studyRepo.FindCompletedSessions(ctx, userID, sevenDaysAgo, todayEnd)
	if err != nil {
		return err
	}

	activeDates := make(map[string]struct{})
	for _, sess := range studySessions {
		if sess.DurationSeconds >= 600 {
			activeDates[sess.StartedAt.UTC().Format("2006-01-02")] = struct{}{}
		}
	}
	activeStudyDays := len(activeDates)

	tasks, _, err := s.taskRepo.FindAll(ctx, userID, repositories.TaskFilter{
		Limit: 100,
	})
	if err != nil {
		return err
	}

	pendingStudyTasks := 0
	for _, t := range tasks {
		isAcademic := strings.EqualFold(t.Category, "Study") ||
			strings.EqualFold(t.Category, "Academic") ||
			strings.EqualFold(t.Category, "Belajar") ||
			strings.EqualFold(t.Category, "Project")
		if isAcademic && (t.Status == models.TaskStatusPending || t.Status == models.TaskStatusInProgress) {
			pendingStudyTasks++
		}
	}

	if activeStudyDays > 2 || pendingStudyTasks < 1 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	focusIntervals, _ := s.focusRepo.FindCompletedIntervals(ctx, userID, sevenDaysAgo, todayEnd)
	focusCount := len(focusIntervals)

	dateStartStr := sevenDaysAgo.Format("2006-01-02")
	dateEndStr := todayStart.Format("2006-01-02")
	evalKey := fmt.Sprintf("REC-STUDY-001:%s:%s:%s", userID.String(), dateStartStr, dateEndStr)

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	evidenceMap := map[string]interface{}{
		"hari_belajar_aktif":          activeStudyDays,
		"periode_evaluasi_hari":       7,
		"tugas_akademik_belum_selesai": pendingStudyTasks,
		"jumlah_interval_fokus":       focusCount,
		"target_konsistensi":          "Minimal 3 hari belajar aktif per minggu",
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	actionRoute := "/study"
	actionLabel := "Mulai Sesi Belajar"
	validUntil := now.Add(24 * time.Hour)

	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		RuleID:                ruleID,
		Category:              "Konsistensi Belajar",
		Priority:              models.RecPriorityHigh,
		Title:                 "Bangun Ritme Belajar yang Lebih Konsisten",
		Message:               fmt.Sprintf("Anda mencatat sesi belajar pada %d dari 7 hari terakhir, sementara masih ada %d tugas akademik yang belum selesai.", activeStudyDays, pendingStudyTasks),
		Explanation:           "Membagi waktu belajar secara rutin beberapa hari dalam seminggu membantu pemahaman bertahan lebih lama dan mengurangi kelelahan dibanding belajar menumpuk menjelang tenggat.",
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &actionRoute,
		ActionLabel:           &actionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: sevenDaysAgo,
		EvaluationPeriodEnd:   todayEnd,
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}

// -----------------------------------------------------------------------------
// Rule 6 Implementation: REC-SCORE-001 (Productivity Score Linked)
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecScore001(ctx context.Context, userID uuid.UUID, todayStart, todayEnd, now time.Time) error {
	ruleID := "REC-SCORE-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	latestPred, err := s.predictionRepo.FindLatest(ctx, userID)
	if err != nil {
		return err
	}

	if latestPred == nil || latestPred.PredictedScore >= 65.0 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	interp := latestPred.Interpretation
	if interp == nil {
		sleepVal := models.SleepHoursMean
		if latestPred.SleepHours != nil {
			sleepVal = *latestPred.SleepHours
		}
		phoneVal := models.PhoneHoursMean
		if latestPred.PhoneUsageHours != nil {
			phoneVal = *latestPred.PhoneUsageHours
		}
		stressVal := models.StressLevelMean
		if latestPred.StressLevel != nil {
			stressVal = float64(*latestPred.StressLevel)
		}
		interp = models.BuildScoreInterpretation(
			latestPred.PredictedScore,
			latestPred.StudyHours,
			sleepVal,
			phoneVal,
			stressVal,
			false,
			latestPred.SleepHours == nil,
			latestPred.PhoneUsageHours == nil,
			latestPred.StressLevel == nil,
		)
	}

	var negativeLabels []string
	topRoute := "/analytics"
	topActionLabel := "Lihat Rincian Skor"
	for _, f := range interp.ContributingFactors {
		if f.IsRecorded && f.Direction == "negative" {
			if len(negativeLabels) == 0 {
				if f.Feature == "study_hours" {
					topRoute = "/study"
					topActionLabel = "Tambah Sesi Belajar"
				} else {
					topRoute = "/lifestyle"
					topActionLabel = "Perbaiki Kebiasaan"
				}
			}
			negativeLabels = append(negativeLabels, fmt.Sprintf("%s (%s)", f.Label, f.ValueDisplay))
		}
	}

	predDateStr := latestPred.PredictionDate.Format("2006-01-02")
	evalKey := fmt.Sprintf("REC-SCORE-001:%s:%s", userID.String(), predDateStr)

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	priority := models.RecPriorityMedium
	title := fmt.Sprintf("Tingkatkan Skor Produktivitas Anda (Saat Ini %.1f/100 — %s)", latestPred.PredictedScore, interp.Category)
	if latestPred.PredictedScore < 50.0 {
		priority = models.RecPriorityHigh
		title = fmt.Sprintf("Skor Produktivitas Perlu Perhatian (%.1f/100 — %s)", latestPred.PredictedScore, interp.Category)
	}

	factorDesc := "pola belajar dan kebiasaan harian yang masih bisa dioptimalkan"
	if len(negativeLabels) > 0 {
		factorDesc = strings.Join(negativeLabels, ", ")
	}
	suggestionText := ""
	if len(interp.ActionSuggestions) > 0 {
		suggestionText = interp.ActionSuggestions[0]
	}

	evidenceMap := map[string]interface{}{
		"skor_produktivitas": latestPred.PredictedScore,
		"kategori_skor":      interp.Category,
		"tanggal_prediksi":   predDateStr,
		"faktor_penekan":     negativeLabels,
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	validUntil := now.Add(48 * time.Hour)

	predIDCopy := latestPred.ID
	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		PredictionID:          &predIDCopy,
		RuleID:                ruleID,
		Category:              "Skor Produktivitas",
		Priority:              priority,
		Title:                 title,
		Message:               fmt.Sprintf("Berdasarkan prediksi tanggal %s, skor produktivitas Anda berada pada kategori %s karena %s.", predDateStr, interp.Category, factorDesc),
		Explanation:           fmt.Sprintf("%s %s", interp.CategoryMeaning, suggestionText),
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &topRoute,
		ActionLabel:           &topActionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: todayStart,
		EvaluationPeriodEnd:   todayEnd,
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}

// -----------------------------------------------------------------------------
// Rule 7 Implementation: REC-PHONE-001 (Excessive Screen Time)
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecPhone001(ctx context.Context, userID uuid.UUID, todayStart, todayEnd, now time.Time) error {
	ruleID := "REC-PHONE-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	startDate := todayStart.AddDate(0, 0, -6)
	records, err := s.lifestyleRepo.FindByDateRange(ctx, userID, startDate, todayEnd)
	if err != nil {
		return err
	}

	recordedDays := 0
	totalPhoneHours := 0.0
	for _, r := range records {
		if r.PhoneUsageHours != nil {
			recordedDays++
			totalPhoneHours += *r.PhoneUsageHours
		}
	}

	if recordedDays < 1 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	avgPhone := totalPhoneHours / float64(recordedDays)
	if avgPhone < 5.0 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	dateStartStr := startDate.Format("2006-01-02")
	dateEndStr := todayStart.Format("2006-01-02")
	evalKey := fmt.Sprintf("REC-PHONE-001:%s:%s:%s", userID.String(), dateStartStr, dateEndStr)

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	priority := models.RecPriorityMedium
	if avgPhone >= 7.0 {
		priority = models.RecPriorityHigh
	}

	evidenceMap := map[string]interface{}{
		"rata_rata_layar_ponsel_jam": math.Round(avgPhone*100) / 100,
		"jumlah_hari_tercatat":       recordedDays,
		"ambang_batas_saran":         "Kurang dari 5.0 jam per hari",
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	actionRoute := "/lifestyle"
	actionLabel := "Evaluasi Waktu Layar"
	validUntil := now.Add(48 * time.Hour)

	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		RuleID:                ruleID,
		Category:              "Gaya Hidup",
		Priority:              priority,
		Title:                 "Kurangi Waktu Layar Ponsel agar Fokus Lebih Terjaga",
		Message:               fmt.Sprintf("Penggunaan ponsel Anda tercatat rata-rata %.1f jam per hari dalam %d hari terakhir.", avgPhone, recordedDays),
		Explanation:           "Penggunaan ponsel yang tinggi cenderung memecah perhatian saat belajar dan berdampak negatif pada estimasi skor produktivitas. Coba aktifkan mode jangan ganggu selama sesi belajar.",
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &actionRoute,
		ActionLabel:           &actionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: startDate,
		EvaluationPeriodEnd:   todayEnd,
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}

// -----------------------------------------------------------------------------
// Rule 8 Implementation: REC-STRESS-001 (Elevated Stress Level)
// -----------------------------------------------------------------------------
func (s *recommendationService) evaluateRecStress001(ctx context.Context, userID uuid.UUID, todayStart, todayEnd, now time.Time) error {
	ruleID := "REC-STRESS-001"

	if dismissed, err := s.recRepo.FindDismissedRecent(ctx, userID, ruleID, now); err != nil {
		return err
	} else if dismissed != nil {
		return nil
	}

	startDate := todayStart.AddDate(0, 0, -6)
	records, err := s.lifestyleRepo.FindByDateRange(ctx, userID, startDate, todayEnd)
	if err != nil {
		return err
	}

	var latestStress *int
	var latestDate time.Time
	for _, r := range records {
		if r.StressLevel != nil && (latestStress == nil || r.RecordDate.After(latestDate)) {
			latestStress = r.StressLevel
			latestDate = r.RecordDate
		}
	}

	if latestStress == nil || *latestStress < 7 {
		return s.recRepo.InvalidatePendingByRule(ctx, userID, ruleID)
	}

	dateStr := latestDate.Format("2006-01-02")
	evalKey := fmt.Sprintf("REC-STRESS-001:%s:%s", userID.String(), dateStr)

	if resolved, err := s.isRecommendationResolved(ctx, userID, evalKey); err != nil {
		return err
	} else if resolved {
		return nil
	}

	evidenceMap := map[string]interface{}{
		"tingkat_stres_tercatat": fmt.Sprintf("%d / 10", *latestStress),
		"tanggal_catatan":        dateStr,
	}
	evidenceBytes, _ := json.Marshal(evidenceMap)

	actionRoute := "/focus"
	actionLabel := "Atur Ritme Fokus"
	validUntil := now.Add(48 * time.Hour)

	rec := &models.Recommendation{
		ID:                    uuid.New(),
		UserID:                userID,
		RuleID:                ruleID,
		Category:              "Gaya Hidup",
		Priority:              models.RecPriorityHigh,
		Title:                 "Jaga Keseimbangan saat Beban Stres Meningkat",
		Message:               fmt.Sprintf("Tingkat stres terakhir Anda tercatat di angka %d/10 pada tanggal %s.", *latestStress, dateStr),
		Explanation:           "Stres tinggi membuat konsentrasi lebih cepat terkuras. Memecah tugas menjadi target 25 menit dengan jeda istirahat singkat dapat membantu menurunkan tekanan dan menjaga progres tetap berjalan.",
		Evidence:              models.JSONB(evidenceBytes),
		ActionRoute:           &actionRoute,
		ActionLabel:           &actionLabel,
		Status:                models.RecStatusPending,
		EvaluationPeriodStart: startDate,
		EvaluationPeriodEnd:   todayEnd,
		EvaluationKey:         evalKey,
		ValidUntil:            validUntil,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	return s.recRepo.UpsertPending(ctx, rec)
}
