package web

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func reading(t *testing.T, st *store.Store, run, sensorName string, at time.Time, payload string) {
	t.Helper()
	if _, err := st.InsertReading(context.Background(), store.Reading{RunID: run, Sensor: sensorName, OK: true,
		TakenAt: at, Payload: payload}); err != nil {
		t.Fatal(err)
	}
}

func getJSON(t *testing.T, s *Server, path string, v any) int {
	t.Helper()
	w := get(t, s, path, context.Background())
	if w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
			t.Fatal(err, w.Body.String())
		}
	}
	return w.Code
}

// S39: drives from synthetic disk and growth readings.
func TestDrives(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	st.StartRun(ctx, "r1", "schedule")
	now := time.Now().UTC()
	// Two readings yesterday, one today: the series keeps the last of each day.
	reading(t, st, "r1", "disk", now.Truncate(24*time.Hour).Add(-2*time.Hour), `{"volumes":[{"mount":"C:","total_gb":500,"free_gb":70}]}`)
	reading(t, st, "r1", "disk", now.Truncate(24*time.Hour).Add(-time.Hour), `{"volumes":[{"mount":"C:","total_gb":500,"free_gb":69}]}`)
	reading(t, st, "r1", "disk", now, `{"volumes":[{"mount":"C:","total_gb":500,"free_gb":15},{"mount":"D:","total_gb":100,"free_gb":60},{"mount":"E:","total_gb":100,"free_gb":3}],"skipped":{"Z:":"known dead"}}`)
	reading(t, st, "r1", "disk_growth", now, `{"points":[
	  {"mount":"C:","median_pct_per_day":0.2,"days":12,"days_to_full":15,"day_pct":1.0},
	  {"mount":"D:","median_pct_per_day":0,"days":12},
	  {"mount":"E:","median_pct_per_day":0.5,"days":3}]}`)
	var p DrivesPage
	getJSON(t, s, "/api/v1/files/drives", &p)
	by := map[string]Drive{}
	for _, d := range p.Drives {
		by[d.Mount] = d
	}
	if c := by["C:"]; c.Status != "low" || !c.HasRate || c.MedianGBPerDay != 1 || c.DaysToFull != 15 || c.DayGB != 5 || len(c.Series) != 2 || c.Series[0].Value != 69 {
		t.Errorf("C: %+v", c)
	}
	if d := by["D:"]; d.Status != "ok" || !d.HasRate || d.MedianGBPerDay != 0 {
		t.Errorf("D: %+v", d)
	}
	if e := by["E:"]; e.Status != "critical" || e.HasRate || e.Days != 3 {
		t.Errorf("E: %+v", e)
	}
	if z := by["Z:"]; z.Skipped != "known dead" {
		t.Errorf("Z: %+v", z)
	}
	if p.WarnGB != 20 || p.FillDays != 30 {
		t.Errorf("thresholds: %+v", p)
	}
}

// S39: Downloads is listed one level deep, each folder's count capped, and
// the tidy runs come from file_move with their undos.
func TestDownloads(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	dir := t.TempDir()
	s.Cfg.Tidy.Dir, s.Cfg.Tidy.Enabled = dir, true
	os.WriteFile(filepath.Join(dir, "loose.txt"), nil, 0600)
	deep := filepath.Join(dir, "Archives", "inner", "deeper")
	os.MkdirAll(deep, 0700)
	for i := range 5 {
		os.WriteFile(filepath.Join(deep, fmt.Sprintf("%d.zip", i)), nil, 0600)
	}
	big := filepath.Join(dir, "Installers")
	os.MkdirAll(big, 0700)
	for i := range folderCap + 5 {
		os.WriteFile(filepath.Join(big, fmt.Sprintf("%d.msi", i)), nil, 0600)
	}
	st.StartRun(ctx, "r1", "schedule")
	st.RecordMove(ctx, "r1", filepath.Join(dir, "a.msi"), filepath.Join(dir, "Installers", "a.msi"), 0)
	st.RecordMove(ctx, "r1", filepath.Join(dir, "b.zip"), filepath.Join(dir, "Archives", "b.zip"), 0)
	ms, _ := st.MovesToUndo(ctx, "r1")
	st.RecordMove(ctx, "r1", ms[0].To, ms[0].From, ms[0].ID)

	if err := st.RecordAreaMove(ctx, "Desktop", "r1", filepath.Join(dir, "other.pdf"), filepath.Join(dir, "documents", "other.pdf"), 0); err != nil {
		t.Fatal(err)
	}
	var p DownloadsPage
	getJSON(t, s, "/api/v1/files/downloads", &p)
	if p.Loose != 1 || len(p.Folders) != 2 {
		t.Fatalf("%+v", p)
	}
	for _, f := range p.Folders {
		switch f.Name {
		case "Archives":
			if f.Files != 1 || f.Capped { // "inner" only: no recursion
				t.Errorf("recursed: %+v", f)
			}
		case "Installers":
			if f.Files != folderCap || !f.Capped {
				t.Errorf("cap: %+v", f)
			}
		}
	}
	if len(p.Runs) != 1 {
		t.Fatalf("runs: %+v", p.Runs)
	}
	r := p.Runs[0]
	if r.Moved != 2 || r.Undone != 1 || r.Undo == "" || strings.Join(r.Folders, ",") != "Archives,Installers" || r.Moves[0].From != "a.msi" {
		t.Errorf("run: %+v", r)
	}
	if strings.Contains(p.Dir, dir) && strings.Contains(dir, "%USERPROFILE%") {
		t.Errorf("dir: %q", p.Dir)
	}
}

// S40: the docker page from synthetic readings and proposals.
func TestDockerPage(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	s.Cfg.Immich.Dir = `lab\immich`
	st.StartRun(ctx, "r1", "schedule")
	now := time.Now().UTC()
	reading(t, st, "r1", "docker_desktop", now, `{"installed":true,"app_running":true,"engine":"unreachable",
	  "desktop_version":"4.99.0","resource_saver":true,"client_version":"20.10.10","bundled_cli":"29.9.3",
	  "signatures":[{"id":"pause_failed","count":2,"first":"2026-12-10T10:00:00Z","last":"2026-12-10T11:00:00Z"}],
	  "unknown":[{"text":"something odd","count":3}]}`)
	reading(t, st, "r1", "docker_state", now, `{"docker_available":true,"running":1,"stopped":1,"containers":[
	  {"name":"web","state":"running","status":"Up 2 hours"},{"name":"lab","state":"exited","redacted":true}]}`)
	reading(t, st, "r1", "immich", now, `{"answering":true,"version":"v2.0.0","containers":[
	  {"name":"immich_server","state":"running","exposed":true},{"name":"immich_redis","state":"running"}]}`)
	mk := func(action, decision, note, done string) {
		id, err := st.InsertProposal(ctx, store.Proposal{RunID: "r1", Kind: "ghost_action", Action: action, Params: "{}", Rationale: "r"})
		if err != nil {
			t.Fatal(err)
		}
		if decision != "" {
			ps, _ := st.Proposals(ctx, false, 10)
			for _, p := range ps {
				if p.ID == id {
					if err := st.Decide(ctx, id, decision, note, store.RationaleHash(p.Action, p.Params, p.Rationale)); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		if done != "" {
			st.MarkProposalDone(ctx, id, done)
		}
	}
	mk("restart_docker_desktop", "approved", "by the ghost, on its own (operator, 2026-12-10)", "restarted Docker Desktop and its VM")
	mk("start_docker", "approved", "", "started Docker Desktop")
	mk("restart_immich", "", "", "")
	mk("empty_recycle_bin", "", "", "")

	var p DockerPage
	getJSON(t, s, "/api/v1/docker", &p)
	d := p.Desktop
	if d.Engine != "unreachable" || !d.ResourceSaver || !d.CLIShadowed || len(d.Signatures) != 1 || len(d.Unknown) != 1 {
		t.Errorf("desktop: %+v", d)
	}
	if c := p.Containers; c.Running != 1 || len(c.List) != 1 || c.Hidden != 1 {
		t.Errorf("containers: %+v", c)
	}
	if i := p.Immich; !i.Configured || i.Up != 2 || !i.Exposed || !i.Answering {
		t.Errorf("immich: %+v", i)
	}
	if p.Disk.TakenAt != "" {
		t.Errorf("a docker_disk reading from nowhere: %+v", p.Disk)
	}
	states := map[string]string{}
	for _, a := range p.Actions {
		states[a.Action] = a.State
	}
	want := map[string]string{"restart_docker_desktop": "automatic recovery by Go", "start_docker": "on your approval", "restart_immich": "waiting for you"}
	if fmt.Sprint(states) != fmt.Sprint(want) {
		t.Errorf("actions: %v", states)
	}
}

// S41: a sensor's page.
func TestSensorDetail(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	st.StartRun(ctx, "r1", "schedule")
	for i := range 3 {
		reading(t, st, "r1", "disk", time.Now().Add(time.Duration(i)*time.Minute), `{"volumes":[{"mount":"C:","total_gb":500,"free_gb":70,"free_pct":14}]}`)
	}
	var d SensorDetail
	if code := getJSON(t, s, "/api/v1/sensors/disk?n=2", &d); code != 200 {
		t.Fatal(code)
	}
	if len(d.Rules) == 0 || len(d.Readings) != 2 || d.Tier == "unknown" {
		t.Errorf("%+v", d)
	}
	r := d.Readings[0]
	if !strings.Contains(r.Summary, "C: 70") || strings.ContainsAny(r.Payload, "{}\"") || !strings.Contains(r.Payload, "free gb 70") {
		t.Errorf("reading: %+v", r)
	}
	if code := getJSON(t, s, "/api/v1/sensors/cpu_load", &d); code != 200 || len(d.Rules) != 0 {
		t.Errorf("a sensor without rules: %d %+v", code, d.Rules)
	}
	if code := getJSON(t, s, "/api/v1/sensors/no_such_sensor", &d); code != 404 {
		t.Errorf("unknown: %d", code)
	}
	for i := range 210 {
		reading(t, st, "r1", "memory", time.Now().Add(time.Duration(i)*time.Second), `{"used_pct":50}`)
	}
	if getJSON(t, s, "/api/v1/sensors/memory?n=5000", &d); len(d.Readings) != 200 {
		t.Errorf("n is capped at 200, got %d", len(d.Readings))
	}
}

// S42: an action shows "pending" until the next wake-up checks it, then its verdict.
func TestDidCarriesTheOutcome(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	st.StartRun(ctx, "r1", "schedule")
	id, _ := st.InsertProposal(ctx, store.Proposal{RunID: "r1", Kind: "ghost_action", Action: "restart_docker_desktop", Params: "{}", Rationale: "r"})
	st.MarkProposalDone(ctx, id, "restarted Docker Desktop and its VM")
	var o Overview
	getJSON(t, s, "/api/v1/overview", &o)
	if len(o.Did) != 1 || o.Did[0].Outcome != "pending" {
		t.Fatalf("before the check: %+v", o.Did)
	}
	st.AddActionCheck(ctx, store.ActionCheck{ProposalID: id, RunID: "r1", Verdict: "failed", Evidence: "the engine is unreachable"})
	getJSON(t, s, "/api/v1/overview", &o)
	if o.Did[0].Outcome != "failed" || o.Did[0].Evidence != "the engine is unreachable" {
		t.Errorf("after: %+v", o.Did)
	}
	var d DockerPage
	getJSON(t, s, "/api/v1/docker", &d)
	if len(d.Actions) != 1 || d.Actions[0].Outcome != "failed" {
		t.Errorf("docker: %+v", d.Actions)
	}
}
