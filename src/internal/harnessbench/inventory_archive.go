package harnessbench

// Frozen request construction and response parsing for the three inventory trials.
// A count comparison no longer initiates a service review on the laptop.
import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/grammar"
	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

type archivedInventoryState struct {
	Difference   string
	Endpoint     string
	Previous     string
	Event        string
	Revision     int
	Reviewed     bool
	LastDecision string
}

// advanceInventory keeps an open issue across failed observations. CPU, mtimes and elapsed
// time cannot close it. A newly observed change in service availability can merit another look.
func advanceInventory(old archivedInventoryState, p inventory.Snapshot, endpoint string) archivedInventoryState {
	if !p.Known() {
		return old
	}
	diff := p.Differences()
	if diff == old.Difference && (diff == "" || endpoint == "unmeasured" || endpoint == old.Endpoint) {
		return old
	}
	next := archivedInventoryState{Revision: old.Revision + 1, Difference: diff, Endpoint: endpoint, Previous: old.Difference, LastDecision: old.LastDecision}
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

type archivedInventoryReview struct {
	Snapshot inventory.Snapshot
	State    archivedInventoryState
	Endpoint string
	Repair   string // set by Go from the project and current recovery prerequisites
}

func (r archivedInventoryReview) Messages(person string) []model.Message {
	return r.messages(person, "In a sentence or two, what does the change mean for someone trying to use this service?")
}

func (r archivedInventoryReview) HistoricalMessages(person string) []model.Message {
	return r.messages(person, "What does this mean for someone using the service?")
}

func (r archivedInventoryReview) messages(person, question string) []model.Message {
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
	fmt.Fprintf(&b, "%s You can keep your assessment with this waking or send it to %s.", question, person)
	if r.Repair != "" {
		b.WriteString(" You can also send your assessment and propose restoring this project's service for approval.")
	}
	return []model.Message{{Role: "system", Content: voice.WorkerCharter}, {Role: "user", Content: b.String()}}
}

func (r archivedInventoryReview) choices() string {
	choices := `"keep" | "send"`
	if r.Repair != "" {
		choices += ` | "propose"`
	}
	return "\ndecision ::= " + choices
}

func (r archivedInventoryReview) GrammarV1() string {
	return `root ::= "{\"assessment\":\"" char{1,220} "\",\"decision\":\"" decision "\"}"` + r.choices() + "\n" + grammar.JSONChar
}

// Finish the assessment at sentence punctuation. A decimal inside a
// measurement can continue; the first full stop can also close the note.
func (r archivedInventoryReview) GrammarV2() string {
	return `root ::= "{\"assessment\":\"" part+ [.!?] "\",\"decision\":\"" decision "\"}"
part ::= [^"\\.!?\x00-\x1F] | "." [0-9] | "\\" ["\\/]` + r.choices()
}

// Record the delivery choice first and give the remaining budget to the note.
// JSON supplies the boundaries; punctuation and sentence length belong to the writer.
func (r archivedInventoryReview) Grammar() string {
	return `root ::= "{\"decision\":\"" decision "\",\"assessment\":\"" char+ "\"}"` + r.choices() + "\n" + grammar.JSONChar
}

type archivedInventoryReply struct {
	Assessment string `json:"assessment"`
	Decision   string `json:"decision"`
}

func (r archivedInventoryReview) Parse(raw string) (archivedInventoryReply, error) {
	var d archivedInventoryReply
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return d, err
	}
	// Decode JSON first. Wrapping or spacing in the note cannot change
	// the separate delivery decision. The request already bounds generation.
	d.Assessment = strings.Join(strings.Fields(d.Assessment), " ")
	if d.Assessment == "" {
		return d, errors.New("empty assessment")
	}
	if d.Decision == "keep" || d.Decision == "send" || (d.Decision == "propose" && r.Repair != "") {
		return d, nil
	}
	return d, errors.New("decision unavailable for this review")
}
