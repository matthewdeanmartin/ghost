package ghost

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/gpureview"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestGPUDecisionReachesLetter(t *testing.T) {
	for _, tc := range []struct {
		choice         string
		letter, failed bool
	}{
		{"Keep with waking", false, false}, {"Send to owner", true, false}, {"bad envelope", false, true},
	} {
		t.Run(tc.choice, func(t *testing.T) {
			ctx := context.Background()
			const sentence = "NVIDIA listed the process serving the endpoint, but the reply slowed down."
			var asked []string
			g, st := noteGhost(t, "Assessment: "+sentence+"\n"+tc.choice, &asked)
			if err := st.StartRun(ctx, "previous", "manual"); err != nil {
				t.Fatal(err)
			}
			if _, err := st.InsertLetter(ctx, store.Letter{RunID: "previous", MessageID: "prev", Path: "prev"}); err != nil {
				t.Fatal(err)
			}
			p := sensor.ModelGPUPayload{Window: &gpureview.Window{Rate: 5, Median: 25, Comparisons: 4, Placement: "NVIDIA listed the process serving the endpoint.", Task: "reflection", Model: "fixture", At: time.Now()}}
			g.Source = fixedSource{fixed{"model_gpu", sensor.Reading{Interesting: true, Severity: "info", Payload: p}}}
			g.Diary = nil
			out, err := g.Run(ctx, "manual")
			if (err != nil) != tc.failed || (out.Letters == 1) != tc.letter || (out.Findings == 1) != tc.letter {
				t.Fatalf("%+v %v", out, err)
			}
			if len(asked) != 1 || strings.Contains(asked[0], "battery") || !strings.Contains(asked[0], "comparable replies") {
				t.Fatalf("unexpected prompt: %v", asked)
			}
		})
	}
}

// Opt-in smoke uses only a fictional prompt and a temporary state directory.
func TestResidentGPUCapture(t *testing.T) {
	if os.Getenv("GHOST_TEST_GPU_CAPTURE") != "1" {
		t.Skip("set GHOST_TEST_GPU_CAPTURE=1 on the resident laptop")
	}
	cfg, err := config.Load(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	lock, err := runlock.Acquire(cfg.LockDir())
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()
	var asked []string
	g, st := noteGhost(t, "", &asked)
	ctx := context.Background()
	g.Model = model.New(cfg.Model.BaseURL, cfg.Model.Name, 80, 0, 2*time.Minute)
	g.Cfg.Model.Name = cfg.Model.Name
	busy, err := g.Model.SlotBusy(ctx)
	if err != nil || busy {
		t.Fatalf("slot unavailable: %t %v", busy, err)
	}
	g.currentRun = "fictional-reflection"
	if err := st.StartRun(ctx, g.currentRun, "manual"); err != nil {
		t.Fatal(err)
	}
	g.ObserveGPU = sensor.ObserveGPU
	_, _, err = g.completeWaking(ctx, "reflection", []model.Message{{Role: "system", Content: "You keep the field station's journal."}, {Role: "user", Content: "Write four short diary entries about a fictional ornithologist counting terns on the coast. Each day brings a different observation."}}, "", 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	r := (sensor.ModelGPU{BaseURL: cfg.Model.BaseURL, RunDir: g.Cfg.RunDir()}).Read(ctx)
	p := r.Payload.(sensor.ModelGPUPayload)
	if !p.OnNVIDIA || p.Window == nil {
		t.Fatal("missing listener or workload evidence")
	}
	for _, s := range p.Window.Samples {
		if s.Active && s.CardPct != nil && s.AvailableMB != nil && s.SharedMB != nil {
			t.Logf("Observed busy slot, GPU %d%%, shared memory %d MiB, %d timed samples", *s.CardPct, *s.SharedMB, len(p.Window.Samples))
			return
		}
	}
	t.Fatalf("no active sample with both driver and Windows telemetry: %+v", p.Window)
}
