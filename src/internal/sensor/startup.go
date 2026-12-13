package sensor

import (
	"strings"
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

func (p StartupPayload) Classify() (string, bool) { return "info", false }
