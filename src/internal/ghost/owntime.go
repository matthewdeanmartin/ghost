package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// THE GHOST'S OWN TIME. The garden and the guessing game, once a day each,
// after the mail has gone. Nothing here is work, and no result changes what
// anyone is told about the computer. What it leaves is a past: things that
// happened to the ghost, that it can look back on without being told who it is.

// mayPlay is shared by everything the ghost does for itself.
func (g *Ghost) mayPlay(ctx context.Context) bool {
	scheduled := g.Scheduled && !g.AllTiers && g.Cfg.Realm == config.RealmProd
	if (!scheduled && !g.Cfg.IsCanary()) || g.Weekly || g.IsSimulated() {
		return false
	}
	return g.Cfg.HasModel() && g.Model != nil && ctx.Err() == nil && g.plan.Optional(time.Now(), 23*time.Second) == ""
}

// bodily is something about its own body the ghost can guess at.
type bodily struct {
	metric, sensor, label, unit string
	read                        func([]byte) (float64, bool)
}

var bodilies = []bodily{
	{"disk_free", "disk", "free space on the main disk", "GB", func(b []byte) (float64, bool) {
		var p struct {
			Volumes []struct {
				Free float64 `json:"free_gb"`
			}
		}
		if json.Unmarshal(b, &p) != nil || len(p.Volumes) == 0 {
			return 0, false
		}
		return round1(p.Volumes[0].Free), true
	}},
	{"memory_used", "memory", "memory in use", "percent", field("used_pct")},
	{"processes", "process_list", "programs running at once", "", field("total")},
	{"commit", "memory", "memory promised to programs", "GB", field("commit_gb")},
}

func field(name string) func([]byte) (float64, bool) {
	return func(b []byte) (float64, bool) {
		var p map[string]any
		if json.Unmarshal(b, &p) != nil {
			return 0, false
		}
		v, ok := p[name].(float64)
		return round1(v), ok
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func amount(v float64, unit string) string {
	s := strings.TrimSuffix(fmt.Sprintf("%.1f", v), ".0")
	if unit != "" {
		s += " " + unit
	}
	return s
}

// settleGuesses answers yesterday's question with today's reading. It needs no
// model, so a guess is settled even on a day the ghost cannot play.
func (g *Ghost) settleGuesses(ctx context.Context) {
	if g.IsSimulated() {
		return
	}
	list, err := g.Store.Guesses(ctx, 5)
	if err != nil {
		g.logf("guesses: %v", err)
		return
	}
	snap, err := g.Store.SnapshotAt(ctx, time.Now())
	if err != nil {
		g.logf("guesses: %v", err)
		return
	}
	born, err := g.Store.Born(ctx)
	if err != nil {
		g.logf("guesses: %v", err)
		return
	}
	for _, q := range list {
		if q.Outcome != "" || q.Day >= g.plan.Day() {
			continue
		}
		for _, b := range bodilies {
			reading, ok := snap[b.sensor]
			if b.metric != q.Metric || !ok || reading.At.Local().Format(time.DateOnly) <= q.Day {
				continue
			}
			if now, ok := b.read(reading.Payload); ok {
				outcome := judged(q, now)
				if err := g.Store.SettleGuess(ctx, q.ID, now, g.plan.Day(), outcome); err != nil {
					g.logf("guesses: %v", err)
				} else if q.AskedAt >= born.UTC().Format(time.RFC3339) { // an earlier ghost's guess is not this one's
					q.Became, q.Outcome = now, outcome
					g.keepMoments(ctx, life.Guessed(g.plan.Day(), outcome, guessed(q)))
				}
			}
		}
	}
}

func judged(q store.Guess, now float64) string {
	switch {
	case now == q.Was:
		return "same"
	case (now > q.Was) == (q.Choice == "more"):
		return "right"
	}
	return "wrong"
}

// playGuess asks one question about tomorrow.
func (g *Ghost) playGuess(ctx context.Context) {
	if !g.mayPlay(ctx) {
		return
	}
	if on, err := g.Store.FeatureEnabled(ctx, garden.Feature, true); err != nil || !on {
		return
	}
	past, err := g.Store.Guesses(ctx, 200)
	if err != nil || len(past) > 0 && past[0].Day >= g.plan.Day() {
		return
	}
	snap, err := g.Store.SnapshotAt(ctx, time.Now())
	if err != nil {
		return
	}
	// Take the subjects in turn, skipping any not read today.
	var b bodily
	var was float64
	found := false
	for i := range bodilies {
		b = bodilies[(len(past)+i)%len(bodilies)]
		reading, ok := snap[b.sensor]
		if !ok || reading.At.Local().Format(time.DateOnly) != g.plan.Day() {
			continue
		}
		if was, found = b.read(reading.Payload); found {
			break
		}
	}
	if !found {
		return
	}
	// Half of what looks like a small model's preference is the order of the
	// menu, so the order alternates each time a subject comes round again.
	options := []string{"more", "less"}
	if (len(past)/len(bodilies))%2 == 1 {
		options = []string{"less", "more"}
	}
	history := ""
	if old, err := g.Store.PayloadsSince(ctx, b.sensor, 8, 200); err == nil {
		history = dailyLine(old, b, g.plan.Day())
	}
	if born, err := g.Store.Born(ctx); err == nil {
		history += guessLine(past, b, born.UTC().Format(time.RFC3339))
	}
	prompt := fmt.Sprintf("A guessing game. Right now the %s: %s.%s\nNext time you play, will it be %s or %s?\nReply with one word.",
		b.label, amount(was, b.unit), history, options[0], options[1])

	turn, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := *g.Model
	client.MaxTokens, client.Temp, client.RejectTruncation = 8, 0, true
	if busy, err := client.SlotBusy(turn); err != nil || busy {
		g.decision(ctx, "guess", "deferred", "no idle slot")
		return
	}
	result, err := client.Complete(turn, []model.Message{{Role: "system", Content: "You are playing a small game about the computer you live in."}, {Role: "user", Content: prompt}},
		fmt.Sprintf("root ::= %q | %q", options[0], options[1]))
	choice := strings.TrimSpace(result.Content)
	if err != nil || choice != "more" && choice != "less" {
		g.decision(ctx, "guess", "deferred", "no guess made")
		return
	}
	if err := g.Store.AddGuess(ctx, store.Guess{Day: g.plan.Day(), Metric: b.metric, Label: b.label, Unit: b.unit, Was: was,
		Options: strings.Join(options, ","), Choice: choice, Model: g.loaded}); err != nil {
		g.decision(ctx, "guess", "deferred", "guess not saved")
		return
	}
	g.decision(ctx, "guess", "done", "guessed "+choice+": "+b.label)
}

// dailyLine is one value for each earlier day, which is what makes the game
// something that could be got better at.
func dailyLine(list []store.TimedPayload, b bodily, today string) string {
	var days, values []string
	for _, p := range list {
		day := p.At.Local().Format(time.DateOnly)
		v, ok := b.read(p.Payload)
		if !ok || day >= today {
			continue
		}
		if len(days) > 0 && days[len(days)-1] == day {
			values[len(values)-1] = amount(v, "")
			continue
		}
		days, values = append(days, day), append(values, amount(v, ""))
	}
	if n := len(values); n > 5 {
		values = values[n-5:]
	}
	if len(values) == 0 {
		return ""
	}
	return " On earlier days, oldest first: " + strings.Join(values, ", ") + "."
}

// guessLine is how the ghost's own guesses have gone, first about this subject and
// then in all. An earlier ghost's guesses, asked before born, are left out. list
// is newest first.
func guessLine(list []store.Guess, b bodily, born string) string {
	var here []string
	right, settled := 0, 0
	for _, q := range list {
		if q.Outcome == "" || q.AskedAt < born {
			continue
		}
		settled++
		if q.Outcome == "right" {
			right++
		}
		if q.Metric == b.metric && len(here) < 5 {
			here = append(here, fmt.Sprintf("you said %s than %s and it became %s", q.Choice, amount(q.Was, ""), amount(q.Became, "")))
		}
	}
	if settled == 0 {
		return ""
	}
	line := ""
	if len(here) > 0 {
		line = "\nYour guesses about this, newest first: " + strings.Join(here, "; ") + "."
	}
	return line + fmt.Sprintf("\nYou have been right about %d of your %d guesses so far.", right, settled)
}

// guessed is a settled guess as something that happened to the ghost.
func guessed(q store.Guess) string {
	return fmt.Sprintf("you found out about a guess. You had guessed there would be %s %s than %s. It turned out to be %s, so you were %s",
		q.Choice, q.Label, amount(q.Was, q.Unit), amount(q.Became, q.Unit), map[string]string{"right": "right", "wrong": "wrong", "same": "neither right nor wrong"}[q.Outcome])
}
