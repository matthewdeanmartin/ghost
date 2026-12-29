// Package caretaker is the job of looking after this house: what the holder is
// told, what they may answer, and how Go checks it.
//
// It is a job and not a model. Anything that can answer a Question can hold
// it: a hosted model today, a local one when there is a machine for it.
//
// Nothing here can act. A reply is text to read, a page for the notebook, and
// requests that wait for a person's approval.
package caretaker

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

//go:embed charter.md
var seed string

// CharterFile is the editable copy in the state directory.
const CharterFile = "caretaker.md"

// Seed is the charter a new caretaker starts from.
func Seed() string { return seed }

// Charter reads the caretaker's charter, writing the shipped one the first time.
func Charter(stateDir string, headless bool) (string, error) {
	seed := seed
	if headless {
		seed = house.Replace(seed)
	}
	if stateDir == "" { // never write into whatever folder this runs from
		return seed, nil
	}
	path := filepath.Join(stateDir, CharterFile)
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(seed)
		return seed, errors.Join(err, f.Close())
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", fmt.Errorf("%s is empty", CharterFile)
	}
	return string(raw), nil
}

// Case is everything the house has recorded, as numbered lines.
type Case struct {
	// Memories are the numbers of the memories in this file, the only ones a
	// reply may put away.
	Memories []int64
	// Cases are the numbers of the open cases in this file, the only ones a reply
	// may write on.
	Cases []int64

	areas []string
	lines map[string][]string
	facts map[string]string
}

// Add records one fact and returns its number.
func (c *Case) Add(area, text string) string {
	if c.facts == nil {
		c.facts, c.lines = map[string]string{}, map[string][]string{}
	}
	id := "F" + strconv.Itoa(len(c.facts)+1)
	text = strings.TrimSpace(text)
	c.facts[id] = text
	if _, ok := c.lines[area]; !ok {
		c.areas = append(c.areas, area)
	}
	c.lines[area] = append(c.lines[area], id+": "+text)
	return id
}

func (c *Case) Len() int { return len(c.facts) }

func (c *Case) Fact(id string) string { return c.facts[id] }

func (c *Case) String() string {
	var b strings.Builder
	for _, a := range c.areas {
		fmt.Fprintf(&b, "# %s\n%s\n\n", a, strings.Join(c.lines[a], "\n"))
	}
	return strings.TrimSpace(b.String())
}

// Question is one visit's worth of asking.
type Question struct {
	Charter, Case string
	Schema        map[string]any
}

// Answer is what came back, before Go has looked at it.
type Answer struct{ Model, Text string }

// Mind is anything that can hold the job.
type Mind func(context.Context, Question) (Answer, error)

// Memory is something to keep past the notebook's last page.
type Memory struct {
	About string `json:"about"`
	Text  string `json:"text"`
}

// CloseCase is the word that ends a case.
const CloseCase = "close"

// CaseLine is something to say on a case. Case 0 opens a new one.
type CaseLine struct {
	Case  int64  `json:"case"`
	Title string `json:"title"`
	Says  string `json:"says"`
	Next  string `json:"next"`
}

var caseNext = []string{store.ForAgent, store.ForPerson, store.ForMachine, CloseCase}

// Reply is a checked answer.
type Reply struct {
	Write    bool          `json:"write"`
	Letter   string        `json:"letter"`
	Claims   []store.Claim `json:"claims"`
	Offers   []store.Offer `json:"offers"`
	Notebook string        `json:"notebook"`
	Watch    []string      `json:"watch"`
	ForGhost string        `json:"for_ghost"`
	Remember []Memory      `json:"remember"`
	Forget   []int64       `json:"forget"`
	Cases    []CaseLine    `json:"cases"`
	// Loose are numbers in the letter that none of the cited facts contain.
	Loose []string `json:"-"`
	// Dropped says what Go could not use, in words for the caretaker.
	Dropped []string `json:"dropped,omitempty"`

	undecided bool
}

// Schema describes a reply. Repairs are an enumeration, so an action that is
// not on offer cannot be spelled.
func Schema(offers []string) map[string]any {
	text := map[string]any{"type": "string"}
	texts := map[string]any{"type": "array", "items": text}
	object := func(props map[string]any) map[string]any {
		var names []string
		for k := range props {
			names = append(names, k)
		}
		slices.Sort(names)
		return map[string]any{"type": "object", "properties": props, "required": names, "additionalProperties": false}
	}
	props := map[string]any{
		"write":     map[string]any{"type": "boolean", "description": "true to send the letter"},
		"letter":    map[string]any{"type": "string", "description": "the letter, or empty when staying quiet"},
		"claims":    map[string]any{"type": "array", "items": object(map[string]any{"says": text, "facts": texts}), "description": "what the letter states about this house, with the case-file numbers behind each statement"},
		"notebook":  map[string]any{"type": "string", "description": fmt.Sprintf("today's page for the next caretaker, up to %d characters", maxNotebook)},
		"watch":     map[string]any{"type": "array", "items": text, "description": fmt.Sprintf("the few things to check next time, up to %d characters each", maxLine)},
		"for_ghost": map[string]any{"type": "string", "description": fmt.Sprintf("one line for the ghost, up to %d characters, or empty", maxLine)},
	}
	props["remember"] = map[string]any{"type": "array", "description": fmt.Sprintf("what to know on every later visit, usually none, up to %d characters each", store.MaxCaretakerMemoryText),
		"items": object(map[string]any{"about": map[string]any{"type": "string", "enum": store.MemoryAbout}, "text": text})}
	props["forget"] = map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "numbers of memories that are wrong or finished with"}
	props["cases"] = map[string]any{"type": "array", "description": fmt.Sprintf("lines to add to cases, often none, up to %d characters each", maxCaseLine),
		"items": object(map[string]any{"case": map[string]any{"type": "integer", "description": "the case's number, or 0 to open a new one"},
			"title": map[string]any{"type": "string", "description": "a short title for a new case, else empty"}, "says": text,
			"next": map[string]any{"type": "string", "enum": caseNext, "description": "who has it next: agent, person, or machine for yourself. close ends it"}})}
	if len(offers) > 0 {
		props["offers"] = map[string]any{"type": "array", "description": fmt.Sprintf("repairs to ask approval for, usually none, with a reason of up to %d characters", maxLine),
			"items": object(map[string]any{"action": map[string]any{"type": "string", "enum": offers}, "why": text})}
	}
	return object(props)
}

// Long letters stand: only the person's time is at stake, and they can say so.
// The other limits exist because the text is read again on later visits.
const (
	maxNotebook = 3000
	maxLine     = 300
	maxCaseLine = 2000
)

var factID = regexp.MustCompile(`^F[1-9][0-9]*$`)

// Parse keeps every part of a reply that can be used, and lists in Dropped what
// was left out or cut, for the caretaker to read next time. One bad field used
// to void a visit that had been paid for. Only a reply with nothing to read in
// it is an error.
func Parse(raw string, c *Case, offers []string) (Reply, error) {
	var r Reply
	var fields map[string]json.RawMessage
	if err := json.NewDecoder(strings.NewReader(raw)).Decode(&fields); err != nil {
		return r, fmt.Errorf("unreadable reply: %w", err)
	}
	drop := func(format string, a ...any) { r.Dropped = append(r.Dropped, fmt.Sprintf(format, a...)) }
	for _, f := range []struct {
		name string
		into any
	}{{"write", &r.Write}, {"letter", &r.Letter}, {"claims", &r.Claims}, {"offers", &r.Offers}, {"notebook", &r.Notebook},
		{"watch", &r.Watch}, {"for_ghost", &r.ForGhost}, {"remember", &r.Remember}, {"forget", &r.Forget}, {"cases", &r.Cases}} {
		if v, ok := fields[f.name]; ok {
			if err := json.Unmarshal(v, f.into); err != nil {
				drop("%s could not be read.", f.name)
				r.undecided = r.undecided || f.name == "write"
			}
			delete(fields, f.name)
		} else if f.name == "write" {
			drop("The reply did not say whether to write, so no letter was sent.")
			r.undecided = true
		}
	}
	if len(fields) > 0 {
		drop("The reply had %d field(s) that the form does not have.", len(fields))
	}
	// fit cuts what is read again on later visits.
	fit := func(what, s string, lines bool, n int) string {
		s = clean(s, lines)
		if len(s) > n {
			drop("%s was cut at %d bytes. It had %d.", what, n, len(s))
			s = strings.ToValidUTF8(s[:n-len("…")], "") + "…"
		}
		return s
	}
	r.Letter = clean(r.Letter, true)
	r.Notebook = fit("The notebook page", r.Notebook, true, maxNotebook)
	r.ForGhost = fit("The line for the ghost", r.ForGhost, false, maxLine)
	if r.Notebook == "" && r.Letter == "" {
		return r, errors.New("the reply has no letter and no notebook page")
	}
	if r.Notebook == "" {
		drop("The notebook page was empty.")
	}
	for i, w := range r.Watch {
		r.Watch[i] = fit("A watch line", w, false, maxLine)
	}
	r.Watch = slices.DeleteFunc(r.Watch, func(s string) bool { return s == "" })

	var kept []Memory
	for _, m := range r.Remember {
		m.Text = fit("A new memory", m.Text, false, store.MaxCaretakerMemoryText)
		switch {
		case m.Text == "":
			drop("A new memory was empty.")
		case !slices.Contains(store.MemoryAbout, m.About):
			drop("A memory was not kept, because %q is not one of its subjects: %s", short(clean(m.About, false), 40), m.Text)
		default:
			kept = append(kept, m)
		}
	}
	r.Remember = kept
	r.Forget = slices.DeleteFunc(r.Forget, func(id int64) bool {
		stray := !slices.Contains(c.Memories, id)
		if stray {
			drop("Memory %d was not put away, because it is not in the case file.", id)
		}
		return stray
	})
	var lines []CaseLine
	for _, m := range r.Cases {
		m.Says, m.Title = fit("A line on a case", m.Says, true, maxCaseLine), clean(m.Title, false)
		switch {
		case m.Says == "":
			drop("A line on case %d was empty.", m.Case)
			continue
		case m.Case != 0 && !slices.Contains(c.Cases, m.Case):
			drop("Case %d is not an open case, so this was not kept: %s", m.Case, m.Says)
			continue
		case m.Case == 0 && m.Next == CloseCase:
			drop("A new case was opened and closed at once, so it was not kept: %s", m.Says)
			continue
		case !slices.Contains(caseNext, m.Next):
			m.Next = store.ForAgent
		}
		if m.Title == "" {
			m.Title = m.Says
		}
		lines = append(lines, m)
	}
	r.Cases = lines
	var asked []store.Offer
	for _, o := range r.Offers {
		if !slices.Contains(offers, o.Action) {
			drop("%q was not asked for, because it is not a repair on the list.", short(clean(o.Action, false), 60))
			continue
		}
		if o.Why = fit("The reason for "+o.Action, o.Why, false, maxLine); o.Why == "" {
			o.Why = "no reason given"
		}
		asked = append(asked, o)
	}
	r.Offers = asked

	if !r.Write {
		r.Letter, r.Claims = "", nil
		return r, nil
	}
	if r.Letter == "" {
		drop("The letter was empty, so none was sent.")
		r.Claims, r.undecided = nil, true
		return r, nil
	}
	var cited strings.Builder
	for i, claim := range r.Claims {
		r.Claims[i].Says = clean(claim.Says, false)
		var real []string
		for _, id := range claim.Facts {
			if !factID.MatchString(id) || c.Fact(id) == "" {
				drop("The letter cited %q, which is not a line in the case file.", short(clean(id, false), 20))
				continue
			}
			real = append(real, id)
			cited.WriteString(c.Fact(id) + "\n")
		}
		r.Claims[i].Facts = real
	}
	r.Loose = looseNumbers(r.Letter, cited.String())
	return r, nil
}

// clean removes control characters, so a reply cannot forge a mail header or
// hide text in a terminal.
func clean(s string, lines bool) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' && lines {
			return r
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s))
}

var number = regexp.MustCompile(`\d+(?:,\d{3})*(?:\.\d+)?`)

// looseNumbers lists figures in the letter that no cited fact contains, at the
// precision the letter used. Single digits are left alone: they are mostly
// "one of 3 things".
func looseNumbers(letter, facts string) []string {
	parse := func(s string) (float64, int) {
		s = strings.ReplaceAll(s, ",", "")
		v, _ := strconv.ParseFloat(s, 64)
		_, frac, _ := strings.Cut(s, ".")
		return v, len(frac)
	}
	var known []float64
	for _, s := range number.FindAllString(facts, -1) {
		v, _ := parse(s)
		known = append(known, v)
	}
	var loose []string
	for _, s := range number.FindAllString(letter, -1) {
		v, places := parse(s)
		if v < 10 && places == 0 || slices.Contains(loose, s) {
			continue
		}
		scale := math.Pow(10, float64(places))
		if !slices.ContainsFunc(known, func(k float64) bool { return math.Round(k*scale) == math.Round(v*scale) }) {
			loose = append(loose, s)
		}
	}
	return loose
}

// Render is the letter as mailed: the caretaker's words under their byline,
// then Go's list of what they rest on.
func (r Reply) Render(c *Case, model string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n    ~ caretaker, %s\n\n", r.Letter, model)
	if len(r.Claims) == 0 {
		b.WriteString("This letter names no records that it rests on.\n")
	} else {
		b.WriteString("What that rests on:\n")
	}
	for _, claim := range r.Claims {
		fmt.Fprintf(&b, "  - %s\n", claim.Says)
		if len(claim.Facts) == 0 {
			b.WriteString("      (no record named)\n")
		}
		for _, id := range claim.Facts {
			fmt.Fprintf(&b, "      %s\n", short(c.Fact(id), 160))
		}
	}
	if len(r.Loose) > 0 {
		fmt.Fprintf(&b, "Go could not find these figures in the records cited: %s.\n", strings.Join(r.Loose, ", "))
	}
	return b.String()
}

// Undecided says the reply neither chose quiet nor gave a letter to send.
func (r Reply) Undecided() bool { return r.undecided }

// Resolve replaces fact numbers with the facts, since the numbers mean nothing
// once the case file is gone.
func (r Reply) Resolve(c *Case) []store.Claim {
	out := []store.Claim{}
	for _, claim := range r.Claims {
		k := store.Claim{Says: claim.Says}
		for _, id := range claim.Facts {
			k.Facts = append(k.Facts, short(c.Fact(id), 300))
		}
		out = append(out, k)
	}
	return out
}

func short(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
