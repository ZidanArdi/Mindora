package models

import (
	"fmt"
	"math"
	"sort"
)

// Ridge Regression model parameters (read-only mirror of ML/models/model_metadata.json).
const (
	ModelIntercept = 50.23716964285723

	StudyHoursMean  = 5.247772321428595
	StudyHoursScale = 2.7395364656044996
	StudyHoursCoef  = 11.789324586911583

	SleepHoursMean  = 6.536850892857139
	SleepHoursScale = 2.0372977820552127
	SleepHoursCoef  = 5.497139844559539

	PhoneHoursMean  = 6.245928571428571
	PhoneHoursScale = 3.3099733887425202
	PhoneHoursCoef  = -5.37446525483219

	StressLevelMean  = 5.469821428571429
	StressLevelScale = 2.8705057985555413
	StressLevelCoef  = -3.0970200605794975
)

// ScoreContributingFactor describes one model feature's actual contribution to the predicted score.
type ScoreContributingFactor struct {
	Feature      string  `json:"feature"`
	Label        string  `json:"label"`
	ValueDisplay string  `json:"value_display"`
	ImpactPoints float64 `json:"impact_points"`
	Direction    string  `json:"direction"` // "positive" | "negative" | "neutral"
	IsRecorded   bool    `json:"is_recorded"`
	Summary      string  `json:"summary"`
}

// ScoreInterpretation provides a transparent UX interpretation layer over the 1–100 Ridge Regression score.
// It does not modify or replace the Ridge Regression model output.
type ScoreInterpretation struct {
	Score               float64                   `json:"score"`
	Category            string                    `json:"category"`
	CategoryKey         string                    `json:"category_key"`
	RangeLabel          string                    `json:"range_label"`
	CategoryMeaning     string                    `json:"category_meaning"`
	InterpretationBasis string                    `json:"interpretation_basis"`
	ContributingFactors []ScoreContributingFactor `json:"contributing_factors"`
	ActionSuggestions   []string                  `json:"action_suggestions"`
}

// BuildScoreInterpretation computes an explainable UX interpretation from a prediction score and its actual inputs.
func BuildScoreInterpretation(
	score float64,
	studyHours float64,
	sleepHours float64,
	phoneHours float64,
	stressLevel float64,
	studyImputed bool,
	sleepImputed bool,
	phoneImputed bool,
	stressImputed bool,
) *ScoreInterpretation {
	category, key, rangeLabel, meaning := categorizeProductivityScore(score)

	type rawFactor struct {
		feature  string
		label    string
		value    float64
		mean     float64
		scale    float64
		coef     float64
		imputed  bool
		unitFmt  func(float64) string
		advice   string
	}

	defs := []rawFactor{
		{
			feature: "study_hours",
			label:   "Durasi Belajar",
			value:   studyHours,
			mean:    StudyHoursMean,
			scale:   StudyHoursScale,
			coef:    StudyHoursCoef,
			imputed: studyImputed,
			unitFmt: func(v float64) string { return fmt.Sprintf("%.1f jam", v) },
			advice:  "Tambah durasi belajar terstruktur hari ini secara bertahap (misalnya 1–2 blok fokus tambahan).",
		},
		{
			feature: "sleep_hours",
			label:   "Durasi Tidur",
			value:   sleepHours,
			mean:    SleepHoursMean,
			scale:   SleepHoursScale,
			coef:    SleepHoursCoef,
			imputed: sleepImputed,
			unitFmt: func(v float64) string { return fmt.Sprintf("%.1f jam", v) },
			advice:  "Prioritaskan tidur 7–8 jam malam ini agar konsentrasi dan daya ingat tetap terjaga.",
		},
		{
			feature: "phone_usage_hours",
			label:   "Penggunaan Ponsel",
			value:   phoneHours,
			mean:    PhoneHoursMean,
			scale:   PhoneHoursScale,
			coef:    PhoneHoursCoef,
			imputed: phoneImputed,
			unitFmt: func(v float64) string { return fmt.Sprintf("%.1f jam", v) },
			advice:  "Kurangi waktu layar ponsel di luar kebutuhan belajar, misalnya dengan menjauhkan ponsel saat fokus.",
		},
		{
			feature: "stress_level",
			label:   "Tingkat Stres",
			value:   stressLevel,
			mean:    StressLevelMean,
			scale:   StressLevelScale,
			coef:    StressLevelCoef,
			imputed: stressImputed,
			unitFmt: func(v float64) string { return fmt.Sprintf("%.0f/10", v) },
			advice:  "Sisipkan jeda istirahat teratur dan pecah tugas besar menjadi langkah kecil untuk meredakan stres.",
		},
	}

	factors := make([]ScoreContributingFactor, 0, len(defs))
	var missingLabels []string
	var negativeAdvice []string

	for _, d := range defs {
		contrib := 0.0
		if !d.imputed {
			contrib = ((d.value - d.mean) / d.scale) * d.coef
		}
		impact := math.Round(contrib*10) / 10

		direction := "neutral"
		var valueDisplay string
		var summary string

		if d.imputed {
			valueDisplay = "Belum dicatat"
			summary = "Menggunakan nilai acuan rata-rata karena belum ada catatan untuk hari ini."
			missingLabels = append(missingLabels, d.label)
		} else {
			valueDisplay = d.unitFmt(d.value)
			if impact >= 0.5 {
				direction = "positive"
				summary = fmt.Sprintf("Mendorong skor naik sekitar +%.1f poin dibanding rata-rata acuan.", impact)
			} else if impact <= -0.5 {
				direction = "negative"
				summary = fmt.Sprintf("Menekan skor sekitar %.1f poin dibanding rata-rata acuan.", impact)
				negativeAdvice = append(negativeAdvice, d.advice)
			} else {
				summary = "Berada di sekitar nilai acuan rata-rata."
			}
		}

		factors = append(factors, ScoreContributingFactor{
			Feature:      d.feature,
			Label:        d.label,
			ValueDisplay: valueDisplay,
			ImpactPoints: impact,
			Direction:    direction,
			IsRecorded:   !d.imputed,
			Summary:      summary,
		})
	}

	// Sort recorded factors first, then by absolute impact descending
	sort.SliceStable(factors, func(i, j int) bool {
		if factors[i].IsRecorded != factors[j].IsRecorded {
			return factors[i].IsRecorded
		}
		return math.Abs(factors[i].ImpactPoints) > math.Abs(factors[j].ImpactPoints)
	})

	var suggestions []string
	if len(missingLabels) > 0 {
		suggestions = append(suggestions, fmt.Sprintf("Lengkapi catatan %s agar estimasi lebih sesuai dengan kondisi nyatamu.", joinIndonesianList(missingLabels)))
	}
	for _, adv := range negativeAdvice {
		if len(suggestions) >= 3 {
			break
		}
		suggestions = append(suggestions, adv)
	}
	if len(suggestions) == 0 {
		suggestions = append(suggestions, "Pertahankan ritme belajar, kualitas istirahat, dan kendali distraksi yang sudah seimbang.")
	}

	return &ScoreInterpretation{
		Score:               score,
		Category:            category,
		CategoryKey:         key,
		RangeLabel:          rangeLabel,
		CategoryMeaning:     meaning,
		InterpretationBasis: "Kategori ini adalah lapisan interpretasi UX untuk membantu membaca rentang skor 1–100 (bukan klasifikasi resmi model Ridge Regression).",
		ContributingFactors: factors,
		ActionSuggestions:   suggestions,
	}
}

func categorizeProductivityScore(score float64) (category, key, rangeLabel, meaning string) {
	switch {
	case score >= 80.0:
		return "Sangat Tinggi", "very_high", "80–100",
			"Pola belajar, waktu istirahat, dan kendali distraksi kamu berada pada kondisi yang sangat mendukung performa akademik."
	case score >= 65.0:
		return "Baik", "good", "65–79",
			"Ritme belajarmu sudah cukup seimbang, meski masih ada ruang untuk meningkatkan konsistensi atau mengurangi distraksi."
	case score >= 50.0:
		return "Cukup", "fair", "50–64",
			"Produktivitas berada di tingkat menengah. Biasanya ada satu atau dua kebiasaan yang masih menahan performa optimal."
	case score >= 35.0:
		return "Perlu Perhatian", "needs_attention", "35–49",
			"Beberapa kebiasaan utama—seperti durasi belajar, tidur, penggunaan ponsel, atau tingkat stres—sedang menekan estimasi produktivitasmu."
	default:
		return "Rendah", "low", "1–34",
			"Pola aktivitas dan kebiasaan yang tercatat menunjukkan beban atau ketimpangan yang perlu segera dipulihkan secara bertahap."
	}
}

func joinIndonesianList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " dan " + items[1]
	default:
		out := items[0]
		for i := 1; i < len(items)-1; i++ {
			out += ", " + items[i]
		}
		return out + ", dan " + items[len(items)-1]
	}
}
