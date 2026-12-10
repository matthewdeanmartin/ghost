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
