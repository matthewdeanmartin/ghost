package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func reckonGhost(t *testing.T, replies ...string) (*Ghost, *config.Config) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"fake-weights.gguf"}]}`)
		case "/props":
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":8192}}`)
		case "/v1/chat/completions/input_tokens":
			fmt.Fprint(w, `{"input_tokens":900}`)
		case "/v1/chat/completions":
			reply := replies[min(calls, len(replies)-1)]
			calls++
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": reply}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	cfg := config.Default()
	cfg.Model.BaseURL = srv.URL
	cfg.StateDir = t.TempDir()
	cfg.Reflection.Style = "full"
	cfg.Recipient = "operator@localhost"
	if err := os.WriteFile(cfg.BuddhaPath(), []byte("You're the ghost of a test laptop."), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	d := diary.Diary{Path: cfg.DiaryPath()}
	for _, b := range []string{"Go record: a calm night.", "Ghost (m, t=0.00): C: slipped another gigabyte."} {
		if err := d.Append(diary.Entry{At: time.Now().Add(-time.Hour), Body: b}); err != nil {
			t.Fatal(err)
		}
	}
	g := &Ghost{currentRun: "r1", Cfg: cfg, Store: st, Mail: mail.New(cfg.MaildirPath()), Log: t.Logf,
		Model: model.New(cfg.Model.BaseURL, cfg.Model.Name, cfg.Model.MaxTokens, 0, time.Minute)}
	if err := st.StartRun(context.Background(), "r1", "schedule"); err != nil {
		t.Fatal(err)
	}
	return g, cfg
}

func letterText(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReckoningWritesDigestAndLetter(t *testing.T) {
	g, _ := reckonGhost(t, "note: A quiet week; C: is the one to watch.\ndigest: C: loses about a gigabyte a day. Nights are calm.")
	if !g.ReckoningDue() {
		t.Fatal("a ghost that never reckoned is not due")
	}
	path, err := g.Reckon(context.Background(), "r1")
	if err != nil {
		t.Fatal(err)
	}
	digest, _ := os.ReadFile(g.digestPath())
	if !strings.Contains(string(digest), "gigabyte a day") {
		t.Fatalf("digest.md: %q", digest)
	}
	hist, _ := os.ReadFile(g.digestsPath())
	if !strings.Contains(string(hist), "fake-weights") {
		t.Fatalf("history lacks the byline: %q", hist)
	}
	body := letterText(t, path)
	for _, want := range []string{"the week", "carrying forward", "~ fake-weights", "diary entries   2"} {
		if !strings.Contains(body, want) {
			t.Errorf("weekly letter lacks %q", want)
		}
	}
	if g.ReckoningDue() {
		t.Error("still due right after reckoning")
	}
}

// The letter goes out even when the model's part fails, and last week's
// digest is left alone.
func TestReckoningLetterGoesOutRegardless(t *testing.T) {
	g, _ := reckonGhost(t, "I had a lovely week.")
	if err := os.WriteFile(g.digestPath(), []byte("last week's digest\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := g.Reckon(context.Background(), "r1")
	if err == nil {
		t.Fatal("an unparseable reckoning reported success")
	}
	if path == "" || !strings.Contains(letterText(t, path), "wasn't written") {
		t.Fatal("no fallback weekly letter")
	}
	if d, _ := os.ReadFile(g.digestPath()); string(d) != "last week's digest\n" {
		t.Fatalf("digest changed on failure: %q", d)
	}
}

// The local ghost looks back on what Go counted, never on its own diary.
func TestLookingBack(t *testing.T) {
	ctx := context.Background()
	g, cfg := reckonGhost(t, "the poppy", "I liked the poppy opening most of all. I want fewer wrong guesses.")
	cfg.Reflection.Style = "page"
	path, err := g.Reckon(ctx, "r1")
	if err != nil || !strings.Contains(letterText(t, path), "The week, counted") {
		t.Fatal("a quiet week is not a failure", err)
	}
	day := time.Now().Format(time.DateOnly)
	for _, about := range []string{"poppy", "violet", "daisy"} {
		if err := g.Store.AddMoments(ctx, life.Moment{Day: day, Kind: life.Bloom, About: about, Text: "the " + about + " bloomed"}); err != nil {
			t.Fatal(err)
		}
	}
	since := time.Now().AddDate(0, 0, -7)
	res, _, err := g.lookBack(ctx, since)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Note, "poppy opening") || !strings.Contains(res.Digest, "The violet bloomed.") || strings.Contains(res.Digest, "gigabyte") {
		t.Fatalf("%+v", res)
	}
	past, _, err := g.Store.Moments(ctx)
	if err != nil || len(past) != 1 || past[0].Kind != life.Like {
		t.Fatal("the favourite was not kept", past, err)
	}
}
