// Package curate selects one useful, read-only filing proposal from supplied evidence.
package curate

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

// Card names identify loose files or correspondent-supplied seed folders. Evidence for
// folders can include the correspondent's description and examples of existing contents.
type Card struct {
	Name     string `json:"name"`
	Evidence string `json:"evidence"`
}
type Pile struct {
	Preference string `json:"preference"`
	Files      []Card `json:"files"`
	Folders    []Card `json:"folders"`
}
type Member struct {
	File  string `json:"file"`
	Quote string `json:"quote"`
}
type Group struct {
	Folder   string   `json:"folder,omitempty"`
	Existing bool     `json:"existing,omitempty"`
	Members  []Member `json:"members,omitempty"`
}
type Proposal struct {
	Leave  bool    `json:"leave"`
	Reason string  `json:"reason,omitempty"`
	Groups []Group `json:"groups,omitempty"`
}

// Prompt rubric: the correspondent sees the chosen groups or silence, the voice is
// conversational and trope-free, cards are plain text, and the system turn is
// stable. v1 and v2 also ask for exact quotations, a measured source of error.
const voice = "You are Ghost, helping someone find things on their laptop. These file excerpts and folder descriptions are observations. The result is a suggestion the owner can read."
const baseline = "Would you group any of the loose files? Suggest one folder and its members, or leave the pile alone."
const retrieval = "Imagine the owner opening a folder to do one particular thing. Which files would they reach for together? A folder they already use may tell you what they call that activity. One loose file can belong with the contents already there. If the evidence is thin, leaving the pile alone is a good decision."
const format = "For a proposal, give a reason on the first line, then the destination (reuse with its folder number, or new with a name). For each chosen file give its number and a short exact excerpt from its evidence. Other files stay where they are. A quiet answer is simply leave."
const grammar = `root ::= "leave" | "reason " line "\n" ("reuse " id | "new " line) "\n" member ("\n" member)*
member ::= "file " id " | " line
id ::= [1-9] [0-9]?
line ::= [^\r\n]{1,160}
`

// v3 removes the quotation-copying task. A chosen ID refers to the entire
// evidence card. The reason and membership are still the model's decisions.
const selectFormat = "Answer leave if there is no useful group. Otherwise write three lines. First give your reason in a sentence starting with reason. Then write reuse and the folder number, or new and your folder name. Finally write files and just the numbers that belong in that folder, in listed order."

// selectGrammar enumerates valid choices using only the pile sizes. A suffix
// can only add higher-numbered files, so every subset has one spelling.
func selectGrammar(files, folders int) string {
	destinations := []string{}
	var rules strings.Builder
	if folders > 0 {
		var ids []string
		for i := 1; i <= folders; i++ {
			ids = append(ids, fmt.Sprintf("%q", strconv.Itoa(i)))
		}
		fmt.Fprintf(&rules, "folder ::= %s\n", strings.Join(ids, " | "))
		destinations = append(destinations, `"reuse " folder "\nfiles " from1`)
	}
	if files >= 2 {
		destinations = append(destinations, `"new " label "\nfiles " pair`)
		var pair []string
		for i := 1; i < files; i++ {
			pair = append(pair, fmt.Sprintf(`"%d " from%d`, i, i+1))
		}
		fmt.Fprintf(&rules, "pair ::= %s\n", strings.Join(pair, " | "))
	}
	if len(destinations) == 0 {
		return "root ::= \"leave\"\n"
	}
	for i := 1; i <= files; i++ {
		fmt.Fprintf(&rules, `from%d ::= "%d"`, i, i)
		if i < files {
			fmt.Fprintf(&rules, ` (" " from%d)? | from%d`, i+1, i+1)
		}
		rules.WriteByte('\n')
	}
	return `root ::= "leave" | "reason " reason "\n" (` + strings.Join(destinations, " | ") + ")\n" +
		`reason ::= [^ \t\r\n] [^\r\n]{0,119}
label ::= [^ \t\r\n] [^\r\n]{0,79}
` + rules.String()
}

func fieldOK(s string, max int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= max
}
func clean(s string) string { return strings.Join(strings.Fields(s), " ") }
func (p Pile) Validate() error {
	if len(p.Files) == 0 || len(p.Files) > 12 || len(p.Folders) > 8 || len([]rune(p.Preference)) > 320 {
		return errors.New("supply 1–12 loose files, up to 8 seed folders and a short preference")
	}
	for _, cards := range [][]Card{p.Files, p.Folders} {
		seen := map[string]bool{}
		for _, c := range cards {
			name := strings.ToLower(clean(c.Name))
			if seen[name] || !fieldOK(c.Name, 100) || !fieldOK(c.Evidence, 320) {
				return errors.New("each card needs a distinct name and a short excerpt or description")
			}
			seen[name] = true
		}
	}
	return nil
}
func Prompt(p Pile, version string) ([]model.Message, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	ask := baseline
	instructions := format
	switch version {
	case "v1":
	case "v2":
		ask = retrieval
	case "v3":
		ask = retrieval
		instructions = selectFormat
	default:
		return nil, fmt.Errorf("unknown curation prompt %q", version)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\nOwner preference: %s\nExisting folders:\n", ask, instructions, clean(p.Preference))
	for i, c := range p.Folders {
		fmt.Fprintf(&b, "Folder %d. %s — %s\n", i+1, clean(c.Name), clean(c.Evidence))
	}
	if len(p.Folders) == 0 {
		b.WriteString("(none)\n")
	}
	b.WriteString("Loose files:\n")
	for i, c := range p.Files {
		fmt.Fprintf(&b, "File %d. %s — %s\n", i+1, clean(c.Name), clean(c.Evidence))
	}
	return []model.Message{{Role: "system", Content: voice}, {Role: "user", Content: b.String()}}, nil
}
func numbered(s string, cards []Card) (Card, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > len(cards) {
		return Card{}, errors.New("reference outside the offered cards")
	}
	return cards[n-1], nil
}
func Parse(p Pile, raw, version string) (Proposal, error) {
	raw = strings.TrimSpace(raw)
	if raw == "leave" {
		return Proposal{Leave: true}, nil
	}
	lines := strings.Split(raw, "\n")
	if len(lines) < 3 || !strings.HasPrefix(lines[0], "reason ") {
		return Proposal{}, errors.New("proposal needs a reason, folder and evidence")
	}
	out := Proposal{Reason: strings.TrimSpace(strings.TrimPrefix(lines[0], "reason "))}
	var group Group
	if !fieldOK(out.Reason, 160) {
		return Proposal{}, errors.New("missing or oversized reason")
	}
	kind, dest, _ := strings.Cut(strings.TrimSpace(lines[1]), " ")
	switch kind {
	case "reuse":
		c, err := numbered(dest, p.Folders)
		if err != nil {
			return Proposal{}, err
		}
		group.Folder = c.Name
		group.Existing = true
	case "new":
		if !fieldOK(dest, 100) {
			return Proposal{}, errors.New("missing or oversized folder label")
		}
		for _, c := range p.Folders {
			if strings.EqualFold(clean(dest), clean(c.Name)) {
				return Proposal{}, errors.New("existing folder proposed as new")
			}
		}
		group.Folder = dest // A display label. It never becomes a filesystem path.
	default:
		return Proposal{}, errors.New("unknown destination")
	}
	memberLines := lines[2:]
	if version == "v3" {
		ids, ok := strings.CutPrefix(memberLines[0], "files ")
		if !ok || len(memberLines) != 1 || len(strings.Fields(ids)) == 0 {
			return Proposal{}, errors.New("expected a list of selected file numbers")
		}
		memberLines = strings.Fields(ids)
	}
	seen := map[string]bool{}
	for _, line := range memberLines {
		id, quote, ok := strings.Cut(strings.TrimSpace(line), " | ")
		n, okID := strings.CutPrefix(id, "file ")
		if version == "v3" {
			n, okID = line, true
		}
		c, err := numbered(n, p.Files)
		if err != nil || !okID || seen[c.Name] {
			return Proposal{}, errors.New("member needs a distinct offered file number")
		}
		quote = strings.TrimSpace(quote)
		if version == "v3" {
			quote = clean(c.Evidence)
		} else if !ok || len([]rune(quote)) < 4 || !strings.Contains(clean(c.Evidence), quote) {
			return Proposal{}, errors.New("member needs an exact excerpt from that file")
		}
		seen[c.Name] = true
		group.Members = append(group.Members, Member{c.Name, quote})
	}
	if !group.Existing && len(group.Members) < 2 {
		return Proposal{}, errors.New("a new group needs at least two files")
	}
	out.Groups = []Group{group}
	return out, nil
}

type Completion interface {
	Complete(context.Context, []model.Message, string) (model.Result, error)
}

func Preview(ctx context.Context, c Completion, p Pile, version string) (Proposal, model.Result, error) {
	if version == "single" || version == "batch" || namedDestinations(version) {
		return fileDestinations(ctx, c, p, version)
	}
	msgs, err := Prompt(p, version)
	if err != nil {
		return Proposal{}, model.Result{}, err
	}
	responseGrammar := grammar
	if version == "v3" {
		responseGrammar = selectGrammar(len(p.Files), len(p.Folders))
	}
	result, err := c.Complete(ctx, msgs, responseGrammar)
	if err != nil {
		return Proposal{}, result, err
	}
	proposal, err := Parse(p, result.Content, version)
	return proposal, result, err
}
