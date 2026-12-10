package ghost

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"time"
)

// WARM START (S25). The reflection's prompt opens with the charter, the
// digest and the week's diary: ~1,300 tokens the server reads from cache
// when it has seen them, and at ~45 tok/s reads fresh for half a minute
// when it has not. It has not after every restart of the server: the RAM
// cache dies with the process. So after an accepted reflection the ghost
// asks the server to save its slot to disk, and before the next reflection,
// if the server holds nothing (it has just started), to restore it.
//
// THE FILE IS NAMED FOR THE MODEL AND THE STATE. A KV cache belongs to the
// weights that computed it; restoring one model's cache into another's
// slot would be garbage. Production and canary share the server and its
// slot folder, so each keeps its own file. All of it is best effort: a
// failure costs the cold read it was meant to save, and is logged.

// warmName is the slot file for the loaded model and this state folder, or
// "" when the loaded model is unverified.
func (g *Ghost) warmName(model string) string {
	if model == "" || g.Cfg.Model.Name+" (unverified)" == model {
		return ""
	}
	abs, err := filepath.Abs(g.Cfg.StateDir)
	if err != nil {
		abs = g.Cfg.StateDir
	}
	sum := sha256.Sum256([]byte(model + "\x00" + abs))
	return "ghost-" + hex.EncodeToString(sum[:8]) + ".bin"
}

// warmUp restores the last reflection's slot if the server has just started.
func (g *Ghost) warmUp(ctx context.Context, model string) {
	name := g.warmName(model)
	if name == "" || g.Model == nil {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	held, err := g.Model.SlotTokens(cctx)
	if err != nil || held > 0 {
		return // warm already, or a server without /slots
	}
	start := time.Now()
	n, err := g.Model.RestoreSlot(cctx, name)
	if err != nil {
		g.logf("warm start: nothing restored (%v)", err)
		return
	}
	g.logf("warm start: restored %d tokens in %s", n, time.Since(start).Round(time.Millisecond))
}

// keepWarm saves the slot after an accepted reflection.
func (g *Ghost) keepWarm(ctx context.Context, model string) {
	name := g.warmName(model)
	if name == "" || g.Model == nil {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if _, err := g.Model.SaveSlot(cctx, name); err != nil {
		g.logf("warm start: slot not saved (%v)", err)
	}
}
