package ghost

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func (g *Ghost) renderSection(r sensor.Reading, res finding.Result) string {
	var b strings.Builder
	if res.IsRefusal {
		fmt.Fprintf(&b, "%s -- REFUSED (%s)\n  %s\n", r.Sensor, res.Reason, res.Body)
		return b.String()
	}
	fmt.Fprintf(&b, "%s [%s]\n  %s\n", r.Sensor, strings.ToUpper(res.Severity), res.Body)
	return b.String()
}

// deliver writes the letter.
//
// The body ends with the RAW MEASUREMENTS. That footer is not padding: it lets
// the operator check the model's claim against ground truth without opening
// SQLite, which is the same reason schema.sql keeps readings separate from
// findings. A letter the operator cannot audit is a letter they have to trust.
func (g *Ghost) deliver(ctx context.Context, runID, worst string, parts []string,
	readings []taken, quiet []string, gap time.Duration) (string, error) {

	if g.Cfg.Owner == "" {
		return "", fmt.Errorf("no owner address: set GHOST_OWNER or `owner` in config.local.json")
	}
	sensors := []string{}
	for _, t := range readings {
		sensors = append(sensors, t.r.Sensor)
	}
	// SUBJECT LINE RULE: sensor NAMES only, never sensor VALUES. An SSID, a
	// volume label or a process name in a subject would put an operator trace
	// (and attacker-controlled text) into mail headers and notification
	// popups. AGENTS.md constraint #6.
	what := strings.Join(sensors, ", ")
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
	body.WriteString("Raw measurements, so you can check the above:\n\n")
	for _, t := range readings {
		body.WriteString(indentJSON(t.r.Sensor, t.r.PayloadJSON()))
	}
	fmt.Fprintf(&body, "\nmodel: %s\nrun:   %s\n", g.Cfg.Model.Name, runID)

	b := make([]byte, 8)
	rand.Read(b)
	msgID := runID + "." + hex.EncodeToString(b) + "@ghost.localhost"

	path, err := g.Mail.Deliver(mail.Letter{
		MessageID: msgID,
		From:      "ghost@localhost",
		To:        g.Cfg.Owner,
		Subject:   subject,
		Date:      time.Now(),
		Body:      body.String(),
	})
	if err != nil {
		return "", err
	}
	// Record AFTER the file exists. The UNIQUE constraint on message_id is what
	// makes a crash between these two steps safe to retry: a duplicate insert
	// fails loudly instead of silently double-sending.
	if _, err := g.Store.InsertLetter(ctx, store.Letter{
		RunID: runID, MessageID: msgID, Subject: subject, Path: path,
	}); err != nil {
		return path, fmt.Errorf("letter written to %s but not recorded: %w", path, err)
	}
	return path, nil
}

func indentJSON(name, raw string) string {
	var any1 any
	if err := json.Unmarshal([]byte(raw), &any1); err != nil {
		return "  " + name + ": " + raw + "\n"
	}
	pretty, err := json.MarshalIndent(any1, "  ", "  ")
	if err != nil {
		return "  " + name + ": " + raw + "\n"
	}
	return "  " + name + ":\n  " + string(pretty) + "\n"
}
