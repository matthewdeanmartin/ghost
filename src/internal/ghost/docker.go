package ghost

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// START DOCKER, ON APPROVAL (S26).
//
// The operator: "docker not running should have a runbook. Start docker
// desktop!" The rule docker.stopped finds Docker down and names the remedy;
// this file turns it into ONE proposal, and on a later wake-up, once the
// operator has approved it, starts Docker Desktop.
//
// WHY APPROVAL AND NOT AUTOMATIC. Docker Desktop with WSL takes gigabytes on
// this laptop, whose commit limit was exhausted once already (2026-12-09),
// and the operator stops Docker on purpose often. Starting it uninvited at
// 3 a.m. would be the ghost deciding how the operator's memory is spent.
// And the executor still refuses when memory commit is already high, even
// with approval: the approval was given days ago, the memory is now.

const startDockerAction = "start_docker"

// dockerDesktop is the one program this action starts. A literal, with no
// arguments; approved in boundary_test.go.
const dockerDesktop = `C:\Program Files\Docker\Docker\Docker Desktop.exe`

const (
	// dockerProposalLife: starting Docker is a now-ish act; an approval found
	// days later is for a machine that has moved on.
	dockerProposalLife = 48 * time.Hour
	// dockerDeclineQuiet: after a rejection, Docker being stopped is taken as
	// meant, and not proposed again for a week.
	dockerDeclineQuiet = 7 * 24 * time.Hour
	// dockerMaxCommitPct: at or over this, the executor refuses.
	dockerMaxCommitPct = 80.0
)

// launchDockerDesktop starts Docker Desktop and lets it go: the ghost does
// not wait for it, own it, or stop it.
func launchDockerDesktop() error {
	cmd := exec.Command(dockerDesktop)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// proposeStartDocker files the proposal unless one is already open, approved
// and not yet done, or was rejected in the last week. It reports whether it
// filed one.
func (g *Ghost) proposeStartDocker(ctx context.Context, runID string, findingID int64) (bool, error) {
	return g.proposeService(ctx, runID, findingID, startDockerAction, "Docker isn't running. Approved, Go starts Docker Desktop on the next wake-up, "+
		fmt.Sprintf("unless memory commit is then at %.0f%% or more. ", dockerMaxCommitPct)+"Quit it from the tray to undo. Rejected, the ghost takes Docker being stopped as meant and does not ask again for a week.")
}
func (g *Ghost) proposeService(ctx context.Context, runID string, findingID int64, action, rationale string) (bool, error) {
	ps, err := g.Store.ServiceProposals(ctx, action)
	if err != nil {
		return false, err
	}
	now := time.Now()
	for _, p := range ps {
		if p.Action != action {
			continue
		}
		switch p.Decision {
		case "", "deferred":
			if !expired(p, now) {
				return false, nil
			}
		case "approved":
			if p.DoneAt == "" {
				return false, nil
			}
		case "rejected":
			if t, err := time.Parse(time.RFC3339, p.DecidedAt); err == nil && now.Sub(t) < dockerDeclineQuiet {
				return false, nil
			}
		}
	}
	_, err = g.Store.InsertProposal(ctx, store.Proposal{
		RunID: runID, FindingID: findingID, Kind: "ghost_action", Action: action, Params: "{}", Rationale: rationale,
		ExpiresAt: now.UTC().Add(dockerProposalLife).Format(time.RFC3339),
	})
	return err == nil, err
}

func expired(p store.Proposal, now time.Time) bool {
	t, err := time.Parse(time.RFC3339, p.ExpiresAt)
	return err == nil && now.After(t)
}

// applyStartDocker carries out approved proposals, with this run's readings
// in hand: whether Docker is already up, and how much memory is committed.
func (g *Ghost) applyStartDocker(ctx context.Context, readings []sensor.Reading) {
	todo, err := g.Store.ApprovedToDo(ctx, startDockerAction)
	if err != nil {
		g.logf("docker: %v", err)
		return
	}
	started := false
	for _, p := range todo {
		note := "not needed: Docker was started by an earlier approval this run"
		if !started {
			note = g.startDockerOne(p, readings)
			started = note == "started Docker Desktop"
		}
		if err := g.Store.MarkProposalDone(ctx, p.ID, note); err != nil {
			g.logf("docker: proposal %d: %v", p.ID, err)
			continue
		}
		g.logf("docker: proposal %d: %s", p.ID, note)
	}
}

func (g *Ghost) startDockerOne(p store.Proposal, readings []sensor.Reading) string {
	if ok, why := runbook.MayGhostPerform(startDockerAction); !ok {
		return "refused: " + why
	}
	if expired(p, time.Now()) {
		return "refused: expired " + p.ExpiresAt
	}
	var commit float64
	knowMemory := false
	for _, r := range readings {
		switch pl := r.Payload.(type) {
		case sensor.DockerStatePayload:
			if r.Sensor == "docker_state" && !pl.DaemonDown && pl.Available {
				return "not needed: Docker was already running"
			}
		case sensor.MemoryPayload:
			if r.Sensor == "memory" {
				commit, knowMemory = pl.CommitPct, true
			}
		}
	}
	if !knowMemory {
		return "refused: memory could not be read, so there is no knowing whether Docker fits"
	}
	if commit >= dockerMaxCommitPct {
		return fmt.Sprintf("refused: memory commit is at %.0f%%, at or over %.0f%%", commit, dockerMaxCommitPct)
	}
	start := g.StartDocker
	if start == nil {
		start = launchDockerDesktop
	}
	if err := start(); err != nil {
		return "refused: " + err.Error()
	}
	return "started Docker Desktop"
}
