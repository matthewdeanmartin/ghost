package sensor

import (
	"context"
	"golang.org/x/sys/windows/registry"
)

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
