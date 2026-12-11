// Package inventory compares the running membership of explicitly managed Compose projects.
package inventory

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/grammar"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

const Immich = "immich"
const Books = "ghost-books"

type Snapshot struct {
	Project  string         `json:"project"`
	Expected map[string]int `json:"expected"`
	Running  map[string]int `json:"running"`
	Unknown  string         `json:"unknown,omitempty"`
}

func (p Snapshot) Known() bool { return p.Unknown == "" && p.Expected != nil && p.Running != nil }

func (p Snapshot) MissingReplicas() []string {
	var names []string
	for service, want := range p.Expected {
		if p.Running[service] < want {
			names = append(names, service)
		}
	}
	sort.Strings(names)
	return names
}

// Differences is a stable, human-readable key. The service names were validated
// as Compose identifiers by the collector. Healthy unrelated services do not refresh an issue.
func (p Snapshot) Differences() string {
	var rows []string
	counts := map[string]int{}
	for k := range p.Running {
		counts[k] = p.Expected[k]
	}
	for k, n := range p.Expected {
		counts[k] = n
	}
	for k, n := range counts {
		if p.Running[k] != n {
			rows = append(rows, fmt.Sprintf("%s: expected %d, running %d", k, n, p.Running[k]))
		}
	}
	sort.Strings(rows)
	return strings.Join(rows, "; ")
}

type State struct {
	Difference   string
	Endpoint     string
	Previous     string
	Event        string
	Revision     int
	Reviewed     bool
	LastDecision string
}

// Advance keeps an open issue across failed observations. CPU, mtimes and elapsed
// time cannot close it. A newly observed change in service availability can merit another look.
func Advance(old State, p Snapshot, endpoint string) State {
	if !p.Known() {
		return old
	}
	diff := p.Differences()
	if diff == old.Difference && (diff == "" || endpoint == "unmeasured" || endpoint == old.Endpoint) {
		return old
	}
	next := State{Revision: old.Revision + 1, Difference: diff, Endpoint: endpoint, Previous: old.Difference, LastDecision: old.LastDecision}
	switch {
	case diff == "":
		next.Event = "recovered"
	case old.Difference == "":
		next.Event = "opened"
	default:
		next.Event = "changed"
	}
	return next
}

type Review struct {
	Snapshot Snapshot
	State    State
	Endpoint string
	Repair   string // set by Go from the project and current recovery prerequisites
}

func (r Review) Messages(person string) []model.Message {
	p, s := r.Snapshot, r.State
	var b strings.Builder
	fmt.Fprintf(&b, "Managed Compose project: %s\nInventory issue: %s\n", p.Project, s.Event)
	if s.Previous != "" {
		fmt.Fprintf(&b, "Previously: %s\n", s.Previous)
	}
	if s.Difference == "" {
		b.WriteString("Now: all declared replica counts match.\n")
	} else {
		fmt.Fprintf(&b, "Now: %s\n", s.Difference)
	}
	fmt.Fprintf(&b, "Service endpoint: %s\n", r.Endpoint)
	if s.LastDecision != "" {
		fmt.Fprintf(&b, "Previous review chose: %s\n", s.LastDecision)
	}
	fmt.Fprintf(&b, "What does this mean for someone using the service? You can keep your assessment with this waking or send it to %s.", person)
	if r.Repair != "" {
		b.WriteString(" You can also send your assessment and propose restoring this project's service for approval.")
	}
	return []model.Message{{Role: "system", Content: voice.WorkerCharter}, {Role: "user", Content: b.String()}}
}

func (r Review) choices() string {
	choices := `"keep" | "send"`
	if r.Repair != "" {
		choices += ` | "propose"`
	}
	return "\ndecision ::= " + choices
}

func (r Review) GrammarV1() string {
	return `root ::= "{\"assessment\":\"" char{1,220} "\",\"decision\":\"" decision "\"}"` + r.choices() + "\n" + grammar.JSONChar
}

// Finish the assessment at sentence punctuation. A decimal inside a
// measurement can continue; the first full stop can also close the note.
func (r Review) Grammar() string {
	return `root ::= "{\"assessment\":\"" part+ [.!?] "\",\"decision\":\"" decision "\"}"
part ::= [^"\\.!?\x00-\x1F] | "." [0-9] | "\\" ["\\/]` + r.choices()
}

type Reply struct {
	Assessment string `json:"assessment"`
	Decision   string `json:"decision"`
}

func (r Review) Parse(raw string) (Reply, error) {
	var d Reply
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return d, err
	}
	d.Assessment = strings.TrimSpace(d.Assessment)
	if d.Assessment == "" || strings.ContainsAny(d.Assessment, "\r\n") || len([]rune(d.Assessment)) > 512 {
		return d, errors.New("invalid assessment")
	}
	if d.Decision == "keep" || d.Decision == "send" || (d.Decision == "propose" && r.Repair != "") {
		return d, nil
	}
	return d, errors.New("decision unavailable for this review")
}
