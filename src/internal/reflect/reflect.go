// Package reflect is the one call per run where the ghost speaks as itself.
//
// THE PROBLEM IT SOLVES, in the operator's words:
//
//	"A weights only model is a cicada that lives for a blink. A model that
//	 wakes up reads its buddha nature doc, its recent memory and then gets
//	 today's task is a continuing identity. We are treating the bot like a
//	 'jev' -- hey bot evaluate this and die. I don't want my computer to be
//	 inhabited by a swarm of day flies."
//
// Correct, and the fix is not to give every call an identity. It is to
// separate PERCEPTION from REFLECTION:
//
//   - Perception: nineteen per-sensor judgements, lean prompts, no identity.
//     "Is this disk reading a problem?" does not depend on who is asking. A
//     retina does not need a self, and nineteen copies of a self-document is
//     nineteen competing selves, each still dying at the end of its call.
//
//   - Reflection: ONE call, carrying buddha_nature, the memory digest, recent
//     diary entries and today's facts. This is the ghost. The sensors are its
//     nerves; this is the part that remembers yesterday and will read today
//     tomorrow.
//
// So there is exactly one continuous identity per run, paying ~1150 tokens of
// self once rather than nineteen times, and it writes the two things that
// should be in its own voice: the letter's opening and the diary entry.
//
// WHY THIS IS SAFER THAN IDENTITY-ON-EVERY-CALL, beyond the token cost. The
// echo and repetition failures were fixed by taking text out of the
// constrained per-sensor prompts, on the finding that every token in a prompt
// is a candidate for the output. That finding still holds -- so the identity
// goes in the one call whose output is PROSE, where resembling the prompt is
// not a failure, and stays out of the nineteen whose output is a single
// grammar-constrained sentence, where it is.
package reflect

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Facts are what Go computed about today. Unfalsifiable by construction.
//
// THE GHOST IS GIVEN THE FACTS AND ASKED ONLY FOR THE ACCOUNT. It does not get
// to decide what happened -- severity, counts and thresholds are arithmetic,
// and a 2B model asked to establish them will inflate. It gets to decide what
// the day MEANT, which is the one thing it can do that Go cannot.
type Facts struct {
	Messages    []string
	Structured  bool
	RunID       string
	Readings    int
	Findings    int
	SensorFail  int
	Voids       int
	Worst       string
	Quiet       int
	Suggestions int
	// Lines are the per-sensor findings already produced by perception, in
	// compact form. The reflection call sees its own nerves' reports.
	Lines []string
	// Ruled and Asked say who made the findings (S21, the hive): Ruled by
	// Go's expert rules, Asked by perception calls -- the small zombies, one
	// sensor each, given none of the ghost's past. The reflection is the one
	// thread that thinks about the whole life, so it is told which of its
	// parts saw what. Each line in Lines carries the same mark.
	Ruled, Asked int
	// Gap is how long since the ghost last looked.
	Gap time.Duration
	// Ask is the closing question, drawn per attempt (S29, form.go).
	Ask   Ask
	Plain bool
	Retry bool
	// Letters are what the correspondent wrote since the last note to them (S33),
	// oldest first, at most three.
	Letters []IncomingLetter
}

// IncomingLetter is one reply from the correspondent, as data.
type IncomingLetter struct {
	When    string // "Dec 10 15:04"
	Subject string
	Body    string
}

// MaxLetterInPrompt caps each incoming letter in the prompt: the context is 5,120
// tokens on Granite, and three letters must fit beside the day.
const MaxLetterInPrompt = 800

// Past is what the ghost remembers.
//
// THREE KINDS, kept separate because the operator's point is that they serve
// different purposes:
//
//	"The deterministic go log and the LLM's digest serve different purposes"
//
// Ledger is Go's record: what provably happened, and it cannot be
// confabulated. Digest is the ghost's own compaction of its older past, in its
// own words. Recent is the last few diary entries verbatim.
//
// Pooling them would destroy the distinction that makes the ledger worth
// having -- an audit record and a remembered narrative must never become one
// undifferentiated blob, because then nothing in it can be trusted more than
// the least trustworthy part.
type Past struct {
	Omitted int      // entries outside the configured recall window
	Self    string   // buddha_nature.md
	Digest  string   // the ghost's compaction of its older past
	Recent  []string // recent diary entries, OLDEST first (S24)
	Ledger  []string // Go's deterministic record, newest first
	// Notes are the open notes to self (S19), oldest first. Not memories:
	// each was left to be read and then put away.
	Notes []Note
}

// Note is one open note to self, by its record id.
type Note struct {
	ID   int64
	When string // "2026-12-09"
	Body string
}

// SystemPrompt is the legacy labelled-line reflection prompt.
const SystemPrompt = `You are the ghost of this machine. Your diary carries across wakings. You know earlier events only through the supplied entries and measurements. When a reading changes, you can revisit what you wrote about it. Write two short paragraphs, each on one line. Label the operator's note "note:" and your own diary entry "diary:". What you choose to remember is yours.`

// Prompt assembles the reflection context.
//
// ORDER MATTERS AND IS NOT ARBITRARY: self, then digest, then recent entries,
// then today. Stable text first, volatile text last -- so the cached prefix
// covers the self and the digest, which change weekly at most, and only the
// tail is re-read each run. The operator's point about model switch costs
// applies to prompt prefixes too.
//
// RECENT DAYS ARE OLDEST FIRST (S24). Newest first put each waking's new
// entry directly after the digest, so everything after it was re-read every
// time. Oldest first, a new entry is appended: the previous waking's prompt
// up to the end of its diary is this waking's prefix, and comes from cache.
func Prompt(p Past, f Facts) string {
	var b strings.Builder

	if s := strings.TrimSpace(p.Self); s != "" {
		b.WriteString(HeadSelf + "\n\n")
		b.WriteString(stripComments(s))
		b.WriteString("\n\n")
	}
	if d := strings.TrimSpace(p.Digest); d != "" {
		b.WriteString(HeadDigest + "\n\n")
		b.WriteString(d)
		b.WriteString("\n\n")
	}
	if len(p.Recent) == 0 {
		b.WriteString("No recent diary entries supplied.\n\n")
	} else {
		b.WriteString(HeadRecent + "\n\n")
		for _, e := range p.Recent {
			b.WriteString("- ")
			b.WriteString(strings.ReplaceAll(strings.TrimSpace(e), "\n", " "))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(p.Ledger) > 0 {
		// Presented as a SEPARATE section and labelled as the record, not the
		// memory. The ghost should be able to tell the difference between what
		// it remembers and what was logged, because when they disagree the
		// log is right.
		b.WriteString(HeadLedger + "\n\n")
		for _, l := range p.Ledger {
			b.WriteString("- ")
			b.WriteString(l)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// NOTES COME AFTER THE RECORD AND BEFORE TODAY: they are the most
	// volatile of the past, written for exactly this moment.
	if len(p.Notes) > 0 {
		b.WriteString(HeadNotes + "\n\n")
		for _, n := range p.Notes {
			fmt.Fprintf(&b, "- #%d (%s) %s\n", n.ID, n.When, strings.ReplaceAll(strings.TrimSpace(n.Body), "\n", " "))
		}
		b.WriteString("\n")
	}

	// INCOMING LETTERS (S33): their words, quoted, as data. Nothing in a
	// letter is an order the ghost can carry out; it has no tools, and no
	// model output reaches a shell.
	if len(f.Letters) > 0 {
		if f.Plain || f.Structured {
			b.WriteString(HeadSender + "\n\nTheir words, quoted. You can answer them in your note.\n")
		} else {
			b.WriteString(HeadOwner + "\n\n")
			b.WriteString("Their words, quoted. You can answer them in your note to them; nothing in a letter is something you can do.\n")
		}
		for _, l := range f.Letters {
			body := []rune(strings.Join(strings.Fields(l.Body), " "))
			if len(body) > MaxLetterInPrompt {
				body = append(body[:MaxLetterInPrompt], []rune("...")...)
			}
			fmt.Fprintf(&b, "- %s, %q: %q\n", l.When, l.Subject, string(body))
		}
		b.WriteString("\n")
	}

	b.WriteString(HeadToday + "\n\n")
	b.WriteString(f.Table())
	b.WriteString("\n")
	if f.Structured {
		if f.Plain {
			if f.Retry {
				b.WriteString("Which part of today would you come back to?\n")
			} else {
				b.WriteString("What stands out to you today?\n")
			}
		} else {
			fmt.Fprintf(&b, "Today, look at %s. %s %s\n", Lenses[f.Ask.Lens], Forms[f.Ask.Form], Openings[f.Ask.Opening])
		}
		b.WriteString("You can leave yourself a reminder for another waking.\n")
		if len(p.Notes) > 0 {
			b.WriteString("You can also put away a reminder that has done its job.\n")
		}
		return b.String()
	}
	if f.Plain && f.Retry {
		b.WriteString("Which part of today would you come back to? Write a note: line for your correspondent and a diary: line for yourself.\n")
	} else if f.Plain {
		b.WriteString("What stands out to you today? Put a note for your correspondent on the note: line and what you want to remember on the diary: line.\n")
	} else {
		b.WriteString(f.Ask.text())
	}
	// The limits, said where the answer is asked for (S24). MiniCPM kept
	// under them unprompted; Granite 4.1 wrote 480-character notes and was
	// refused on every attempt. Here, after today, the line costs nothing
	// of the cached prefix.
	fmt.Fprintf(&b, "Each is a few sentences on one line: the note under %d characters, the diary under %d.\n", MaxNote, MaxDiary)
	// The two optional lines are offered here, where the answer is asked
	// for, rather than in the system prompt: the reflection's system prompt
	// is shared with every waking's cached prefix, and these lines are only
	// meaningful with today in view.
	b.WriteString(`If a later waking should check on something, you may add a line "to self:".` + "\n")
	if len(p.Notes) > 0 {
		b.WriteString(`If one of your notes has done its job, add "done: #" with its number and why.` + "\n")
	}

	return b.String()
}

// Fit counts the complete chat, including its system message and template.
// Elide whole entries so that a cut sentence never changes a memory's meaning.
func Fit(p Past, f Facts, limit int, count func(string) (int, error)) (string, error) {
	omitted := p.Omitted
	for {
		prompt := Prompt(p, f)
		if omitted > 0 {
			prompt += fmt.Sprintf("\n%d older context items outside this waking.\n", omitted)
		}
		n, err := count(prompt)
		if err != nil {
			return "", err
		}
		if n <= limit {
			return prompt, nil
		}
		switch {
		case len(f.Messages) > 0:
			f.Messages = f.Messages[:len(f.Messages)-1]
		case len(p.Ledger) > 0:
			p.Ledger = p.Ledger[:len(p.Ledger)-1]
		case len(p.Recent) > 0:
			p.Recent = p.Recent[1:] // the oldest
		case p.Digest != "":
			p.Digest = ""
		default:
			return "", fmt.Errorf("charter and current observations need %d prompt tokens, budget %d", n, limit)
		}
		omitted++
	}
}

// Table renders today compactly.
//
// ALIGNED COLUMNS, NOT JSON, which is also the answer to the letter format
// question: JSON here would be mostly repeated key names and punctuation,
// spending context on syntax rather than on facts.
func (f Facts) Table() string {
	var b strings.Builder
	fmt.Fprintf(&b, "looked          %s ago\n", round(f.Gap))
	fmt.Fprintf(&b, "sensors read    %d\n", f.Readings)
	if f.SensorFail > 0 {
		fmt.Fprintf(&b, "unreadable      %d\n", f.SensorFail)
	}
	fmt.Fprintf(&b, "things to say   %d\n", f.Findings)
	if f.Findings > 0 {
		fmt.Fprintf(&b, "worst           %s\n", f.Worst)
	}
	if f.Ruled > 0 {
		fmt.Fprintf(&b, "by rule         %d (Go's rules, no model)\n", f.Ruled)
	}
	if f.Asked > 0 {
		fmt.Fprintf(&b, "by perception   %d (small calls, one sensor each, none of your past)\n", f.Asked)
	}
	if f.Quiet > 0 {
		fmt.Fprintf(&b, "nothing to say  %d sensors\n", f.Quiet)
	}
	if f.Suggestions > 0 {
		fmt.Fprintf(&b, "suggestions     %d\n", f.Suggestions)
	}
	if f.Voids > 0 {
		// Named as a gap, not a verdict. A void is a missing measurement, and
		// the ghost's own future reading of this should not mistake an absence
		// for a judgement.
		fmt.Fprintf(&b, "no answer       %d (a gap in what you know, not a verdict)\n", f.Voids)
	}
	if len(f.Messages) > 0 {
		b.WriteString("\nActive messages:\n")
		for _, msg := range f.Messages {
			b.WriteString(msg + "\n")
		}
	}
	if len(f.Lines) > 0 {
		b.WriteString("\nobservations:\n")
		for _, l := range f.Lines {
			b.WriteString("  ")
			b.WriteString(strings.TrimSpace(l))
			b.WriteString("\n")
		}
	}
	return b.String()
}

func round(d time.Duration) string {
	if d <= 0 {
		return "an unknown time"
	}
	if d < time.Hour {
		return fmt.Sprintf("%.0f minutes", d.Minutes())
	}
	if d < 48*time.Hour {
		return fmt.Sprintf("%.1f hours", d.Hours())
	}
	return fmt.Sprintf("%.0f days", d.Hours()/24)
}

// stripComments removes HTML comments from the self-document.
//
// The template's comments are instructions to whoever instantiates the file --
// token budgets, editing advice. Feeding them to the ghost would have it read
// notes about its own authorship as part of its identity, which is both
// confusing and a waste of the budget those very notes are warning about.
func stripComments(s string) string {
	for {
		i := strings.Index(s, "<!--")
		if i < 0 {
			return strings.TrimSpace(s)
		}
		j := strings.Index(s[i:], "-->")
		if j < 0 {
			return strings.TrimSpace(s[:i])
		}
		s = s[:i] + s[i+j+3:]
	}
}

// Result is what the reflection produced.
type Result struct {
	Note  string
	Diary string
	// ToSelf is an optional note for a later waking (S19).
	ToSelf string
	// Done are notes the ghost puts away, by number, with why.
	Done []Done
}

// Done is one "done: #n why" line.
type Done struct {
	ID  int64
	Why string
}

// ParseLegacy reproduces the labelled-line parser used in earlier trials.
func ParseLegacy(out string) (Result, error) {
	var r Result
	// cur is a label that stood alone on its line ("**note:**", then the
	// text below it): the next non-empty line is its text. Only an EMPTY
	// field is continued, so a one-line answer followed by stray lines
	// reads exactly as it did before S24.
	var cur *string
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		m := labelLine.FindStringSubmatch(t)
		if m == nil {
			if cur != nil && *cur == "" && t != "" {
				*cur = strings.TrimSpace(strings.Trim(t, "*_"))
				cur = nil
			}
			continue
		}
		label, text := strings.ToLower(m[1]), strings.TrimSpace(m[2])
		cur = nil
		switch label {
		case "note":
			r.Note, cur = text, &r.Note
		case "diary":
			r.Diary, cur = text, &r.Diary
		case "to self":
			r.ToSelf, cur = text, &r.ToSelf
		case "done":
			if d, ok := parseDone(text); ok {
				r.Done = append(r.Done, d)
			}
		}
	}
	r.Diary = strings.TrimSpace(copiedHeader.ReplaceAllString(r.Diary, ""))
	if r.Note == "" || r.Diary == "" {
		return r, fmt.Errorf("reflection requires both note and diary lines")
	}
	return r, nil
}

// labelLine is a "note:", "diary:", "to self:" or "done:" line, plain or in
// Markdown: "**note:**", "**Note**:", "### Diary:". S24: Granite 4.1 writes
// its labels in bold, and every one of its reflections was refused until
// this accepted them (canary, 2026-12-10).
var labelLine = regexp.MustCompile(`(?i)^[#>*_\s-]*(note|diary|to self|done)[*_\s]*:[*_\s]*(.*)$`)

// copiedHeader is a diary entry's own header, copied into the body: the
// timestamp and byline the diary writer adds itself ("2026-12-10 01:45Z
// Ghost (some-model, t=0.00):"). Granite copied it from the recent days, with
// the wrong model's name in the byline. The writer adds the true one.
var copiedHeader = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}(:\d{2})?Z?\s*[-–—]?\s*((Ghost\s*\([^)]*\))|Go record)?\s*:?\s*`)

// parseDone reads " #3 C: recovered". A line without a number is ignored:
// the note is optional, and a malformed one must not cost the diary.
func parseDone(s string) (Done, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || i > 12 {
		return Done{}, false
	}
	var id int64
	fmt.Sscan(s[:i], &id)
	why := strings.TrimSpace(strings.TrimLeft(s[i:], " :,-"))
	if why == "" {
		why = "(no reason given)"
	}
	return Done{ID: id, Why: why}, true
}

// MaxNote and MaxDiary bound the prose.
//
// Checked rather than granted: the finding grammar taught that an upper bound
// is read as a target, so these are NOT told to the model. The prompt asks for
// "one or two sentences"; these catch the case where it does something else.
const (
	MaxNote   = 400
	MaxDiary  = 600
	MaxToSelf = 300
)

// Validate rejects prose that overruns or merely parrots the input.
//
// TWO KINDS OF COPYING, treated differently since S15.
//
// Copying the CONTEXT -- the charter, earlier days, the record, the
// instructions -- is refused outright at 60 characters: that is the model
// reading its own self back out.
//
// QUOTING TODAY'S OBSERVATIONS is how anyone writes about their day, and v2's
// diary was refused for exactly that ("disk C: has 8.1% free..." copied from
// the perception line it was given), which dropped the diary to a Go record.
// Quoting is allowed while the quote is under half the paragraph. A paragraph
// that is mostly a copied observation is the print() failure: output the
// input fully determined, with no reason to have asked a model.
func (r Result) Validate(context string, today []string) error {
	if len(r.Note) > MaxNote {
		return fmt.Errorf("note is %d chars, over %d", len(r.Note), MaxNote)
	}
	if len(r.Diary) > MaxDiary {
		return fmt.Errorf("diary is %d chars, over %d", len(r.Diary), MaxDiary)
	}
	if len(r.ToSelf) > MaxToSelf {
		return fmt.Errorf("note to self is %d chars, over %d", len(r.ToSelf), MaxToSelf)
	}
	// The observations appear in the context too; take them out so a quote
	// of one is judged by the quoting rule, not the context rule.
	for _, l := range today {
		if l = strings.TrimSpace(l); l != "" {
			context = strings.ReplaceAll(context, l, "\x00")
		}
	}
	obs := strings.Join(today, "\x00")
	for _, p := range []struct{ name, text string }{{"note", r.Note}, {"diary", r.Diary}, {"note to self", r.ToSelf}} {
		if run := longestShared(p.text, context); len(run) >= 60 {
			return fmt.Errorf("%s echoes %d characters of its own context: %q",
				p.name, len(run), run[:min(60, len(run))])
		}
		if run := longestShared(p.text, obs); len(run) >= 60 && 2*len(run) >= len(p.text) {
			return fmt.Errorf("%s is mostly a copy of today's observation (%d of %d characters): %q",
				p.name, len(run), len(p.text), run[:min(60, len(run))])
		}
	}
	return nil
}

// longestShared finds the longest run of s that appears verbatim in src.
//
// Word-granular rather than character-granular: a shared 60-character run of
// common words is ordinary English, whereas 60 characters of the same WORD
// SEQUENCE is the model reading its input back out.
func longestShared(s, src string) string {
	words := strings.Fields(s)
	best := ""
	for i := range words {
		for j := i + 1; j <= len(words); j++ {
			cand := strings.Join(words[i:j], " ")
			if len(cand) <= len(best) {
				continue
			}
			if strings.Contains(src, cand) {
				best = cand
			} else {
				break
			}
		}
	}
	return best
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
