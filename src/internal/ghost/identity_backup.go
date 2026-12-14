package ghost

import (
	"context"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/vault"
)

func (g *Ghost) identityBackup(ctx context.Context) {
	if !g.Scheduled || g.AllTiers || g.IsSimulated() || g.Cfg.Realm != config.RealmProd || ctx.Err() != nil {
		return
	}
	v := vault.Open(g.Cfg.StateDir)
	if !v.Enrolled() {
		return
	}
	enabled, err := g.Store.FeatureEnabled(ctx, vault.Feature, false)
	if err != nil || !enabled {
		return
	}
	if !v.Due(time.Now()) {
		return
	}
	s := v.Status()
	if !s.Connected {
		g.decision(ctx, vault.Feature, "deferred", s.Problem)
		return
	}
	result, err := v.Run()
	if err != nil {
		g.decision(ctx, vault.Feature, "failed", "Identity backup could not be verified.")
		return
	}
	g.decision(ctx, vault.Feature, "done", result)
}
