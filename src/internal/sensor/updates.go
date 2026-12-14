package sensor

import (
	"context"
	"strings"
)

func init() {
	Register(WingetOutdated{})
	Register(Smart{})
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

// ---------------------------------------------------------------- smart

type SmartPayload struct {
	Available bool         `json:"available"`
	Reason    string       `json:"reason,omitempty"`
	Drives    []SmartDrive `json:"drives,omitempty"`
}

type SmartDrive struct {
	Model      string `json:"model"`
	Assessment string `json:"assessment"`
}

type Smart struct{}

func (Smart) Name() string { return "smart" }
func (Smart) Tier() Tier   { return Tier2 }

// Read reports honestly that it cannot work, rather than installing anything.
//
// smartmontools is NOT present on this machine and the ghost does not install
// software. A sensor that silently returns no drives would read as "disks are
// fine"; this one says why it has nothing to say. That distinction is the whole
// lesson of void-versus-wrong applied to sensors.
func (s Smart) Read(ctx context.Context) Reading {
	out, err := runLiteral(ctx, "smartctl", "--scan")
	if err != nil {
		return ok(s.Name(), SmartPayload{
			Available: false,
			Reason: "smartctl not on PATH. smartmontools is not installed and " +
				"the ghost does not install software -- this is a gap in " +
				"coverage, not a clean bill of health for the drives.",
		}, "info", false)
	}
	p := SmartPayload{Available: true}
	for _, line := range strings.Split(out, "\n") {
		if dev := strings.Fields(line); len(dev) > 0 && strings.HasPrefix(dev[0], "/dev/") {
			p.Drives = append(p.Drives, SmartDrive{Model: dev[0], Assessment: "scanned"})
		}
	}
	sev, interesting := p.Classify()
	return ok(s.Name(), p, sev, interesting)
}

func (p SmartPayload) Classify() (string, bool) {
	if !p.Available {
		return "info", false
	}
	for _, d := range p.Drives {
		if strings.Contains(strings.ToLower(d.Assessment), "fail") {
			return "critical", true
		}
	}
	return "info", false
}
