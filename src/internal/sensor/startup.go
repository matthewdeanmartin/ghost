//go:build windows

package sensor

import (
	"context"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func init() { Register(Startup{}) }

// neverFlag are autoruns the operator has PERMANENTLY exempted, with the
// reason. These are not bugs and not candidates for cleanup.
//
// DO NOT "FIX" THIS LIST. Each entry is a decision the operator already made:
//
//	SynTPEnh -- the touchpad helper. The operator uses gestures, and disabling
//	            it removes them. Asked for explicitly.
//
// A future reader who sees a touchpad daemon in an autoruns report and helpfully
// recommends removing it would be undoing a stated preference, so the exemption
// lives in code with the reason attached rather than in someone's memory.
var neverFlag = map[string]string{
	"syntpenh":   "the operator uses touchpad gestures; disabling this removes them",
	"syntpstart": "same touchpad stack as SynTPEnh",
}

// NeverFlag reports whether an autorun is permanently exempt, and why.
func NeverFlag(name string) (string, bool) {
	base := strings.ToLower(strings.TrimSuffix(name, ".exe"))
	why, ok := neverFlag[base]
	return why, ok
}

type AutoRun struct {
	Name      string `json:"name"`
	Source    string `json:"source"`  // which key or folder
	Command   string `json:"command"` // DATA. never executed.
	Exempt    bool   `json:"exempt,omitempty"`
	ExemptWhy string `json:"exempt_why,omitempty"`
}

type StartupPayload struct {
	Items  []AutoRun `json:"items"`
	Count  int       `json:"count"`
	Exempt int       `json:"exempt_count"`
}

type Startup struct{}

func (Startup) Name() string { return "startup_items" }
func (Startup) Tier() Tier   { return Tier2 }

func (s Startup) Read(ctx context.Context) Reading {
	p := StartupPayload{}
	type loc struct {
		root  registry.Key
		path  string
		label string
	}
	for _, l := range []loc{
		{registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, "HKCU Run"},
		{registry.LOCAL_MACHINE, `Software\Microsoft\Windows\CurrentVersion\Run`, "HKLM Run"},
		{registry.LOCAL_MACHINE, `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`, "HKLM Run (32-bit)"},
	} {
		k, err := registry.OpenKey(l.root, l.path, registry.QUERY_VALUE)
		if err != nil {
			continue // not present, or not readable unelevated: not an error
		}
		names, err := k.ReadValueNames(0)
		if err != nil {
			k.Close()
			continue
		}
		for _, n := range names {
			cmd, _, _ := k.GetStringValue(n)
			a := AutoRun{Name: n, Source: l.label, Command: cmd}
			if why, ok := NeverFlag(n); ok {
				a.Exempt, a.ExemptWhy = true, why
				p.Exempt++
			}
			p.Items = append(p.Items, a)
		}
		k.Close()
	}
	p.Count = len(p.Items)
	sev, interesting := p.Classify()
	return ok(s.Name(), p, sev, interesting)
}

// Classify: an autoruns inventory is context, not an alert. A ghost that
// reports "you have 14 startup items" as a warning every six hours is noise.
func (p StartupPayload) Classify() (string, bool) { return "info", false }
