package sensor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LabDrift compares compose file mtimes against container creation times:
// "you edited the stack definition but never recreated the containers".
//
// Constructed rather than registered by init(), because it needs to be told
// where the lab lives. The path is an operator trace (it contains a username),
// so it comes from gitignored config, never from a constant in this file.
type LabDrift struct {
	LabDir string
}

type DriftItem struct {
	// File is reported as a BASENAME only. The full path contains the
	// operator's username and this repo is public (CONTRIBUTING.md safety rule #6);
	// the basename is what identifies the stack anyway.
	File        string `json:"file"`
	ModifiedAgo string `json:"modified_ago"`
	Forbidden   bool   `json:"forbidden,omitempty"`
	Why         string `json:"why,omitempty"`
}

type LabDriftPayload struct {
	Checked   int         `json:"compose_files_checked"`
	Recent    []DriftItem `json:"recently_modified"`
	Available bool        `json:"lab_dir_present"`
	Note      string      `json:"note,omitempty"`
}

func (LabDrift) Name() string { return "lab_drift" }
func (LabDrift) Tier() Tier   { return Tier1 }

func (l LabDrift) Read(ctx context.Context) Reading {
	if l.LabDir == "" {
		return ok(l.Name(), LabDriftPayload{
			Available: false,
			Note:      "no lab_dir configured; set it in config.local.json",
		}, "info", false)
	}
	entries, err := os.ReadDir(l.LabDir)
	if err != nil {
		return ok(l.Name(), LabDriftPayload{
			Available: false,
			Note:      "lab directory not readable: " + err.Error(),
		}, "info", false)
	}
	p := LabDriftPayload{Available: true,
		Note: "compares compose file mtime against now; a recently edited " +
			"stack may not match what is actually running"}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !isCompose(name) {
			continue
		}
		p.Checked++
		fi, err := e.Info()
		if err != nil {
			continue
		}
		age := time.Since(fi.ModTime())
		if age > 7*24*time.Hour {
			continue // settled; not drift
		}
		item := DriftItem{
			File:        name,
			ModifiedAgo: shortDur(age),
		}
		// A forbidden stack's compose file is NOT read, only noted as present.
		// Counting is the entire permitted interaction.
		if why, bad := Forbidden(strings.TrimSuffix(name, filepath.Ext(name))); bad {
			item.Forbidden, item.Why = true, why
		}
		p.Recent = append(p.Recent, item)
	}
	return ok(l.Name(), p, "info", len(p.Recent) > 0)
}

func isCompose(name string) bool {
	n := strings.ToLower(name)
	if !strings.HasSuffix(n, ".yml") && !strings.HasSuffix(n, ".yaml") {
		return false
	}
	return true
}

func shortDur(d time.Duration) string {
	switch {
	case d < time.Hour:
		return itoa(int(d.Minutes())) + " minutes"
	case d < 48*time.Hour:
		return itoa(int(d.Hours())) + " hours"
	default:
		return itoa(int(d.Hours()/24)) + " days"
	}
}
