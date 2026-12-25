package ghost

import (
	"context"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// helper is the caretaker doing one skilled job, or nil when the local model
// does it. See advisor.Helper for the rule.
func (g *Ghost) helper(ctx context.Context, job string) *model.Client {
	if g.IsSimulated() || g.Store == nil {
		return nil
	}
	if g.Hand != nil {
		return g.Hand(job)
	}
	if job == "filing" {
		return advisor.Sorter(ctx, g.Cfg, g.Store, g.Model, g.loaded, job)
	}
	return advisor.Helper(ctx, g.Cfg, g.Store, g.Model, g.loaded, job)
}
