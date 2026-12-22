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
func Charter(stateDir string) (string, error) {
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
	// Loose are numbers in the letter that none of the cited facts contain.
	Loose []string `json:"-"`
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
		"notebook":  map[string]any{"type": "string", "description": "today's page for the next caretaker"},
		"watch":     map[string]any{"type": "array", "items": text, "description": "the few things to check next time"},
		"for_ghost": map[string]any{"type": "string", "description": "one line for the ghost, or empty"},
	}
	props["remember"] = map[string]any{"type": "array", "description": "what to know on every later visit, usually none",
		"items": object(map[string]any{"about": map[string]any{"type": "string", "enum": store.MemoryAbout}, "text": text})}
	props["forget"] = map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "numbers of memories that are wrong or finished with"}
	if len(offers) > 0 {
		props["offers"] = map[string]any{"type": "array", "description": "repairs to ask approval for, usually none",
			"items": object(map[string]any{"action": map[string]any{"type": "string", "enum": offers}, "why": text})}
	}
	return object(props)
}

const (
	maxLetter   = 4000
	maxNotebook = 3000
	maxLine     = 300
	maxClaims   = 12
	maxWatch    = 8
	maxRemember = 5
)

var factID = regexp.MustCompile(`^F[1-9][0-9]*$`)

// Parse checks a reply against the case it answers. It refuses a letter whose
// claims cite nothing, or cite lines that do not exist.
func Parse(raw string, c *Case, offers []string) (Reply, error) {
	var r Reply
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&r); err != nil {
		return r, fmt.Errorf("unreadable reply: %w", err)
	}
	r.Letter, r.Notebook = clean(r.Letter, true), clean(r.Notebook, true)
	r.ForGhost = clean(r.ForGhost, false)
	if r.Notebook == "" {
		return r, errors.New("the notebook page is missing")
	}
	if len(r.Letter) > maxLetter || len(r.Notebook) > maxNotebook || len(r.ForGhost) > maxLine || len(r.Claims) > maxClaims || len(r.Watch) > maxWatch {
		return r, errors.New("the reply is too long")
	}
	for i, w := range r.Watch {
		if r.Watch[i] = clean(w, false); len(r.Watch[i]) > maxLine {
			return r, errors.New("a watch line is too long")
		}
	}
	r.Watch = slices.DeleteFunc(r.Watch, func(s string) bool { return s == "" })
	if len(r.Remember) > maxRemember {
		return r, errors.New("too many new memories for one visit")
	}
	for i, m := range r.Remember {
		r.Remember[i].Text = clean(m.Text, false)
		if n := len(r.Remember[i].Text); !slices.Contains(store.MemoryAbout, m.About) || n == 0 || n > store.MaxCaretakerMemoryText {
			return r, errors.New("a memory needs a subject and a short text")
		}
	}
	for _, id := range r.Forget {
		if !slices.Contains(c.Memories, id) {
			return r, errors.New("the reply puts away a memory that is not in the case file")
		}
	}
	for i, o := range r.Offers {
		if !slices.Contains(offers, o.Action) {
			return r, errors.New("the reply asks for a repair that was not offered")
		}
		if r.Offers[i].Why = clean(o.Why, false); r.Offers[i].Why == "" || len(r.Offers[i].Why) > maxLine {
			return r, errors.New("a repair needs a short reason")
		}
	}
	if !r.Write {
		r.Letter, r.Claims = "", nil
		return r, nil
	}
	if r.Letter == "" || len(r.Claims) == 0 {
		return r, errors.New("a letter needs text and at least one claim")
	}
	var cited strings.Builder
	for i, claim := range r.Claims {
		r.Claims[i].Says = clean(claim.Says, false)
		if len(claim.Facts) == 0 {
			return r, errors.New("a claim cites nothing")
		}
		for _, id := range claim.Facts {
			if !factID.MatchString(id) || c.Fact(id) == "" {
				return r, errors.New("a claim cites a line that is not in the case file")
			}
			cited.WriteString(c.Fact(id) + "\n")
		}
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
	fmt.Fprintf(&b, "%s\n    ~ caretaker, %s\n\nWhat that rests on:\n", r.Letter, model)
	for _, claim := range r.Claims {
		fmt.Fprintf(&b, "  - %s\n", claim.Says)
		for _, id := range claim.Facts {
			fmt.Fprintf(&b, "      %s\n", short(c.Fact(id), 160))
		}
	}
	if len(r.Loose) > 0 {
		fmt.Fprintf(&b, "Go could not find these figures in the records cited: %s.\n", strings.Join(r.Loose, ", "))
	}
	return b.String()
}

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
