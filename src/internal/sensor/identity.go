package sensor

import (
	"context"

	"github.com/matthewdeanmartin/ghost/internal/vault"
)

type IdentityBackup struct{ State string }

func (IdentityBackup) Name() string { return vault.Feature }
func (IdentityBackup) Tier() Tier   { return Tier1 }
func (s IdentityBackup) Read(context.Context) Reading {
	v := vault.Open(s.State).Status()
	payload := map[string]any{"connected": v.Connected, "last_verified": v.LastCheck, "result": v.Result, "problem": v.Problem, "free_mib": v.FreeMiB, "snapshots": len(v.History)}
	if v.Result == "failed" || v.Connected && v.Problem != "" {
		return ok(s.Name(), payload, "warning", true)
	}
	return ok(s.Name(), payload, "info", false)
}
