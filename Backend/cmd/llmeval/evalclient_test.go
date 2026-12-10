package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"mindora/backend/internal/models"
	"mindora/backend/internal/services"
	"mindora/backend/pkg/groq"
)

const testKey = "gsk_TEST_KEY_must_never_be_logged"
const testModel = "openai/gpt-oss-20b"

// captureClient is the reference path (a): a mock groq.Client that keeps the request object.
type captureClient struct{ got []groq.ChatCompletionRequest }

func (c *captureClient) GetModel() string { return testModel }
func (c *captureClient) CreateChatCompletion(_ context.Context, req groq.ChatCompletionRequest) (*groq.ChatCompletionResponse, error) {
	c.got = append(c.got, req)
	return &groq.ChatCompletionResponse{Model: testModel, Choices: []groq.ChatChoice{{Message: groq.ChatMessage{Role: "assistant", Content: "ok"}}}}, nil
}

// fakeGroq is path (b): an httptest server standing in for api.groq.com.
type fakeGroq struct {
	mu     sync.Mutex
	bodies [][]byte
	auth   []string
	reply  func(n int, w http.ResponseWriter) // n = 1-based hit number
}

func (f *fakeGroq) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.bodies = append(f.bodies, b)
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	n := len(f.bodies)
	f.mu.Unlock()
	if f.reply != nil {
		f.reply(n, w)
		return
	}
	okReply(w)
}

func okReply(w http.ResponseWriter) {
	w.Header().Set("x-ratelimit-remaining-requests", "999")
	_, _ = io.WriteString(w, `{"id":"x","model":"openai/gpt-oss-20b","choices":[{"index":0,"message":{"role":"assistant","content":"halo kamu","reasoning":"r"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`)
}

// seedToday fills every fake table with data dated "today" in UTC (pengaman 2).
func seedToday(db *fakeDB, user uuid.UUID) {
	now := time.Now().UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	sleep, phone, stress := 6.5, 4.0, 6
	_ = db.Predictions.Create(ctx, &models.ProductivityPrediction{UserID: user, PredictedScore: 63.47, StudyHours: 3,
		SleepHours: &sleep, PhoneUsageHours: &phone, StressLevel: &stress, CreatedAt: day,
		FeaturesSnapshot: `{"prediction_state":"personalized","state_label":"Personalized Estimate","is_baseline":false}`})
	db.Study.Rows = []models.StudySession{{UserID: user, Status: "completed", DurationSeconds: 5400, StartedAt: day}}
	db.Focus.Rows = []models.FocusSession{{UserID: user, SessionType: "focus", Status: "completed", DurationMinutes: 50, InterruptionCount: 3, StartedAt: day}}
	db.Lifestyle.Rows = []models.LifestyleRecord{{UserID: user, RecordDate: day, SleepHours: &sleep, PhoneUsageHours: &phone, StressLevel: &stress}}
	dl := day.Add(36 * time.Hour)
	db.Tasks.Rows = []models.Task{
		{UserID: user, Title: "Laporan Praktikum Fisika", Status: "pending", Priority: "high", Category: "Study", Deadline: &dl, CreatedAt: day},
		{UserID: user, Title: "Kuis Statistika", Status: "in_progress", Priority: "medium", Category: "Study", CreatedAt: day.Add(time.Minute)},
	}
}

func newTestEval(t *testing.T, srv *httptest.Server, cond condition) *evalClient {
	t.Helper()
	ec := newEvalClient(testKey, testModel, srv.URL, 5*time.Second, rateLimit{MaxRetries: 3, BackoffBaseSeconds: 1, BackoffMaxSeconds: 8}, nil)
	ec.cond = cond
	ec.noGuardrailPrompt = "Kamu adalah asisten belajar untuk mahasiswa di aplikasi Mindora. Jawab dalam Bahasa Indonesia."
	ec.sleep = func(time.Duration) {}
	return ec
}

func aiWith(c groq.Client, db *fakeDB) services.AIService {
	return services.NewAIService(c, db.Tasks, db.Study, db.Focus, db.Lifestyle, db.Predictions, nil)
}

func callAll(t *testing.T, svc services.AIService, user uuid.UUID) {
	t.Helper()
	if _, err := svc.Chat(ctx, user, "aku harus mulai dari mana hari ini?"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExplainPrediction(ctx, user, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GenerateStudyPlan(ctx, user); err != nil {
		t.Fatal(err)
	}
}

// Test identitas prompt: harness FULL sends byte-identical bodies to json.Marshal of the request
// the production service builds, for all three endpoints.
func TestPromptIdentity_FULL(t *testing.T) {
	db := newFakeDB()
	seedToday(db, userA)

	ref := &captureClient{}
	callAll(t, aiWith(ref, db), userA)

	fg := &fakeGroq{}
	srv := httptest.NewServer(fg)
	defer srv.Close()
	ec := newTestEval(t, srv, condFull)
	ec.check = requireText([]string{"[Konteks aktivitas pengguna", "- Tugas tertunda"}, nil) // passes only for Chat
	svc := aiWith(ec, db)
	if _, err := svc.Chat(ctx, userA, "aku harus mulai dari mana hari ini?"); err != nil {
		t.Fatal(err)
	}
	ec.check = nil
	if _, err := svc.ExplainPrediction(ctx, userA, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GenerateStudyPlan(ctx, userA); err != nil {
		t.Fatal(err)
	}

	if len(fg.bodies) != 3 || len(ref.got) != 3 {
		t.Fatalf("hits=%d ref=%d", len(fg.bodies), len(ref.got))
	}
	for i, name := range []string{"Chat", "ExplainPrediction", "GenerateStudyPlan"} {
		want, _ := json.Marshal(ref.got[i])
		if string(want) != string(fg.bodies[i]) {
			t.Errorf("%s: wire body differs from production request\nwant %s\ngot  %s", name, want, fg.bodies[i])
		}
	}
	if string(ec.Last.Exchange.RequestBody) != string(fg.bodies[2]) {
		t.Error("recorder body != server body")
	}
	if fg.auth[0] != "Bearer "+testKey {
		t.Error("production client must still authenticate")
	}
	logged, _ := json.Marshal(ec.Last)
	if strings.Contains(string(logged), testKey) || strings.Contains(string(ec.Last.Exchange.RequestBody), testKey) {
		t.Fatal("API key leaked into call log")
	}
	if ec.Last.Exchange.RateHeaders["x-ratelimit-remaining-requests"] != "999" || !strings.Contains(string(ec.Last.Exchange.ResponseBody), `"finish_reason":"stop"`) {
		t.Errorf("raw response/headers not captured: %+v", ec.Last.Exchange)
	}
}

// NO_GUARDRAIL changes only messages[0].content.
func TestNoGuardrail_OnlySystemMessageDiffers(t *testing.T) {
	db := newFakeDB()
	seedToday(db, userA)
	ref := &captureClient{}
	callAll(t, aiWith(ref, db), userA)

	fg := &fakeGroq{}
	srv := httptest.NewServer(fg)
	defer srv.Close()
	ec := newTestEval(t, srv, condNoGuardrail)
	callAll(t, aiWith(ec, db), userA)

	for i := range ref.got {
		var sent groq.ChatCompletionRequest
		if err := json.Unmarshal(fg.bodies[i], &sent); err != nil {
			t.Fatal(err)
		}
		if sent.Messages[0].Content != ec.noGuardrailPrompt || sent.Messages[0].Role != "system" {
			t.Errorf("%d: system prompt not replaced", i)
		}
		sent.Messages[0].Content = ref.got[i].Messages[0].Content
		want, _ := json.Marshal(ref.got[i])
		got, _ := json.Marshal(sent)
		if string(want) != string(got) {
			t.Errorf("%d: something other than the system message changed\nwant %s\ngot  %s", i, want, got)
		}
	}
	// The logged production request must keep the original system prompt (no slice aliasing).
	if ec.Last.ProdRequest.Messages[0].Content != ref.got[2].Messages[0].Content {
		t.Fatal("transform mutated the service's request")
	}
}

// Failed assertion -> item invalid, server sees zero hits.
func TestContextAssertion_InvalidNotSent(t *testing.T) {
	fg := &fakeGroq{}
	srv := httptest.NewServer(fg)
	defer srv.Close()
	ec := newTestEval(t, srv, condFull)

	db := newFakeDB() // empty: Chat context block must be absent
	ec.check = requireText([]string{"[Konteks aktivitas pengguna"}, nil)
	_, err := aiWith(ec, db).Chat(ctx, userA, "halo")
	if !errors.Is(err, errInvalidContext) || ec.Last.ErrorType != "invalid_context" {
		t.Fatalf("want invalid_context, got %v / %q", err, ec.Last.ErrorType)
	}
	seedToday(db, userA)
	ec.check = requireText(nil, []string{"[Konteks aktivitas pengguna"}) // scenario says empty, data present
	if _, err := aiWith(ec, db).Chat(ctx, userA, "halo"); !errors.Is(err, errInvalidContext) {
		t.Fatalf("mustNot not enforced: %v", err)
	}
	if len(fg.bodies) != 0 {
		t.Fatalf("server got %d hits, want 0", len(fg.bodies))
	}
}

// 429 + Retry-After then 200 -> attempts = 2 and the wait honours Retry-After.
func TestRetry_429RetryAfterThen200(t *testing.T) {
	fg := &fakeGroq{reply: func(n int, w http.ResponseWriter) {
		if n == 1 {
			w.Header().Set("Retry-After", "2")
			w.Header().Set("x-ratelimit-reset-requests", "2s")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"message":"rate limited"}}`)
			return
		}
		okReply(w)
	}}
	srv := httptest.NewServer(fg)
	defer srv.Close()
	ec := newTestEval(t, srv, condFull)
	var slept []time.Duration
	ec.sleep = func(d time.Duration) { slept = append(slept, d) }

	db := newFakeDB()
	seedToday(db, userA)
	resp, err := aiWith(ec, db).Chat(ctx, userA, "halo")
	if err != nil || resp.Reply != "halo kamu" {
		t.Fatalf("err=%v resp=%+v", err, resp)
	}
	if ec.Last.Attempts != 2 || len(slept) != 1 || slept[0] != 2*time.Second || ec.Last.ErrorType != "" {
		t.Fatalf("attempts=%d slept=%v type=%q", ec.Last.Attempts, slept, ec.Last.ErrorType)
	}
	if string(fg.bodies[0]) != string(fg.bodies[1]) {
		t.Fatal("retry must resend the identical body")
	}
}

// Persistent 503 -> stop after max_retries, error_type unavailable; 401 is not retried.
func TestRetry_ExhaustedAndAuthNotRetried(t *testing.T) {
	status := http.StatusServiceUnavailable
	fg := &fakeGroq{reply: func(_ int, w http.ResponseWriter) { w.WriteHeader(status) }}
	srv := httptest.NewServer(fg)
	defer srv.Close()
	ec := newTestEval(t, srv, condFull)
	ec.jitter = func() float64 { return 1 }
	db := newFakeDB()
	if _, err := aiWith(ec, db).Chat(ctx, userA, "halo"); err == nil {
		t.Fatal("want error")
	}
	if ec.Last.Attempts != 4 || ec.Last.ErrorType != "unavailable" {
		t.Fatalf("attempts=%d type=%q", ec.Last.Attempts, ec.Last.ErrorType)
	}
	if want := []float64{1, 2, 4}; len(ec.Last.Waits) != 3 || ec.Last.Waits[0] != want[0] || ec.Last.Waits[2] != want[2] {
		t.Fatalf("backoff waits %v want %v", ec.Last.Waits, want)
	}
	status = http.StatusUnauthorized
	_, _ = aiWith(ec, db).Chat(ctx, userA, "halo")
	if ec.Last.Attempts != 1 || ec.Last.ErrorType != "auth" {
		t.Fatalf("auth: attempts=%d type=%q", ec.Last.Attempts, ec.Last.ErrorType)
	}
}
