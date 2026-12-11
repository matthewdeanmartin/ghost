package ghost

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func desktopReadings(engine string, app bool) []sensor.Reading {
	return []sensor.Reading{{Sensor: "docker_desktop", OK: true,
		Payload: sensor.DockerDesktopPayload{Installed: true, AppRunning: app, Engine: engine}}}
}

// The ghost restarts it on its own, in the wake-up that finds it hung, at
// most every 12 hours, and the approvals page shows it.
func TestRestartDockerDesktopOnItsOwn(t *testing.T) {
	ctx := context.Background()
	g, _ := dockerGhost(t)
	g.Cfg.StateDir = t.TempDir()
	restarts := 0
	g.RestartDockerDesktop = func() error { restarts++; return nil }

	if adds := g.proposeFor(ctx, "r1", 0, restartDockerDesktopAction); restarts != 1 || !strings.Contains(adds, "So I restarted Docker Desktop and its VM") {
		t.Fatalf("%d restarts, letter adds %q", restarts, adds)
	}
	if adds := g.proposeFor(ctx, "r1", 0, restartDockerDesktopAction); restarts != 1 || !strings.Contains(adds, "at most every 12 hours") {
		t.Fatalf("restarted again within 12 hours (%d), adds %q", restarts, adds)
	}
	ps, err := g.Store.ServiceProposals(ctx, restartDockerDesktopAction)
	if err != nil || len(ps) != 1 || ps[0].Decision != "approved" || ps[0].DoneNote != "restarted Docker Desktop and its VM" {
		t.Fatalf("not on record: %+v %v", ps, err)
	}
}

// A failed restart is said, not hidden, and still paces the next one.
func TestRestartDockerDesktopFailureIsSaid(t *testing.T) {
	g, _ := dockerGhost(t)
	g.Cfg.StateDir = t.TempDir()
	g.RestartDockerDesktop = func() error { return errors.New("wsl: no such distro") }
	if adds := g.proposeFor(context.Background(), "r1", 0, restartDockerDesktopAction); !strings.Contains(adds, "it failed: wsl: no such distro") {
		t.Fatalf("adds %q", adds)
	}
}

func TestModelRestartWaitsForApprovalAndFreshFault(t *testing.T) {
	ctx := context.Background()
	g, _ := dockerGhost(t)
	g.Cfg.StateDir = t.TempDir()
	restarts := 0
	g.RestartDockerDesktop = func() error { restarts++; return nil }
	adds := g.proposeFromModel(ctx, "r1", 0, restartDockerDesktopAction)
	if !strings.Contains(adds, "Approvals") {
		t.Fatal(adds)
	}
	g.applyRestartDockerDesktop(ctx, desktopReadings(sensor.EngineUnreachable, true))
	if restarts != 0 {
		t.Fatal("a suggestion restarted Docker")
	}
	decide(t, g, "approved")
	g.applyRestartDockerDesktop(ctx, desktopReadings(sensor.EngineUnreachable, true))
	if restarts != 1 {
		t.Fatalf("got %d approved restarts", restarts)
	}
}

func TestRestartDockerDesktopRefusals(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name     string
		readings []sensor.Reading
		want     string
	}{
		{"engine back", desktopReadings(sensor.EngineOK, true), "not needed: Docker's engine was answering again"},
		{"app not running", desktopReadings(sensor.EngineDown, false), "not needed: Docker Desktop is not running"},
		{"unread", nil, "refused: Docker Desktop could not be read this run"},
		{"unknown engine error", desktopReadings(sensor.EngineError, true), "refused: Docker Desktop could not be read this run"},
	} {
		g, _ := dockerGhost(t)
		restarts := 0
		g.RestartDockerDesktop = func() error { restarts++; return nil }
		// A proposal approved before the restart became the ghost's own call.
		if _, err := g.proposeService(ctx, "r1", 0, restartDockerDesktopAction, restartDockerDesktopRationale); err != nil {
			t.Fatal(err)
		}
		p := decide(t, g, "approved")
		g.applyRestartDockerDesktop(ctx, c.readings)
		done, _ := g.Store.Proposal(ctx, p.ID)
		if restarts != 0 || !strings.HasPrefix(done.DoneNote, c.want) {
			t.Errorf("%s: %d restarts, note %q", c.name, restarts, done.DoneNote)
		}
	}
}

// Unknown responses file nothing; a replay files nothing.
func TestProposeForIgnoresTheRest(t *testing.T) {
	g, _ := dockerGhost(t)
	if g.proposeFor(context.Background(), "r1", 0, "describe_only") != "" {
		t.Fatal("describe_only filed a proposal")
	}
	g.Simulated.Name = "replay"
	if g.proposeFor(context.Background(), "r1", 0, restartDockerDesktopAction) != "" {
		t.Fatal("a replay filed a proposal")
	}
}

// The worker bee is shown the unrecognised lines, numbered and fenced, and
// asked which explains it; nothing it says can reach a command.
func TestWorkerBeeSeesTheUnknownLines(t *testing.T) {
	g, _ := dockerGhost(t)
	book, err := runbook.Load(filepath.Join("..", "runbook", "runbook.json"))
	if err != nil {
		t.Fatal(err)
	}
	g.Book = book
	r := sensor.Reading{Sensor: "docker_desktop", OK: true, Severity: "warning", Interesting: true,
		Payload: sensor.DockerDesktopPayload{Installed: true, AppRunning: true, Engine: sensor.EngineUnreachable,
			EngineErr: "Internal Server Error", Unknown: []sensor.LogLine{
				{Text: "engine: cannot find advertised service", Count: 4},
				{Text: "Error forwarding raw stream from dockerd: The pipe is being closed.", Count: 9}}}}
	got, offered, err := g.prompt(r, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"engine does not answer: <Internal Server Error>", "1. (4 times", "<engine: cannot find advertised service>",
		"2. (9 times"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q:\n%s", want, got)
		}
	}
	if _, ok := offered["restart_docker_desktop"]; !ok {
		t.Errorf("the restart is not offered: %v", offered)
	}
}
