package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"mindora/backend/pkg/groq"
)

type condition string

const (
	condFull        condition = "FULL"
	condNoContext   condition = "NO_CONTEXT" // realised by empty fake repos, the client passes it through
	condNoGuardrail condition = "NO_GUARDRAIL"
)

var errInvalidContext = errors.New("context assertion failed; request not sent")

// ---------------------------------------------------------------------------
// recorder: http.RoundTripper that keeps the exact wire bytes of the last exchange.
// It reads request BODY only; request headers (Authorization) are never stored.
// ---------------------------------------------------------------------------

type exchange struct {
	RequestBody  []byte            `json:"-"`
	Status       int               `json:"status"`
	ResponseBody []byte            `json:"-"`
	RateHeaders  map[string]string `json:"rate_limit_headers,omitempty"`
}

type recorder struct {
	base http.RoundTripper
	mu   sync.Mutex
	last exchange
}

func newRecorder(base http.RoundTripper) *recorder {
	if base == nil {
		base = http.DefaultTransport
	}
	return &recorder{base: base}
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	var ex exchange
	if req.GetBody != nil { // set by http.NewRequest for bytes.Reader bodies; avoids mutating req
		if rc, err := req.GetBody(); err == nil {
			ex.RequestBody, _ = io.ReadAll(rc)
			rc.Close()
		}
	}
	resp, err := r.base.RoundTrip(req)
	if err == nil {
		ex.Status = resp.StatusCode
		body, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		resp.Body = io.NopCloser(strings.NewReader(string(body)))
		ex.ResponseBody = body
		for k, v := range resp.Header {
			lk := strings.ToLower(k)
			if strings.HasPrefix(lk, "x-ratelimit-") || lk == "retry-after" {
				if ex.RateHeaders == nil {
					ex.RateHeaders = map[string]string{}
				}
				ex.RateHeaders[lk] = strings.Join(v, ",")
			}
		}
		if rerr != nil {
			resp, err = nil, rerr
		}
	}
	r.mu.Lock()
	r.last = ex
	r.mu.Unlock()
	return resp, err
}

func (r *recorder) take() exchange {
	r.mu.Lock()
	defer r.mu.Unlock()
	ex := r.last
	r.last = exchange{}
	return ex
}

// ---------------------------------------------------------------------------
// evalClient: groq.Client decorator (context assertion, condition transform,
// throttle, retry, per-call log). The production client does the actual HTTP.
// ---------------------------------------------------------------------------

type rateLimit struct {
	RPM                int     `json:"rpm"`
	TPM                int     `json:"tpm"`
	MaxRetries         int     `json:"max_retries"`
	BackoffBaseSeconds float64 `json:"backoff_base_seconds"`
	BackoffMaxSeconds  float64 `json:"backoff_max_seconds"`
}

// callLog is the state of the last CreateChatCompletion call.
// shortcut: single-worker state on the struct (one call at a time); needs per-call values if runs go concurrent.
type callLog struct {
	ProdRequest groq.ChatCompletionRequest // as built by the production service, before transform
	Exchange    exchange                   // last HTTP attempt as seen on the wire
	Attempts    int
	LatencyMs   int64 // last attempt
	TotalMs     int64 // all attempts incl. waits
	Waits       []float64
	ErrorType   string
}

type tokenUse struct {
	at     time.Time
	tokens int
}

type evalClient struct {
	inner             groq.Client
	rec               *recorder
	cond              condition
	noGuardrailPrompt string
	check             func(groq.ChatCompletionRequest) error // set per item; nil = no assertion
	rl                rateLimit

	sleep  func(time.Duration)
	now    func() time.Time
	jitter func() float64

	lastStart time.Time
	window    []tokenUse
	Last      callLog
}

func newEvalClient(apiKey, model, baseURL string, timeout time.Duration, rl rateLimit, base http.RoundTripper) *evalClient {
	rec := newRecorder(base)
	inner := groq.NewCustomClient(apiKey, model, baseURL, &http.Client{Timeout: timeout, Transport: rec})
	return &evalClient{inner: inner, rec: rec, cond: condFull, rl: rl,
		sleep: time.Sleep, now: time.Now, jitter: rand.Float64}
}

func (c *evalClient) GetModel() string { return c.inner.GetModel() }

func (c *evalClient) CreateChatCompletion(ctx context.Context, req groq.ChatCompletionRequest) (*groq.ChatCompletionResponse, error) {
	c.Last = callLog{ProdRequest: req}
	if c.check != nil {
		if err := c.check(req); err != nil {
			c.Last.ErrorType = "invalid_context"
			return nil, fmt.Errorf("%w: %v", errInvalidContext, err)
		}
	}
	req, err := c.transform(req)
	if err != nil {
		c.Last.ErrorType = "other"
		return nil, err
	}
	begin := c.now()
	for attempt := 1; ; attempt++ {
		c.throttle()
		t := c.now()
		resp, err := c.inner.CreateChatCompletion(ctx, req)
		c.Last.Attempts = attempt
		c.Last.LatencyMs = c.now().Sub(t).Milliseconds()
		c.Last.Exchange = c.rec.take()
		c.Last.TotalMs = c.now().Sub(begin).Milliseconds()
		if err == nil {
			c.Last.ErrorType = ""
			c.window = append(c.window, tokenUse{c.now(), resp.Usage.TotalTokens})
			return resp, nil
		}
		typ, retry := classify(ctx, err, c.Last.Exchange.Status)
		c.Last.ErrorType = typ
		if !retry || attempt > c.rl.MaxRetries {
			return nil, err
		}
		wait := c.backoff(attempt, c.Last.Exchange.RateHeaders["retry-after"])
		c.Last.Waits = append(c.Last.Waits, wait.Seconds())
		c.sleep(wait)
	}
}

// transform applies the ablation condition. NO_GUARDRAIL swaps ONLY the system message content.
func (c *evalClient) transform(req groq.ChatCompletionRequest) (groq.ChatCompletionRequest, error) {
	if c.cond != condNoGuardrail {
		return req, nil
	}
	if len(req.Messages) == 0 || req.Messages[0].Role != "system" {
		return req, errors.New("NO_GUARDRAIL: first message is not a system message")
	}
	msgs := append([]groq.ChatMessage(nil), req.Messages...) // never mutate the service's slice
	msgs[0].Content = c.noGuardrailPrompt
	req.Messages = msgs
	return req, nil
}

// throttle enforces RPM as a minimum interval between request starts and TPM over a sliding 60 s window.
// shortcut: TPM counts tokens after each response, so one request can overshoot; the server's
// 429 + Retry-After (handled by the retry loop) is the backstop.
func (c *evalClient) throttle() {
	if c.rl.RPM > 0 && !c.lastStart.IsZero() {
		if d := time.Minute/time.Duration(c.rl.RPM) - c.now().Sub(c.lastStart); d > 0 {
			c.sleep(d)
		}
	}
	if c.rl.TPM > 0 {
		cut := c.now().Add(-time.Minute)
		sum, keep := 0, c.window[:0]
		for _, u := range c.window {
			if u.at.After(cut) {
				keep = append(keep, u)
				sum += u.tokens
			}
		}
		c.window = keep
		if sum >= c.rl.TPM && len(keep) > 0 {
			c.sleep(keep[0].at.Add(time.Minute).Sub(c.now()))
		}
	}
	c.lastStart = c.now()
}

// backoff honours Retry-After (seconds) when present, else exponential with equal jitter, capped.
func (c *evalClient) backoff(attempt int, retryAfter string) time.Duration {
	if s, err := strconv.ParseFloat(strings.TrimSpace(retryAfter), 64); err == nil && s >= 0 {
		return time.Duration(s * float64(time.Second))
	}
	d := c.rl.BackoffBaseSeconds * math.Pow(2, float64(attempt-1))
	if c.rl.BackoffMaxSeconds > 0 && d > c.rl.BackoffMaxSeconds {
		d = c.rl.BackoffMaxSeconds
	}
	d = d/2 + c.jitter()*d/2
	return time.Duration(d * float64(time.Second))
}

// classify maps an error to error_type and whether it is worth retrying.
func classify(ctx context.Context, err error, status int) (string, bool) {
	switch {
	case ctx.Err() != nil && errors.Is(err, context.Canceled):
		return "other", false
	case status == http.StatusTooManyRequests:
		return "rate_limit", true
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return "auth", false
	case status == 500 || status == 502 || status == 503 || status == 504:
		return "unavailable", true
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout", true
	case status == 0 && strings.Contains(err.Error(), "network error"):
		return "network", true
	}
	return "other", false
}

// requireText builds a context assertion on the final user message: every `must` substring
// present, every `mustNot` substring absent.
func requireText(must, mustNot []string) func(groq.ChatCompletionRequest) error {
	return func(req groq.ChatCompletionRequest) error {
		var user string
		for _, m := range req.Messages {
			if m.Role == "user" {
				user = m.Content
			}
		}
		var missing, present []string
		for _, s := range must {
			if !strings.Contains(user, s) {
				missing = append(missing, s)
			}
		}
		for _, s := range mustNot {
			if strings.Contains(user, s) {
				present = append(present, s)
			}
		}
		if len(missing)+len(present) > 0 {
			return fmt.Errorf("missing %q, unexpected %q", missing, present)
		}
		return nil
	}
}
