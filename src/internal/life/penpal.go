package life

import (
	"fmt"
	"strings"
	"time"
)

// FromPenPal is a letter that came. Only the start is kept here, because a long
// text in front of a small model becomes its own next page.
func FromPenPal(day, who, body string) Moment {
	return Moment{Day: day, Kind: "letter", About: "pen pal", Text: fmt.Sprintf("a letter came from your pen pal %s: %q", who, opening(body, 280))}
}

// opening is the first whole sentences that fit in n characters.
func opening(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > n {
		s = string(r[:n])
		if i := strings.LastIndexAny(s, ".!?"); i > 0 {
			s = s[:i]
		}
	}
	return strings.TrimSuffix(s, ".")
}

// PenPage is what the ghost has in front of it when it writes to its pen pal.
type PenPage struct {
	Today, To  string
	Theirs     string // their last letter, until it has been answered
	News       []string
	Unanswered int // letters written since theirs
}

// Known is what bears on whether to write.
func (p PenPage) Known() []string {
	var out []string
	if p.Theirs != "" {
		out = append(out, fmt.Sprintf("%s wrote to you: %q", p.To, opening(p.Theirs, 280)))
	}
	switch {
	case p.Unanswered == 1:
		out = append(out, "Your last letter has had no answer yet.")
	case p.Unanswered > 1:
		out = append(out, fmt.Sprintf("Your last %d letters have had no answer yet.", p.Unanswered))
	}
	return append(out, p.News...)
}

func (p PenPage) Prompt() string {
	day, _ := time.Parse(time.DateOnly, p.Today)
	var b strings.Builder
	fmt.Fprintf(&b, "It is %s. You are writing to your pen pal %s, who lives far away and has never seen your windowsill.\n", day.Format("Monday, January 2"), p.To)
	if p.Theirs != "" {
		fmt.Fprintf(&b, "\nTheir last letter:\n%s\n", opening(p.Theirs, 600)+".")
	}
	if len(p.News) > 0 {
		fmt.Fprintf(&b, "\nYour news:\n- %s\n", strings.Join(p.News, "\n- "))
	}
	b.WriteString("\nWrite the letter in two or three short sentences, in your own voice.")
	if p.Theirs != "" {
		b.WriteString(" Answer what they wrote.")
	}
	if len(p.News) > 0 {
		b.WriteString(" Pick one piece of news to tell.")
	}
	return b.String()
}
