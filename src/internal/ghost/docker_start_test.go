package ghost

import (
	"context"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func TestStoppedDockerStartsInSameWakingAndAttributesGo(t *testing.T) {
	g, starts := dockerGhost(t)
	ctx := context.Background()
	readings := dockerReadings(45, true)
	s := g.startStoppedDocker(ctx, "r1", 0, readings)
	if *starts != 1 || !strings.Contains(s, "started Docker Desktop") {
		t.Fatal(s, *starts)
	}
	g.startStoppedDocker(ctx, "r1", 0, readings)
	if *starts != 1 {
		t.Fatal("duplicate launch")
	}
	ps, err := g.Store.ServiceProposals(ctx, startDockerAction)
	if err != nil || len(ps) != 1 || ps[0].Decision != "approved" || ps[0].DecidedBy != "go" || ps[0].DoneNote != "started Docker Desktop" {
		t.Fatal(ps, err)
	}
	events, err := g.Store.Memories(ctx, 10)
	if err != nil || len(events) != 1 || events[0].Who != "go" {
		t.Fatal(events, err)
	}
}
func TestStoppedDockerRespectsRealmAndAStartingApp(t *testing.T) {
	for _, mode := range []string{"canary", "sim", "app already launching"} {
		g, starts := dockerGhost(t)
		readings := dockerReadings(40, true)
		switch mode {
		case "canary":
			g.Cfg.Realm = config.RealmCanary
		case "sim":
			g.Simulated.Name = "fixture"
		default:
			readings = append(readings, sensor.Reading{OK: true, Sensor: "docker_desktop", Payload: sensor.DockerDesktopPayload{AppRunning: true}})
		}
		g.startStoppedDocker(context.Background(), "r1", 0, readings)
		if *starts != 0 {
			t.Fatal(mode, *starts)
		}
	}
}
