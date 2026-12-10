package ghost

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func dockerGhost(t *testing.T) (*Ghost, *int) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.StartRun(context.Background(), "r1", "manual"); err != nil {
		t.Fatal(err)
	}
	starts := 0
	g := &Ghost{Cfg: config.Default(), Store: st, Log: t.Logf, StartDocker: func() error { starts++; return nil }}
	return g, &starts
}

func decide(t *testing.T, g *Ghost, decision string) store.Proposal {
	t.Helper()
	ps, err := g.Store.Proposals(context.Background(), true, 10)
	if err != nil || len(ps) == 0 {
		t.Fatalf("no pending proposal (%v)", err)
	}
	p := ps[0]
	if err := g.Store.Decide(context.Background(), p.ID, decision, "", store.RationaleHash(p.Action, p.Params, p.Rationale)); err != nil {
		t.Fatal(err)
	}
	return p
}

func dockerReadings(commit float64, down bool) []sensor.Reading {
	return []sensor.Reading{
		{Sensor: "memory", OK: true, Payload: sensor.MemoryPayload{CommitPct: commit}},
		{Sensor: "docker_state", OK: true, Payload: sensor.DockerStatePayload{DaemonDown: down, Available: !down}},
	}
}

// S26: one proposal at a time; approved, Docker is started once, on the next
// wake-up, and only if memory has room; rejected, not asked again for a week.
func TestStartDockerOnlyOnApproval(t *testing.T) {
	ctx := context.Background()
	g, starts := dockerGhost(t)

	if ok, err := g.proposeStartDocker(ctx, "r1", 0); !ok || err != nil {
		t.Fatalf("first proposal: %v %v", ok, err)
	}
	if ok, _ := g.proposeStartDocker(ctx, "r1", 0); ok {
		t.Fatal("a second proposal was filed while the first is open")
	}
	g.applyStartDocker(ctx, dockerReadings(40, true))
	if *starts != 0 {
		t.Fatal("Docker was started without approval")
	}

	p := decide(t, g, "approved")
	if ok, _ := g.proposeStartDocker(ctx, "r1", 0); ok {
		t.Fatal("a proposal was filed while an approved one waits to be done")
	}
	g.applyStartDocker(ctx, dockerReadings(40, true))
	g.applyStartDocker(ctx, dockerReadings(40, true))
	if *starts != 1 {
		t.Fatalf("started %d times, want once", *starts)
	}
	if done, _ := g.Store.Proposal(ctx, p.ID); done.DoneNote != "started Docker Desktop" {
		t.Fatalf("done note %q", done.DoneNote)
	}

	// Done, so a new stop may be proposed again; this one is rejected.
	if ok, _ := g.proposeStartDocker(ctx, "r1", 0); !ok {
		t.Fatal("no new proposal after the last was carried out")
	}
	decide(t, g, "rejected")
	if ok, _ := g.proposeStartDocker(ctx, "r1", 0); ok {
		t.Fatal("asked again within a week of a rejection")
	}
}

func TestStartDockerRefusals(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name     string
		readings []sensor.Reading
		want     string
	}{
		{"memory tight", dockerReadings(85, true), "refused: memory commit is at 85%"},
		{"memory unknown", dockerReadings(40, true)[1:], "refused: memory could not be read"},
		{"already up", dockerReadings(40, false), "not needed"},
	} {
		g, starts := dockerGhost(t)
		if _, err := g.proposeStartDocker(ctx, "r1", 0); err != nil {
			t.Fatal(err)
		}
		p := decide(t, g, "approved")
		g.applyStartDocker(ctx, c.readings)
		done, _ := g.Store.Proposal(ctx, p.ID)
		if *starts != 0 || !strings.HasPrefix(done.DoneNote, c.want) {
			t.Errorf("%s: started %d, note %q, want %q", c.name, *starts, done.DoneNote, c.want)
		}
	}

	g, starts := dockerGhost(t)
	if _, err := g.proposeStartDocker(ctx, "r1", 0); err != nil {
		t.Fatal(err)
	}
	p := decide(t, g, "approved")
	if _, err := g.Store.Proposal(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	stale := p
	stale.ExpiresAt = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	if note := g.startDockerOne(stale, dockerReadings(40, true)); !strings.HasPrefix(note, "refused: expired") || *starts != 0 {
		t.Errorf("expired approval: %q, started %d", note, *starts)
	}
}
