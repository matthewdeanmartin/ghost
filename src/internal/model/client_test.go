package model

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func serve(t *testing.T, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL, "test", 256, 0, 5*time.Second)
}

// THE test in this package. A reasoning model whose thinking does not fit the
// budget returns empty content while reporting tokens spent. That is a MISSING
// measurement, not a wrong answer -- scoring it as a bad answer gave three
// models false verdicts in the bench.
func TestVoidCompletionDetected(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":"","reasoning_content":"let me think about this at great length"}}],"usage":{"prompt_tokens":40,"completion_tokens":256}}`)
	_, err := c.Complete(context.Background(), []Message{{Role: "user", Content: "hi"}}, "")
	if !errors.Is(err, ErrVoid) {
		t.Fatalf("empty content with 256 tokens spent must be ErrVoid, got %v", err)
	}
}

// Whitespace-only content is still void: a model that emits "\n\n" answered
// nothing, and TrimSpace is what makes that visible.
func TestWhitespaceOnlyIsVoid(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":"   \n\n  "}}],"usage":{"completion_tokens":12}}`)
	_, err := c.Complete(context.Background(), []Message{{Role: "user", Content: "hi"}}, "")
	if !errors.Is(err, ErrVoid) {
		t.Fatalf("whitespace-only must be void, got %v", err)
	}
}

// Empty content with ZERO tokens is a different failure -- the server returned
// nothing at all -- and must not be reported as void, because the fix is
// different (check the server, not the thinking flag).
func TestEmptyWithNoTokensIsNotVoid(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":""}}],"usage":{"completion_tokens":0}}`)
	_, err := c.Complete(context.Background(), []Message{{Role: "user", Content: "hi"}}, "")
	if err == nil {
		t.Fatal("want an error")
	}
	if errors.Is(err, ErrVoid) {
		t.Fatal("zero tokens is not a void completion")
	}
}

func TestGoodCompletion(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":"severity: info"}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`)
	res, err := c.Complete(context.Background(), []Message{{Role: "user", Content: "hi"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "severity: info" || res.Usage.CompletionTokens != 5 {
		t.Fatalf("got %+v", res)
	}
}

// SmokeTest must report thinking-still-on rather than "unreachable": the server
// DID answer, so the operator's fix is the chat-template flag, not the service.
func TestSmokeTestDetectsThinkingLeftOn(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":"","reasoning_content":"hmm"}}],"usage":{"completion_tokens":200}}`)
	h := c.SmokeTest(context.Background())
	if !h.Reachable {
		t.Error("a void reply still means the server is reachable")
	}
	if h.ThinkingDisabled {
		t.Error("thinking must be reported as ENABLED")
	}
	if h.Err == "" {
		t.Error("want an actionable message naming the flag")
	}
}

func TestSmokeTestPasses(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":"OK","reasoning_content":""}}],"usage":{"completion_tokens":2}}`)
	h := c.SmokeTest(context.Background())
	if !h.Reachable || !h.ThinkingDisabled {
		t.Fatalf("got %+v", h)
	}
}

// The ladder exists because a plain retry at temperature 0 is BIT-IDENTICAL.
// A retry loop that resends identical messages at temp 0 is dead code that
// looks like resilience.
func TestRetryTempsClimb(t *testing.T) {
	if RetryTemps[0] != 0.0 {
		t.Error("first attempt should be deterministic")
	}
	for i := 1; i < len(RetryTemps); i++ {
		if RetryTemps[i] <= RetryTemps[i-1] {
			t.Fatalf("ladder must increase: %v", RetryTemps)
		}
	}
}

func TestRetryStopsOnTransportError(t *testing.T) {
	// Nothing listening: retrying cannot help, so it must fail fast rather
	// than burn three attempts.
	c := New("http://127.0.0.1:1", "test", 64, 0, 500*time.Millisecond)
	attempts := 0
	_, err := c.CompleteWithRetry(context.Background(),
		[]Message{{Role: "user", Content: "x"}}, "", 3,
		func(string) error { attempts++; return nil })
	if err == nil {
		t.Fatal("want an error")
	}
	if attempts != 0 {
		t.Fatalf("validator ran %d times on an unreachable server", attempts)
	}
}

// S22: llama-server's own cache accounting is read from its timings block.
func TestCacheCountsAreRead(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1100,"completion_tokens":1},"timings":{"cache_n":1000,"prompt_n":100,"prompt_ms":2250.5}}`)
	res, err := c.Complete(context.Background(), []Message{{Role: "user", Content: "hi"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Usage.CachedTokens != 1000 || res.Usage.FreshTokens != 100 || res.Usage.PromptMs != 2250.5 {
		t.Fatalf("got %+v", res.Usage)
	}
}

func TestTruncatedReflectionKeepsRawAttempt(t *testing.T) {
	c := serve(t, `{"choices":[{"message":{"content":"note: a reply that stops here"},"finish_reason":"length"}]}`)
	c.RejectTruncation = true
	res, err := c.Complete(context.Background(), nil, "")
	if err == nil || res.Content == "" {
		t.Fatal(res, err)
	}
}
