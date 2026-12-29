// Package expert is the ghost's rule base (S18): old-school AI.
//
// THE DIVISION OF LABOUR. Sensors perceive: they measure and reduce, in Go,
// and have no opinions beyond a threshold. Rules conclude: each one is a
// piece of an expert's knowledge about this kind of machine, written down as
// a Go function that reads ALL of a run's perceptions together. The model is
// left with what the rules cannot settle.
//
// Before this, every interesting reading was handed to a 2B model alone,
// with a charter and nothing else: a zombie, with a task and no context,
// applying the if/then/else that Go had already applied. "C: is below 15%"
// became a model call that could only restate the threshold. A rule can say
// what the threshold cannot: how fast it is filling, where the space is,
// what Docker could give back, and whether the pagefile is to blame.
//
// WHY GO AND NOT A RULE LANGUAGE. Rule languages (OPS5, CLIPS, Drools) were
// sold as a way for domain experts to write rules without programmers. The
// experts did not write them; programmers did, in a weaker language with
// worse tools. What was worth keeping is the explanation: every conclusion
// can say which facts it rests on. Here a rule returns its facts with its
// conclusion, and the letter and the record carry them. At tens of rules,
// matching speed (Rete) is irrelevant.
//
// THE RULES ARE WRITTEN BY CLAUDE, AS THE EXPERT, and each has a test that
// shows it firing and a test that shows it holding back.
package expert

import (
	"fmt"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// Limits are the operator's thresholds, from config.
type Limits struct {
	DiskWarnFreeGB float64
	DiskCritFreeGB float64
	DiskFillDays   float64
	DiskJumpGB     float64
}

// Facts is everything one run perceived. Failed readings are absent: a rule
// never reasons from a measurement that was not taken.
type Facts struct {
	readings map[string]sensor.Reading
	failed   []string // sensors that could not be read this run
	Limits   Limits
}

func NewFacts(rs []sensor.Reading, l Limits) Facts {
	f := Facts{readings: map[string]sensor.Reading{}, Limits: l}
	for _, r := range rs {
		if r.OK {
			f.readings[r.Sensor] = r
		} else {
			f.failed = append(f.failed, r.Sensor)
		}
	}
	return f
}

// get returns a sensor's payload as its type, if that sensor was read.
func get[T any](f Facts, name string) (T, bool) {
	var zero T
	r, ok := f.readings[name]
	if !ok {
		return zero, false
	}
	p, ok := r.Payload.(T)
	return p, ok
}

func (f Facts) interesting(name string) bool { return f.readings[name].Interesting }
func (f Facts) floor(name string) string     { return f.readings[name].Severity }

// Conclusion is a rule's verdict on one sensor's reading.
type Conclusion struct {
	Rule     string // which rule; filled in by Settle
	Sensor   string // the reading it speaks for; filled in by Settle
	Severity string
	// Says is Go's text for the operator. Empty when Quiet.
	Says string
	// Because lists the facts the conclusion rests on, one per item, each
	// starting with the sensor it came from: the explanation trace.
	Because []string
	// Response is a runbook response id, or "".
	Response string
	// Quiet means settled with nothing to say: already said elsewhere, or
	// explained away by another fact.
	Quiet bool
}

// Sources are the sensors the conclusion read, in the order first used.
func (c Conclusion) Sources() []string {
	var out []string
	seen := map[string]bool{}
	for _, b := range c.Because {
		s, _, _ := strings.Cut(b, ":")
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// Rule is one piece of expertise. It speaks for exactly one sensor, and may
// read any of them.
type Rule struct {
	ID     string
	Speaks string
	// Knows is the expertise, in a sentence: what an SRE who knows this
	// machine would know.
	Knows  string
	Decide func(Facts) (Conclusion, bool)
}

// Settle runs every rule. For each sensor the first rule that fires, in
// Rules order, settles it; sensors no rule settled are left for the model.
func Settle(f Facts) map[string]Conclusion {
	out := map[string]Conclusion{}
	for _, r := range Rules {
		if _, done := out[r.Speaks]; done {
			continue
		}
		if _, read := f.readings[r.Speaks]; !read {
			continue
		}
		c, fired := r.Decide(f)
		if !fired {
			continue
		}
		c.Rule, c.Sensor = r.ID, r.Speaks
		if c.Severity == "" {
			c.Severity = f.floor(r.Speaks)
		}
		if c.Severity == "" {
			c.Severity = "info"
		}
		out[r.Speaks] = c
	}
	// A house reading brings its own conclusion, reached from that reading alone.
	for name, r := range f.readings {
		g, ok := r.Payload.(sensor.Graded)
		if _, done := out[name]; ok && !done && g.Says != "" {
			out[name] = Conclusion{Rule: name + ".own", Sensor: name, Severity: g.Severity, Response: "describe_only", Says: g.Says, Because: []string{name + ": " + g.Line}}
		}
	}
	return out
}

func gb(x float64) string {
	if x >= 10 {
		return fmt.Sprintf("%.0f GB", x)
	}
	return fmt.Sprintf("%.1f GB", x)
}

func days(h float64) string {
	if h < 48 {
		return fmt.Sprintf("%.0f hours", h)
	}
	return fmt.Sprintf("%.1f days", h/24)
}

// list joins up to n names, then "and k more".
func list(names []string, n int) string {
	if len(names) <= n {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:n], ", ") + fmt.Sprintf(", and %d more", len(names)-n)
}
