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
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type fixed struct {
	name string
	r    sensor.Reading
}

func (f fixed) Name() string      { return f.name }
func (f fixed) Tier() sensor.Tier { return sensor.Tier0 }
func (f fixed) Read(context.Context) sensor.Reading {
	f.r.Sensor, f.r.TakenAt, f.r.OK = f.name, time.Now(), true
	return f.r
}

type fixedSource []sensor.Sensor

func (s fixedSource) Sensors() []sensor.Sensor { return s }

// S18: a reading the rules settle is concluded in Go and never sent to the
// model; a reading no rule settles still is. The letter carries both, and
// says which is which.
func TestRulesSettleBeforeTheModelIsAsked(t *testing.T) {
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"fake-weights"}]}`)
		case "/props":
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":8192}}`)
		case "/v1/chat/completions/input_tokens":
			fmt.Fprint(w, `{"input_tokens":320}`)
		case "/v1/chat/completions":
			var req struct{ Messages []struct{ Content string } }
			json.NewDecoder(r.Body).Decode(&req)
			last := req.Messages[len(req.Messages)-1].Content
			asked = append(asked, last)
			reply := "note: A quiet day.\ndiary: Nothing pressed."
			if strings.HasPrefix(last, "sensor: smart") {
				reply = "write The drive says it is failing."
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": reply}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := config.Default()
	cfg.Reflection.Style = "full" // the charter-and-diary reflection; page_test.go covers the daily page
	cfg.Model.BaseURL = server.URL
	cfg.StateDir = t.TempDir()
	cfg.Recipient = "operator@localhost"
	if err := os.WriteFile(cfg.BuddhaPath(), []byte("# Who I am\nA test ghost.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	src := fixedSource{
		fixed{"disk", sensor.Reading{Severity: "warning", Interesting: true, Payload: sensor.DiskPayload{
			Volumes: []sensor.Volume{{Mount: "Q:", TotalGB: 100, FreeGB: 9, FreePct: 9}}}}},
		fixed{"smart", sensor.Reading{Severity: "critical", Interesting: true, Payload: sensor.SmartPayload{
			Available: true, Drives: []sensor.SmartDrive{{Model: "test drive", Assessment: "Pred Fail"}}}}},
	}
	g := Ghost{Cfg: cfg, Store: st, Source: src, Log: t.Logf, AllTiers: true,
		Model: model.New(server.URL, cfg.Model.Name, cfg.Model.MaxTokens, 0, time.Minute),
		Mail:  mail.New(cfg.MaildirPath()), Diary: &diary.Diary{Path: cfg.DiaryPath()},
		Simulated: fixture.Manifest{Name: "rules"}}
	out, err := g.Run(context.Background(), "sim")
	if err != nil {
		t.Fatal(err)
	}
	if out.Ruled != 1 || out.Findings != 2 {
		t.Errorf("outcome %+v: want 1 finding by rule and 2 in all", out)
	}
	var smart string
	for _, a := range asked {
		if strings.HasPrefix(a, "sensor: disk") {
			t.Errorf("the model was asked to judge the disk, which a rule settled:\n%s", a)
		}
		if strings.HasPrefix(a, "sensor: smart") {
			smart = a
		}
	}
	// Step 2: the unsettled reading is judged with the whole picture.
	for _, want := range []string{"the rest of this look:", "your finding is about smart", "disk is warning (rule disk.low)", "disk: Q: 9.0 GB free of 100 GB"} {
		if !strings.Contains(smart, want) {
			t.Errorf("smart prompt lacks %q:\n%s", want, smart)
		}
	}
	// S21, the hive: the reflection is told which of its parts saw what.
	var day string
	for _, a := range asked {
		if strings.Contains(a, "What stands out to you today?") {
			day = a
		}
	}
	for _, want := range []string{"by rule         1", "by perception   1", "(rule disk.low)", "failing. (perception)"} {
		if !strings.Contains(day, want) {
			t.Errorf("reflection prompt lacks %q:\n%s", want, day)
		}
	}
	fs, err := st.Findings(context.Background(), 10, "", "")
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]store.FindingRow{}
	for _, f := range fs {
		by[f.Sensor] = f
	}
	if d := by["disk"]; d.Rule != "disk.low" || d.Model != "" || !strings.Contains(d.Because, "disk: Q: 9.0 GB free") {
		t.Errorf("disk finding: %+v", d)
	}
	if s := by["smart"]; s.Rule != "" || s.Model == "" {
		t.Errorf("smart finding should be the model's: %+v", s)
	}
	letters, _ := filepath.Glob(filepath.Join(cfg.MaildirPath(), "new", "*"))
	if len(letters) != 1 {
		t.Fatalf("%d letters", len(letters))
	}
	raw, _ := os.ReadFile(letters[0])
	body := strings.ReplaceAll(string(raw), "\r\n", "\n")
	for _, want := range []string{"disk [WARNING]\n  Q: has 9.0 GB free", "(rule disk.low, from disk)\n", "smart [CRITICAL]", "~ fake-weights"} {
		if !strings.Contains(body, want) {
			t.Errorf("letter lacks %q:\n%s", want, body)
		}
	}
}

type countingJob struct{ ran *int }

func TestPendingRepairIsContextInsteadOfAnotherModelOption(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "quiet", &asked)
	if _, err := st.RequestService(ctx, "", 0, "restart_immich", "Restore the photo library", true); err != nil {
		t.Fatal(err)
	}
	offered := map[string]runbook.Response{"restore": {Kind: runbook.KindPropose, Action: "restart_immich"}}
	res, _, _, _, err := g.sensorMail(ctx, sensor.Reading{Sensor: "immich", Severity: "warning"}, "Photo service did not answer.", offered)
	if err != nil || !res.Quiet || len(asked) != 1 || !strings.Contains(asked[0], "Already waiting for approval") || strings.Contains(asked[0], "Optional proposal") {
		t.Fatalf("pending request: %+v %q %v", res, asked, err)
	}
}

func TestPendingMaintenanceStaysOutOfMailAcrossWakings(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "quiet", &asked)
	g.Diary = nil
	// A heartbeat has its own schedule. A recent letter isolates the update decision.
	if err := st.StartRun(ctx, "previous", "manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertLetter(ctx, store.Letter{RunID: "previous", MessageID: "recent", Path: "recent"}); err != nil {
		t.Fatal(err)
	}
	g.Source = fixedSource{
		fixed{"uptime", sensor.Reading{Interesting: true, Severity: "warning", Payload: sensor.UptimePayload{PendingReboot: true, UptimeHours: 900}}},
		fixed{"updates_pending", sensor.Reading{Interesting: true, Severity: "info", Payload: sensor.UpdatesPayload{Available: true, Count: 4}}},
	}
	for range 2 {
		out, err := g.Run(ctx, "manual")
		if err != nil || out.Readings != 2 || out.Findings != 0 || out.Letters != 0 || len(asked) != 0 {
			t.Fatalf("routine maintenance: %+v, calls %d, err %v", out, len(asked), err)
		}
	}
}

func TestDiscretionarySensorControlsItsLetter(t *testing.T) {
	for _, reply := range []string{"quiet", "write The drive reports a failure."} {
		t.Run(reply, func(t *testing.T) {
			ctx := context.Background()
			var asked []string
			g, st := noteGhost(t, reply, &asked)
			if err := st.StartRun(ctx, "previous", "manual"); err != nil {
				t.Fatal(err)
			}
			if _, err := st.InsertLetter(ctx, store.Letter{RunID: "previous", MessageID: "recent", Path: "recent"}); err != nil {
				t.Fatal(err)
			}
			g.Cfg.DisplayName = "Alex"
			g.Diary = nil
			g.Source = fixedSource{fixed{"smart", sensor.Reading{Interesting: true, Severity: "warning", Payload: sensor.SmartPayload{Available: true, Drives: []sensor.SmartDrive{{Model: "fictional", Assessment: "Pred Fail"}}}}}}
			out, err := g.Run(ctx, "manual")
			want := reply != "quiet"
			if err != nil || (out.Letters == 1) != want || (out.Findings == 1) != want || len(asked) != 1 || !strings.Contains(asked[0], "help Alex") {
				t.Fatalf("reply %q: %+v %v", reply, out, err)
			}
		})
	}
}

func (j countingJob) Name() string  { return "counting" }
func (j countingJob) Wakes() string { return "always" }
func (j countingJob) Fresh(context.Context) (bool, string, error) {
	return true, "always fresh", nil
}
func (j countingJob) Run(context.Context) (quiet.Result, error) {
	*j.ran++
	return quiet.Result{Job: "counting"}, nil
}

// An idle model can do a due job even when the disk produced a warning.
func TestQuietJobsRunWithFindings(t *testing.T) {
	var asked []string
	g, _ := noteGhost(t, "note: n\ndiary: d", &asked)
	ran := 0
	g.Quiet = quiet.NewRegistry(countingJob{&ran})
	g.Source = fixedSource{fixed{"disk", sensor.Reading{Severity: "warning", Interesting: true, Payload: sensor.DiskPayload{
		Volumes: []sensor.Volume{{Mount: "Q:", TotalGB: 100, FreeGB: 9, FreePct: 9}}}}}}
	if _, err := g.Run(context.Background(), "manual"); err != nil {
		t.Fatal(err)
	}
	if ran != 1 {
		t.Error("a due job did not run beside a disk warning")
	}
	g.Source = fixedSource{fixed{"disk", sensor.Reading{Severity: "info", Payload: sensor.DiskPayload{
		Volumes: []sensor.Volume{{Mount: "Q:", TotalGB: 100, FreeGB: 50, FreePct: 50}}}}}}
	if _, err := g.Run(context.Background(), "manual"); err != nil {
		t.Fatal(err)
	}
	if ran != 1 {
		t.Errorf("on a calm day the job ran %d times", ran)
	}
}
