package reflect

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// THE ASK VARIES (S29).
//
// The operator, from a project with Mastodon bots: "It needs a variety of
// prompts in a combinatorial explosion of forms or else you get roughly the
// same thing day after day. A single prompt gets roughly, one response."
//
// Granite proved it on its first day as the default: asked the same question
// over the same diary, it rewrote its previous entry, the echo check refused
// it twice, and the day fell to Go's one-line record.
//
// So the closing ask is drawn from three independent sets: what to look at
// (Lenses), how to say it (Forms) and how to begin (Openings). 9 x 6 x 6 is
// 324 asks. The draw is Go's, seeded by the run and the attempt, so a retry
// after a refusal is asked a DIFFERENT question rather than the same one
// hotter -- the same prompt again mostly gets the same answer again.
//
// WHERE IT GOES. After today, at the very end, so the cached prefix (self,
// digest, days, record) is untouched by the draw.
//
// WHAT EVERY ASK KEEPS. "Say what you make of it" (the operator: a good
// entry says what the ghost makes of the day, not a list of figures), and
// the format and limits the parser and Validate depend on. A lens may only
// point at things the prompt actually holds: today's table, the record, the
// recent days, the notes. Nothing here invites the model to invent.

// Lenses: what to attend to today.
var Lenses = []string{
	"the reading that changed most since you last wrote, and why it might have",
	"what worries you most about this machine right now, and how much",
	"something that went well, however small",
	"something you are not sure of, and what would settle it",
	"how today compares with a day earlier in your entries",
	"which of your parts saw what today: the rules, the small calls, you",
	"what you would tell the owner if you sat down with them for a minute",
	"a habit of this machine you have noticed across your entries",
	"what you expect the next waking to find",
}

// Forms: how to say it, in the diary.
var Forms = []string{
	"Give one observation and one opinion.",
	"End the diary with a question you would like a later waking to answer.",
	"Write the diary in plain words, as if to a friend who knows nothing about computers.",
	"Keep the diary to two sentences.",
	"Compare one thing now with one thing earlier.",
	"Say what you would do about it if it were up to you.",
}

// Openings: how the diary begins.
var Openings = []string{
	"Begin the diary with the thing you care about most today.",
	"Begin the diary with how long it has been since you last looked.",
	"Begin the diary with what you expected to find.",
	"Begin the diary with a question.",
	"Begin the diary with one word for the day, then explain it.",
	"Begin the diary with the owner.",
}

// Ask is one draw: an index into each set.
type Ask struct{ Lens, Form, Opening int }

// Draw picks the ask for a run and an attempt. Deterministic, so the
// waking's recorded prompt and a replay agree; varied, because run IDs are.
func Draw(runID string, attempt int) Ask {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s\x00%d", runID, attempt)
	n := h.Sum64()
	a := Ask{Lens: int(n % uint64(len(Lenses)))}
	n /= uint64(len(Lenses))
	a.Form = int(n % uint64(len(Forms)))
	n /= uint64(len(Forms))
	a.Opening = int(n % uint64(len(Openings)))
	return a
}

// ID names the draw in logs and tests: "lens 3, form 1, opening 5".
func (a Ask) ID() string {
	return fmt.Sprintf("lens %d, form %d, opening %d", a.Lens, a.Form, a.Opening)
}

// text is the ask as the model reads it.
func (a Ask) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Today, look at %s. Say what you make of it, not only what was measured.\n", Lenses[a.Lens%len(Lenses)])
	b.WriteString("Leave a note for the owner and a diary entry for yourself. ")
	b.WriteString(Forms[a.Form%len(Forms)] + " ")
	b.WriteString(Openings[a.Opening%len(Openings)] + "\n")
	b.WriteString("Do not repeat an earlier entry: if nothing has changed, say what you make of that.\n")
	return b.String()
}
