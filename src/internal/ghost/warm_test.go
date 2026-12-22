package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/fixture"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// warmServer is a fake llama-server that records slot requests.
type warmServer struct {
	mu      sync.Mutex
	held    int    // what GET /slots reports
	loaded  string // what /v1/models reports; "" fails the request
	reply   string // the reflection's answer
	actions []string
}

func (w *warmServer) handler(rw http.ResponseWriter, r *http.Request) {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch {
	case r.URL.Path == "/v1/models":
		if w.loaded == "" {
			http.Error(rw, "no", 500)
			return
		}
		fmt.Fprintf(rw, `{"data":[{"id":%q}]}`, w.loaded)
	case r.URL.Path == "/props":
		fmt.Fprint(rw, `{"default_generation_settings":{"n_ctx":5120}}`)
	case r.URL.Path == "/v1/chat/completions/input_tokens":
		fmt.Fprint(rw, `{"input_tokens":320}`)
	case r.URL.Path == "/slots" && r.Method == http.MethodGet:
		fmt.Fprintf(rw, `[{"id":0,"n_prompt_tokens":%d}]`, w.held)
	case r.URL.Path == "/slots/0":
		var body struct{ Filename string }
		json.NewDecoder(r.Body).Decode(&body)
		w.actions = append(w.actions, r.URL.Query().Get("action")+" "+body.Filename)
		fmt.Fprint(rw, `{"n_saved":1300,"n_restored":1300}`)
	case r.URL.Path == "/v1/chat/completions":
		w.held = 1300
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": w.reply}}}})
	default:
		http.NotFound(rw, r)
	}
}

func warmRun(t *testing.T, srv *warmServer, state string) []string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer server.Close()
	cfg := config.Default()
	cfg.Reflection.Style = "full" // the charter-and-diary reflection; page_test.go covers the daily page
	cfg.Model.BaseURL = server.URL
	cfg.StateDir = state
	cfg.Recipient = "operator@localhost"
	if err := os.WriteFile(cfg.BuddhaPath(), []byte("# Who I am\nA test ghost.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	src := fixedSource{fixed{"quiet", sensor.Reading{Severity: "info"}}}
	g := Ghost{Cfg: cfg, Store: st, Source: src, Log: t.Logf, AllTiers: true,
		Model: model.New(server.URL, cfg.Model.Name, cfg.Model.MaxTokens, 0, time.Minute),
		Mail:  mail.New(cfg.MaildirPath()), Diary: &diary.Diary{Path: cfg.DiaryPath()},
		Simulated: fixture.Manifest{Name: "warm"}}
	if _, err := g.Run(context.Background(), "sim"); err != nil {
		t.Fatal(err)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	return append([]string(nil), srv.actions...)
}

// S25: a server that has just started gets the last reflection's slot back
// before any model call, and every accepted reflection is saved; a warm
// server is left alone; an unverified model is never restored into; and
// production and canary keep separate files.
func TestWarmStart(t *testing.T) {
	good := "note: A quiet day.\ndiary: Nothing pressed tonight."

	cold := &warmServer{held: 0, loaded: "granite", reply: good}
	acts := warmRun(t, cold, t.TempDir())
	if len(acts) != 2 || !strings.HasPrefix(acts[0], "restore ghost-") || !strings.HasPrefix(acts[1], "save ghost-") ||
		acts[0][len("restore "):] != acts[1][len("save "):] {
		t.Fatalf("cold server: want restore then save of one file, got %q", acts)
	}

	warm := &warmServer{held: 900, loaded: "granite", reply: good}
	if acts := warmRun(t, warm, t.TempDir()); len(acts) != 1 || !strings.HasPrefix(acts[0], "save ") {
		t.Fatalf("warm server: want only a save, got %q", acts)
	}

	refused := &warmServer{held: 900, loaded: "granite", reply: "not a reflection"}
	if acts := warmRun(t, refused, t.TempDir()); len(acts) != 0 {
		t.Fatalf("refused reflection: want no save, got %q", acts)
	}

	unknown := &warmServer{held: 0, loaded: "", reply: good}
	if acts := warmRun(t, unknown, t.TempDir()); len(acts) != 0 {
		t.Fatalf("unverified model: want no slot requests, got %q", acts)
	}

	a := (&Ghost{Cfg: &config.Config{StateDir: "one"}}).warmName("granite")
	b := (&Ghost{Cfg: &config.Config{StateDir: "two"}}).warmName("granite")
	c := (&Ghost{Cfg: &config.Config{StateDir: "one"}}).warmName("minicpm")
	if a == b || a == c || a == "" {
		t.Fatalf("slot files must differ by state and by model: %q %q %q", a, b, c)
	}
}
