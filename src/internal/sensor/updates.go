//go:build windows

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
	// RECOMMEND ONLY. The operator performs all upgrades and uninstalls
	// (CONTRIBUTING.md safety rule #4). This sensor exists to produce a sentence, and
	// the upgrade command it names is a string in a letter -- never a call.
	out, err := runLiteral(ctx, "winget", "upgrade",
		"--include-unknown", "--disable-interactivity")
	if err != nil {
		return Fail(w.Name(), err)
	}
	p := WingetPayload{
		Note: "recommendation only: the operator performs all upgrades. Any " +
			"command in the letter is text for a human to run, never executed " +
			"by the ghost.",
	}
	// winget's table output has no machine-readable mode that is stable across
	// versions, so parse defensively and accept undercounting over inventing
	// rows. A missed upgrade is a smaller error than a fabricated one.
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		if strings.HasPrefix(line, "Name") || strings.HasPrefix(line, "---") ||
			strings.Contains(line, "upgrades available") {
			continue
		}
		// Heuristic: the last two fields are versions, the second-to-last pair
		// is id + installed. Anything that does not fit is skipped.
		av, inst := fields[len(fields)-2], fields[len(fields)-3]
		if !looksLikeVersion(av) || !looksLikeVersion(inst) {
			continue
		}
		p.Packages = append(p.Packages, Upgradable{
			Name:      strings.Join(fields[:len(fields)-3], " "),
			Installed: inst, Available: av,
		})
	}
	p.Count = len(p.Packages)
	sev, interesting := p.Classify()
	return ok(w.Name(), p, sev, interesting)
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
