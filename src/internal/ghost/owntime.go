package ghost

import (
	"context"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

// THE GHOST'S OWN TIME. The garden, once a day,
// after the mail has gone. Nothing here is work, and no result changes what
// anyone is told about the computer. What it leaves is a past: things that
// happened to the ghost, that it can look back on without being told who it is.

// mayPlay is shared by everything the ghost does for itself.
func (g *Ghost) mayPlay(ctx context.Context) bool {
	scheduled := g.Scheduled && !g.AllTiers && g.Cfg.Realm == config.RealmProd
	if (!scheduled && !g.Cfg.IsCanary()) || g.Weekly || g.IsSimulated() {
		return false
	}
	return g.Cfg.HasModel() && g.Model != nil && ctx.Err() == nil && g.plan.Optional(time.Now(), 23*time.Second) == ""
}
