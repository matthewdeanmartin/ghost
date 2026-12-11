package ghost

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

const immichRationale = `Immich is down or unwell. Approved, Go runs "docker compose up -d" in its folder on the next wake-up, unless memory commit is then at 80% or more. Rejected, the ghost does not ask again for a week.`

func (g *Ghost) applyRestartImmich(ctx context.Context, readings []sensor.Reading) {
	todo, err := g.Store.ApprovedToDo(ctx, "restart_immich")
	if err != nil {
		g.logf("immich: %v", err)
		return
	}
	started := false
	for _, p := range todo {
		note := "not needed: Immich was already up"
		if !started {
			note = g.restartImmich(ctx, p, readings)
			started = acted(note)
		}
		if err := g.Store.MarkProposalDone(ctx, p.ID, note); err != nil {
			g.logf("immich: proposal %d: %v", p.ID, err)
		}
	}
}
func (g *Ghost) restartImmich(ctx context.Context, p store.Proposal, readings []sensor.Reading) string {
	if ok, why := runbook.MayGhostPerform("restart_immich"); !ok {
		return "refused: " + why
	}
	if expired(p, time.Now()) {
		return "refused: expired " + p.ExpiresAt
	}
	var stack *sensor.ImmichPayload
	var memory *sensor.MemoryPayload
	var desired inventory.Snapshot
	for _, r := range readings {
		if !r.OK {
			continue
		}
		switch v := r.Payload.(type) {
		case inventory.Snapshot:
			if r.Sensor == "immich_inventory" && v.Project == inventory.Immich && v.Known() {
				desired = v
			}
		case sensor.ImmichPayload:
			if r.Sensor == "immich" {
				stack = &v
			}
		case sensor.MemoryPayload:
			if r.Sensor == "memory" {
				memory = &v
			}
		}
	}
	if stack == nil {
		return "refused: Immich could not be read"
	}
	if stack.DockerDown {
		return "refused: Docker isn't running"
	}
	missing := len(stack.Missing()) > 0
	if desired.Known() {
		missing = len(desired.MissingReplicas()) > 0
	}
	if !missing && stack.Answering && stack.Unhealthy() == "" {
		return "not needed: Immich was already up"
	}
	if memory == nil {
		return "refused: memory could not be read, so there is no knowing whether Immich fits"
	}
	if memory.CommitPct >= dockerMaxCommitPct {
		return fmt.Sprintf("refused: memory commit is at %.0f%%, at or over 80%%", memory.CommitPct)
	}
	lab, err := filepath.EvalSymlinks(g.Cfg.LabDir)
	dir, derr := filepath.EvalSymlinks(g.Cfg.Immich.Dir)
	rel, rerr := filepath.Rel(lab, dir)
	if !filepath.IsAbs(g.Cfg.LabDir) || !filepath.IsAbs(g.Cfg.Immich.Dir) || err != nil || derr != nil || rerr != nil || rel == "." || !filepath.IsLocal(rel) {
		return "refused: the Immich folder is not inside lab_dir"
	}
	fi, err := os.Lstat(filepath.Join(dir, "docker-compose.yml"))
	if err != nil || !fi.Mode().IsRegular() {
		return "refused: no docker-compose.yml in the Immich folder"
	}
	if g.ComposeUp != nil {
		err = g.ComposeUp(dir)
	} else {
		// A first install pulls all three images. Give it the remaining waking
		// budget, leaving time to persist the result before Run's deadline.
		deadline := time.Now().Add(25 * time.Minute)
		if end, ok := ctx.Deadline(); ok && end.Add(-30*time.Second).Before(deadline) {
			deadline = end.Add(-30 * time.Second)
		}
		ctx, cancel := context.WithDeadline(ctx, deadline)
		defer cancel()
		if ctx.Err() != nil {
			return "refused: no time left in this wake-up to start Immich"
		}
		cmd := exec.CommandContext(ctx, "docker", "compose", "up", "-d")
		cmd.Dir = dir
		// On Windows docker.exe spawns a Compose plugin. Killing the parent
		// does not close the plugin's inherited output pipes. Bound that wait
		// too, and let S42 check the real service after an ambiguous timeout.
		cmd.WaitDelay = 2 * time.Second
		_, err = cmd.Output()
		if ctx.Err() != nil && cmd.Process != nil {
			return "attempted: docker compose up -d outlasted this wake-up's action budget; check the Immich sensor"
		}
		if exit, ok := err.(*exec.ExitError); ok {
			msg := strings.TrimSpace(string(exit.Stderr))
			if len(msg) > 300 {
				// Pull progress is printed first; the cause of a failure is last.
				msg = "..." + msg[len(msg)-297:]
			}
			err = fmt.Errorf("%w: %s", err, msg)
		}
	}
	if err != nil {
		return "refused: " + err.Error()
	}
	return "started: docker compose up -d"
}
