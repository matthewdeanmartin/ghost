package ghost

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func (g *Ghost) applyCalibre(ctx context.Context, readings []sensor.Reading, repair func(context.Context) string) {
	if !g.Cfg.Books.Enabled || g.Cfg.IsCanary() {
		return
	}
	todo, err := g.Store.ApprovedToDo(ctx, "restart_calibre_web")
	if err != nil {
		g.logf("calibre: %v", err)
		return
	}
	var stack *sensor.CalibrePayload
	var memory *sensor.MemoryPayload
	var shortOfReplicas bool
	for _, r := range readings {
		if !r.OK {
			continue
		}
		switch p := r.Payload.(type) {
		case inventory.Snapshot:
			if r.Sensor == "calibre_inventory" && p.Project == inventory.Books && p.Known() {
				shortOfReplicas = p.Running["calibre-web"] < p.Expected["calibre-web"]
			}
		case sensor.CalibrePayload:
			if r.Sensor == "calibre_web" {
				stack = &p
			}
		case sensor.MemoryPayload:
			if r.Sensor == "memory" {
				memory = &p
			}
		}
	}
	attempted := false
	for _, p := range todo {
		var note string
		expires, err := time.Parse(time.RFC3339, p.ExpiresAt)
		switch {
		case attempted:
			note = "not needed: already attempted this wake-up"
		case err != nil || !expires.After(time.Now()):
			note = "refused: approval expired"
		case stack == nil || memory == nil:
			continue // wait for this service's next sensor tier
		case stack.DockerDown || stack.Exposed:
			note = "refused: Docker unavailable or port exposed"
		case stack.Answering && stack.Running && !shortOfReplicas:
			note = "not needed: Calibre-Web already answers"
		case memory.CommitPct >= dockerMaxCommitPct:
			note = "refused: memory commit is at or over 80%"
		default:
			attempted = true
			note = repair(ctx)
		}
		if err := g.Store.MarkProposalDone(ctx, p.ID, note); err != nil {
			g.logf("calibre: %v", err)
		}
	}
}
func restoreCalibre(ctx context.Context) string {
	if ok, why := runbook.MayGhostPerform("restart_calibre_web"); !ok {
		return "refused: " + why
	}
	base := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(base) {
		return "refused: local application directory unavailable"
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "up", "-d", "--pull", "never", "--force-recreate", "--no-deps", "calibre-web")
	cmd.Dir = filepath.Join(base, "Ghost", "CalibreWeb")
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		return "refused: Calibre-Web compose failed: " + err.Error()
	}
	return "started: recreated Calibre-Web from the installed image"
}
