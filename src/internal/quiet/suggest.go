package quiet

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Suggest proposes home-lab additions from what the machine already does.
//
// TWO INPUTS, both of which change on their own:
//
//   - The PROCESS LIST says what the operator actually runs. Installed-but-
//     never-launched software is noise; a process seen repeatedly is a real
//     signal about how the machine is used.
//   - BROWSING NOVELTY says what they have been reading about lately. Hosts
//     new in the last week, measured against the months before, are the one
//     genuinely fresh input on this machine.
//
// WHY BOTH. Either alone misleads. Process list only tells you the present and
// suggests more of what you have. History only tells you curiosity, which
// includes everything read once and dismissed. The INTERSECTION is the useful
// case: reading about a thing AND already running the thing it plugs into.
//
// WHY THE CATALOGUE IS DATA, NOT A MODEL CALL. A 2B model asked "what should I
// self-host" will produce a plausible list drawn from its weights, unanchored
// to this machine, and it will produce roughly the same list every time -- the
// toilet-bowl problem restated. The catalogue is a fixed set of candidates
// with explicit preconditions; Go decides which preconditions hold, and the
// model's only job is to write the sentence. Judgement in Go, prose in the
// model, which is the division that holds everywhere else in this program.
type Suggest struct {
	Catalogue []Candidate
	// Seen is the process-name set observed on this machine, lowercased.
	Seen map[string]int
	// NewHosts is the novelty signal from the browser sensor.
	NewHosts []string
	// AlreadySuggested suppresses repeats. Suggesting the same thing weekly is
	// nagging, which is the failure mode that gets a tool muted.
	AlreadySuggested map[string]time.Time
	// Cooldown is how long a declined or already-made suggestion stays quiet.
	Cooldown time.Duration
	Enabled  bool
}

// Candidate is one thing the operator might add.
//
// Preconditions are expressed as data so they can be tested without running
// the suggester, and so that a wrong suggestion is traceable to a wrong
// precondition rather than to a model's mood.
type Candidate struct {
	ID   string `json:"id"`
	What string `json:"what"`
	// NeedsProcess is satisfied if ANY of these process names was seen. Empty
	// means no process precondition.
	NeedsProcess []string `json:"needs_process,omitempty"`
	// NeedsInterest is satisfied if any of these host substrings appears among
	// the newly-visited hosts. Empty means no interest precondition.
	NeedsInterest []string `json:"needs_interest,omitempty"`
	// Because is the operator-facing justification, and must reference the
	// machine rather than the idea: "you run X" beats "X is popular".
	Because string `json:"because"`
	// Cost is a plain-language note on what it would take. A suggestion
	// without a cost is a wish.
	Cost string `json:"cost"`
}

func (Suggest) Name() string { return "lab_suggestion" }

func (s Suggest) Wakes() string {
	return "newly-visited hosts in browsing history, or a process not seen before"
}

func (s Suggest) Fresh(ctx context.Context) (bool, string, error) {
	if !s.Enabled {
		return false, "disabled in config", nil
	}
	if len(s.NewHosts) == 0 {
		return false, "no newly-visited hosts since the baseline", nil
	}
	ready := 0
	for _, c := range s.Catalogue {
		if s.eligible(c) {
			ready++
		}
	}
	if ready == 0 {
		return false, fmt.Sprintf("%d new hosts but no candidate's preconditions hold",
			len(s.NewHosts)), nil
	}
	return true, fmt.Sprintf("%d new hosts, %d candidates eligible",
		len(s.NewHosts), ready), nil
}

// eligible applies the preconditions.
//
// A candidate with BOTH kinds of precondition needs both, deliberately. The
// whole point of combining the two signals is that their intersection is
// narrow; an OR would make every candidate eligible the moment any new host
// appeared, which is how a suggestion engine becomes a spam engine.
func (s Suggest) eligible(c Candidate) bool {
	if cd := s.Cooldown; cd > 0 {
		if when, ok := s.AlreadySuggested[c.ID]; ok && time.Since(when) < cd {
			return false
		}
	}
	if len(c.NeedsProcess) > 0 {
		hit := false
		for _, p := range c.NeedsProcess {
			if s.Seen[strings.ToLower(p)] > 0 {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	if len(c.NeedsInterest) > 0 {
		hit := false
		for _, want := range c.NeedsInterest {
			for _, h := range s.NewHosts {
				if strings.Contains(strings.ToLower(h), strings.ToLower(want)) {
					hit = true
					break
				}
			}
			if hit {
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

func (s Suggest) Run(ctx context.Context) (Result, error) {
	started := time.Now()
	res := Result{Job: s.Name()}
	var hits []Candidate
	for _, c := range s.Catalogue {
		if s.eligible(c) {
			hits = append(hits, c)
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].ID < hits[j].ID })

	// AT MOST TWO. The constraint is the reader, not the compute: two
	// suggestions get considered, six get skimmed, and skimming wastes the
	// work rather than saving it.
	if len(hits) > 2 {
		hits = hits[:2]
	}
	for _, c := range hits {
		res.Notes = append(res.Notes, fmt.Sprintf("%s -- %s (%s)", c.What, c.Because, c.Cost))
	}
	if len(hits) == 0 {
		res.Why = "no candidate's preconditions hold against what this machine runs"
	} else {
		res.Why = fmt.Sprintf(
			"drawn from %d newly-visited hosts and %d distinct processes seen; each "+
				"suggestion required a precondition about THIS machine to hold, not "+
				"merely that the thing is popular",
			len(s.NewHosts), len(s.Seen))
	}
	res.Ran = time.Since(started)
	return res, nil
}

// All returns the registered job types for the declaration test.
//
// Constructed empty: the test checks that each job can describe what wakes it,
// which is a property of the type rather than of a configured instance.
func All() []Job {
	return []Job{Inbox{}, Suggest{}}
}
