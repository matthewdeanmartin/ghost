package ghost

import (
	"context"
	"errors"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type failingJob struct{ countingJob }

func (j failingJob) Run(ctx context.Context) (quiet.Result, error) {
	*j.ran++
	return quiet.Result{}, errors.New("test failure")
}
func TestQuietGates(t *testing.T) {
	for _, tc := range []string{"busy", "unloaded", "unknown slot", "23 hours", "replay", "failure"} {
		t.Run(tc, func(t *testing.T) {
			var asked []string
			g, _ := noteGhost(t, "", &asked)
			g.loaded = "fake"
			ran := 0
			g.Quiet = quiet.NewRegistry(failingJob{countingJob{&ran}})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc == "unknown slot" {
					fmt.Fprint(w, `[{}]`)
				} else {
					fmt.Fprintf(w, `[{"is_processing":%t}]`, tc == "busy")
				}
			}))
			defer server.Close()
			g.Model = model.New(server.URL, "fake", 256, 0, time.Second)
			path := filepath.Join(g.Cfg.RunDir(), "quiet.json")
			want := ""
			switch tc {
			case "busy", "unknown slot":
				want = "the model is busy"
			case "unloaded":
				g.loaded = ""
				want = "the model is not loaded"
			case "23 hours":
				if err := marker.Write(path, map[string]time.Time{"counting": time.Now().Add(-23 * time.Hour)}); err != nil {
					t.Fatal(err)
				}
				want = "last ran"
			case "replay":
				g.Simulated.Name = "test"
			}
			var logs []string
			g.Log = func(f string, a ...any) { logs = append(logs, fmt.Sprintf(f, a...)) }
			out := Outcome{RunID: "r"}
			var parts []string
			g.runQuiet(context.Background(), &out, &parts)
			if tc == "failure" {
				g.runQuiet(context.Background(), &out, &parts)
				if ran != 1 {
					t.Fatal(ran)
				}
				want = "last ran"
			} else if ran != 0 {
				t.Fatal(ran)
			}
			if !strings.Contains(strings.Join(logs, "\n"), want) {
				t.Fatalf("missing %q: %s", want, logs)
			}
		})
	}
}

// An early wake-up does not wait for the day: a job that ran an hour ago
// runs again. The model being busy still holds it back -- that is not pacing.
func TestEarlyIgnoresPacingOnly(t *testing.T) {
	for _, busy := range []bool{false, true} {
		var asked []string
		g, _ := noteGhost(t, "", &asked)
		g.loaded = "fake"
		g.Early = true
		ran := 0
		g.Quiet = quiet.NewRegistry(countingJob{&ran})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `[{"is_processing":%t}]`, busy)
		}))
		g.Model = model.New(server.URL, "fake", 256, 0, time.Second)
		if err := marker.Write(filepath.Join(g.Cfg.RunDir(), "quiet.json"), map[string]time.Time{"counting": time.Now().Add(-time.Hour)}); err != nil {
			t.Fatal(err)
		}
		out := Outcome{RunID: "r"}
		var parts []string
		g.runQuiet(context.Background(), &out, &parts)
		server.Close()
		if want := map[bool]int{false: 1, true: 0}[busy]; ran != want {
			t.Fatalf("busy=%v: ran %d, want %d", busy, ran, want)
		}
	}
}
