package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/config"
)

const interviewUsage = `ghost caretaker interview run [--candidates luna,haiku,local] [--cases 5] [--local URL]
                          each candidate answers the saved case files. Hosted ones cost money
                          and are sent everything in the file. local is a server on this computer.
ghost caretaker interview judge   read the replies without names, and pick one
ghost caretaker interview score   the table`

func cmdInterview(ctx context.Context, cfg *config.Config, args []string) int {
	verb := "score"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		verb, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("interview", flag.ContinueOnError)
	_ = fs.Bool("prod", true, "accepted for consistency: this is production unless GHOST_REALM=canary")
	names := fs.String("candidates", "luna,haiku", "who sits: luna, haiku, local")
	cases := fs.Int("cases", 5, "how many saved cases, newest first")
	local := fs.String("local", cfg.Model.BaseURL, "the local candidate's server")
	if fs.Parse(args) != nil || fs.NArg() != 0 || *cases < 1 {
		return exitConfig
	}
	var err error
	switch verb {
	case "run":
		err = interviewRun(ctx, cfg, strings.Split(*names, ","), *cases, *local)
	case "judge":
		err = interviewJudge(cfg.StateDir, os.Stdin, os.Stdout, rand.Shuffle)
	case "score":
		var sat []caretaker.Sitting
		var votes []caretaker.Vote
		if sat, err = caretaker.Sittings(cfg.StateDir); err == nil {
			votes, err = caretaker.Votes(cfg.StateDir)
		}
		if err == nil && len(sat) == 0 {
			fmt.Println("Nobody has been interviewed yet.")
		} else if err == nil {
			fmt.Print(caretaker.Score(sat, votes))
		}
	default:
		fmt.Fprintln(os.Stderr, interviewUsage)
		return exitConfig
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	return exitOK
}

func interviewRun(ctx context.Context, cfg *config.Config, names []string, n int, local string) error {
	g, cleanup, err := build(cfg)
	if err != nil {
		return err
	}
	defer cleanup()
	minds := map[string]caretaker.Mind{}
	for _, name := range names {
		if name == "local" {
			minds[name], err = caretaker.Local(local)
		} else {
			minds[name], err = advisor.Candidate(cfg, g.Store, name)
		}
		if err != nil {
			return err
		}
	}
	saved, err := caretaker.Cases(cfg.StateDir, n)
	if err != nil {
		return err
	}
	if len(saved) == 0 {
		fmt.Println("No visit has been recorded yet, so today's case file is used.")
		if err := g.KeepCase(ctx); err != nil {
			return err
		}
		if saved, err = caretaker.Cases(cfg.StateDir, n); err != nil {
			return err
		}
	}
	past, err := caretaker.Sittings(cfg.StateDir)
	if err != nil {
		return err
	}
	done := map[string]bool{}
	for _, s := range past {
		// A failed sitting can be tried again. A paid-for reply is kept.
		done[s.Case+s.Candidate] = done[s.Case+s.Candidate] || s.Reply != nil
	}
	before, err := g.Store.Expenses(ctx, time.Now())
	if err != nil {
		return err
	}
	for _, c := range saved {
		for _, name := range names {
			if done[c.ID+name] {
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			s := caretaker.Sit(ctx, c, name, minds[name])
			if err := caretaker.AddSitting(cfg.StateDir, s); err != nil {
				return err
			}
			result := "answered"
			if s.Reply == nil {
				result = s.Problem
			}
			fmt.Printf("%s  %-6s %4.0fs  %s\n", c.At.Format("Jan 2 15:04"), name, s.Seconds, result)
		}
	}
	after, err := g.Store.Expenses(ctx, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("Cost $%.4f. Next: ghost caretaker interview judge\n", after.Total-before.Total)
	return nil
}

func interviewJudge(state string, in io.Reader, out io.Writer, shuffle func(int, func(int, int))) error {
	sat, err := caretaker.Sittings(state)
	if err != nil {
		return err
	}
	votes, err := caretaker.Votes(state)
	if err != nil {
		return err
	}
	cases, err := caretaker.Cases(state, 1000)
	if err != nil {
		return err
	}
	judged := map[string]bool{}
	for _, v := range votes {
		judged[v.Case] = true
	}
	lines, count := bufio.NewScanner(in), 0
	for _, c := range cases {
		var replies []caretaker.Sitting
		for _, s := range sat {
			if s.Case == c.ID && s.Reply != nil {
				replies = append(replies, s)
			}
		}
		if judged[c.ID] || len(replies) < 2 {
			continue
		}
		shuffle(len(replies), func(i, j int) { replies[i], replies[j] = replies[j], replies[i] })
		count++
		fmt.Fprintf(out, "\n======== %s ========\n", c.At.Format("Monday January 2, 15:04"))
		for _, area := range []string{"What Go concludes", "What changed"} {
			for i, l := range c.Area(area) {
				if i == 6 {
					break
				}
				fmt.Fprintln(out, "  "+l)
			}
		}
		for i, r := range replies {
			letter := "(Stayed quiet.)"
			if r.Reply.Write {
				letter = r.Reply.Letter
			}
			fmt.Fprintf(out, "\n---- %c ----\n%s\n\nNotebook: %s\n", 'A'+i, letter, r.Reply.Notebook)
		}
		for {
			fmt.Fprintf(out, "\nWhich would you rather have had? A-%c, t for a tie, s to skip, q to stop: ", 'A'+len(replies)-1)
			if !lines.Scan() {
				return lines.Err()
			}
			pick := strings.ToUpper(strings.TrimSpace(lines.Text()))
			if pick == "Q" {
				return nil
			}
			if pick == "S" {
				break
			}
			v := caretaker.Vote{Case: c.ID}
			for _, r := range replies {
				v.Shown = append(v.Shown, r.Candidate)
			}
			if len(pick) == 1 && pick[0] >= 'A' && int(pick[0]-'A') < len(replies) {
				v.Winner = replies[pick[0]-'A'].Candidate
			} else if pick != "T" {
				continue
			}
			if err := caretaker.AddVote(state, v); err != nil {
				return err
			}
			break
		}
	}
	if count == 0 {
		fmt.Fprintln(out, "Nothing to judge. A case needs usable replies from two candidates.")
	}
	return nil
}
