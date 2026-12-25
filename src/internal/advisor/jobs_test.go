package advisor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestSmall(t *testing.T) {
	for _, c := range []struct {
		n    int64
		name string
		want bool
	}{
		{3402836480, "granite-4.1-3b", true}, {12_000_000_000, "anything-3b", false}, {0, "granite-4.1-3b-Q3_K_S.gguf", true},
		{0, "qwen-14b-q4", false}, {0, "qwen-8B.gguf", false}, {0, "SmolVLM2-500M", true}, {0, "mystery", true},
	} {
		if got := Small(c.n, c.name); got != c.want {
			t.Errorf("%d %s: %v", c.n, c.name, got)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"x","meta":{"n_params":3402836480}}]}`)
	}))
	defer srv.Close()
	if n := model.New(srv.URL, "x", 1, 0, time.Second).Weights(context.Background()); n != 3402836480 {
		t.Error(n)
	}
}

func TestSkilledWorkOverTheWire(t *testing.T) {
	ctx := context.Background()
	s, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key := func() ([]byte, error) { return []byte("sk-or-test-key-0123456789"), nil }
	calls, answer, sent := 0, "", ""
	wire := trip(func(r *http.Request) (*http.Response, error) {
		calls++
		b, _ := io.ReadAll(r.Body)
		sent = string(b)
		content, _ := json.Marshal(answer)
		body := fmt.Sprintf(`{"model":"openai/gpt-6-luna","choices":[{"message":{"content":%s},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"cost":0.001}}`, content)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	books := helper(s, "luna", "books", key, wire)
	ask := []model.Message{{Role: "user", Content: "Pick one."}}
	if _, err := books.Complete(ctx, ask, ""); err == nil || calls != 0 {
		t.Fatal("a job was done by nobody", err)
	}
	if err := s.SetCaretakerPolicy(ctx, store.CaretakerPolicy{Hired: true, Mind: "luna", YearlyUSD: 5}); err != nil {
		t.Fatal(err)
	}
	answer = "quiet"
	if res, err := books.Complete(ctx, ask, ""); err != nil || res.Content != "quiet" {
		t.Fatal(res, err)
	}
	if !strings.Contains(sent, `"data_collection":"deny"`) {
		t.Error(sent)
	}
	uses, err := s.HostedUses(ctx)
	if err != nil || len(uses) != 1 || uses[0].Calls != 1 || uses[0].Cost != 0.001 {
		t.Fatal(uses, err)
	}
}
