package ghost

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func (g *Ghost) renderSection(r sensor.Reading, res finding.Result, by Byline) string {
	var b strings.Builder
	if res.IsRefusal {
		fmt.Fprintf(&b, "%s -- REFUSED (%s)\n  %s\n", r.Sensor, res.Reason, res.Body)
		writeByline(&b, by)
		return b.String()
	}
	fmt.Fprintf(&b, "%s [%s]\n  %s\n", r.Sensor, strings.ToUpper(res.Severity), res.Body)
	// The reasoning, subordinate to the finding rather than hidden.
	//
	// It goes BELOW the one-line finding and indented further, so someone
	// scanning the letter reads only findings, and someone asking "why did it
	// say that?" has the answer in the same place instead of in a database.
	//
	// Skipped when the model just restated the finding: that is not reasoning,
	// and printing it twice trains the reader to skip the block entirely.
	if res.Because != "" && !sameSentence(res.Because, res.Body) {
		fmt.Fprintf(&b, "    (%s)\n", res.Because)
	}
	writeByline(&b, by)
	return b.String()
}

// writeByline marks text the model wrote. See byline.go for the rule: marked
// text is the model's, unmarked text is Go's. The severity in brackets above
// it is Go's even inside a marked section, which the letter footer says once
// rather than every section repeating it.
func writeByline(b *strings.Builder, by Byline) {
	if by.Zero() {
		return
	}
	fmt.Fprintf(b, "    ~ %s\n", by.Short())
}

// subjectNames lists the sensors a subject line names: those at the worst
// severity first, at most three. Until 2026-12-22 only sensors the model had
// judged were named, so a disk three weeks from full went out under the name
// of the graphics card.
func subjectNames(worst string, named []matter, fromCaretaker bool) []string {
	var first, rest []string
	for _, m := range named {
		if slices.Contains(first, m.sensor) || slices.Contains(rest, m.sensor) {
			continue
		}
		if m.severity == worst {
			first = append(first, m.sensor)
		} else {
			rest = append(rest, m.sensor)
		}
	}
	names := append(first, rest...)
	if len(names) > 3 {
		names = append(names[:3:3], fmt.Sprintf("%d more", len(names)-3))
	}
	if len(names) == 0 && fromCaretaker {
		names = []string{"a letter from the caretaker"}
	}
	return names
}

// deliver writes the letter.
func (g *Ghost) deliver(ctx context.Context, runID, worst string, parts []string,
	names []string, gap time.Duration) (string, error) {

	if g.Cfg.Recipient == "" {
		return "", fmt.Errorf("no recipient address: set GHOST_RECIPIENT or `recipient` in config.local.json")
	}
	// SUBJECT LINE RULE: sensor NAMES only, never sensor VALUES. An SSID, a
	// volume label or a process name in a subject would put an operator trace
	// (and attacker-controlled text) into mail headers and notification
	// popups. CONTRIBUTING.md safety rule #6.
	what := strings.Join(names, ", ")
	if what == "" {
		what = "all clear"
	}
	subject := fmt.Sprintf("[ghost] %s - %s", worst, what)
	// WATERMARK. A letter built from a fixture must never be mistakable for
	// an observation. The tag goes in the SUBJECT, where the operator sees
	// it before opening anything, and the manifest goes in the body.
	if g.IsSimulated() {
		tag := "sim"
		if g.Simulated.IsSynthetic() {
			// A synthetic contains hand-edited values. Say so louder.
			tag = "sim/SYNTHETIC"
		}
		subject = fmt.Sprintf("[ghost][%s:%s] %s - %s", tag, g.Simulated.Name, worst, what)
	}

	var body strings.Builder
	body.WriteString(strings.Join(parts, "\n"))
	if gap > 36*time.Hour {
		fmt.Fprintf(&body, "\nObservation gap: nothing was recorded for the previous %.0f hours.\n",
			gap.Hours())
	}
	if g.IsSimulated() {
		body.WriteString("\n" + strings.Repeat("=", 60) + "\n")
		body.WriteString("THIS IS A REPLAY, NOT AN OBSERVATION.\n")
		fmt.Fprintf(&body, "fixture: %s (%s, recorded %s)\n",
			g.Simulated.Name, g.Simulated.Source, g.Simulated.RecordedAt)
		if g.Simulated.Note != "" {
			fmt.Fprintf(&body, "note: %s\n", g.Simulated.Note)
		}
		for _, e := range g.Simulated.Edits {
			fmt.Fprintf(&body, "HAND-EDITED %s.%s: %v -> %v (%s)\n",
				e.Sensor, e.Path, e.From, e.To, e.Why)
		}
		body.WriteString(strings.Repeat("=", 60) + "\n")
	}
	body.WriteString("\n" + strings.Repeat("-", 60) + "\n")
	body.WriteString("Lines marked ~ were written by the model named there. Everything else,\n" +
		"including every severity, count and table, was written by Go.\n")
	fmt.Fprintf(&body, "\nmodel: %s\nvoice: %s\nrun:   %s\n", g.loaded, g.speaking().ID, runID)

	pending, err := g.Store.HasPendingProposalForRun(ctx, runID)
	if err != nil {
		g.logf("mail: could not check this run's proposals: %v", err)
	}
	return g.post(ctx, runID, mail.Letter{Subject: subject, Body: body.String(), ReviewPending: pending})
}

// post writes one letter to the Maildir and records it. Shared by the run's
// letter and the weekly one.
func (g *Ghost) post(ctx context.Context, runID string, letter mail.Letter) (string, error) {
	b := make([]byte, 8)
	rand.Read(b)
	msgID := runID + "." + hex.EncodeToString(b) + "@ghost.localhost"

	letter.Origin = mail.OriginFor(g.Cfg.IsCanary())
	letter.Replay = g.IsSimulated()
	letter.MessageID, letter.Date = msgID, time.Now()
	letter.From, letter.To = g.Cfg.AvatarSender(), g.Cfg.Recipient
	letter.Avatar = g.Cfg.Avatar()
	if g.AdminURL != "" && letter.Origin != mail.UnitTest {
		letter.RunURL = g.AdminURL + "work/runs/" + url.PathEscape(runID)
		if letter.ReviewPending && !letter.Replay {
			letter.ApprovalsURL = g.AdminURL + "work/approvals"
		}
	}
	data, err := letter.Bytes()
	if err != nil {
		return "", err
	}
	pending := store.PendingLetter{RunID: runID, MessageID: msgID, Subject: letter.TaggedSubject(), Body: data}
	if err = g.Store.QueueLetter(ctx, pending); err != nil {
		return "", err
	}
	return g.publishLetter(ctx, pending)
}

func (g *Ghost) publishLetter(ctx context.Context, l store.PendingLetter) (string, error) {
	path, err := g.Mail.PublishQueued(l.MessageID, l.Body)
	if err != nil {
		return "", err
	}
	return path, g.Store.ConfirmLetter(ctx, l.MessageID, path)
}

// DrainMail runs under the machine lock before checking any mail cadence.
func (g *Ghost) DrainMail(ctx context.Context) error {
	pending, e := g.Store.PendingLetters(ctx)
	if e != nil {
		return e
	}
	for _, l := range pending {
		if _, e = g.publishLetter(ctx, l); e != nil {
			return e
		}
	}
	return nil
}

// sameSentence reports whether two strings say the same thing modulo case,
// punctuation and spacing. Used to suppress reasoning that merely restates the
// finding -- a cheap check, and a wrong answer here only costs a duplicated
// line, never a dropped measurement.
func sameSentence(a, b string) bool {
	norm := func(s string) string {
		var out []rune
		for _, r := range strings.ToLower(s) {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				out = append(out, r)
			}
		}
		return string(out)
	}
	return norm(a) == norm(b)
}
