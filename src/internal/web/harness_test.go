package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

func harnessModel(t *testing.T, s *Server) HarnessModel {
	t.Helper()
	var h HarnessModel
	w := get(t, s, "/api/v1/harness/model", context.Background())
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &h) != nil {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	return h
}

func TestHarnessSlot(t *testing.T) {
	for _, c := range []struct {
		name  string
		slots string // "" = no server
		want  SlotState
	}{
		{"busy", `[{"id":0,"n_prompt_tokens":2400,"is_processing":true}]`, SlotState{Up: true, Tokens: 2400, Busy: true}},
		{"idle", `[{"id":0,"n_prompt_tokens":0,"is_processing":false}]`, SlotState{Up: true}},
		{"unreachable", "", SlotState{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, _ := newTestServer(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/slots" {
					fmt.Fprint(w, c.slots)
					return
				}
				http.NotFound(w, r)
			}))
			if c.slots == "" {
				srv.Close()
			} else {
				defer srv.Close()
			}
			s.Cfg.Model.BaseURL = srv.URL
			if got := harnessModel(t, s).Slot; got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// The warm-start file is found by the name the ghost gives it, in the model
// server's slot folder, and only stat-ed.
func TestHarnessWarmFileAndStorage(t *testing.T) {
	s, st := newTestServer(t)
	dir := t.TempDir()
	s.Cfg.StateDir, s.Cfg.ProdStateDir = dir, dir
	s.Cfg.Model.BaseURL = "http://127.0.0.1:1" // nothing listens
	ctx := context.Background()
	st.StartRun(ctx, "r1", "manual")
	st.SetRunModel(ctx, "r1", "granite-test", "v3")
	slots := filepath.Join(dir, "run", "slots")
	os.MkdirAll(slots, 0700)
	os.WriteFile(filepath.Join(slots, model.WarmName("granite-test", dir)), make([]byte, 1<<20), 0600)
	os.WriteFile(filepath.Join(dir, "days.md"), []byte("x"), 0600)
	os.MkdirAll(filepath.Join(dir, "mail", "new"), 0700)
	os.WriteFile(filepath.Join(dir, "mail", "new", "1"), []byte("a"), 0600)
	os.WriteFile(filepath.Join(dir, "mail", "new", "2"), []byte("b"), 0600)

	h := harnessModel(t, s)
	if h.Warm.File != model.WarmName("granite-test", dir) || h.Warm.SizeMB != 1 || h.Warm.SavedAt == "" {
		t.Errorf("warm: %+v", h.Warm)
	}
	if h.GPU.Read {
		t.Errorf("a GPU reading from nowhere: %+v", h.GPU)
	}

	var p HarnessStorage
	w := get(t, s, "/api/v1/harness/storage", ctx)
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	byName := map[string]StoredFile{}
	for _, f := range p.Files {
		byName[f.Name] = f
	}
	if !byName["days.md"].Exists || byName["digest.md"].Exists || byName["mail"].Files != 2 || byName["model slots"].Files != 1 {
		t.Errorf("files: %+v", p.Files)
	}
}

func TestProfileRelative(t *testing.T) {
	home, _ := os.UserHomeDir()
	if got := profileRelative(filepath.Join(home, ".ghost")); got != `%USERPROFILE%`+string(filepath.Separator)+".ghost" {
		t.Errorf("%q", got)
	}
	if got := profileRelative(filepath.ToSlash(home) + "/.ghost"); got != `%USERPROFILE%`+string(filepath.Separator)+".ghost" {
		t.Errorf("forward slashes: %q", got)
	}
	if got := profileRelative(`Z:\elsewhere`); got != `Z:\elsewhere` {
		t.Errorf("%q", got)
	}
}
