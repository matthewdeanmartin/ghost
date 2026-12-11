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

// BudgetedDocumentGrammar leaves room for all three fields. At the laptop's
// full budget the ordinary prose limits apply. Short benchmark generations
// otherwise frequently end inside a string. Character caps reserve space
// approximately; tokenization varies with the words the model chooses.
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
			field("note", min(MaxNote, tokens*2/3)),
			field("diary", min(MaxDiary, tokens)),
			field("reminder", min(MaxToSelf, tokens/2)),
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
		r := Result{Note: strings.TrimSpace(doc.Note), Diary: strings.TrimSpace(doc.Diary), ToSelf: strings.TrimSpace(doc.ToSelf), Done: doc.Done}
		for _, d := range r.Done {
			if strings.ContainsAny(d.Why, "\r\n") {
				return Result{}, errors.New("a reminder reason must fit on one line")
			}
		}
		if strings.ContainsAny(r.Note+r.Diary+r.ToSelf, "\r\n") {
			return Result{}, errors.New("reflection paragraphs must fit on one line")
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
