package ghost

import (
	"context"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

func (g *Ghost) visitGarden(ctx context.Context, out Outcome) {
	scheduled := g.Scheduled && !g.AllTiers && g.Cfg.Realm == config.RealmProd
	if (!scheduled && !g.Cfg.IsCanary()) || g.Weekly || g.IsSimulated() {
		return
	}
	if !g.Cfg.HasModel() || g.Model == nil || out.Status != "ok" || out.Letters != 0 || out.Findings != 0 {
		return
	}
	if ctx.Err() != nil || g.plan.Optional(time.Now(), 23*time.Second) != "" {
		return
	}
	on, err := g.Store.FeatureEnabled(ctx, garden.Feature, true)
	if err != nil || !on {
		return
	}
	state, err := g.Store.Garden(ctx)
	if err != nil {
		g.decision(ctx, "garden", "failed", "garden unavailable")
		return
	}
	day := g.plan.Day()
	if len(state.Visits) > 0 && state.Visits[len(state.Visits)-1].Day >= day {
		return
	}
	turn, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := *g.Model
	client.MaxTokens = 24
	client.Temp = 0
	client.RejectTruncation = true
	if busy, e := client.SlotBusy(turn); e != nil || busy {
		g.decision(ctx, "garden", "deferred", "no idle slot")
		return
	}
	prompt, grammar := state.Prompt(g.wakingTime())

	result, err := client.Complete(turn, []model.Message{{Role: "system", Content: g.Cfg.Character() + " You keep a garden across wakings."}, {Role: "user", Content: prompt}}, grammar)
	if err != nil || state.Apply(day, strings.TrimSpace(result.Content)) != nil {
		g.decision(ctx, "garden", "deferred", "no valid move")
		return
	}
	if err = g.Store.SaveGarden(turn, state); err != nil {
		g.decision(ctx, "garden", "deferred", "visit not saved")
		return
	}
	g.decision(ctx, "garden", "done", state.Visits[len(state.Visits)-1].Receipt)
}
