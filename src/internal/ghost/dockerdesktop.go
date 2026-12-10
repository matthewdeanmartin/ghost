package ghost

import (
	"context"
	"os/exec"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// RESTART DOCKER DESKTOP, ON APPROVAL (2026-12-10).
//
// The fix that worked the day Docker Desktop hung: quit it, stop its Linux
// VM, start it again. Only the docker-desktop WSL distro is stopped; the
// operator's other WSL distros are left alone. Containers inside stop with
// the VM and come back with it if they have a restart policy (Immich's
// compose file says `restart: always`).

const restartDockerDesktopAction = "restart_docker_desktop"

const restartDockerDesktopRationale = "Docker Desktop is running but its engine isn't answering. Approved, Go quits Docker Desktop, stops its Linux VM (wsl --terminate docker-desktop, nothing else in WSL) and starts it again on the next wake-up; containers with a restart policy come back with it. Rejected, the ghost does not ask again for a week."

const restartDockerDesktopAsked = ". I've asked to restart Docker Desktop and its VM: once you approve it on the admin site, the next wake-up does it"

// restartDockerDesktop is the real restart. Every argument is a literal.
// taskkill's exit status is ignored: a process that is already gone is the
// state wanted.
func restartDockerDesktop() error {
	for _, cmd := range []*exec.Cmd{
		exec.Command("taskkill", "/IM", "Docker Desktop.exe", "/F"),
		exec.Command("taskkill", "/IM", "com.docker.backend.exe", "/F"),
		exec.Command("taskkill", "/IM", "com.docker.build.exe", "/F"),
	} {
		_ = cmd.Run()
	}
	time.Sleep(3 * time.Second)
	if err := exec.Command("wsl", "--terminate", "docker-desktop").Run(); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)
	return launchDockerDesktop()
}

// applyRestartDockerDesktop carries out approved proposals with this run's
// readings in hand.
func (g *Ghost) applyRestartDockerDesktop(ctx context.Context, readings []sensor.Reading) {
	todo, err := g.Store.ApprovedToDo(ctx, restartDockerDesktopAction)
	if err != nil {
		g.logf("docker desktop: %v", err)
		return
	}
	done := false
	for _, p := range todo {
		note := "not needed: Docker Desktop was restarted by an earlier approval this run"
		if !done {
			note = g.restartDockerDesktopOne(p.ExpiresAt, readings)
			done = note == "restarted Docker Desktop and its VM"
		}
		if err := g.Store.MarkProposalDone(ctx, p.ID, note); err != nil {
			g.logf("docker desktop: proposal %d: %v", p.ID, err)
			continue
		}
		g.logf("docker desktop: proposal %d: %s", p.ID, note)
	}
}

func (g *Ghost) restartDockerDesktopOne(expiresAt string, readings []sensor.Reading) string {
	if ok, why := runbook.MayGhostPerform(restartDockerDesktopAction); !ok {
		return "refused: " + why
	}
	if t, err := time.Parse(time.RFC3339, expiresAt); err == nil && time.Now().After(t) {
		return "refused: expired " + expiresAt
	}
	known := false
	for _, r := range readings {
		if pl, ok := r.Payload.(sensor.DockerDesktopPayload); ok && r.Sensor == "docker_desktop" {
			known = true
			if pl.Engine == sensor.EngineOK {
				return "not needed: Docker's engine was answering again"
			}
			if !pl.AppRunning {
				return "not needed: Docker Desktop is not running (starting it is start_docker)"
			}
		}
	}
	if !known {
		return "refused: Docker Desktop could not be read this run"
	}
	restart := g.RestartDockerDesktop
	if restart == nil {
		restart = restartDockerDesktop
	}
	if err := restart(); err != nil {
		return "refused: " + err.Error()
	}
	return "restarted Docker Desktop and its VM"
}

// proposeFor files the proposal a finding's response names, for a rule's
// finding or a perception's alike, and returns what the letter adds once it
// is stored ("" when nothing was filed).
func (g *Ghost) proposeFor(ctx context.Context, runID string, fid int64, response string) string {
	if g.IsSimulated() {
		return ""
	}
	var (
		proposed bool
		err      error
		adds     string
	)
	switch response {
	case "restart_immich":
		proposed, err = g.proposeService(ctx, runID, fid, "restart_immich", immichRationale)
		adds = ". I've asked to bring Immich back up: once you approve it on the admin site, the next wake-up does it"
	case startDockerAction:
		proposed, err = g.proposeStartDocker(ctx, runID, fid)
		// Said only once the proposal is stored: the letter must not
		// promise a button the site does not have.
		adds = ". I've asked to start Docker Desktop: once you approve it on the admin site, the next wake-up starts it"
	case restartDockerDesktopAction:
		proposed, err = g.proposeService(ctx, runID, fid, restartDockerDesktopAction, restartDockerDesktopRationale)
		adds = restartDockerDesktopAsked
	default:
		return ""
	}
	if err != nil {
		g.logf("%s: proposal not filed (%v)", response, err)
	}
	if !proposed {
		return ""
	}
	return adds
}
