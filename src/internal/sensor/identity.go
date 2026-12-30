package sensor

import (
	"context"

	"github.com/matthewdeanmartin/ghost/internal/vault"
)

type IdentityBackup struct{ State string }

func (IdentityBackup) Name() string { return vault.Feature }
func (IdentityBackup) Tier() Tier   { return Tier1 }
func (s IdentityBackup) Read(context.Context) Reading {
	v, err := vault.Open(s.State).Monitor()
	if err != nil {
		return ok(s.Name(), map[string]any{"problem": "Invalid backup registry"}, "warning", true)
	}
	newest := v.LastCheck
	for _, d := range v.Destinations {
		newest = max(newest, d.LastCheck)
	}
	for _, d := range v.Destinations {
		if d.Result == "failed" || d.Connected && d.Problem != "" {
			v.Problem = "A destination failed verification."
			v.Result = "failed"
			break
		}
	}
	saved, listed := 0, 0
	for _, g := range v.Coverage.Groups {
		saved, listed = saved+g.Saved, listed+g.Count
	}
	payload := map[string]any{"destinations": len(v.Destinations), "connected": v.Connected, "last_verified": newest, "result": v.Result, "problem": v.Problem, "free_mib": v.FreeMiB, "snapshots": len(v.History), "files_saved": saved, "files_listed": listed}
	if v.Result == "failed" || v.Connected && v.Problem != "" {
		return ok(s.Name(), payload, "warning", true)
	}
	return ok(s.Name(), payload, "info", false)
}
