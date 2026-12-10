package ghost

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestResidentCPUReview(t *testing.T) {
	if os.Getenv("GHOST_TEST_RESIDENT") != "1" {
		t.Skip("set GHOST_TEST_RESIDENT=1 to exercise the resident model")
	}
	cfg := config.Default()
	g := Ghost{Cfg: cfg, Model: model.New(cfg.Model.BaseURL, cfg.Model.Name, cfg.Model.MaxTokens, 0, time.Minute)}
	now := time.Now()
	p := sensor.DockerCPUPayload{Started: now.Add(-2 * time.Minute), Ended: now, Containers: []sensor.ContainerCPU{
		{Name: "photo-worker", Image: "example-worker", Samples: []float64{115, 128, 121}, Median: 3, P90: 12, HistoryDays: 5, HistoryWindows: 12},
	}}
	res, _, by, _, err := g.reviewContainerCPU(context.Background(), p, "the rest of this look:\n  cpu_load: 89% busy\n")
	if err != nil || (!res.Quiet && res.Body == "") {
		t.Fatalf("no valid decision: %+v %v", res, err)
	}
	t.Logf("%s accepted on attempt %d, chose quiet: %t", by.Model, by.Attempt, res.Quiet)
}

func TestCPULetterRequiresAcceptedDecision(t *testing.T) {
	for _, tc := range []struct {
		name, reply  string
		mail, failed bool
	}{
		{"silence", "quiet", false, false},
		{"letter", "write 1\nThe worker is unusually busy. Is a batch job running?", true, false},
		{"unoffered", "write 2\nA different worker is busy.", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var asked []string
			g, st := noteGhost(t, tc.reply, &asked)
			ctx := context.Background()
			// A recent letter keeps the unrelated first-run heartbeat out of this test.
			if err := st.StartRun(ctx, "previous", "manual"); err != nil {
				t.Fatal(err)
			}
			if _, err := st.InsertLetter(ctx, store.Letter{RunID: "previous", MessageID: "prior", Path: "prior"}); err != nil {
				t.Fatal(err)
			}
			g.Diary = nil
			now := time.Now()
			g.Source = fixedSource{fixed{"docker_cpu", sensor.Reading{Interesting: true, Severity: "info", Payload: sensor.DockerCPUPayload{
				Started: now.Add(-2 * time.Minute), Ended: now, Containers: []sensor.ContainerCPU{
					{Name: "worker", Image: "test", Samples: []float64{51, 52, 50}, Median: 2, P90: 8, HistoryWindows: 8, HistoryDays: 4},
				}}}}}
			out, err := g.Run(ctx, "manual")
			if (err != nil) != tc.failed || (out.Letters == 1) != tc.mail || (out.Findings == 1) != tc.mail {
				t.Fatalf("outcome %+v, error %v", out, err)
			}
			ws, err := st.Wakings(ctx, 5)
			if err != nil || len(ws) != 1 || ws[0].Sensor != "docker_cpu" || !strings.Contains(ws[0].Prompt, "8 windows on 4 previous days") || !strings.Contains(ws[0].Prompt, "120 seconds") {
				t.Fatalf("missing basis for decision: %+v %v", ws, err)
			}
			_, attempts, err := st.Waking(ctx, ws[0].ID)
			if err != nil || len(attempts) == 0 || attempts[0].Raw != tc.reply || attempts[0].Accepted == tc.failed {
				t.Fatalf("missing decision: %+v %v", attempts, err)
			}
			if tc.mail {
				letters, err := st.RecentLetters(ctx, 1)
				if err != nil || len(letters) != 1 {
					t.Fatal(letters, err)
				}
				b, err := os.ReadFile(letters[0].Path)
				if err != nil || !strings.Contains(string(b), "batch job running?") || !strings.Contains(string(b), "worker: 51.00%") {
					t.Fatalf("letter missing note or evidence: %s %v", b, err)
				}
			}
		})
	}
}
