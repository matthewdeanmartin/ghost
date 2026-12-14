package ghost

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/model"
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
	defer func() {
		if ctx.Err() != nil || g.plan.Optional(time.Now(), 35*time.Second) != "" {
			return
		}
		batch, cancel := context.WithTimeout(ctx, 35*time.Second)
		defer cancel()
		if e := v.Household(batch, true, true, g.reviewCoverage); e != nil {
			g.decision(ctx, "identity_backup", "deferred", "household coverage check incomplete")
		}
	}()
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

// One local judgment on a changed group. Never send filenames, excerpts,
// credentials or drive identifiers. A verdict cannot authorize a copy.
func (g *Ghost) reviewCoverage(ctx context.Context, group vault.FileGroup) string {
	if !g.Cfg.HasModel() || g.Model == nil || g.Model.BaseURL != "http://127.0.0.1:18800" {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client := *g.Model
	client.MaxTokens = 12
	client.Temp = 0
	client.Recover = nil
	client.RejectTruncation = true
	if busy, err := client.SlotBusy(ctx); err != nil || busy {
		return ""
	}
	prompt := fmt.Sprintf("You're looking after the household's backups. In %s there are %d files classified as %s, %d MiB total, %d already copied. Would losing these hurt? Recommend protect for hard-to-recreate work, family memories and personal records. The owner never wants to copy things available again online. Recommend replaceable for redownloadable files and disposable noise. Downloads often mix replaceable and original files. Choose ask for sensitive, mixed or uncertain groups. The owner decides.", group.Folder, group.Count, group.Kind, group.Bytes>>20, group.Saved)
	result, err := client.Complete(ctx, []model.Message{{Role: "user", Content: prompt}}, `root ::= ("protect" | "ask" | "replaceable")`)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(result.Content)
}
