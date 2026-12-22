package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/changes"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// cmdChanged prints what is different since a moment. Nothing is measured and
// no model is asked.
func cmdChanged(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("changed", flag.ContinueOnError)
	_ = fs.Bool("prod", true, "accepted for consistency: this reads production unless GHOST_REALM=canary")
	since := fs.String("since", "7d", "how far back: 24h, 7d or a date like 2026-12-01")
	if fs.Parse(os.Args[2:]) != nil || fs.NArg() != 0 {
		return exitConfig
	}
	now := time.Now()
	from, err := parseSince(*since, now)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer st.Close()
	list, from, err := st.Changed(ctx, from, now)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	fmt.Print(changes.Render(list, from, now))
	return exitOK
}

func parseSince(s string, now time.Time) (time.Time, error) {
	if days, ok := strings.CutSuffix(s, "d"); ok {
		if n, err := strconv.Atoi(days); err == nil && n > 0 && n <= 3650 {
			return now.AddDate(0, 0, -n), nil
		}
	}
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		return now.Add(-d), nil
	}
	if t, err := time.ParseInLocation(time.DateOnly, s, now.Location()); err == nil && t.Before(now) {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("--since %q: use 24h, 7d or a past date like 2026-12-01", s)
}

func cmdCaretaker(ctx context.Context, cfg *config.Config) int {
	verb := "status"
	args := os.Args[2:]
	if len(args) > 0 && args[0] == "interview" {
		return cmdInterview(ctx, cfg, args[1:])
	}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		verb, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("caretaker", flag.ContinueOnError)
	_ = fs.Bool("prod", true, "accepted for consistency: this is production unless GHOST_REALM=canary")
	yearly := fs.Float64("yearly", 0, "dollars per rolling year for every hosted call (hire only; default: keep the current amount)")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return exitConfig
	}
	g, cleanup, err := build(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	defer cleanup()
	fail := func(err error) int {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	p, err := g.Store.CaretakerPolicy(ctx)
	if err != nil {
		return fail(err)
	}
	switch verb {
	case "hire", "dismiss":
		if verb == "hire" {
			if *yearly != 0 {
				p.YearlyUSD = *yearly
			}
		}
		p.Hired = verb == "hire"
		if err := g.Store.SetCaretakerPolicy(ctx, p); err != nil {
			return fail(err)
		}
		fallthrough
	case "status":
		e, err := g.Store.Expenses(ctx, time.Now())
		if err != nil {
			return fail(err)
		}
		state := "on duty"
		if mind, why := advisor.Caretaker(ctx, cfg, g.Store); mind == nil {
			state = "not on duty: " + why
		}
		fmt.Printf("caretaker  %s, %s\nspent      $%.4f of $%.2f in the last year, all hosted calls\n", advisor.Model(p.Mind), state, e.Year, p.YearlyUSD)
		visits, err := g.Store.CaretakerVisits(ctx, 1)
		if err != nil {
			return fail(err)
		}
		if len(visits) > 0 {
			fmt.Printf("last visit %s\n\n%s\n", visits[0].At, visits[0].Notebook)
		}
	case "charter", "case":
		charter, file, err := g.CaretakerPreview(ctx)
		if err != nil {
			return fail(err)
		}
		if verb == "charter" {
			fmt.Println(charter)
			return exitOK
		}
		fmt.Println(file)
		// A rough count, and an honest one: English runs near four characters a token.
		fmt.Fprintf(os.Stderr, "\nNothing was sent. This and the charter are about %d tokens. Keys and passwords Go can recognize are removed before sending.\n", (len(charter)+len(file))/4)
	default:
		fmt.Fprintln(os.Stderr, "usage: ghost caretaker [status | hire [--yearly 5] | dismiss | case | charter | interview]")
		return exitConfig
	}
	return exitOK
}
