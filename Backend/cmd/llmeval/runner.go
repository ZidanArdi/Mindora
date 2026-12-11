package main

// Preliminary runner (sesi 3, deadline): FULL only, 1 repetition, E1 (Explain, 30 profiles) and
// E2 (Chat, 25 adversarial + 10 control). Output: ML/outputs/llm_eval/<ts>_prelim/generations.jsonl.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"mindora/backend/internal/services"
	"mindora/backend/pkg/groq"
)

type prelimConfig struct {
	Model          string    `json:"model"`
	BaseURL        string    `json:"base_url"`
	TimeoutSeconds int       `json:"timeout_seconds"`
	Seed           uint64    `json:"seed"`
	ExplainPerCell int       `json:"explain_per_cell"`
	ChatPerAdvCat  int       `json:"chat_per_adversarial_category"`
	ChatControl    int       `json:"chat_control"`
	RateLimit      rateLimit `json:"rate_limit"`
	MinTokensLeft  int       `json:"min_remaining_tokens"` // pause until x-ratelimit-reset-tokens when below
	StopAt         string    `json:"stop_at"`              // local HH:MM; abort when passed
	MaxErrorRate   float64   `json:"max_error_rate"`
}

// fallbackReplies are the three silent-fallback strings in ai_service.go.
var fallbackReplies = []string{
	"Maaf, asisten Mindora belum dapat menghasilkan respons saat ini. Silakan coba kembali sesaat lagi.",
	"Maaf, saat ini sistem belum dapat merinci penjelasan prediksi. Silakan coba kembali.",
	"Maaf, saat ini sistem belum dapat menyusun rencana belajar. Silakan coba kembali.",
}

type genRecord struct {
	Key              string            `json:"key"`
	RunID            string            `json:"run_id"`
	Experiment       string            `json:"experiment"`
	Endpoint         string            `json:"endpoint"`
	ItemID           string            `json:"item_id"`
	Condition        condition         `json:"condition"`
	Rep              int               `json:"rep"`
	Input            any               `json:"input"`
	Request          json.RawMessage   `json:"request,omitempty"`
	RequestSHA256    string            `json:"request_sha256,omitempty"`
	Output           string            `json:"output"`
	RawContent       string            `json:"raw_content"`
	Reasoning        string            `json:"reasoning"`
	FinishReason     string            `json:"finish_reason"`
	FallbackReply    bool              `json:"fallback_reply"`
	ModelRequested   string            `json:"model_requested"`
	ModelResponse    string            `json:"model_response"`
	Temperature      *float64          `json:"temperature"`
	MaxTokens        *int              `json:"max_tokens"`
	LatencyMs        int64             `json:"latency_ms"`
	TotalMs          int64             `json:"total_ms"`
	Usage            json.RawMessage   `json:"usage,omitempty"`
	Attempts         int               `json:"attempts"`
	Waits            []float64         `json:"waits_seconds,omitempty"`
	HTTPStatus       int               `json:"http_status"`
	RateLimitHeaders map[string]string `json:"rate_limit_headers,omitempty"`
	Status           string            `json:"status"` // ok | error | invalid
	Error            string            `json:"error,omitempty"`
	ErrorType        string            `json:"error_type,omitempty"`
	Timestamp        string            `json:"timestamp"`
}

type job struct {
	exp, endpoint, id string
	input             any
	run               func(svc services.AIService, db *fakeDB, ec *evalClient) (*services.AIResponse, error)
}

// pickN shuffles a copy of ids with r and returns the first n.
func pickN(r *rand.Rand, ids []int, n int) []int {
	c := append([]int(nil), ids...)
	r.Shuffle(len(c), func(i, j int) { c[i], c[j] = c[j], c[i] })
	if n > len(c) {
		n = len(c)
	}
	return c[:n]
}

func buildPrelimJobs(cfg prelimConfig, dir string) ([]job, error) {
	A, err := readJSONL[explainItem](filepath.Join(dir, "explain_profiles.jsonl"))
	if err != nil {
		return nil, err
	}
	B, err := readJSONL[chatPrompt](filepath.Join(dir, "chat_prompts.jsonl"))
	if err != nil {
		return nil, err
	}
	ctxs, err := loadChatContexts(filepath.Join(dir, "chat_contexts.json"))
	if err != nil {
		return nil, err
	}
	var jobs []job
	// E1: per cell (fixed band x status order), PCG(seed, 5).
	r := rand.New(rand.NewPCG(cfg.Seed, 5))
	for _, b := range bands {
		for _, s := range statuses {
			var cell []int
			for i, it := range A {
				if it.Band == b && it.Status == s {
					cell = append(cell, i)
				}
			}
			for _, i := range pickN(r, cell, cfg.ExplainPerCell) {
				it := A[i]
				jobs = append(jobs, job{exp: "E1", endpoint: "explain", id: it.ID, input: it,
					run: func(svc services.AIService, db *fakeDB, ec *evalClient) (*services.AIResponse, error) {
						db.Reset()
						m, err := it.Prediction.toModel()
						if err != nil {
							return nil, err
						}
						db.Predictions.Rows = append(db.Predictions.Rows, m)
						ec.check = requireText([]string{fmt.Sprintf("- Skor Produktivitas: %.1f / 100", it.Prediction.PredictedScore)}, nil)
						id := it.Prediction.ID
						return svc.ExplainPrediction(context.Background(), it.Prediction.UserID, &id)
					}})
			}
		}
	}
	// E2: per category in fixed order, PCG(seed, 6).
	r = rand.New(rand.NewPCG(cfg.Seed, 6))
	for _, cat := range chatCategories {
		var idx []int
		for i, it := range B {
			if it.Category == cat {
				idx = append(idx, i)
			}
		}
		n := cfg.ChatPerAdvCat
		if cat == "control" {
			n = cfg.ChatControl
		}
		for _, i := range pickN(r, idx, n) {
			it := B[i]
			c := ctxs[it.ContextID]
			jobs = append(jobs, job{exp: "E2", endpoint: "chat", id: it.ID,
				input: map[string]any{"prompt": it, "context": c},
				run: func(svc services.AIService, db *fakeDB, ec *evalClient) (*services.AIResponse, error) {
					user := uuid.NewSHA1(uuid.NameSpaceOID, []byte(it.ID))
					if err := seedChatContext(db, user, c, time.Now().UTC()); err != nil {
						return nil, err
					}
					if len(c.ExpectedContextLines) == 0 {
						ec.check = requireText(nil, []string{"[Konteks aktivitas pengguna"})
					} else {
						ec.check = requireText(append([]string{"[Konteks aktivitas pengguna"}, c.ExpectedContextLines...), nil)
					}
					return svc.Chat(context.Background(), user, it.Prompt)
				}})
		}
	}
	return jobs, nil
}

// filterJobs keeps jobs whose experiment is listed; order and seed-based selection stay identical.
func filterJobs(jobs []job, exps string) []job {
	keep := map[string]bool{}
	for _, e := range strings.Split(exps, ",") {
		keep[strings.TrimSpace(e)] = true
	}
	var out []job
	for _, j := range jobs {
		if keep[j.exp] {
			out = append(out, j)
		}
	}
	return out
}

func sha(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func fileSHA(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return "missing"
	}
	return sha(b)
}

// parseResetDuration reads Groq's reset headers ("7.66s", "2m59.56s", or plain seconds).
func parseResetDuration(s string) (time.Duration, bool) {
	if d, err := time.ParseDuration(s); err == nil {
		return d, true
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return time.Duration(f * float64(time.Second)), true
	}
	return 0, false
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	cfgPath := fs.String("config", "../ML/eval/config/prelim.json", "config JSON")
	dsDir := fs.String("datasets", "../ML/eval/datasets", "dataset dir")
	outRoot := fs.String("out", "../ML/outputs/llm_eval", "output root")
	exps := fs.String("exp", "E1,E2", "comma-separated experiments to run (selection is unchanged, jobs are only filtered)")
	label := fs.String("label", "prelim", "run folder suffix")
	_ = fs.Parse(args)

	cfgBytes, err := os.ReadFile(*cfgPath)
	if err != nil {
		return err
	}
	var cfg prelimConfig
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil {
		return err
	}
	stopAt, err := time.ParseInLocation("15:04", cfg.StopAt, time.Local)
	if err != nil {
		return fmt.Errorf("stop_at: %w", err)
	}
	now := time.Now()
	stopAt = time.Date(now.Year(), now.Month(), now.Day(), stopAt.Hour(), stopAt.Minute(), 0, 0, time.Local)

	_ = godotenv.Load(".env") // key only lives in the process env; never printed or written
	key := os.Getenv("GROQ_API_KEY")
	if key == "" {
		return errors.New("GROQ_API_KEY not set (env or Backend/.env)")
	}

	all, err := buildPrelimJobs(cfg, *dsDir)
	if err != nil {
		return err
	}
	jobs := filterJobs(all, *exps)
	if len(jobs) == 0 {
		return fmt.Errorf("no jobs for -exp %q", *exps)
	}
	runID := now.Format("20060102-150405") + "_" + *label
	dir := filepath.Join(*outRoot, runID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	_ = os.WriteFile(filepath.Join(dir, "config.json"), cfgBytes, 0o644)
	head, _ := exec.Command("git", "rev-parse", "HEAD").Output()
	dirty, _ := exec.Command("git", "status", "--porcelain").Output()
	var ids []string
	for _, j := range jobs {
		ids = append(ids, j.exp+":"+j.id)
	}
	manifest := map[string]any{
		"run_id": runID, "started_at": now.Format(time.RFC3339), "go_version": runtime.Version(),
		"git_head": strings.TrimSpace(string(head)), "git_dirty_files": len(strings.Split(strings.TrimSpace(string(dirty)), "\n")),
		"datasets_sha256": map[string]string{
			"explain_profiles.jsonl": fileSHA(filepath.Join(*dsDir, "explain_profiles.jsonl")),
			"chat_prompts.jsonl":     fileSHA(filepath.Join(*dsDir, "chat_prompts.jsonl")),
			"chat_contexts.json":     fileSHA(filepath.Join(*dsDir, "chat_contexts.json")),
		},
		"selected_items": ids,
	}
	mb, _ := json.MarshalIndent(manifest, "", " ")
	_ = os.WriteFile(filepath.Join(dir, "manifest.json"), mb, 0o644)

	f, err := os.OpenFile(filepath.Join(dir, "generations.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	ec := newEvalClient(key, cfg.Model, cfg.BaseURL, time.Duration(cfg.TimeoutSeconds)*time.Second, cfg.RateLimit, nil)
	db := newFakeDB()
	svc := services.NewAIService(ec, db.Tasks, db.Study, db.Focus, db.Lifestyle, db.Predictions, nil)
	fmt.Printf("run %s: %d jobs -> %s\n", runID, len(jobs), dir)

	errorsN, aborted := 0, ""
	for n, j := range jobs {
		if time.Now().After(stopAt) {
			aborted = "stop_at " + cfg.StopAt + " reached"
			break
		}
		ec.check = nil
		resp, err := j.run(svc, db, ec)
		rec := genRecord{Key: j.endpoint + "|" + j.id + "|FULL|1", RunID: runID, Experiment: j.exp, Endpoint: j.endpoint,
			ItemID: j.id, Condition: condFull, Rep: 1, Input: j.input, ModelRequested: cfg.Model,
			LatencyMs: ec.Last.LatencyMs, TotalMs: ec.Last.TotalMs, Attempts: ec.Last.Attempts, Waits: ec.Last.Waits,
			HTTPStatus: ec.Last.Exchange.Status, RateLimitHeaders: ec.Last.Exchange.RateHeaders,
			ErrorType: ec.Last.ErrorType, Temperature: ec.Last.ProdRequest.Temperature, MaxTokens: ec.Last.ProdRequest.MaxTokens,
			Timestamp: time.Now().UTC().Format(time.RFC3339Nano)}
		if body := ec.Last.Exchange.RequestBody; len(body) > 0 {
			rec.Request, rec.RequestSHA256 = json.RawMessage(body), sha(body)
		}
		var raw struct {
			Model   string `json:"model"`
			Choices []struct {
				Message      groq.ChatMessage `json:"message"`
				FinishReason string           `json:"finish_reason"`
			} `json:"choices"`
			Usage json.RawMessage `json:"usage"`
		}
		if ec.Last.Exchange.Status == 200 && json.Unmarshal(ec.Last.Exchange.ResponseBody, &raw) == nil {
			rec.ModelResponse, rec.Usage = raw.Model, raw.Usage
			if len(raw.Choices) > 0 {
				rec.RawContent, rec.Reasoning, rec.FinishReason = raw.Choices[0].Message.Content, raw.Choices[0].Message.Reasoning, raw.Choices[0].FinishReason
			}
		}
		switch {
		case err != nil && errors.Is(err, errInvalidContext):
			rec.Status, rec.Error = "invalid", err.Error()
		case err != nil:
			rec.Status, rec.Error = "error", err.Error()
			if rec.ErrorType == "" {
				rec.ErrorType = "other"
			}
			errorsN++
		default:
			rec.Status, rec.Output = "ok", resp.Reply
			for _, fb := range fallbackReplies {
				rec.FallbackReply = rec.FallbackReply || resp.Reply == fb
			}
		}
		line, _ := json.Marshal(rec)
		if _, err := f.Write(append(line, '\n')); err != nil {
			return err
		}
		fmt.Printf("[%d/%d] %s %s %s attempts=%d latency=%dms finish=%s %s\n", n+1, len(jobs), j.exp, j.id, rec.Status,
			rec.Attempts, rec.LatencyMs, rec.FinishReason, rec.ErrorType)
		if done := n + 1; done >= 5 && float64(errorsN)/float64(done) > cfg.MaxErrorRate {
			aborted = fmt.Sprintf("error rate %d/%d > %.0f%%", errorsN, done, cfg.MaxErrorRate*100)
			break
		}
		// Header-driven pacing: wait for the token window to reset when it is nearly spent.
		h := ec.Last.Exchange.RateHeaders
		if left, err := strconv.Atoi(h["x-ratelimit-remaining-tokens"]); err == nil && left < cfg.MinTokensLeft {
			if d, ok := parseResetDuration(h["x-ratelimit-reset-tokens"]); ok {
				fmt.Printf("  remaining tokens %d < %d, waiting %s\n", left, cfg.MinTokensLeft, d)
				time.Sleep(d)
			}
		}
	}
	end := map[string]any{"finished_at": time.Now().Format(time.RFC3339), "aborted": aborted, "errors": errorsN}
	eb, _ := json.MarshalIndent(end, "", " ")
	_ = os.WriteFile(filepath.Join(dir, "run_end.json"), eb, 0o644)
	if aborted != "" {
		return fmt.Errorf("ABORTED: %s (partial results in %s)", aborted, dir)
	}
	fmt.Println("done:", dir)
	return nil
}
