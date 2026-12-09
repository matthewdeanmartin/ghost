package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// canned serves a fixed sequence of completions, one per request.
func canned(t *testing.T, bodies ...string) *httptest.Server {
	t.Helper()
	n := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := n
		n++
		if i >= len(bodies) {
			i = len(bodies) - 1
		}
		resp := map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": bodies[i]}}},
			"usage": map[string]any{
				"prompt_tokens": 100, "completion_tokens": 20, "total_tokens": 120,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
}

// THE POINT OF THE WHOLE TRANSCRIPT FEATURE.
//
// A rejected attempt used to be discarded inside the retry loop, so the record
// showed a clean answer where there had been an argument. This test is the only
// proof that refusals now survive -- and it has to be deterministic, because a
// live run may well accept every attempt first try, as four out of four did
// when the feature went in.
func TestTheObserverSeesRefusedAttempts(t *testing.T) {
	srv := canned(t, "first try, bad", "second try, bad", "third try, good")
	defer srv.Close()
	c := New(srv.URL, "test-model", 200, 0.2, 5*time.Second)

	calls := 0
	accept := func(s string) error {
		calls++
		if calls < 3 {
			return errors.New("prompt echo rejected")
		}
		return nil
	}
	var seen []Attempt
	res, err := c.CompleteObserved(context.Background(),
		[]Message{{Role: "user", Content: "hi"}}, "", 3, accept,
		func(a Attempt) { seen = append(seen, a) })
	if err != nil {
		t.Fatalf("should have succeeded on the third attempt: %v", err)
	}
	if res.Content != "third try, good" {
		t.Errorf("content = %q, want the accepted attempt", res.Content)
	}
	if len(seen) != 3 {
		t.Fatalf("observer saw %d attempts, want 3 -- the refusals are the "+
			"informative part and must not be dropped", len(seen))
	}
	for i, want := range []bool{false, false, true} {
		if seen[i].Accepted() != want {
			t.Errorf("attempt %d accepted=%v, want %v", i+1, seen[i].Accepted(), want)
		}
	}
	if seen[0].Reason() != "echo" {
		t.Errorf("attempt 1 reason = %q, want echo", seen[0].Reason())
	}
	// The RAW text of a refused attempt must be kept. A cleaned-up transcript
	// cannot show why something was refused, which is the only reason to keep
	// refused attempts at all.
	if seen[0].Content != "first try, bad" {
		t.Errorf("refused attempt 1 content = %q; the raw text must survive", seen[0].Content)
	}
	// The temperature ladder should be visible: a retry at the same
	// temperature is not a retry, it is a re-roll of the same distribution.
	if len(RetryTemps) > 1 && seen[1].Temp == seen[0].Temp {
		t.Errorf("attempt 2 ran at the same temperature (%v) as attempt 1", seen[0].Temp)
	}
}

// When every attempt is refused the call fails -- and the transcript must STILL
// hold all of them, because a waking that produced nothing usable is exactly
// the case someone will want to read later.
func TestRefusalsSurviveATotalFailure(t *testing.T) {
	srv := canned(t, "nope")
	defer srv.Close()
	c := New(srv.URL, "test-model", 200, 0.2, 5*time.Second)

	var seen []Attempt
	_, err := c.CompleteObserved(context.Background(),
		[]Message{{Role: "user", Content: "hi"}}, "", 3,
		func(string) error { return errors.New("repetition detected") },
		func(a Attempt) { seen = append(seen, a) })
	if err == nil {
		t.Fatal("expected failure after three refusals")
	}
	if len(seen) != 3 {
		t.Errorf("observer saw %d attempts, want 3", len(seen))
	}
	for _, a := range seen {
		if a.Reason() != "repetition" {
			t.Errorf("reason = %q, want repetition", a.Reason())
		}
	}
}

// A void result -- empty content with completion_tokens > 0 -- is a MISSING
// MEASUREMENT, not a wrong answer, and must be labelled distinctly so it is
// never averaged in with refusals.
func TestVoidIsLabelledAsVoidNotAsARefusal(t *testing.T) {
	a := Attempt{N: 1, Err: fmt.Errorf("wrapped: %w", ErrVoid)}
	if got := a.Reason(); got != "void" {
		t.Errorf("reason = %q, want void", got)
	}
	if a.Accepted() {
		t.Error("a void attempt is not accepted")
	}
}
