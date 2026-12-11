package reflect

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const jsonTextRule = `text ::= "\"" char+ "\""
char ::= [^"\\\x00-\x1F] | "\\" (["\\/bfnrt] | "u" [0-9a-fA-F]{4})`

const WeeklyGrammar = `root ::= "{\"note\":" text ",\"digest\":" text (",\"charter\":" text)? "}"` + "\n" + jsonTextRule

// DocumentGrammar supplies keys and punctuation. Only the prose and optional
// memory decisions are generated. The open-note IDs come from this waking.
func DocumentGrammar(notes []Note) string {
	root := `root ::= "{\"note\":" text ",\"diary\":" text (",\"to_self\":" text)?`
	if len(notes) > 0 {
		root += ` (",\"done\":[" item ("," item)* "]")?`
	}
	g := root + ` "}"` + "\n" + jsonTextRule
	if len(notes) > 0 {
		var ids []string
		for _, n := range notes {
			ids = append(ids, strconv.Quote(strconv.FormatInt(n.ID, 10)))
		}
		g += "\n" + `item ::= "{\"id\":" id ",\"why\":" text "}"` + "\nid ::= " + strings.Join(ids, " | ")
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
		case "note", "noteforcorrespondent", "noteforthecorrespondent", "notetocorrespondent", "noteforthelaptopuser":
			label = "note"
		case "diary", "diaryentry", "diaryentryghost", "ghostsdiary":
			label = "diary"
		default:
			continue
		}
		lines[i] = fmt.Sprintf("%s: %s", label, strings.TrimSpace(body))
	}
	return ParseLegacy(strings.Join(lines, "\n"))
}
