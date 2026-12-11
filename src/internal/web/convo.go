package web

import (
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/md"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// THE CONVERSATION, PART BY PART.
//
// A waking's stored prompt is one string, but it was built from parts, and
// the operator's question is which parts a given bot had:
//
//	system prompt | who it is | what it remembers | the task | its tools
//
// A bot that was given a task and nothing of itself, no charter and no
// diary, has only its weights for an identity. The operator calls that a
// ZOMBIE, and the page has to make one obvious, because the whole design
// (DESIGN.md, "the self is in files") assumes the files are there.
//
// The split uses the headings the builders write (reflect.Head*,
// runbook.PromptLead, store.PromptSeparator), never a guess at wording.
// Text the split does not recognise stays inside the part before it, so
// nothing is dropped: the parts always add back up to the prompt.

// Part kinds. Kept short: they are CSS classes too.
const (
	partSystem = "system" // the system message: the job and the answer's format
	partSelf   = "self"   // the charter, buddha_nature.md
	partMemory = "memory" // days.md, the digest
	partRecord = "record" // the ledger: measured, not remembered
	partTask   = "task"   // what to look at now
	partTools  = "tools"  // the runbook's responses the bot may choose from
)

type section struct{ head, kind, title string }

var selfSection = section{reflect.HeadSelf, partSelf, "the charter"}

// The headings each builder writes after the charter. Only one builder's set
// is looked for in a prompt, so a heading the charter happens to contain is
// not mistaken for one the other builder would have written.
var (
	reflectionSections = []section{
		{reflect.HeadDigest, partMemory, "what it has come to know"},
		{reflect.HeadRecent, partMemory, "its recent days"},
		{reflect.HeadRecentS20, partMemory, "its recent days"},
		{reflect.HeadLedger, partRecord, "past runs, as logged"},
		{reflect.HeadNotes, partMemory, "notes it left itself"},
		{reflect.HeadOwner, partRecord, "correspondence"},
		{reflect.HeadSender, partRecord, "correspondence"},
		{reflect.HeadToday, partTask, "today"},
	}
	reckoningSections = []section{
		{reflect.HeadCarried, partMemory, "what it carried forward"},
		{reflect.HeadWeekDiary, partMemory, "its diary this week"},
		{reflect.HeadWeekRecord, partTask, "the week, counted"},
	}
)

// promptParts splits a stored prompt into its parts, in order.
func promptParts(prompt string) []PromptPart {
	sys, user, ok := strings.Cut(prompt, store.PromptSeparator)
	if !ok {
		return []PromptPart{newPart(partTask, "the prompt", prompt)}
	}
	type cut struct {
		at          int
		kind, title string
	}
	var cuts []cut
	// The charter comes first and is free text the operator wrote, so a later
	// heading could appear inside it: those are taken at their LAST
	// occurrence. The charter's own heading is taken at its FIRST, because
	// buddha_nature.md opens with the same words.
	//
	// What this cannot handle: a charter containing one of its builder's
	// headings that the builder left out this time (no diary entries, say).
	// The text is then labelled wrongly, never lost; recording the parts at
	// build time would remove the guess, but stored prompts predate that.
	if at := lineAt(user, selfSection.head, false, true); at >= 0 {
		cuts = append(cuts, cut{at, selfSection.kind, selfSection.title})
	}
	family := reflectionSections
	if lineAt(user, reflect.HeadWeekRecord, true, true) >= 0 {
		family = reckoningSections
	}
	for _, s := range family {
		if at := lineAt(user, s.head, true, true); at >= 0 {
			cuts = append(cuts, cut{at, s.kind, s.title})
		}
	}
	if strings.HasPrefix(user, "sensor: ") {
		cuts = append(cuts, cut{0, partTask, "the measurements"})
	}
	// S18: the rest of the run, as numbers, after the sensor's own block.
	if at := lineAt(user, expert.PromptHead, true, true); at >= 0 {
		cuts = append(cuts, cut{at, partRecord, "the rest of this look"})
	}
	if at := lineAt(user, runbook.PromptLead, true, false); at >= 0 {
		cuts = append(cuts, cut{at, partTools, "the runbook's responses"})
	}
	// Order by position; a cut at the same place as another is a duplicate.
	for i := 1; i < len(cuts); i++ {
		for j := i; j > 0 && cuts[j].at < cuts[j-1].at; j-- {
			cuts[j], cuts[j-1] = cuts[j-1], cuts[j]
		}
	}
	parts := []PromptPart{newPart(partSystem, "the job and the answer's shape", sys)}
	if len(cuts) == 0 || cuts[0].at > 0 {
		end := len(user)
		if len(cuts) > 0 {
			end = cuts[0].at
		}
		if t := user[:end]; strings.TrimSpace(t) != "" {
			parts = append(parts, newPart(partTask, "the prompt", t))
		}
	}
	for i, c := range cuts {
		if i > 0 && c.at == cuts[i-1].at {
			continue
		}
		end := len(user)
		if i+1 < len(cuts) {
			end = cuts[i+1].at
		}
		parts = append(parts, newPart(c.kind, c.title, user[c.at:end]))
	}
	return parts
}

// lineAt finds a line that is (whole) or starts with (!whole) s, and returns
// the offset of the line's start, or -1.
func lineAt(text, s string, last, whole bool) int {
	at := -1
	for i := 0; i <= len(text); {
		j := strings.Index(text[i:], s)
		if j < 0 {
			break
		}
		p := i + j
		end := p + len(s)
		if (p == 0 || text[p-1] == '\n') && (!whole || end == len(text) || text[end] == '\n') {
			at = p
			if !last {
				return at
			}
		}
		i = p + 1
	}
	return at
}

func newPart(kind, title, text string) PromptPart {
	return PromptPart{Kind: kind, Title: title, Bytes: len(text), Text: text,
		Html: string(md.Render(text)), Stable: kind == partSystem || kind == partSelf}
}

// zombie reports a bot that was given no self: no charter and no memory.
func zombie(parts []PromptPart) bool {
	for _, p := range parts {
		if p.Kind == partSelf || p.Kind == partMemory {
			return false
		}
	}
	return true
}
