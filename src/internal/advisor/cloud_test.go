package advisor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestWholeGhost(t *testing.T) {
	ctx := context.Background()
	s, err := store.Open(filepath.Join(t.TempDir(), "temp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const key = "sk-or-unit-credential"
	t.Setenv("GHOST_BACKUP_GITHUB_TOKEN", "opaque-value")
	for _, name := range []string{"luna", "haiku"} {
		if err = s.SetCloudPolicy(ctx, "cloud", name); err != nil {
			t.Fatal(err)
		}
		c := model.New("http://unused.invalid", "local", 24, 0, time.Second)
		Attach(c, s, name, "chat")
		if id, err := c.LoadedModel(ctx); err != nil || id != Model(name) {
			t.Fatal(id, err)
		}
		if busy, err := c.SlotBusy(ctx); err != nil || busy {
			t.Fatal(err)
		}
		msgs := []model.Message{{Role: "user", Content: "A diary passage " + key + " opaque-value Bearer confidential\npassword=hidden\nBackup passphrase is fictional multi word phrase\nnewPassword: old phrase\n-----BEGIN PRIVATE KEY-----\nhidden\n-----END PRIVATE KEY-----"}}
		if n, e := c.InputTokens(ctx, msgs); e != nil || n <= 0 {
			t.Fatal(n, e)
		}
		keyFn := func() ([]byte, error) { return []byte(key), nil }
		tr := stub(func(r *http.Request) (*http.Response, error) {
			data, _ := io.ReadAll(r.Body)
			var req struct {
				Model    string
				Messages []model.Message
			}
			if json.Unmarshal(data, &req) != nil || req.Model != Model(name) || r.Header.Get("Authorization") != "Bearer "+key || r.URL.Host != "openrouter.ai" {
				t.Fatal("bad routing")
			}
			if !strings.Contains(string(data), `"enum":["pass","fail"]`) {
				t.Fatal("missing structured choice")
			}
			if !strings.Contains(string(data), "A diary passage") {
				t.Fatal("lost ordinary context")
			}
			for _, v := range []string{key, "opaque-value", "hidden", "confidential", "fictional", "phrase"} {
				if strings.Contains(string(data), v) {
					t.Fatal("secret in prompt")
				}
			}
			reply := fmt.Sprintf(`{"model":%q,"choices":[{"finish_reason":"stop","message":{"content":"{\"choice\":\"pass\"}"}}],"usage":{"cost":0.0001,"prompt_tokens":82,"completion_tokens":4}}`, req.Model)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(reply))}, nil
		})
		res, e := generate(ctx, c, s, name, "chat", msgs, `root ::= ("pass" | "fail")`, keyFn, tr)
		if e != nil || res.Content != "pass" || res.Usage.PromptTokens != 82 {
			t.Fatal(res, e)
		}
		registry := filepath.Join(filepath.Dir(s.Path()), "backup-destinations.json")
		if err = os.WriteFile(registry, []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
		blocked := stub(func(*http.Request) (*http.Response, error) {
			t.Fatal("contacted router with unreadable backup registry")
			return nil, nil
		})
		if _, e = generate(ctx, c, s, name, "chat", msgs, "", keyFn, blocked); e == nil {
			t.Fatal("missing preflight error")
		}
		if err = os.Remove(registry); err != nil {
			t.Fatal(err)
		}
		if err = s.SetCloudPolicy(ctx, "local", name); err != nil {
			t.Fatal(err)
		}
		attach(c, s, name, "chat", keyFn, tr)
		if _, e = c.Complete(ctx, msgs, ""); e == nil {
			t.Fatal("continued after opt out")
		}
	}
	if s.SetCloudPolicy(ctx, "cloud", "sol") == nil {
		t.Fatal("expensive primary")
	}
	if _, err = s.StartCloud(ctx, "model", "chat", 0.02); err != nil {
		t.Fatal(err)
	}
	id, err := s.ReserveHelp(ctx, "test", time.Now().Format(time.DateOnly), "test")
	if err != nil {
		t.Fatal(err)
	}
	cost := 0.02
	if err = s.FinishHelp(ctx, id, "done", "test", &cost); err != nil {
		t.Fatal(err)
	}
	bill, err := s.Expenses(ctx, time.Now())
	if err != nil || bill.Calls != 4 || bill.Help != 1 || bill.Unknown != 1 || bill.Input != 164 || bill.Output != 8 || bill.Total < 0.02019 || bill.Total > 0.02021 || bill.Month != bill.Total {
		t.Fatal(bill, err)
	}
}
