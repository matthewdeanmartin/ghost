package ghost

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/store"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// RESTART DOCKER DESKTOP, ON ITS OWN (2026-12-10).
//
// First built on approval; the same day the operator made it the ghost's
// call: "Heck a script that runs at 3pm could do it, so if we remove the
// script and let ghost decide a docker reboot is needed, then we get fewer
// reboots and at worst, the bot always reboots." So when a rule finds the app up and its engine gone, the ghost restarts it in the
// same wake-up, at most once every 12 hours, and says so in the letter. Each
// restart is recorded as a proposal approved by the ghost and done, so the
// approvals page shows it. Proposals approved before this change are still
// carried out by applyRestartDockerDesktop.
//
// The fix that worked the day Docker Desktop hung: quit it, stop its Linux
// VM, start it again. Only the docker-desktop WSL distro is stopped; the
// operator's other WSL distros are left alone. Containers inside stop with
// the VM and come back with it if they have a restart policy (Immich's
// compose file says `restart: always`).

const restartDockerDesktopAction = "restart_docker_desktop"

const restartDockerDesktopRationale = "Docker Desktop was running but its engine wasn't answering. The ghost quit Docker Desktop, stopped its Linux VM (wsl --terminate docker-desktop, nothing else in WSL) and started it again, on its own, as the operator decided on 2026-12-10; containers with a restart policy come back with it. At most once every 12 hours."

// restartDockerDesktopEvery paces the restart: a VM that hangs again within
// hours is a problem for a person, not a loop for the ghost.
const restartDockerDesktopEvery = 12 * time.Hour

func (g *Ghost) proposeFromModel(ctx context.Context, run string, fid int64, action string) string {
	if action != restartDockerDesktopAction {
		return g.proposeFor(ctx, run, fid, action)
	}
	if g.IsSimulated() || g.Cfg.IsCanary() {
		return ""
	}
	created, err := g.proposeService(ctx, run, fid, action, "Restart Docker Desktop and its VM if the engine is still unavailable. Running containers will stop during the restart.")
	if err != nil {
		g.logf("restart proposal: %v", err)
	}
	if created {
		return ". A Docker Desktop restart is waiting in Approvals."
	}
	return ""
}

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
		if pl, ok := r.Payload.(sensor.DockerDesktopPayload); ok && r.OK && r.Sensor == "docker_desktop" {
			known = pl.Engine == sensor.EngineUnreachable || pl.Engine == sensor.EngineDown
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

// proposeFor dispatches compiled recovery actions. Model-originated decisions
// enter through proposeFromModel so a forced restart waits for approval.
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
	case "restart_calibre_web":
		proposed, err = g.proposeService(ctx, runID, fid, response, "Bring Calibre-Web back using the installed image and its existing library and settings.")
		adds = ". I've asked for approval to bring the book library back."
	case "restart_immich":
		proposed, err = g.proposeService(ctx, runID, fid, "restart_immich", immichRationale)
		adds = ". I've asked to bring Immich back up: once you approve it on the admin site, the next wake-up does it"
	case startDockerAction:
		proposed, err = g.proposeStartDocker(ctx, runID, fid)
		// Said only once the proposal is stored: the letter must not
		// promise a button the site does not have.
		adds = ". I've asked to start Docker Desktop: once you approve it on the admin site, the next wake-up starts it"
	case restartDockerDesktopAction:
		return g.restartDockerDesktopNow(ctx, runID, fid)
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

// restartDockerDesktopNow restarts Docker Desktop in this wake-up, paced,
// and returns what the letter adds.
func (g *Ghost) restartDockerDesktopNow(ctx context.Context, runID string, fid int64) string {
	if ok, why := runbook.MayBeAutonomous(restartDockerDesktopAction); !ok {
		g.logf("docker desktop: not restarted (%s)", why)
		return ""
	}
	path := filepath.Join(g.Cfg.RunDir(), "docker_desktop_restart.json")
	var last time.Time
	if err := marker.Read(path, &last); err != nil && !os.IsNotExist(err) {
		g.logf("docker desktop: %v", err)
		return ""
	}
	if why := g.restartBlocked(ctx); why != "" {
		return why
	}
	if since := time.Since(last); since < restartDockerDesktopEvery {
		return fmt.Sprintf(". I last restarted Docker Desktop %s ago and restart it at most every 12 hours, so this one is yours", since.Round(time.Minute))
	}
	// The clock is written first: a restart that takes the ghost down with
	// it must not be repeated on the next wake-up.
	if err := marker.Write(path, time.Now().UTC()); err != nil {
		g.logf("docker desktop: %v", err)
		return ""
	}
	id, err := g.Store.InsertProposal(ctx, store.Proposal{
		RunID: runID, FindingID: fid, Kind: "ghost_action", Action: restartDockerDesktopAction, Params: "{}",
		Rationale: restartDockerDesktopRationale, ExpiresAt: time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
	})
	if err == nil {
		err = g.Store.Decide(ctx, id, "approved", "by the ghost, on its own (operator, 2026-12-10)",
			store.RationaleHash(restartDockerDesktopAction, "{}", restartDockerDesktopRationale))
	}
	if err != nil {
		g.logf("docker desktop: not recorded, so not restarted (%v)", err)
		return ""
	}
	restart := g.RestartDockerDesktop
	if restart == nil {
		restart = restartDockerDesktop
	}
	note, adds := "restarted Docker Desktop and its VM", ". So I restarted Docker Desktop and its VM; the next wake-up will say whether the engine came back"
	if rerr := restart(); rerr != nil {
		note, adds = "refused: "+rerr.Error(), ". I tried to restart Docker Desktop and its VM, and it failed: "+rerr.Error()
	}
	if err := g.Store.MarkProposalDone(ctx, id, note); err != nil {
		g.logf("docker desktop: proposal %d: %v", id, err)
	}
	return adds
}
