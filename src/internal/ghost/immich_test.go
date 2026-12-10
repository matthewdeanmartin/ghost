package ghost

import (
	"context"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func immichTest(t *testing.T) (*Ghost, []sensor.Reading, *int) {
	g, n := dockerGhost(t)
	g.Cfg.LabDir = t.TempDir()
	g.Cfg.Immich.Dir = filepath.Join(g.Cfg.LabDir, "photos")
	if err := os.Mkdir(g.Cfg.Immich.Dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(g.Cfg.Immich.Dir, "docker-compose.yml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	g.ComposeUp = func(dir string) error {
		if !strings.EqualFold(dir, g.Cfg.Immich.Dir) {
			t.Fatal(dir)
		}
		(*n)++
		return nil
	}
	return g, []sensor.Reading{{Sensor: "immich", OK: true, Payload: sensor.ImmichPayload{}}, {Sensor: "memory", OK: true, Payload: sensor.MemoryPayload{CommitPct: 40}}}, n
}
func TestRestartImmichOnlyOnApproval(t *testing.T) {
	ctx := context.Background()
	g, r, n := immichTest(t)
	propose := func() bool {
		ok, err := g.proposeService(ctx, "r1", 0, "restart_immich", immichRationale)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !propose() || propose() {
		t.Fatal("one open proposal expected")
	}
	g.applyRestartImmich(ctx, r)
	if *n != 0 {
		t.Fatal("unapproved")
	}
	p := decide(t, g, "approved")
	if propose() {
		t.Fatal("approved proposal pending")
	}
	g.applyRestartImmich(ctx, r)
	g.applyRestartImmich(ctx, r)
	done, _ := g.Store.Proposal(ctx, p.ID)
	if *n != 1 || done.DoneNote != "started: docker compose up -d" {
		t.Fatal(done, *n)
	}
	if !propose() {
		t.Fatal("new proposal expected")
	}
	decide(t, g, "rejected")
	if propose() {
		t.Fatal("decline cooldown")
	}
}
func TestImmichPreservesTimeToRecordTheOutcome(t *testing.T) {
	g, readings, _ := immichTest(t)
	g.ComposeUp = nil
	t.Setenv("PATH", t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if note := g.restartImmich(ctx, store.Proposal{}, readings); note != "refused: no time left in this wake-up to start Immich" {
		t.Fatalf("short wake-up: %s", note)
	}
}

func TestRestartImmichRefusals(t *testing.T) {
	for _, tc := range []struct{ id, want string }{{"tight", "refused: memory commit is at 80%"}, {"unknown", "refused: memory could not be read"}, {"down", "refused: Docker isn't running"}, {"up", "not needed:"}, {"outside", "refused: the Immich folder"}, {"traversal", "refused: the Immich folder"}, {"no compose", "refused: no docker-compose.yml"}, {"expired", "refused: expired"}} {
		g, r, n := immichTest(t)
		p := store.Proposal{}
		switch tc.id {
		case "tight":
			r[1].Payload = sensor.MemoryPayload{CommitPct: 80}
		case "unknown":
			r = r[:1]
		case "down":
			r[0].Payload = sensor.ImmichPayload{DockerDown: true}
		case "up":
			v := sensor.ImmichPayload{Answering: true}
			for _, name := range []string{"immich_server", "immich_redis", "immich_postgres"} {
				v.Containers = append(v.Containers, sensor.ImmichContainer{Name: name, State: "running"})
			}
			r[0].Payload = v
		case "outside":
			g.Cfg.Immich.Dir = t.TempDir()
		case "traversal":
			g.Cfg.Immich.Dir += string(os.PathSeparator) + ".." + string(os.PathSeparator) + ".."
		case "no compose":
			if err := os.Remove(filepath.Join(g.Cfg.Immich.Dir, "docker-compose.yml")); err != nil {
				t.Fatal(err)
			}
		case "expired":
			p.ExpiresAt = time.Now().Add(-time.Hour).Format(time.RFC3339)
		}
		if got := g.restartImmich(context.Background(), p, r); !strings.HasPrefix(got, tc.want) || *n != 0 {
			t.Errorf("%s: %s", tc.id, got)
		}
	}
}
