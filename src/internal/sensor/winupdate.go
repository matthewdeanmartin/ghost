//go:build windows

package sensor

import (
	"context"
	"strings"
)

func init() { Register(UpdatesPending{}) }

type PendingUpdate struct {
	Title string `json:"title"`
}

type UpdatesPayload struct {
	Count     int             `json:"count"`
	Updates   []PendingUpdate `json:"updates,omitempty"`
	Available bool            `json:"query_succeeded"`
	Reason    string          `json:"reason,omitempty"`
	Note      string          `json:"note"`
}

type UpdatesPending struct{}

func (UpdatesPending) Name() string { return "updates_pending" }
func (UpdatesPending) Tier() Tier   { return Tier2 }

// Read enumerates updates that are APPLICABLE and NOT INSTALLED.
//
// It never triggers an install. The search is read-only; the COM object has
// download and install methods and this code must never grow a call to them --
// installing updates is the operator's decision and often needs a reboot they
// have not agreed to (CONTRIBUTING.md safety rules #2 and #4).
func (u UpdatesPending) Read(ctx context.Context) Reading {
	// Fixed command string. No interpolation of any kind.
	const script = `$s=(New-Object -ComObject Microsoft.Update.Session).CreateUpdateSearcher();` +
		`$r=$s.Search("IsInstalled=0 and IsHidden=0");` +
		`$r.Updates | ForEach-Object { $_.Title }`
	out, err := runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	if err != nil {
		// The Windows Update agent commonly refuses an unelevated search with
		// 0x80240044. That is a known limitation, reported honestly rather
		// than as "no updates pending", which would be a comforting lie.
		return ok(u.Name(), UpdatesPayload{
			Available: false,
			Reason:    "update search failed (often requires elevation): " + err.Error(),
			Note:      "a failed search is NOT evidence that the machine is up to date",
		}, "info", false)
	}
	p := UpdatesPayload{Available: true,
		Note: "read-only: the ghost never downloads or installs an update"}
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		p.Count++
		if len(p.Updates) < 10 {
			p.Updates = append(p.Updates, PendingUpdate{Title: t})
		}
	}
	return ok(u.Name(), p, "info", p.Count > 0)
}
