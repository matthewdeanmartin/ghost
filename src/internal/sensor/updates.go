package sensor

import (
	"context"
	"strings"
)

func init() {
	Register(WingetOutdated{})
}

// ---------------------------------------------------------------- winget

type Upgradable struct {
	Source    string `json:"source"`
	Name      string `json:"name"`
	ID        string `json:"id"`
	Installed string `json:"installed"`
	Available string `json:"available"`
}

type WingetPayload struct {
	Packages []Upgradable `json:"packages"`
	Count    int          `json:"count"`
	Note     string       `json:"note"`
}

type WingetOutdated struct{}

func (WingetOutdated) Name() string { return "winget_outdated" }
func (WingetOutdated) Tier() Tier   { return Tier2 }

func (w WingetOutdated) Read(ctx context.Context) Reading {
	// No package or --all argument. This is only an inventory query.
	out, err := runLiteral(ctx, "winget", "upgrade", "--disable-interactivity")
	if err != nil {
		return Fail(w.Name(), err)
	}
	p := parseWinget(out)
	sev, interesting := p.Classify()
	return ok(w.Name(), p, sev, interesting)
}

// Work backwards from the version pair. Single-source tables may omit
// Source. Do not treat an unknown installed version as a confirmed upgrade.
func parseWinget(out string) WingetPayload {
	p := WingetPayload{Note: "Advisory only. Check exact IDs and sources in WinGet before updating."}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		n := len(f)
		if n < 4 {
			continue
		}
		source := ""
		if !looksLikeVersion(f[n-1]) {
			source = f[n-1]
			n--
		}
		if n < 4 || !looksLikeVersion(f[n-2]) || !looksLikeVersion(f[n-1]) {
			continue
		}
		p.Packages = append(p.Packages, Upgradable{Name: strings.Join(f[:n-3], " "), ID: f[n-3], Installed: f[n-2], Available: f[n-1], Source: source})
	}
	p.Count = len(p.Packages)
	return p
}

func looksLikeVersion(s string) bool {
	if s == "" {
		return false
	}
	digits := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	return digits > 0 && (strings.Contains(s, ".") || digits == len(s))
}

func (p WingetPayload) Classify() (string, bool) {
	if p.Count >= 15 {
		return "info", true
	}
	return "info", false
}
