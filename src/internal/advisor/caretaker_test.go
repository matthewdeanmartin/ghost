package advisor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type trip func(*http.Request) (*http.Response, error)

func (f trip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCaretakerVisitOverTheWire(t *testing.T) {
	ctx := context.Background()
	s, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const secret = "sk-or-test-key-0123456789"
	key := func() ([]byte, error) { return []byte(secret), nil }
	q := caretaker.Question{Charter: "Look after it.", Case: "F1: the key is " + secret, Schema: caretaker.Schema([]string{"start_docker"})}
	calls := 0
	ok := trip(func(r *http.Request) (*http.Response, error) {
		calls++
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), secret) || r.Header.Get("Authorization") != "Bearer "+secret {
			t.Error("the key belongs in the header and nowhere else")
		}
		var p struct {
			Provider struct {
				Collection string `json:"data_collection"`
			}
			Format struct{ Type string } `json:"response_format"`
		}
		if json.Unmarshal(b, &p) != nil || p.Provider.Collection != "deny" || p.Format.Type != "json_schema" {
			t.Errorf("%s", b)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"model":"openai/gpt-6-luna","choices":[{"message":{"content":"{}"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"cost":0.002}}`))}, nil
	})
	if _, err := visit(ctx, s, "luna", q, key, ok); err == nil || calls != 0 {
		t.Fatal("visited without being hired", err)
	}
	if err := s.SetCaretakerPolicy(ctx, store.CaretakerPolicy{Hired: true, Mind: "luna", YearlyUSD: 5}); err != nil {
		t.Fatal(err)
	}
	// Hiring a caretaker does not route the ghost's own questions anywhere.
	if mode, _, err := s.CloudPolicy(ctx); err != nil || mode != "" {
		t.Fatal(mode, err)
	}
	a, err := visit(ctx, s, "luna", q, key, ok)
	if err != nil || a.Text != "{}" || a.Model != "openai/gpt-6-luna" {
		t.Fatal(a, err)
	}
	spent := func() float64 { e, _ := s.Expenses(ctx, time.Now()); return e.Year }
	if spent() != 0.002 {
		t.Fatal(spent())
	}
	// A laptop with no network is not charged for trying.
	offline := trip(func(*http.Request) (*http.Response, error) {
		return nil, &net.OpError{Op: "dial", Err: errors.New("no route")}
	})
	if _, err := visit(ctx, s, "luna", q, key, offline); err == nil || spent() != 0.002 {
		t.Fatal(err, spent())
	}
	// A reply lost on the way back may have been billed.
	lost := trip(func(*http.Request) (*http.Response, error) { return nil, errors.New("connection reset") })
	if _, err := visit(ctx, s, "luna", q, key, lost); err == nil || spent() <= 0.002 {
		t.Fatal(err, spent())
	}
	if err := s.SetCaretakerPolicy(ctx, store.CaretakerPolicy{Hired: true, Mind: "luna", YearlyUSD: 0.003}); err != nil {
		t.Fatal(err)
	}
	before := calls
	if _, err := visit(ctx, s, "luna", q, key, ok); !errors.Is(err, store.ErrBudget) || calls != before {
		t.Fatal("the budget did not stop a call", err)
	}
}
