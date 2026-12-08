//go:build windows

package sensor

import (
	"context"
	"strings"
)

func init() { Register(Appx{}) }

// neverRemove are packages the operator has PERMANENTLY exempted from removal
// recommendations, with the reason.
//
// DO NOT "FIX" THIS LIST.
//
//	Xbox / Gaming -- the operator owns a gamebox and cannot tell how deeply
//	Microsoft has wired the Gaming stack into Windows 11. Their words: treat it
//	"like explorer 3, potentially unsafe to remove w/o breaking the OS".
//
// So these are inventoried and never recommended for removal. A debloat list
// that includes them is wrong for this machine regardless of what any guide
// says.
var neverRemove = []string{
	"xbox", "gaming", "gamebar", "xboxgaming",
}

// NeverRemove reports whether a package is exempt from removal advice.
func NeverRemove(pkg string) (string, bool) {
	p := strings.ToLower(pkg)
	for _, n := range neverRemove {
		if strings.Contains(p, n) {
			return "unknown coupling to Windows 11; the operator has ruled this " +
				"potentially unsafe to remove", true
		}
	}
	return "", false
}

type AppxPackage struct {
	Name      string `json:"name"`
	Version   string `json:"version,omitempty"`
	Exempt    bool   `json:"exempt_from_removal,omitempty"`
	ExemptWhy string `json:"exempt_why,omitempty"`
}

type AppxPayload struct {
	Packages []AppxPackage `json:"packages"`
	Count    int           `json:"count"`
	Exempt   int           `json:"exempt_count"`
	Note     string        `json:"note,omitempty"`
}

type Appx struct{}

func (Appx) Name() string { return "appx_inventory" }
func (Appx) Tier() Tier   { return Tier2 }

func (a Appx) Read(ctx context.Context) Reading {
	// Literal arguments. Get-AppxPackage has no unelevated native API, so this
	// is the one place an Appx inventory requires a PowerShell call -- with a
	// fixed command string containing no interpolation of any kind.
	out, err := runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive",
		"-Command", "Get-AppxPackage | Select-Object -ExpandProperty Name")
	if err != nil {
		return Fail(a.Name(), err)
	}
	p := AppxPayload{Note: "inventory only; the operator performs all uninstalls"}
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		pk := AppxPackage{Name: name}
		if why, ok := NeverRemove(name); ok {
			pk.Exempt, pk.ExemptWhy = true, why
			p.Exempt++
		}
		p.Packages = append(p.Packages, pk)
	}
	p.Count = len(p.Packages)
	sev, interesting := p.Classify()
	return ok(a.Name(), p, sev, interesting)
}

func (p AppxPayload) Classify() (string, bool) { return "info", false }
