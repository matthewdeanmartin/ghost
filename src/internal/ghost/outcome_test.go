package ghost

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// doneAction records an action as carried out, as the ghost does.
func doneAction(t *testing.T, st *store.Store, action, note string) int64 {
	t.Helper()
	ctx := context.Background()
	st.StartRun(ctx, "before", "manual")
	id, err := st.InsertProposal(ctx, store.Proposal{RunID: "before", Kind: "ghost_action", Action: action, Params: "{}", Rationale: "r"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.MarkProposalDone(ctx, id, note); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond) // done_at has whole seconds; the run must begin after it
	return id
}

func withReadings(g Ghost, rs ...fixed) Ghost {
	src := fixedSource{}
	for _, r := range rs {
		src = append(src, r)
	}
	g.Source = src
	return g
}

func findingsOf(t *testing.T, st *store.Store, rule string) []store.FindingRow {
	t.Helper()
	fs, err := st.Findings(context.Background(), 100, "", "")
	if err != nil {
		t.Fatal(err)
	}
	var out []store.FindingRow
	for _, f := range fs {
		if f.Rule == rule {
			out = append(out, f)
		}
	}
	return out
}

func TestTheNextWakeUpSaysWhetherAnActionWorked(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "note: n\ndiary: d", &asked)
	g.Cfg.Reflection.Enabled = false
	worked := doneAction(t, st, "restart_immich", "started: docker compose up -d")
	failed := doneAction(t, st, "start_docker", "started Docker Desktop")
	refused := doneAction(t, st, "restart_docker_desktop", "refused: expired yesterday")
	g = withReadings(g,
		fixed{"immich", sensor.Reading{Severity: "info", Payload: sensor.ImmichPayload{Answering: true, Containers: []sensor.ImmichContainer{
			{Name: "immich_server", State: "running"}, {Name: "immich_redis", State: "running"}, {Name: "immich_postgres", State: "running"}}}}},
		fixed{"docker_state", sensor.Reading{Severity: "info", Payload: sensor.DockerStatePayload{DaemonDown: true}}})
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	checks, _ := st.ActionChecks(ctx)
	if checks[worked].Verdict != "worked" || checks[failed].Verdict != "failed" {
		t.Errorf("verdicts: %+v", checks)
	}
	if _, ok := checks[refused]; ok {
		t.Error("a refused action was checked")
	}
	if fs := findingsOf(t, st, "outcome.start_docker"); len(fs) != 1 || fs[0].Severity != "warning" || !strings.HasPrefix(fs[0].Body, "It did not work:") {
		t.Errorf("failed finding: %+v", fs)
	}
	if fs := findingsOf(t, st, "outcome.restart_immich"); len(fs) != 1 || !strings.Contains(fs[0].Body, "all three containers run") {
		t.Errorf("worked finding: %+v", fs)
	}
	// Once: the next run says nothing more.
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	if fs := findingsOf(t, st, "outcome.start_docker"); len(fs) != 1 {
		t.Errorf("said twice: %d", len(fs))
	}
}

func TestAnActionWaitsForItsSensorThenGivesUp(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "note: n\ndiary: d", &asked)
	g.Cfg.Reflection.Enabled = false
	id := doneAction(t, st, "restart_immich", "started: docker compose up -d")
	if _, err := g.Run(ctx, "manual"); err != nil { // battery only: no immich reading
		t.Fatal(err)
	}
	if checks, _ := st.ActionChecks(ctx); len(checks) != 0 {
		t.Fatalf("checked without a reading: %+v", checks)
	}
	_ = id
	// An action a day old with still no reading: unknown.
	old := doneActionAt(t, st, "start_docker", time.Now().Add(-outcomeWindow-time.Hour))
	st.StartRun(ctx, "later", "manual")
	res := g.checkOutcomes(ctx, "later", time.Now(), nil)
	checks, _ := st.ActionChecks(ctx)
	if checks[old].Verdict != "unknown" || len(res) == 0 || !strings.HasPrefix(res[len(res)-1].c.Says, "I can't tell") {
		t.Errorf("checks %+v, said %+v", checks, res)
	}
}

func TestAnActionDoneThisRunIsCheckedNextRun(t *testing.T) {
	ctx := context.Background()
	var asked []string
	_, st := noteGhost(t, "", &asked)
	g, _ := noteGhost(t, "", &asked)
	g.Store = st
	doneAction(t, st, "start_docker", "started Docker Desktop")
	// The run "began" before the action was done.
	st.StartRun(ctx, "now", "manual")
	read := []taken{{0, sensor.Reading{Sensor: "docker_state", OK: true, Payload: sensor.DockerStatePayload{Available: true}}}}
	if res := g.checkOutcomes(ctx, "now", time.Now().Add(-time.Hour), read); len(res) != 0 {
		t.Errorf("checked an action from its own run: %+v", res)
	}
}

func TestAFailedRestartIsNotRepeated(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "", &asked)
	id := doneAction(t, st, restartDockerDesktopAction, "restarted Docker Desktop and its VM")
	st.StartRun(ctx, "r2", "manual")
	if err := st.AddActionCheck(ctx, store.ActionCheck{ProposalID: id, RunID: "r2", Verdict: "failed", Evidence: "x"}); err != nil {
		t.Fatal(err)
	}
	if why := g.restartBlocked(ctx); !strings.Contains(why, "so I won't restart it again; this one is yours") {
		t.Errorf("not blocked: %q", why)
	}
	time.Sleep(1100 * time.Millisecond)
	st.InsertReading(ctx, store.Reading{RunID: "r2", Sensor: "docker_desktop", OK: true, TakenAt: time.Now(),
		Payload: `{"installed":true,"app_running":true,"engine":"ok"}`})
	if why := g.restartBlocked(ctx); why != "" {
		t.Errorf("the engine answered since, yet: %q", why)
	}
	if err := st.AddActionCheck(ctx, store.ActionCheck{ProposalID: id, RunID: "r2", Verdict: "worked", Evidence: "x"}); err == nil {
		t.Error("a second verdict on one action was kept")
	}
}

// doneActionAt records an action done at a given time, by writing done_at
// through the store's own path and then back-dating the check window.
func doneActionAt(t *testing.T, st *store.Store, action string, at time.Time) int64 {
	t.Helper()
	ctx := context.Background()
	st.StartRun(ctx, "old", "manual")
	id, err := st.InsertProposal(ctx, store.Proposal{RunID: "old", Kind: "ghost_action", Action: action, Params: "{}", Rationale: "r"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.MarkProposalDoneAt(ctx, id, "started Docker Desktop", at); err != nil {
		t.Fatal(err)
	}
	return id
}
