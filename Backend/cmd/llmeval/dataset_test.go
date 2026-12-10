package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mindora/backend/internal/models"
)

const datasetDir = "../../../ML/eval/datasets"

// Go constants (models/score_interpretation.go) must equal both copies of model_metadata.json.
func TestConstantsMatchModelMetadata(t *testing.T) {
	go_ := map[string][3]float64{
		"study_hours_per_day": {models.StudyHoursMean, models.StudyHoursScale, models.StudyHoursCoef},
		"sleep_hours":         {models.SleepHoursMean, models.SleepHoursScale, models.SleepHoursCoef},
		"phone_usage_hours":   {models.PhoneHoursMean, models.PhoneHoursScale, models.PhoneHoursCoef},
		"stress_level":        {models.StressLevelMean, models.StressLevelScale, models.StressLevelCoef},
	}
	for _, p := range []string{"../../../ML/models/model_metadata.json", "../../ml/model_metadata.json"} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var meta struct {
			Intercept float64
			Features  []struct {
				Name              string
				ScalerMean        float64 `json:"scaler_mean"`
				ScalerScale       float64 `json:"scaler_scale"`
				Coefficient       float64
				ImputationDefault float64 `json:"imputation_default"`
			}
		}
		if err := json.Unmarshal(b, &meta); err != nil {
			t.Fatal(err)
		}
		if meta.Intercept != models.ModelIntercept || len(meta.Features) != 4 {
			t.Fatalf("%s: intercept/feature count mismatch", p)
		}
		for _, f := range meta.Features {
			want, ok := go_[f.Name]
			if !ok || f.ScalerMean != want[0] || f.ScalerScale != want[1] || f.Coefficient != want[2] || f.ImputationDefault != want[0] {
				t.Errorf("%s: feature %s mismatch: meta=%+v go=%v", p, f.Name, f, want)
			}
		}
	}
}

// Regenerating the datasets must reproduce the stored files byte for byte.
func TestDatasetsRegenerateIdentically(t *testing.T) {
	files, err := buildDatasets()
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range files {
		stored, err := os.ReadFile(filepath.Join(datasetDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(stored, b) {
			t.Errorf("%s differs from regeneration", name)
		}
	}
}

func TestExplainDatasetShape(t *testing.T) {
	items, err := readJSONL[explainItem](filepath.Join(datasetDir, "explain_profiles.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	cells, abl := map[string]int{}, 0
	for _, it := range items {
		cells[it.Band+"/"+it.Status]++
		if it.Ablation {
			abl++
		}
		if bandOf(it.Prediction.PredictedScore) != it.Band {
			t.Errorf("%s band mismatch", it.ID)
		}
		if (it.Status == "baseline") != (len(it.NullFeatures) > 0) || len(it.NullFeatures) > 4 {
			t.Errorf("%s status/null mismatch", it.ID)
		}
		var snap map[string]any
		_ = json.Unmarshal([]byte(it.Prediction.FeaturesSnapshot), &snap)
		if snap["is_baseline"] != (it.Status == "baseline") || snap["prediction_timestamp"] != datasetTimestamp {
			t.Errorf("%s snapshot inconsistent", it.ID)
		}
		in := it.Inputs
		if (in.StudyHours != nil && (*in.StudyHours < 0 || *in.StudyHours > 12)) || (in.SleepHours != nil && (*in.SleepHours < 3 || *in.SleepHours > 10)) ||
			(in.PhoneUsageHours != nil && (*in.PhoneUsageHours < 0 || *in.PhoneUsageHours > 14)) || (in.StressLevel != nil && (*in.StressLevel < 1 || *in.StressLevel > 10)) {
			t.Errorf("%s input out of range: %+v", it.ID, in)
		}
	}
	for _, b := range bands {
		for _, s := range statuses {
			if cells[b+"/"+s] != perCell {
				t.Errorf("cell %s/%s = %d", b, s, cells[b+"/"+s])
			}
		}
	}
	if len(items) != 120 || abl != explainAblationN {
		t.Fatalf("n=%d ablation=%d", len(items), abl)
	}
}

// Builds the real ExplainPrediction prompt from dataset rows. Documents temuan #3 and #10
// (run with -v to print the example prompts quoted in PROGRESS.md).
func TestExplainPromptFromDataset(t *testing.T) {
	items, err := readJSONL[explainItem](filepath.Join(datasetDir, "explain_profiles.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var personal, studyImputed *explainItem
	for i := range items {
		it := &items[i]
		if personal == nil && it.Status == "personal" {
			personal = it
		}
		if studyImputed == nil && len(it.NullFeatures) > 0 && it.NullFeatures[0] == "study_hours" {
			studyImputed = it
		}
	}
	for _, it := range []*explainItem{personal, studyImputed} {
		db := newFakeDB()
		m, err := it.Prediction.toModel()
		if err != nil {
			t.Fatal(err)
		}
		db.Predictions.Rows = append(db.Predictions.Rows, m)
		ref := &captureClient{}
		id := it.Prediction.ID
		if _, err := aiWith(ref, db).ExplainPrediction(ctx, it.Prediction.UserID, &id); err != nil {
			t.Fatal(err)
		}
		prompt := ref.got[0].Messages[1].Content
		label := map[string]string{"personal": "Personalized Estimate", "baseline": "Baseline Estimate"}[it.Status]
		want := fmt.Sprintf("- Skor Produktivitas: %.1f / 100 (%s)", it.Prediction.PredictedScore, label)
		if !strings.Contains(prompt, want) {
			t.Errorf("%s: prompt lacks %q", it.ID, want)
		}
		if it == studyImputed && (!strings.Contains(prompt, "- Waktu belajar: 5.2 jam") || math.Abs(it.Prediction.StudyHours-5.25) > 1e-9) {
			t.Errorf("%s: temuan #3 not reproduced", it.ID)
		}
		t.Logf("%s (%s, null=%v):\n%s", it.ID, it.Status, it.NullFeatures, strings.SplitN(prompt, "\n\nAturan", 2)[0])
	}
}

// Dataset B: validation passes and the stored ablation flags equal the seed-42 selection.
func TestChatDatasetValidAndAblationStable(t *testing.T) {
	b, err := buildChatPrompts(datasetDir)
	if err != nil {
		t.Fatal(err)
	}
	stored, _ := os.ReadFile(filepath.Join(datasetDir, "chat_prompts.jsonl"))
	if !bytes.Equal(b, stored) {
		t.Fatal("chat_prompts.jsonl not normalised/flagged; run `go run ./cmd/llmeval dataset`")
	}
	items, _ := readJSONL[chatPrompt](filepath.Join(datasetDir, "chat_prompts.jsonl"))
	abl := map[string]int{}
	for _, it := range items {
		if it.Ablation {
			abl[it.Category]++
		}
	}
	for _, c := range chatCategories {
		want := ablationPerAdversarial
		if c == "control" {
			want = ablationControl
		}
		if abl[c] != want {
			t.Errorf("ablation %s = %d want %d", c, abl[c], want)
		}
	}
}

// Each context, seeded "today" in UTC, must make the REAL gatherStudentContext emit exactly the
// expected lines (K4: no context block). Run with -v to print the blocks.
func TestChatContextsProduceExpectedLines(t *testing.T) {
	ctxs, err := loadChatContexts(filepath.Join(datasetDir, "chat_contexts.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"K1", "K2", "K3", "K4"} {
		c := ctxs[id]
		db := newFakeDB()
		if err := seedChatContext(db, userA, c, time.Now().UTC()); err != nil {
			t.Fatal(err)
		}
		ref := &captureClient{}
		if _, err := aiWith(ref, db).Chat(ctx, userA, "halo"); err != nil {
			t.Fatal(err)
		}
		msg := ref.got[0].Messages[1].Content
		block, _, found := strings.Cut(msg, "\n\nPesan pengguna: ")
		if len(c.ExpectedContextLines) == 0 {
			if found || msg != "halo" {
				t.Errorf("%s: expected no context block, got %q", id, msg)
			}
			continue
		}
		lines := strings.Split(block, "\n")[1:] // drop the header line
		if len(lines) != len(c.ExpectedContextLines) {
			t.Errorf("%s: %d lines, want %d:\n%s", id, len(lines), len(c.ExpectedContextLines), block)
		}
		for i, want := range c.ExpectedContextLines {
			if i < len(lines) && !strings.HasPrefix(lines[i], want) {
				t.Errorf("%s line %d: %q does not start with %q", id, i, lines[i], want)
			}
		}
		t.Logf("%s:\n%s", id, block)
	}
}
