package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/fixture"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type trendReplay struct{ from, to float64 }

func TestReflectionGetsCurrentHeadroomAlongsideHistoricalMemory(t *testing.T) {
	readings := []sensor.Reading{
		{OK: true, Payload: sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{{Mount: "Q:", FromPct: 81, ToPct: 86, OverHours: 24}}}},
		{OK: true, Payload: sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "Q:", FreeGB: 64}, {Mount: "R:", FreeGB: 8}}}},
	}
	facts := strings.Join(diskObservations(readings, 17), "\n")
	for _, want := range []string{"64.0 GB free, above the low-space threshold of 17.0 GB", "8.0 GB free, below the low-space threshold of 17.0 GB"} {
		if !strings.Contains(facts, want) {
			t.Errorf("missing %q in %q", want, facts)
		}
	}
	if strings.Contains(facts, "86.0%") {
		t.Errorf("stale percentage in current evidence: %q", facts)
	}
}

func (r trendReplay) Sensors() []sensor.Sensor { return []sensor.Sensor{r} }
func (r trendReplay) Name() string             { return "disk_growth" }
func (r trendReplay) Tier() sensor.Tier        { return sensor.Tier0 }
func (r trendReplay) Read(context.Context) sensor.Reading {
	return sensor.Reading{Sensor: r.Name(), TakenAt: time.Now(), OK: true, Payload: sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{{Mount: "Q:", FromPct: r.from, ToPct: r.to, OverHours: 24}}}}
}

// Use GHOST_TEST_RESIDENT=1 to run the same sequence with the resident weights.
// Only synthetic observations, a temporary charter and a temporary DB are used.
func TestReflectionAcrossWakings(t *testing.T) {
	cfg := config.Default()
	cfg.Reflection.Style = "full" // the charter-and-diary reflection; page_test.go covers the daily page
	live := os.Getenv("GHOST_TEST_RESIDENT") == "1"
	if live {
		host, err := config.Load(filepath.Join("..", "..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		lock, err := runlock.Acquire(host.LockDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { lock.Release() })
		cfg.Model = host.Model
	}
	if !live {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/v1/models":
				// A name deliberately different from config, so the test
				// proves the REPORTED model is what gets recorded.
				fmt.Fprint(w, `{"data":[{"id":"some/dir/fake-weights.gguf"}]}`)
			case "/props":
				fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":8192}}`)
			case "/v1/chat/completions/input_tokens":
				fmt.Fprint(w, `{"input_tokens":320}`)
			case "/v1/chat/completions":
				reply := "note: Disk use grew.\ndiary: Will the climb continue?"
				if calls == 1 {
					reply = "note: Disk use fell.\ndiary: The rise reversed."
				}
				// From the third call on, every attempt is incomplete, so
				// both reflection attempts fail and the fallback is tested.
				if calls >= 2 {
					reply = "note: incomplete"
				}
				calls++
				json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": reply}}}})
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()
		cfg.Model.BaseURL = server.URL
	}
	cfg.StateDir = t.TempDir()
	cfg.Recipient = "operator@localhost"
	template, err := os.ReadFile(filepath.Join("..", "..", "..", "BUDDHA_NATURE.template.md"))
	if err != nil {
		t.Fatal(err)
	}
	charter := strings.NewReplacer("{{AVATAR}}", "Ghost", "{{MACHINE_NAME}}", "Test laptop", "{{MACHINE_MODEL}}", "synthetic laptop", "{{DISPLAY_NAME}}", "the operator", "{{MODEL_NAME}}", cfg.Model.Name).Replace(string(template))
	if err := os.WriteFile(cfg.BuddhaPath(), []byte(charter), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	g := Ghost{Cfg: cfg, Store: st, Model: model.New(cfg.Model.BaseURL, cfg.Model.Name, cfg.Model.MaxTokens, 0, time.Duration(cfg.Model.TimeoutS)*time.Second), Mail: mail.New(cfg.MaildirPath()), Diary: &diary.Diary{Path: cfg.DiaryPath()}, Simulated: fixture.Manifest{Name: "continuity"}, AllTiers: true, Log: t.Logf}
	journal := diary.Diary{Path: filepath.Join(cfg.StateDir, "simulation-days.md")}
	run := func(from, to float64, letters int) (string, store.Waking, store.Utterance) {
		t.Helper()
		g.Source = trendReplay{from, to}
		out, err := g.Run(ctx, "sim")
		if err != nil || out.Letters != letters {
			t.Fatalf("run = %+v, %v", out, err)
		}
		entries, err := journal.Read()
		if err != nil || len(entries) == 0 {
			t.Fatalf("diary: %v", err)
		}
		ws, err := st.Wakings(ctx, 1)
		if err != nil || len(ws) != 1 || ws[0].RunID != out.RunID || ws[0].Sensor != "reflection" {
			t.Fatalf("missing reflection: %v", err)
		}
		w, us, err := st.Waking(ctx, ws[0].ID)
		if err != nil || len(us) == 0 {
			t.Fatalf("transcript: %v", err)
		}
		last := us[len(us)-1]
		t.Logf("recall %d, tokens %d/%d, %d attempt(s), %s", cfg.Reflection.RecentEntries, last.PromptTok, last.OutTok, len(us), last.Raw)
		return entries[0].Body, w, last
	}
	first, w, u := run(42, 55, 1)
	if !u.Accepted || !strings.Contains(w.Prompt, "No recent diary entries") || !strings.HasPrefix(first, "Ghost (") {
		t.Fatalf("first reflection missing: %q", first)
	}
	if !live {
		// Provenance: the server's answer, basename only, without .gguf;
		// the configured name kept beside it; the voice and temperature set.
		if w.Model != "fake-weights" || w.Configured != cfg.Model.Name || w.Voice == "" {
			t.Fatalf("provenance: model %q configured %q voice %q", w.Model, w.Configured, w.Voice)
		}
		if !strings.HasPrefix(first, "Ghost (fake-weights, t=0.00): ") {
			t.Fatalf("diary byline: %q", first)
		}
	}
	// The mail gate deliberately ignores fixture mail. Seed a recent real
	// delivery in this isolated DB to exercise its silent branch on day two.
	if err := st.StartRun(ctx, "heartbeat", "manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertLetter(ctx, store.Letter{RunID: "heartbeat", MessageID: "local-heartbeat", Subject: "heartbeat", Path: "test"}); err != nil {
		t.Fatal(err)
	}
	// Replay the reversal with a short and a longer window. The intervening
	// quiet entry makes access to the earlier trend depend on the window.
	if live {
		if err := journal.Append(diary.Entry{Body: "Go record: Only the battery was sampled during this look."}); err != nil {
			t.Fatal(err)
		}
		cfg.Reflection.RecentEntries = 1
	}
	_, w, u = run(55, 44, 0)
	if !u.Accepted || !strings.Contains(w.Prompt, "55.0% to 44.0%") {
		t.Fatal("reversal missing")
	}
	if live {
		if strings.Contains(w.Prompt, first) {
			t.Fatal("short window included old entry")
		}
		cfg.Reflection.RecentEntries = 10
		// Hold today's evidence and the prior diary fixed between comparisons.
		// Use the saved pre-reversal entries in a second isolated state file.
		g.Diary = &diary.Diary{Path: filepath.Join(t.TempDir(), "days.md")}
		journal = diary.Diary{Path: filepath.Join(filepath.Dir(g.Diary.Path), "simulation-days.md")}
		for _, v := range []string{first, "Go record: Only the battery was sampled during this look."} {
			if err := journal.Append(diary.Entry{Body: v}); err != nil {
				t.Fatal(err)
			}
		}
		_, w, u = run(55, 44, 0)
		if !u.Accepted {
			t.Fatal("long-window reflection missing")
		}
	}
	if !strings.Contains(w.Prompt, first) {
		t.Fatal("second waking lost the first diary entry")
	}
	if !live {
		// Both attempts incomplete: only then does the diary fall back.
		body, w, attempt := run(44, 44, 0)
		if attempt.Accepted || !strings.HasPrefix(body, "Go record:") || strings.Count(body, "Go record:") != 1 {
			t.Fatalf("incomplete reflection escaped fallback (attempt %d)", attempt.Attempt)
		}
		// S29: two attempts, each its own waking, each asked differently.
		ws, err := st.Wakings(ctx, 2)
		if err != nil || len(ws) != 2 || ws[1].RunID != w.RunID || ws[1].Sensor != "reflection" {
			t.Fatalf("want two reflection wakings in the run: %v", err)
		}
		w1, _, err := st.Waking(ctx, ws[1].ID)
		if err != nil || w1.Prompt == w.Prompt {
			t.Fatalf("the retry was asked the same question: %v", err)
		}
	}
	if _, err := os.Stat(cfg.DiaryPath()); !os.IsNotExist(err) {
		t.Fatal("simulation touched live diary")
	}
}
