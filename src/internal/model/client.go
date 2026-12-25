// Package model talks to a local llama-server over its OpenAI-compatible API.
//
// Four behaviours in this file were bought with a day of wrong measurements.
// Read models/FINDINGS.md section 5 before relaxing any of them.
package model

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrVoid is the single most important error in this package.
//
// A reasoning model whose thinking does not fit the token budget returns EMPTY
// content while reporting hundreds of generated tokens. That is a MISSING
// measurement, not a wrong answer. Scoring it as a bad answer is how three
// models got false verdicts in the bench -- MiniCPM5-2B read as 5/10 and
// disqualified, then 9/10 and best in field, on one flag.
//
// Detection needs no knowledge of the cause: empty content, tokens spent.
var ErrVoid = errors.New("void completion: model spent tokens but returned no content")

type Client struct {
	Cloud func(context.Context, *Client, []Message, string) (Result, error) `json:"-"`
	// Only the production runner supplies this, while holding the machine lock.
	Recover          func(context.Context) bool `json:"-"`
	Seed             *int                       `json:"-"` // optional reproducible sampling for local experiments
	RejectTruncation bool
	BaseURL          string
	Model            string
	MaxTokens        int
	Temp             float64
	HTTP             *http.Client
}

func New(baseURL, modelName string, maxTokens int, temp float64, timeout time.Duration) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"), Model: modelName,
		MaxTokens: maxTokens, Temp: temp,
		HTTP: &http.Client{Timeout: timeout},
	}
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	// CachedTokens and FreshTokens are llama-server's own accounting
	// (timings.cache_n, timings.prompt_n): prompt tokens served from the KV
	// cache vs read fresh. S22: a long shared prefix is only affordable if
	// it comes from cache, so every call records whether it did. Zero from a
	// server that does not report timings.
	CachedTokens int `json:"-"`
	FreshTokens  int `json:"-"`
	// PromptMs is the server's time to read the fresh tokens
	// (timings.prompt_ms, S25): with FreshTokens it gives this machine's own
	// prefill rate, which is what a cached token is worth.
	PromptMs float64 `json:"-"`
}

type Result struct {
	Content string
	Usage   Usage
	Elapsed time.Duration
	// Reasoning is kept only so `ghost doctor` can assert it is empty. The
	// ghost never reads it for content.
	Reasoning string
}

// TokensPerSec is the throughput figure. Note it is NOISY: ghostbench measured
// 42.4, 36.5 and 29.8 tok/s across three identical runs of one model. Treat a
// single number as an anecdote.
func (r Result) TokensPerSec() float64 {
	s := r.Elapsed.Seconds()
	if s <= 0 || r.Usage.CompletionTokens == 0 {
		return 0
	}
	return float64(r.Usage.CompletionTokens) / s
}

type chatReq struct {
	Seed        *int      `json:"seed,omitempty"`
	Model       string    `json:"model,omitempty"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
	Grammar     string    `json:"grammar,omitempty"`
	Stream      bool      `json:"stream"`

	// CachePrompt reuses the server's KV cache for a matching prompt PREFIX.
	//
	// Every judgement in a run sends a byte-identical system prompt, so the
	// server can skip reprocessing it. Measured on this machine, one judgement
	// with a 127-token system prefix:
	//
	//	off: 146 prompt tokens processed, ~900 ms
	//	on:   19 prompt tokens processed, ~280 ms
	//
	// About 620 ms saved per judgement, and the ghost makes ~17 a run.
	//
	// Beware the tok/s figure when checking this: it DROPS from 155 to 69,
	// because fixed overhead dominates 19 tokens. Total milliseconds is the
	// honest number; throughput over a cached prefix is a ratio with a tiny
	// denominator.
	//
	// This only works because the system prompt is identical and FIRST.
	// Anything run-specific (the gap line, the runbook block) belongs in the
	// user turn, or the prefix stops matching and the saving disappears.
	CachePrompt bool `json:"cache_prompt"`
}

type chatResp struct {
	Choices []struct {
		Message struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage   Usage `json:"usage"`
	Timings struct {
		CacheN   int     `json:"cache_n"`
		PromptN  int     `json:"prompt_n"`
		PromptMs float64 `json:"prompt_ms"`
	} `json:"timings"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Complete sends one request. grammar may be empty.
//
// Grammar use is deliberate and narrow: apply it ONLY where the output shape
// matters. FINDINGS.md section 7 measured grammars making answers WORSE on
// prompts whose correct answer is prose -- the model spends its budget
// satisfying the envelope instead of thinking.
func (c *Client) Complete(ctx context.Context, msgs []Message, grammar string) (Result, error) {
	if c.Cloud != nil {
		return c.Cloud(ctx, c, msgs, grammar)
	}
	res, err := c.completeOnce(ctx, msgs, grammar)
	if err != nil && c.Recover != nil && ctx.Err() == nil && transportFailure(err) && c.Recover(ctx) {
		return c.completeOnce(ctx, msgs, grammar)
	}
	return res, err
}

func transportFailure(err error) bool {
	var u *url.Error
	var op *net.OpError
	return errors.As(err, &op) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &u)
}

func (c *Client) completeOnce(ctx context.Context, msgs []Message, grammar string) (Result, error) {
	body, err := json.Marshal(chatReq{
		Model: c.Model, Messages: msgs, MaxTokens: c.MaxTokens,
		Seed: c.Seed, Temperature: c.Temp, Grammar: grammar, Stream: false, CachePrompt: true,
	})
	if err != nil {
		return Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.BaseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("model: %w (is llama-server running on %s?)", err, c.BaseURL)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Result{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("model: http %d: %s", resp.StatusCode,
			strings.TrimSpace(string(raw[:min(len(raw), 400)])))
	}
	var cr chatResp
	if err := json.Unmarshal(raw, &cr); err != nil {
		return Result{}, fmt.Errorf("model: decode: %w", err)
	}
	if cr.Error != nil {
		return Result{}, fmt.Errorf("model: %s", cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return Result{}, errors.New("model: no choices in response")
	}
	res := Result{
		Content:   cr.Choices[0].Message.Content,
		Reasoning: cr.Choices[0].Message.ReasoningContent,
		Usage:     cr.Usage,
		Elapsed:   time.Since(start),
	}
	res.Usage.CachedTokens, res.Usage.FreshTokens = cr.Timings.CacheN, cr.Timings.PromptN
	res.Usage.PromptMs = cr.Timings.PromptMs
	// THE VOID CHECK. Order matters: this runs before any grading or parsing,
	// so no downstream code can mistake emptiness for a bad answer.
	if strings.TrimSpace(res.Content) == "" && res.Usage.CompletionTokens > 0 {
		return res, fmt.Errorf("%w (%d tokens generated, %d chars of reasoning)",
			ErrVoid, res.Usage.CompletionTokens, len(res.Reasoning))
	}
	if strings.TrimSpace(res.Content) == "" {
		return res, errors.New("model: empty content and no tokens generated")
	}
	if c.RejectTruncation && cr.Choices[0].FinishReason == "length" {
		return res, errors.New("model reply was truncated at the generation limit")
	}
	return res, nil
}

// RetryTemps is the temperature ladder.
//
// A plain retry at temperature 0 is BIT-IDENTICAL -- same prompt, same seed,
// same answer. A retry loop that resends identical messages at temp 0 is dead
// code that looks like resilience. To actually get a different answer you must
// change the messages or raise the temperature.
var RetryTemps = []float64{0.0, 0.35, 0.8}

// CompleteWithRetry climbs the temperature ladder until the output parses.
//
// accept is the caller's validator. It must NOT receive the model's own failure
// reason on a later attempt: a reason string contains the right answer, and
// feeding it back turns a test of the model into a test of the harness.
func (c *Client) CompleteWithRetry(ctx context.Context, msgs []Message, grammar string,
	attempts int, accept func(string) error) (Result, error) {
	return c.CompleteObserved(ctx, msgs, grammar, attempts, accept, nil)
}

// Attempt is one thing the model said, accepted or not.
//
// WHY THIS TYPE EXISTS. Until now a rejected attempt was discarded inside the
// retry loop: only the surviving answer escaped, so the record showed a clean
// answer where there had been an argument. "The model said X, the echo
// validator refused it, it tried again hotter and said Y" is the most
// informative thing there is about how this system behaves -- and it was
// thrown away at the exact moment it was generated.
//
// It is also the latency record. One retry costs ~10 s median on this
// hardware, which wipes out roughly 95% of everything prompt caching saves.
// A table of retries IS the performance budget.
type Attempt struct {
	N       int
	Temp    float64
	Content string
	Usage   Usage
	// TokS is this attempt's throughput. Per attempt rather than per waking,
	// because the retry ladder raises temperature and a hotter sample is not
	// guaranteed to generate at the same rate.
	TokS float64
	// Err is a transport failure or a void result: the model did not produce
	// usable output at all.
	Err error
	// Reject is a validator refusal: the model produced output and it was not
	// acceptable. Distinct from Err, because the two have different causes and
	// different fixes -- one is infrastructure, the other is the prompt.
	Reject error
}

// Accepted reports whether this attempt was the one that survived.
func (a Attempt) Accepted() bool { return a.Err == nil && a.Reject == nil }

// Reason gives a short label for why an attempt was refused, for storage.
func (a Attempt) Reason() string {
	switch {
	case a.Err != nil:
		if errors.Is(a.Err, ErrVoid) {
			return "void"
		}
		return "transport"
	case a.Reject != nil:
		// ASK THE ERROR, do not read its prose.
		//
		// The first version sniffed the message text, and it was wrong within
		// minutes: it looked for "repeat" while the validator says
		// "repetition", so every repetition refusal was filed as "other" --
		// silently, and the retry statistics would have been quietly useless.
		//
		// The validators already have TYPED errors. Letting each declare its
		// own kind puts the knowledge where it belongs and means rewording a
		// message cannot break the statistics. The string fallback remains for
		// errors from elsewhere, and "other" is honest about what it means.
		var k Classified
		if errors.As(a.Reject, &k) {
			return k.RefusalKind()
		}
		return rejectKind(a.Reject.Error())
	}
	return ""
}

// Classified is implemented by a validator error that knows what kind of
// refusal it is. Preferred over inspecting the message, which drifts.
type Classified interface {
	error
	RefusalKind() string
}

func rejectKind(msg string) string {
	m := strings.ToLower(msg)
	switch {
	case strings.Contains(m, "echo"):
		return "echo"
	case strings.Contains(m, "repeat"), strings.Contains(m, "repet"),
		strings.Contains(m, "loop"):
		return "repetition"
	case strings.Contains(m, "parse"), strings.Contains(m, "grammar"):
		return "grammar"
	case strings.Contains(m, "sever"):
		return "severity"
	}
	return "other"
}

// CompleteObserved is CompleteWithRetry with a window into every attempt.
//
// The observer is called for each attempt, accepted or not, BEFORE the function
// returns -- so a caller recording a transcript sees the rejected attempts even
// when the call ultimately fails. An observer that panics or blocks would break
// judging, so it is documented as required to be cheap and non-failing: it
// writes to a slice, and persistence happens afterwards.
func (c *Client) CompleteObserved(ctx context.Context, msgs []Message, grammar string,
	attempts int, accept func(string) error, observe func(Attempt)) (Result, error) {

	if attempts < 1 {
		attempts = 1
	}
	var last Result
	var lastErr error
	orig := c.Temp
	defer func() { c.Temp = orig }()

	for i := 0; i < attempts; i++ {
		if i < len(RetryTemps) {
			c.Temp = RetryTemps[i]
		}
		at := Attempt{N: i + 1, Temp: c.Temp}
		res, err := c.Complete(ctx, msgs, grammar)
		last, lastErr = res, err
		at.Content, at.Usage, at.TokS = res.Content, res.Usage, res.TokensPerSec()
		if err != nil {
			at.Err = err
			if observe != nil {
				observe(at)
			}
			// A void result is worth retrying hotter: a lower-effort sample may
			// fit the budget. A transport error is not the model's fault and
			// retrying will not help, so stop.
			if errors.Is(err, ErrVoid) {
				continue
			}
			return res, err
		}
		if accept != nil {
			if aerr := accept(res.Content); aerr != nil {
				at.Reject = aerr
				if observe != nil {
					observe(at)
				}
				lastErr = aerr
				continue
			}
		}
		if observe != nil {
			observe(at)
		}
		return res, nil
	}
	return last, fmt.Errorf("model: %d attempts exhausted: %w", attempts, lastErr)
}

// Health is what `ghost doctor` reports.
type Health struct {
	Reachable        bool
	ThinkingDisabled bool
	Content          string
	ReasoningChars   int
	Err              string
}

// SmokeTest is MANDATORY before believing any output from a new model.
//
// It asserts the thinking channel is actually off. llama-server ACCEPTS
// {"thinking":false} and SILENTLY IGNORES it on models that honour
// {"enable_thinking":false} -- a wrong flag name produces no warning at all,
// just empty answers that look like stupidity.
func (c *Client) SmokeTest(ctx context.Context) Health {
	var h Health
	res, err := c.Complete(ctx, []Message{
		{Role: "user", Content: "Reply with only the word OK."},
	}, "")
	h.Content = strings.TrimSpace(res.Content)
	h.ReasoningChars = len(strings.TrimSpace(res.Reasoning))
	if err != nil {
		h.Err = err.Error()
		// A void IS a reply: the server answered, the model just spent its
		// whole budget thinking. That means reachable, and thinking still on.
		if errors.Is(err, ErrVoid) {
			h.Reachable = true
			h.ThinkingDisabled = false
			h.Err = "thinking appears to be ENABLED -- " + err.Error() +
				`; start llama-server with --chat-template-kwargs '{"enable_thinking":false}'`
		}
		return h
	}
	h.Reachable = true
	h.ThinkingDisabled = h.ReasoningChars == 0
	return h
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// LoadedModel asks the server which weights are actually resident.
//
// WHY THIS MATTERS MORE THAN IT LOOKS. The model stays loaded across runs by
// design (DESIGN.md, "One model, resident"). That makes a silent swap
// invisible: someone restarts llama-server with a different GGUF, every
// subsequent run succeeds, and findings from before and after the swap sit in
// the same table looking comparable. They are not. A number is only comparable
// to another number produced by the same weights.
//
// So the run records what the SERVER said was loaded, not what the config
// hoped for. Config is an intention; this is an observation.
// Weights is how many parameters the served model has, or 0 when the server does
// not say.
func (c *Client) Weights(ctx context.Context) int64 {
	if c.Cloud != nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", c.BaseURL+"/v1/models", nil)
	if err != nil {
		return 0
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	var out struct {
		Data []struct {
			Meta struct {
				N int64 `json:"n_params"`
			} `json:"meta"`
		} `json:"data"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&out) != nil || len(out.Data) == 0 {
		return 0
	}
	return out.Data[0].Meta.N
}

func (c *Client) LoadedModel(ctx context.Context) (string, error) {
	if c.Cloud != nil {
		return c.Model, nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET", c.BaseURL+"/v1/models", nil)
	if err != nil {
		return "", err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("model list returned HTTP %d", resp.StatusCode)
	}
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Data) == 0 {
		return "", fmt.Errorf("model: server reported no loaded model")
	}
	// Report the basename only: the full path can contain a user directory,
	// and this string is written to a public-repo-adjacent database and shown
	// in letters.
	id := out.Data[0].ID
	if i := strings.LastIndexAny(id, `/\`); i >= 0 {
		id = id[i+1:]
	}
	return id, nil
}
