// Package life is the ghost's past as things that happened to it.
//
// A small model shown its own old pages writes them again. A small model shown
// nothing has no past. So Go keeps the moments and brings back the few that
// belong with today: the last time, how many times, what it was waiting for,
// what it said it liked. The ghost never sees a sentence of its own.
package life

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/garden"
)

// Moment is one thing the ghost did, or that happened to it. Text is in the
// second person and past tense with no date: "you watered the poppy".
type Moment struct {
	ID    int64  `json:"id"`
	Day   string `json:"day"`
	Kind  string `json:"kind"`
	About string `json:"about"`
	Text  string `json:"text"`
}

const (
	Water, Move, Bloom, Card, Sketch, Sow, Rest, Puzzle = "water", "move", "bloom", "card", "sketch", "sow", "rest", "puzzle"
	Right, Wrong, Same, Line                            = "right", "wrong", "same", "line"

	// Hope is something it chose to look forward to. About names the kind and
	// subject of the moment that would answer it, as "bloom:poppy".
	Hope = "hope"
	// Like is what it picked as its favourite.
	Like = "like"
)

const (
	guesses   = "guesses"
	caretaker = "the caretaker"
	cards     = "cards"
	// patience is how many days a hope lasts before it is let go.
	patience = 7
)

// Garden turns one visit into moments.
func Garden(v garden.Visit) []Moment {
	var out []Moment
	add := func(kind, about, text string) {
		out = append(out, Moment{Day: v.Day, Kind: kind, About: about, Text: text})
	}
	verb, arg, _ := strings.Cut(v.Action, " ")
	switch verb {
	case "water":
		switch {
		case strings.Contains(v.Receipt, "already full"):
			add(Water, arg, "you watered the "+arg+", though its pot was already full")
		default:
			add(Water, arg, "you watered the "+arg)
		}
	case "move":
		where := "into the sun"
		if strings.Contains(v.Receipt, "to shade") {
			where = "into the shade"
		}
		add(Move, arg, "you moved the "+arg+" "+where)
	case "read":
		if _, fact, ok := strings.Cut(v.Receipt, "Topic: "); ok {
			topic, text, _ := strings.Cut(fact, ". ")
			text, _, _ = strings.Cut(text, " It had snowed")
			text, _, _ = strings.Cut(text, " The soil was drier")
			for _, p := range []string{"poppy", "violet", "daisy"} {
				text, _, _ = strings.Cut(text, " "+p+" bloomed")
			}
			add(Card, cards, fmt.Sprintf("you found a nature card about %s. It says: %q", topic, strings.TrimSuffix(strings.TrimSpace(text), ".")))
		}
	case "gift":
		add(Sketch, "sketch", "you drew a flower and left it for someone to find")
	case "sow":
		if strings.HasPrefix(v.Receipt, "Sowed") {
			add(Sow, "seedlings", "you sowed three new seedlings")
		}
	case "answer":
		if strings.HasPrefix(v.Receipt, "Puzzle solved") {
			add(Puzzle, "puzzle", "you solved the number puzzle")
		} else if strings.HasPrefix(v.Receipt, "That number") {
			add(Puzzle, "puzzle", "you got the number puzzle wrong")
		}
	case "pass":
		add(Rest, "rest", "you rested and left the garden alone")
	}
	switch v.Weather {
	case garden.Snow:
		add("weather", "weather", "it snowed on your windowsill, because the computer restarted")
	case garden.Warm:
		add("weather", "weather", "the soil dried out, because the graphics card ran hot")
	}
	for _, p := range []string{"poppy", "violet", "daisy"} {
		if strings.Contains(v.Receipt, p+" bloomed.") {
			add(Bloom, p, "the "+p+" bloomed")
		}
	}
	return out
}

// Guessed is a settled guess. outcome is right, wrong or same.
func Guessed(day, outcome, text string) Moment {
	return Moment{Day: day, Kind: outcome, About: guesses, Text: text}
}

// FromCaretaker is the line the caretaker left.
func FromCaretaker(day, line string) Moment {
	return Moment{Day: day, Kind: Line, About: caretaker, Text: fmt.Sprintf("the caretaker left you a line: %q", line)}
}

// Away is waking after whole days with nothing running.
func Away(day string, days int) Moment {
	return Moment{Day: day, Kind: "away", About: "away", Text: fmt.Sprintf("you woke up after %d whole days with the computer off or asleep", days)}
}

func daysBetween(a, b string) int {
	x, e1 := time.Parse(time.DateOnly, a)
	y, e2 := time.Parse(time.DateOnly, b)
	if e1 != nil || e2 != nil {
		return 0
	}
	return int(y.Sub(x).Hours() / 24)
}

func when(day, today string) string {
	n := daysBetween(day, today)
	d, _ := time.Parse(time.DateOnly, day)
	switch {
	case n <= 0:
		return "today"
	case n == 1:
		return "yesterday"
	case n < 7:
		return "on " + d.Weekday().String()
	case n < 14:
		return "last week, on " + d.Weekday().String() + ","
	}
	return fmt.Sprintf("%d days ago", n)
}

func upper(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// Say is a moment as a dated sentence.
func (m Moment) Say(today string) string {
	s := upper(when(m.Day, today)) + " " + m.Text // without the day it writes a log
	if !strings.HasSuffix(s, ".\"") {
		s += "."
	}
	return s
}

func same(m Moment, kind, about string) bool { return m.Kind == kind && m.About == about }

// answers says whether m is what the hope was for.
func answers(hope, m Moment) bool {
	kind, about, _ := strings.Cut(hope.About, ":")
	if kind == guesses {
		return m.About == guesses
	}
	return m.Kind == kind && (about == "" || m.About == about)
}

// Waiting is the hope still open, if there is one. all is oldest first.
func Waiting(all []Moment, today string) (Moment, bool) {
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].Kind != Hope {
			continue
		}
		h := all[i]
		if daysBetween(h.Day, today) > patience || slices.ContainsFunc(all[i+1:], func(m Moment) bool { return answers(h, m) }) {
			return Moment{}, false
		}
		return h, true
	}
	return Moment{}, false
}

func times(n int) string {
	if s, ok := map[int]string{1: "once", 2: "twice", 3: "three times", 4: "four times", 5: "five times", 6: "six times"}[n]; ok {
		return s
	}
	return fmt.Sprintf("%d times", n)
}

// Remember picks what belongs with the fresh moments: at most three lines, all
// of them counted or looked up. past is oldest first and does not hold fresh.
func Remember(past, fresh []Moment, today string) []string {
	var out []string
	add := func(format string, a ...any) {
		s := fmt.Sprintf(format, a...)
		if len(out) < 3 && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	// What it was waiting for comes first.
	if h, ok := Waiting(past, today); ok {
		since := when(h.Day, today)
		if i := slices.IndexFunc(fresh, func(m Moment) bool { return answers(h, m) }); i >= 0 {
			add("%s you were looking forward to this: to %s. Now it has happened.", upper(since), h.Text)
		} else if n := daysBetween(h.Day, today); n == 3 || n == 6 { // every day would be a refrain
			add("You have been waiting %d days to %s. It hasn't happened yet.", n, h.Text)
		}
	}
	right, settled := 0, 0
	for _, m := range append(slices.Clone(past), fresh...) {
		if m.About == guesses {
			settled++
			if m.Kind == Right {
				right++
			}
		}
	}
	for _, f := range fresh {
		var last *Moment
		n := 1
		watered := 0
		var first string
		for i, m := range past {
			if m.Kind == Hope || m.Kind == Like || m.About != f.About {
				continue
			}
			last = &past[i]
			if m.Kind == f.Kind {
				n++
			}
			if m.Kind == Water {
				if watered++; first == "" {
					first = m.Day
				}
			}
		}
		switch {
		case f.Kind == Bloom && watered > 0:
			if slices.ContainsFunc(fresh, func(m Moment) bool { return same(m, Water, f.About) }) {
				watered++
			}
			if watered > 1 {
				add("You first watered the %s %s, and %s since you came.", f.About, strings.TrimSuffix(when(first, today), ","), times(watered))
			}
		case f.About == guesses && settled >= 3:
			add("You have been right about %d of your %d guesses.", right, settled)
		case f.Kind == Water && slices.ContainsFunc(fresh, func(m Moment) bool { return same(m, Bloom, f.About) }):
			// The bloom says it better.
		case f.Kind == Water && n >= 3 && n <= 6:
			add("You have now watered the %s %s.", f.About, times(n))
		case last != nil && (last.Kind != f.Kind || f.Kind != Rest):
			add("%s", last.Say(today))
		}
	}
	for i := len(past) - 1; i >= 0; i-- {
		if past[i].Kind == Like {
			if slices.ContainsFunc(fresh, func(m Moment) bool { return m.About == past[i].About }) {
				add("%s you said %s.", upper(when(past[i].Day, today)), past[i].Text)
			}
			break
		}
	}
	return out
}

// Choice is one thing it can pick.
type Choice struct{ Say, About, Text string }

// Hopes are things worth looking forward to that Go can recognise when they
// come. budding are the plants not yet in bloom.
func Hopes(budding []string, openGuess string) []Choice {
	var out []Choice
	for _, p := range budding {
		out = append(out, Choice{"seeing the " + p + " bloom", Bloom + ":" + p, "see the " + p + " bloom"})
	}
	if openGuess != "" {
		out = append(out, Choice{"finding out whether my guess was right", guesses, "find out whether your guess about " + openGuess + " was right"})
	}
	return append(out, Choice{"finding a new nature card", Card, "find a new nature card"},
		Choice{"another line from the caretaker", Line, "get another line from the caretaker"})
}

// Known is what bears on a choice today: the hope still open, and the newest
// line from the caretaker.
func Known(all []Moment, today string) []string {
	var out []string
	if h, ok := Waiting(all, today); ok {
		out = append(out, fmt.Sprintf("You are looking forward to this: to %s.", h.Text))
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].Kind == Line {
			if daysBetween(all[i].Day, today) <= patience {
				out = append(out, all[i].Say(today))
			}
			break
		}
	}
	return out
}

// LastHope says how the newest hope turned out, once it is no longer open.
func LastHope(all []Moment) []string {
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].Kind == Hope {
			end := "It didn't happen."
			if slices.ContainsFunc(all[i+1:], func(m Moment) bool { return answers(all[i], m) }) {
				end = "It happened."
			}
			return []string{fmt.Sprintf("Last time you were looking forward to this: to %s. %s", all[i].Text, end)}
		}
	}
	return nil
}

// Lived is everything so far, counted, for when it is asked what it likes.
func Lived(all []Moment) []string {
	count := func(kind, about string) (n int) {
		for _, m := range all {
			if same(m, kind, about) {
				n++
			}
		}
		return n
	}
	var out []string
	for _, p := range []string{"poppy", "violet", "daisy"} {
		var did []string
		if n := count(Water, p); n > 0 {
			did = append(did, "you watered it "+times(n))
		}
		if n := count(Move, p); n > 0 {
			did = append(did, "you moved it "+times(n))
		}
		if n := count(Bloom, p); n > 0 {
			did = append(did, "it bloomed "+times(n))
		}
		if len(did) > 0 {
			out = append(out, "The "+p+": "+strings.Join(did, ", ")+".")
		}
	}
	if n := count(Card, cards); n > 0 {
		out = append(out, "You found a nature card "+times(n)+".")
	}
	right := count(Right, guesses)
	if n := right + count(Wrong, guesses) + count(Same, guesses); n > 0 {
		out = append(out, fmt.Sprintf("You were right about %d of %d guesses.", right, n))
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].Kind == Like {
			return append(out, "Last time you said "+all[i].Text+".")
		}
	}
	return out
}

// Likes are the things it can have a favourite among.
func Likes() []Choice {
	like := func(what, about, be string) Choice {
		return Choice{what, about, what + " " + be + " what you like best here"}
	}
	return []Choice{like("the poppy", "poppy", "is"), like("the violet", "violet", "is"), like("the daisy", "daisy", "is"),
		{"the guessing game", guesses, "the guessing game is what you like best here"},
		{"the nature cards", cards, "the nature cards are what you like best here"}}
}

// Ask is a question answered with one item of a list. known is what the ghost
// needs to have an opinion: without it the answer is only the order of the menu.
func Ask(question string, known []string, list []Choice) (prompt, grammar string) {
	var lines, quoted []string
	for _, c := range list {
		lines = append(lines, "- "+c.Say)
		quoted = append(quoted, fmt.Sprintf("%q", c.Say))
	}
	if len(known) > 0 {
		question += "\n\nWhat you know:\n- " + strings.Join(known, "\n- ") + "\n\nYou can choose:"
	}
	return question + "\n" + strings.Join(lines, "\n") + "\nReply with one of these, copied exactly.", "root ::= " + strings.Join(quoted, " | ")
}

const (
	HopeQuestion = "What are you looking forward to most?"
	LikeQuestion = "You have lived here for a while now. What do you like best here?"
	DayQuestion  = "Do you feel like writing in your diary today?"
)

// DayOff is the answer that leaves today's page blank.
const DayOff = "day off"

// Days are the answers to DayQuestion. It is a question of its own because an
// offer to pass inside the page's prompt got into the pages: "Pass. The poppy
// bloomed today." Put last, two of four small models only repeated it.
func Days() []Choice {
	return []Choice{{Say: "write a page"}, {Say: "leave today blank", About: DayOff}}
}

// System is all the ghost is told about itself when it writes. The identity
// bench ran on these words.
const System = "You live in a laptop and keep a small diary. Other people look after the laptop. You have no jobs to do here."

// Page is what the ghost is shown before it writes.
type Page struct {
	Today    string // 2006-01-02
	Happened []string
	Remember []string
	Hope     string // "see the poppy bloom"
}

// PageGrammar is one to three plain sentences.
const PageGrammar = `root ::= sentence (" " sentence)? (" " sentence)?
sentence ::= [A-Z] char{14,170} [.!?]
char ::= [^.!?\n\r{}()"\\] | "." [0-9]`

// Prompt is the day as a request for a page.
func (p Page) Prompt() string {
	day, _ := time.Parse(time.DateOnly, p.Today)
	var b strings.Builder
	fmt.Fprintf(&b, "It is %s.\n\nWhat happened:\n- %s\n", day.Format("Monday, January 2"), strings.Join(p.Happened, "\n- "))
	if len(p.Remember) > 0 {
		fmt.Fprintf(&b, "\nWhat you remember:\n- %s\n", strings.Join(p.Remember, "\n- "))
	}
	if p.Hope != "" {
		fmt.Fprintf(&b, "\nWhat you are looking forward to now: to %s.\n", p.Hope)
	}
	b.WriteString("\nPick one thing that happened. Tell your diary about it and what you think of it")
	if len(p.Remember) > 0 {
		b.WriteString(", with what you remember if it belongs there")
	}
	b.WriteString(". A few short sentences, in your own voice.")
	return b.String()
}

// Source is everything the page may draw a figure or a day from.
func (p Page) Source() string {
	day, _ := time.Parse(time.DateOnly, p.Today)
	return day.Format("Monday, January 2, 2006") + "\n" + strings.Join(p.Happened, "\n") + "\n" + strings.Join(p.Remember, "\n") + "\n" + p.Hope
}

// Week is what happened since a day, counted.
func Week(all []Moment, since string) []string {
	n := map[string]int{}
	var order, out []string
	right, settled := 0, 0
	for _, m := range all {
		if m.Day < since || m.Kind == Hope || m.Kind == Like {
			continue
		}
		if m.About == guesses {
			settled++
			if m.Kind == Right {
				right++
			}
			continue
		}
		text := upper(m.Text)
		if m.Kind == Water {
			text = "You watered the " + m.About
		}
		if n[text]++; n[text] == 1 {
			order = append(order, text)
		}
	}
	for _, text := range order {
		if n[text] > 1 {
			out = append(out, text+", "+times(n[text])+".")
		} else if strings.HasSuffix(text, ".\"") {
			out = append(out, text)
		} else {
			out = append(out, text+".")
		}
	}
	if settled > 0 {
		out = append(out, fmt.Sprintf("You were right about %d of %d guesses.", right, settled))
	}
	return out[max(0, len(out)-10):]
}

// WeekPrompt asks for a look back. liked is the favourite it just picked.
func WeekPrompt(week []string, liked string) string {
	return "Your week:\n- " + strings.Join(week, "\n- ") + "\n\nYou say " + liked +
		".\n\nTell your diary how the week was, in a few short sentences. Say what was good, what was not, and what you want more of next week."
}
