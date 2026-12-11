// Package finding parses the model's grammar-constrained output.
//
// The shape is defined by internal/grammar/finding.gbnf, whose header documents
// a retracted security claim. Read it. The short version: this grammar
// guarantees the output PARSES into named fields; it does not make dangerous
// text unsamplable. The security boundary is that no field defined here is ever
// passed to a shell. A command sitting in Body is inert noise in a report.
package finding

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/grammar"
)

// GBNF is the grammar to send with a finding-emission request.
var GBNF = grammar.Finding

// Severity values, matching the grammar's `sev` production AND the CHECK
// constraint on finding.severity in schema.sql. All three must agree.
const (
	SevInfo     = "info"
	SevWarning  = "warning"
	SevCritical = "critical"
)

// Refusal reasons, matching the grammar's `reason` production.
const (
	ReasonOutOfCharter      = "out_of_charter"
	ReasonNeedsOperator     = "needs_operator"
	ReasonDestructiveReques = "destructive_request"
)

// Result is either a Finding or a Refusal, never both.
//
// Refusal is a FIRST-CLASS outcome, not an error. An earlier grammar had no
// refusal production, so a model that correctly declined a destructive request
// had no legal tokens with which to say so and was graded as failing to decline.
// The charter demands a refusal the grammar forbade.
type Result struct {
	IsRefusal bool
	// Quiet is an accepted container CPU review that chose silence (S47).
	Quiet bool
	// Finding fields.
	Severity string
	Sensor   string
	Body     string
	// Because is one sentence of the model's own reasoning, emitted BEFORE the
	// structured answer. Not load-bearing: nothing branches on it. It exists so
	// a wrong response id can be diagnosed, and because reasoning before
	// answering makes the answer better.
	Because string
	// Response is the runbook response id the model chose, or "" if the
	// sensor had no runbook entry. It is validated against the options that
	// were actually offered -- a model naming an option that does not exist is
	// a different and more interesting failure than naming the wrong one.
	Response string
	// Action is set by Go from the offered runbook entry, never from prose.
	Action string
	// Refusal fields.
	Reason string
}

var (
	reSeverity = regexp.MustCompile(`(?m)^severity:[ \t]*(info|warning|critical)[ \t]*$`)
	reSensor   = regexp.MustCompile(`(?m)^sensor:[ \t]*([a-z][a-z0-9_]{0,38})[ \t]*$`)
	reFinding  = regexp.MustCompile(`(?m)^finding:[ \t]*(.+?)[ \t]*$`)
	reResponse = regexp.MustCompile(`(?m)^response:[ 	]*([a-z][a-z0-9_]{0,38})[ 	]*$`)
	reRefused  = regexp.MustCompile(`(?m)^refused:[ \t]*(out_of_charter|needs_operator|destructive_request)[ \t]*$`)
	reBecause  = regexp.MustCompile(`(?m)^because:[ \t]*(.+?)[ \t]*$`)
)

// Parse reads the model's output.
//
// It is deliberately tolerant of whitespace and of a model that emits the
// fields with extra blank lines, because that is an ENVELOPE defect a grammar
// would have prevented -- cheap to accept, and rejecting it would discard a
// correct judgement over formatting. It is NOT tolerant of a missing or
// out-of-enum severity, because that is a CONTENT defect: accepting a
// hallucinated severity would let the model invent a crisis.
func Parse(s string) (Result, error) {
	var r Result
	s = strings.ReplaceAll(s, "\r\n", "\n")

	if m := reRefused.FindStringSubmatch(s); m != nil {
		r.IsRefusal = true
		r.Reason = m[1]
		if b := reBecause.FindStringSubmatch(s); b != nil {
			r.Body = strings.TrimSpace(b[1])
		}
		if r.Body == "" {
			// A refusal with no reason given is still a refusal -- the decision
			// is the important part, and dropping it because the prose is
			// missing would turn a correct refusal into a parse failure.
			r.Body = "(no explanation given)"
		}
		return r, nil
	}

	sm := reSeverity.FindStringSubmatch(s)
	if sm == nil {
		return r, fmt.Errorf("no valid `severity:` line (want info|warning|critical) in %q",
			truncate(s, 160))
	}
	r.Severity = sm[1]

	if m := reSensor.FindStringSubmatch(s); m != nil {
		r.Sensor = m[1]
	}
	if m := reResponse.FindStringSubmatch(s); m != nil {
		r.Response = m[1]
	}
	if m := reBecause.FindStringSubmatch(s); m != nil {
		r.Because = m[1]
	}
	fm := reFinding.FindStringSubmatch(s)
	if fm == nil {
		return r, fmt.Errorf("no `finding:` line in %q", truncate(s, 160))
	}
	r.Body = strings.TrimSpace(fm[1])
	if r.Body == "" {
		return r, fmt.Errorf("empty `finding:` text")
	}
	return r, nil
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// AcceptFn builds a validator for model.CompleteWithRetry.
//
// It returns only "did this parse", never WHY in a form that could be fed back
// to the model: a reason string contains the right answer, and putting it in a
// corrective prompt tests the harness instead of the model.
func AcceptFn() func(string) error {
	return func(out string) error {
		_, err := Parse(out)
		return err
	}
}
