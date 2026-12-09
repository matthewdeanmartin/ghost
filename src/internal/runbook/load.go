package runbook

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
)

//go:embed runbook.json
var builtin []byte

type file struct {
	Entries []Entry `json:"entries"`
}

// Load reads the runbook. A path may override the built-in one, so the operator
// can edit rules without rebuilding -- but the ACTION ALLOWLIST is compiled in
// and an edited file cannot grant a new power (see actions.go).
func Load(path string) (*Book, error) {
	raw := builtin
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("runbook: %w", err)
		}
		if err == nil {
			raw = b
		}
	}
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("runbook: %w", err)
	}
	b := &Book{entries: map[string][]Entry{}}
	for _, e := range f.Entries {
		b.entries[e.Sensor] = append(b.entries[e.Sensor], e)
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	return b, nil
}

// StanceFor maps a Go-computed severity to a stance.
//
// This is the whole "do not ask the bot whether 50% is bad" idea in four lines.
// By the time the model is involved, the question has already been answered.
//
// Note that `critical` becomes StanceEscalate, not StanceAct: the ghost's
// repertoire is deliberately small, and the right response to a genuine
// emergency is to tell the human, not to improvise.
func StanceFor(severity string, interesting bool) Stance {
	switch severity {
	case "critical":
		return StanceEscalate
	case "warning":
		return StanceAct
	default:
		if interesting {
			return StanceNotice
		}
		return StanceCalm
	}
}
