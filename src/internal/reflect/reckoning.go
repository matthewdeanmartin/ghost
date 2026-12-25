package reflect

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// THE RECKONING: once a week, the ghost compacts its week into digest.md.
//
// Reflection already reads digest.md ("What you have come to know about this
// machine"), between the charter and the recent diary window, but until S15
// nothing wrote it, so anything older than the window was simply gone.
// The ghost writes the digest itself, in its own words, because the choice of
// what to keep IS the act of remembering. A Go summary of the week would be a
// log, and the ledger already is one.

// Week is what Go counted about the week. The model is given these and does
// not establish them.
type Week struct {
	Days     int
	Runs     int
	Failed   int
	Findings int
	Letters  int
	Entries  int
}

// Table renders the week as aligned lines, like Facts.Table.
func (w Week) Table() string {
	var b strings.Builder
	fmt.Fprintf(&b, "days            %d\n", w.Days)
	fmt.Fprintf(&b, "wakings         %d\n", w.Runs)
	if w.Failed > 0 {
		fmt.Fprintf(&b, "failed wakings  %d\n", w.Failed)
	}
	fmt.Fprintf(&b, "findings        %d\n", w.Findings)
	fmt.Fprintf(&b, "letters sent    %d\n", w.Letters)
	fmt.Fprintf(&b, "diary entries   %d\n", w.Entries)
	return b.String()
}

// ReckoningPrompt builds the user turn. Same order rule as Prompt: stable text
// first (the charter, the previous digest), the week last.
func ReckoningPrompt(self, digest string, entries []string, w Week) string {
	return WeekPrompt(self, digest, entries, w, false)
}

func WeekPrompt(self, digest string, entries []string, w Week, structured bool) string {
	var b strings.Builder
	if s := strings.TrimSpace(self); s != "" {
		b.WriteString(HeadSelf + "\n\n")
		b.WriteString(stripComments(s))
		b.WriteString("\n\n")
	}
	b.WriteString(HeadCarried + "\n\n")
	if d := strings.TrimSpace(digest); d != "" {
		b.WriteString(d)
	} else {
		b.WriteString("Nothing yet: this is your first reckoning.")
	}
	b.WriteString("\n\n" + HeadWeekDiary + "\n\n")
	if len(entries) == 0 {
		b.WriteString("No entries this week.\n")
	}
	for _, e := range entries {
		b.WriteString("- ")
		b.WriteString(strings.ReplaceAll(strings.TrimSpace(e), "\n", " "))
		b.WriteString("\n")
	}
	b.WriteString("\n" + HeadWeekRecord + "\n\n")
	b.WriteString(w.Table())
	b.WriteString("\nWhat do you want to keep of this week?\n")
	if structured {
		b.WriteString("If you have a sentence to add to your charter, it can go to review.\n")
	} else {
		b.WriteString(`If the week taught you something that belongs in your charter, you may add one line "charter:" with a sentence to add to it. The operator decides.` + "\n")
	}
	return b.String()
}

// Reckoning is the model's answer.
type Reckoning struct {
	Note   string
	Digest string
	// Margin is Go's note about figures in Note that it did not supply.
	Margin string
	// Charter is an optional sentence the ghost asks to add to its charter
	// (S19). It becomes a proposal; nothing changes without approval.
	Charter string
}

// Bounds, checked and not told to the model.
const (
	MaxReckonNote = 800
	MaxDigest     = 1500
	// MaxCharterLine matches charter.MaxAddition.
	MaxCharterLine = 300
)

// reckonLabel is a label at the start of a line, plain or in Markdown.
var reckonLabel = regexp.MustCompile(`(?im)^[#>*_ \t-]*(note|digest|charter)[*_ \t]*:[*_ \t]*`)

// ParseReckoning reads "note:" (one or more lines) then "digest:" (the rest,
// which may run over several lines: the digest is the ghost's to shape).
func ParseReckoning(raw string) (Reckoning, error) {
	var r Reckoning
	if strings.HasPrefix(strings.TrimSpace(raw), "{") {
		if err := json.Unmarshal([]byte(raw), &r); err != nil {
			return r, err
		}
		if strings.TrimSpace(r.Note) == "" || strings.TrimSpace(r.Digest) == "" {
			return r, fmt.Errorf("reckoning has an empty note or digest")
		}
		return r, nil
	}
	// Markdown labels ("**note:**", "### Digest:") are made plain first (S24:
	// Granite writes them bold), so the rest reads one spelling.
	raw = reckonLabel.ReplaceAllString(raw, "$1: ")
	// The charter line may come anywhere; it is taken out first, so it can
	// never become part of the digest that follows it.
	var kept []string
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(t), "charter:") {
			if r.Charter == "" {
				r.Charter = strings.TrimSpace(t[len("charter:"):])
			}
			continue
		}
		kept = append(kept, line)
	}
	raw = strings.Join(kept, "\n")
	low := strings.ToLower(raw)
	n := strings.Index(low, "note:")
	d := strings.Index(low, "digest:")
	if n < 0 || d < 0 || d < n {
		return r, fmt.Errorf("reckoning needs a note: line followed by a digest: line")
	}
	r.Note = strings.TrimSpace(raw[n+len("note:") : d])
	r.Digest = strings.TrimSpace(raw[d+len("digest:"):])
	if r.Note == "" || r.Digest == "" {
		return r, fmt.Errorf("reckoning has an empty note or digest")
	}
	return r, nil
}

// Validate applies Result.Validate's two rules: copying the context (charter,
// instructions, previous digest) is refused; quoting the week's entries is
// fine while the copy is under half the text. A digest that is mostly one
// diary entry pasted back is not a digest.
func (r Reckoning) Validate(context string, entries []string) error {
	if len(r.Note) > MaxReckonNote {
		return fmt.Errorf("note is %d chars, over %d", len(r.Note), MaxReckonNote)
	}
	if len(r.Digest) > MaxDigest {
		return fmt.Errorf("digest is %d chars, over %d", len(r.Digest), MaxDigest)
	}
	if len(r.Charter) > MaxCharterLine {
		return fmt.Errorf("charter line is %d chars, over %d", len(r.Charter), MaxCharterLine)
	}
	for _, e := range entries {
		if e = strings.TrimSpace(strings.ReplaceAll(e, "\n", " ")); e != "" {
			context = strings.ReplaceAll(context, e, "\x00")
		}
	}
	week := strings.Join(entries, "\x00")
	// A charter line that copies the charter adds nothing to it.
	for _, p := range []struct{ name, text string }{{"note", r.Note}, {"digest", r.Digest}, {"charter line", r.Charter}} {
		if run := longestShared(p.text, context); len(run) >= 60 {
			return fmt.Errorf("%s echoes %d characters of its own context: %q",
				p.name, len(run), run[:min(60, len(run))])
		}
		if run := longestShared(p.text, week); len(run) >= 60 && 2*len(run) >= len(p.text) {
			return fmt.Errorf("%s is mostly a copy of one diary entry (%d of %d characters)",
				p.name, len(run), len(p.text))
		}
	}
	return nil
}
