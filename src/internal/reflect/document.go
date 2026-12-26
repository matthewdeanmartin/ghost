package reflect

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/matthewdeanmartin/ghost/internal/grammar"
)

const jsonTextRule = `text ::= "\"" char+ "\""` + "\n" + grammar.JSONChar

const WeeklyGrammar = `root ::= "{\"note\":" text ",\"digest\":" text (",\"charter\":" text)? "}"` + "\n" + jsonTextRule

// DocumentGrammar supplies keys and punctuation. Only the prose and optional
// memory decisions are generated. The open-note IDs come from this waking.
func DocumentGrammar(notes []Note) string {
	return documentGrammar(notes, 0)
}

// BudgetedDocumentGrammar preserves the field budgets used for the historical
// harnessbench panels. Live reflections use DocumentGrammar.
func BudgetedDocumentGrammar(notes []Note, tokens int) string {
	return documentGrammar(notes, max(tokens, 1))
}

func documentGrammar(notes []Note, tokens int) string {
	root := `root ::= "{\"note\":" text ",\"diary\":" text (",\"to_self\":" text)?`
	prose := jsonTextRule
	if tokens > 0 {
		root = `root ::= "{\"note\":" note ",\"diary\":" diary (",\"to_self\":" reminder)?`
		field := func(name string, limit int) string {
			return fmt.Sprintf(`%s ::= "\"" char{1,%d} "\""`, name, max(limit, 1))
		}
		prose = strings.Join([]string{
			field("note", min(400, tokens*2/3)),
			field("diary", min(600, tokens)),
			field("reminder", min(300, tokens/2)),
			grammar.JSONChar,
		}, "\n")
	}
	if len(notes) > 0 {
		root += ` (",\"done\":[" item ("," item)* "]")?`
	}
	g := root + ` "}"` + "\n" + prose
	if len(notes) > 0 {
		var ids []string
		for _, n := range notes {
			ids = append(ids, strconv.Quote(strconv.FormatInt(n.ID, 10)))
		}
		reason := "text"
		if tokens > 0 {
			reason = "reminder"
		}
		g += "\n" + `item ::= "{\"id\":" id ",\"why\":" ` + reason + ` "}"` + "\nid ::= " + strings.Join(ids, " | ")
	}
	return g
}

// UnmarshalJSON takes the number bare, quoted or as "#1", the way the prompt
// writes it. A grammar holds a local model to the bare form. A hosted one only
// reads the grammar, and one quoted number used to cost the whole day's page.
// Any other id stays 0 and matches no reminder.
func (d *Done) UnmarshalJSON(b []byte) error {
	var v struct {
		ID  json.RawMessage
		Why string
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	d.Why = v.Why
	d.ID, _ = strconv.ParseInt(strings.TrimPrefix(strings.Trim(string(v.ID), `" `), "#"), 10, 64)
	return nil
}

// Parse reads the structured reply. Historical or imported conversations can
// carry labelled prose. Only known field headings are folded on that path.
func Parse(raw string) (Result, error) {
	if strings.HasPrefix(strings.TrimSpace(raw), "{") {
		var doc struct {
			Note, Diary string
			ToSelf      string `json:"to_self"`
			Done        []Done
		}
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			return Result{}, err
		}
		// A line break is folded, so a reply cannot forge a diary heading. It used
		// to void the whole reply, 27 times, under a rule the prompt never gave.
		fold := func(s string) string { return strings.Join(strings.Fields(s), " ") }
		r := Result{Note: fold(doc.Note), Diary: fold(doc.Diary), ToSelf: fold(doc.ToSelf), Done: doc.Done}
		for i := range r.Done {
			r.Done[i].Why = fold(r.Done[i].Why)
		}
		if r.Note == "" || r.Diary == "" {
			return Result{}, errors.New("reflection needs both a note and a diary entry")
		}
		return r, nil
	}
	if r, err := ParseLegacy(raw); err == nil {
		return r, nil
	}
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		heading, body, found := strings.Cut(line, ":")
		if !found {
			heading = line
		}
		key := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, heading)
		var label string
		switch key {
		case "note", "noteforcorrespondent", "noteforthecorrespondent", "notetocorrespondent", "noteforthelaptopuser",
			"notetoowner", "notetotheowner", "notefortheowner":
			label = "note"
		case "diary", "diaryentry", "diaryentryghost", "mydiaryentry", "ghostsdiary", "ghostsdiaryentry", "ghostsdiaryentrytoday":
			label = "diary"
		default:
			continue
		}
		lines[i] = fmt.Sprintf("%s: %s", label, strings.TrimSpace(body))
	}
	return ParseLegacy(strings.Join(lines, "\n"))
}
