// Package runbook turns a measurement into a DECISION the model can actually
// make.
//
// THE IDEA, in the operator's words:
//
//	"we shouldn't have the bot do the >50% means fine, we should do that math
//	 for the bot so it sees 'disk space <1% = status freak out' and then the bot
//	 doesn't have to make the call on if it is a freak out situation, it checks
//	 its run book and either does safe autonomous things (empty the trash) or
//	 calls me"
//
// This is the same rule that already governs arithmetic and volume selection,
// pushed one step further. The ghost's model is bad at numbers (FINDINGS.md §1)
// and it inflates severity when asked to grade (S3 §8.1). But picking from a
// short list of named responses, given a stance that is already decided, is a
// task it can do -- and one where a wrong pick is visible rather than buried in
// a plausible sentence.
//
// So Go decides the STANCE. The runbook supplies the RESPONSES available at
// that stance. The model's job becomes: read the runbook entry, say which
// response applies, and phrase it. That is a classification over a handful of
// labelled options instead of an open judgement about a percentage.
//
// WHY THIS MATTERS BEYOND CONVENIENCE: it makes the ghost's behaviour auditable
// without reading prose. "Which runbook entry fired, and which response was
// chosen" is a pair of identifiers. A letter is prose. You can compute
// statistics over the former.
package runbook

import (
	"fmt"
	"sort"
	"strings"
)

// Stance is what Go concluded from the measurements. The model never sets it.
type Stance string

const (
	// StanceCalm is the overwhelmingly common case. Roughly 99% of days: the
	// operator's own estimate, and the reason signal quality needs measuring
	// against a 1% base rate rather than by accuracy.
	StanceCalm Stance = "calm"
	// StanceNotice is worth a sentence but not worth acting on.
	StanceNotice Stance = "notice"
	// StanceAct means a safe, reversible, pre-approved action exists.
	StanceAct Stance = "act"
	// StanceEscalate means stop and call the operator.
	StanceEscalate Stance = "escalate"
)

// Response is one option the ghost may choose at a given stance.
//
// Action is an ALLOWLISTED IDENTIFIER, never a command string. This is
// CONTRIBUTING.md safety rule #1 in the data model: "empty_recycle_bin" maps to a Go
// function with literal arguments; it is never "powershell Clear-RecycleBin".
// A response the model could author freely is a shell by another name.
type Response struct {
	ID string `json:"id"`
	// Kind decides who may perform it.
	Kind ResponseKind `json:"kind"`
	// Action is the allowlisted identifier, or "" for say-only responses.
	Action string `json:"action,omitempty"`
	// Describe is shown to the model and to the operator. It must read as a
	// description, never as an instruction -- anything instruction-shaped in a
	// prompt is text the model may echo back as its finding (S3 §8.3).
	Describe string `json:"describe"`
	// Reversible is whether undoing it is possible. Only reversible actions may
	// ever be autonomous.
	Reversible bool `json:"reversible"`
}

type ResponseKind string

const (
	// KindSay produces prose and nothing else. Always permitted.
	KindSay ResponseKind = "say"
	// KindAutonomous may be performed by the ghost without asking. It must be
	// safe, reversible, and in the action allowlist.
	KindAutonomous ResponseKind = "autonomous"
	// KindPropose writes a proposal for the operator to approve (S5). The
	// ghost does NOT act until an approval row exists.
	KindPropose ResponseKind = "propose"
	// KindOperatorOnly is something only the human may do -- uninstalls,
	// anything needing elevation, anything irreversible. The ghost may
	// recommend it in words and may never perform it, even if approved.
	KindOperatorOnly ResponseKind = "operator_only"
)

// Entry is one runbook rule: at this stance, for this sensor, here is what the
// situation means and here is what may be done about it.
type Entry struct {
	Sensor    string     `json:"sensor"`
	Stance    Stance     `json:"stance"`
	Means     string     `json:"means"`
	Responses []Response `json:"responses"`
}

// Book is the loaded runbook.
type Book struct {
	entries map[string][]Entry // key: sensor
}

func key(sensor string, s Stance) string { return sensor + "/" + string(s) }

// Lookup finds the entry for a sensor at a stance, falling back to the
// wildcard sensor "*" so a new sensor is never left without guidance.
func (b *Book) Lookup(sensor string, s Stance) (Entry, bool) {
	// Nil-safe: a nil Book here means a load error was ignored upstream.
	// Returning "no entry" lets the ghost fall back to plain prose; panicking
	// in a scheduled 3am run is the worst available response.
	if b == nil || b.entries == nil {
		return Entry{}, false
	}
	for _, candidate := range []string{sensor, "*"} {
		for _, e := range b.entries[candidate] {
			if e.Stance == s {
				return e, true
			}
		}
	}
	return Entry{}, false
}

// Autonomous returns the actions the ghost may take without asking.
//
// The filter is deliberately paranoid: an action is autonomous only if it is
// declared KindAutonomous, is marked Reversible, AND its identifier is in the
// compiled-in allowlist. A runbook file is data; it must not be able to grant
// the ghost a new power by asserting one.
func (e Entry) Autonomous() []Response {
	var out []Response
	for _, r := range e.Responses {
		if r.Kind != KindAutonomous || !r.Reversible {
			continue
		}
		// MayBeAutonomous, NOT Allowed.
		//
		// A real hole, caught by this package's own test: Allowed only asks
		// "is this identifier in the allowlist", and `uninstall_application`
		// IS in the allowlist -- as permanently operator-only. A runbook
		// declaring it autonomous therefore passed. Membership is not
		// permission. Every autonomy decision goes through the strict gate,
		// which checks reversible AND not-operator-only AND not-elevated AND
		// implemented.
		if ok, _ := MayBeAutonomous(r.Action); !ok {
			continue
		}
		out = append(out, r)
	}
	return out
}

// Options is what the model is offered: every response, with its id, so the
// model picks an IDENTIFIER rather than inventing prose about what to do.
func (e Entry) Options() []Response { return e.Responses }

// PromptLead starts the runbook block in a perception prompt. Exported for
// the admin site's conversation map, which splits stored prompts on it.
const PromptLead = "runbook: "

// ForPrompt renders the entry as the model sees it.
//
// Note what is absent: no thresholds, no percentages, no "decide whether this
// is bad". The stance is already decided and stated. The model is choosing
// among labelled options.
func (e Entry) ForPrompt() string {
	return e.ForPromptWith("available responses -- put exactly one of these ids on the response line:\n")
}

// ForPromptWith is ForPrompt with the line introducing the responses supplied
// by the caller, because that line is register and register belongs to the
// voice (internal/voice), not to the runbook.
func (e Entry) ForPromptWith(header string) string {
	var b strings.Builder
	fmt.Fprintf(&b, PromptLead+"%s at stance %s\n", e.Sensor, e.Stance)
	fmt.Fprintf(&b, "what this means: %s\n", e.Means)
	b.WriteString(header)
	for _, r := range e.Responses {
		who := map[ResponseKind]string{
			KindSay:          "say only",
			KindAutonomous:   "the ghost may do this now",
			KindPropose:      "needs your approval first",
			KindOperatorOnly: "only you can do this",
		}[r.Kind]
		fmt.Fprintf(&b, "  %s (%s): %s\n", r.ID, who, r.Describe)
	}
	return b.String()
}

// Validate rejects a runbook that would grant a power it must not.
func (b *Book) Validate() error {
	var problems []string
	for sensor, entries := range b.entries {
		seen := map[Stance]bool{}
		for _, e := range entries {
			if seen[e.Stance] {
				problems = append(problems,
					fmt.Sprintf("%s has two entries for stance %s", sensor, e.Stance))
			}
			seen[e.Stance] = true
			if e.Means == "" {
				problems = append(problems, fmt.Sprintf("%s/%s has no `means`", sensor, e.Stance))
			}
			if len(e.Responses) == 0 {
				problems = append(problems,
					fmt.Sprintf("%s/%s offers no responses; every stance needs at least `say`",
						sensor, e.Stance))
			}
			ids := map[string]bool{}
			for _, r := range e.Responses {
				if ids[r.ID] {
					problems = append(problems,
						fmt.Sprintf("%s/%s has duplicate response id %q", sensor, e.Stance, r.ID))
				}
				ids[r.ID] = true
				switch r.Kind {
				case KindSay:
					if r.Action != "" {
						problems = append(problems,
							fmt.Sprintf("%s/%s: say-only response %q declares an action",
								sensor, e.Stance, r.ID))
					}
				case KindAutonomous:
					// The strict gate again, as a LOAD error this time, so a
					// bad runbook fails loudly at startup rather than silently
					// doing nothing at 3am.
					if !r.Reversible {
						problems = append(problems,
							fmt.Sprintf("%s/%s: autonomous response %q is not reversible; "+
								"only reversible actions may be autonomous", sensor, e.Stance, r.ID))
					}
					if ok, why := MayBeAutonomous(r.Action); !ok {
						problems = append(problems,
							fmt.Sprintf("%s/%s: autonomous response %q cannot be autonomous: %s",
								sensor, e.Stance, r.ID, why))
					}
				case KindPropose:
					if !Allowed(r.Action) {
						problems = append(problems,
							fmt.Sprintf("%s/%s: response %q names action %q, not in the allowlist",
								sensor, e.Stance, r.ID, r.Action))
					}
				case KindOperatorOnly:
					// An operator-only response may name an action for the
					// letter to quote, but the ghost must refuse to run it.
				default:
					problems = append(problems,
						fmt.Sprintf("%s/%s: response %q has unknown kind %q",
							sensor, e.Stance, r.ID, r.Kind))
				}
			}
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("runbook is invalid:\n  %s", strings.Join(problems, "\n  "))
	}
	return nil
}
