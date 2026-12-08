//go:build windows

package sensor

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
)

func init() {
	Register(Firewall{})
	Register(Defender{})
}

func itoa(i int) string { return strconv.Itoa(i) }

// ---------------------------------------------------------------- firewall

type FirewallProfile struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

type FirewallPayload struct {
	Profiles      []FirewallProfile `json:"profiles"`
	AllEnabled    bool              `json:"all_enabled"`
	InboundAllows int               `json:"inbound_allow_rules"`
	Note          string            `json:"note,omitempty"`
}

type Firewall struct{}

func (Firewall) Name() string { return "firewall" }
func (Firewall) Tier() Tier   { return Tier1 }

func (f Firewall) Read(ctx context.Context) Reading {
	out, err := runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive",
		"-Command", "Get-NetFirewallProfile | Select-Object Name,Enabled | ConvertTo-Json -Compress")
	if err != nil {
		return Fail(f.Name(), err)
	}
	p := FirewallPayload{AllEnabled: true,
		Note: "report only: the ghost never adds or removes a firewall rule"}
	var raw []struct {
		Name    string `json:"Name"`
		Enabled any    `json:"Enabled"`
	}
	trimmed := strings.TrimSpace(out)
	if strings.HasPrefix(trimmed, "{") {
		trimmed = "[" + trimmed + "]" // a single profile serialises unwrapped
	}
	if err := json.Unmarshal([]byte(trimmed), &raw); err != nil {
		return Fail(f.Name(), err)
	}
	for _, r := range raw {
		on := truthy(r.Enabled)
		p.Profiles = append(p.Profiles, FirewallProfile{Name: r.Name, Enabled: on})
		if !on {
			p.AllEnabled = false
		}
	}
	sev, interesting := p.Classify()
	return ok(f.Name(), p, sev, interesting)
}

// truthy copes with PowerShell serialising Enabled as 1/0, "True"/"False", or
// a bool depending on version. Guessing wrong here would report the firewall
// off when it is on, which is exactly the kind of confident falsehood the whole
// design is built to avoid.
func truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t == 1
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		return s == "true" || s == "1" || s == "enabled"
	}
	return false
}

// A disabled firewall profile is a genuine finding, and one of very few places
// this sprint justifies a warning.
func (p FirewallPayload) Classify() (string, bool) {
	if !p.AllEnabled {
		return "warning", true
	}
	return "info", false
}

// ---------------------------------------------------------------- defender

type DefenderPayload struct {
	RealTimeEnabled  bool   `json:"realtime_protection_enabled"`
	SignatureAgeDays int    `json:"signature_age_days"`
	LastQuickScan    string `json:"last_quick_scan,omitempty"`
	LastFullScan     string `json:"last_full_scan,omitempty"`
	Note             string `json:"note,omitempty"`
}

type Defender struct{}

func (Defender) Name() string { return "defender" }
func (Defender) Tier() Tier   { return Tier1 }

func (d Defender) Read(ctx context.Context) Reading {
	out, err := runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive",
		"-Command", "Get-MpComputerStatus | Select-Object RealTimeProtectionEnabled,AntivirusSignatureAge,QuickScanEndTime,FullScanEndTime | ConvertTo-Json -Compress")
	if err != nil {
		return Fail(d.Name(), err)
	}
	var raw struct {
		RealTimeProtectionEnabled any    `json:"RealTimeProtectionEnabled"`
		AntivirusSignatureAge     any    `json:"AntivirusSignatureAge"`
		QuickScanEndTime          string `json:"QuickScanEndTime"`
		FullScanEndTime           string `json:"FullScanEndTime"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &raw); err != nil {
		return Fail(d.Name(), err)
	}
	p := DefenderPayload{
		RealTimeEnabled: truthy(raw.RealTimeProtectionEnabled),
		LastQuickScan:   raw.QuickScanEndTime,
		LastFullScan:    raw.FullScanEndTime,
		Note:            "read-only status; the ghost never starts a scan or changes a setting",
	}
	if f, ok := raw.AntivirusSignatureAge.(float64); ok {
		p.SignatureAgeDays = int(f)
	}
	sev, interesting := p.Classify()
	return ok(d.Name(), p, sev, interesting)
}

func (p DefenderPayload) Classify() (string, bool) {
	if !p.RealTimeEnabled {
		return "critical", true
	}
	if p.SignatureAgeDays >= 7 {
		return "warning", true
	}
	return "info", false
}
