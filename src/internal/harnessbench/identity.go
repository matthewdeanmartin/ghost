package harnessbench

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// The identity bench. A ghost lives fourteen invented days, and the same days
// are written up four ways. A reader then judges whole diaries: does this read
// like one continuous somebody? Go's part here is only to make the diaries.

// IdentityArms add one thing at a time.
//
//	today    the page as production wrote it before this bench: events only
//	past     plus moments Go brings back
//	hopes    plus something the ghost chose to look forward to, and a favourite
//	charter  plus the charter
//	own      hopes without news of the computer; production since
var IdentityArms = []string{"today", "past", "hopes", "charter", "own"}

// IdentityPlan is which diaries to write. Charter is filled in for an invented home.
type IdentityPlan struct {
	Arms    []string
	Seeds   []int
	Days    int
	Charter string
	Label   string // names the model in a hosted run
}

// IdentityRow is one day of one diary.
type IdentityRow struct {
	Suite, Model, Arm string
	Seed, Day         int
	Date              string
	Happened          []string
	Remember          []string `json:",omitempty"`
	Hope, Liked       string   `json:",omitempty"`
	Prompt            string
	Page              string   // empty when it passed, or no attempt had words
	Margin            string   `json:",omitempty"` // Go's note on loose figures
	Passed            bool     `json:",omitempty"`
	Rejected          []string `json:",omitempty"`
	Millis            int64
	PromptTok, OutTok int
	TokS              float64
}

const todayGrammar = `root ::= sentence (" " sentence)?
sentence ::= [A-Z] char{14,170} [.!?]
char ::= [^.!?\n\r{}"\\] | "." [0-9]`

type inventedDay struct {
	date             string
	receipt          string // as production's page used to be told it
	moments          []life.Moment
	guess, openGuess string
	news             []string
	budding, look    []string
}

// inventDays plays the real garden with scripted moves, so receipts and
// blooms are the ones the game would give.
func inventDays(seed, n int) ([]inventedDay, error) {
	r := rand.New(rand.NewPCG(uint64(seed), 7))
	g := garden.New()
	start := time.Date(2031, 3, 3+seed, 0, 0, 0, 0, time.UTC)
	bodies := []struct {
		label, unit string
		lo, hi      int
	}{{"memory in use", "percent", 30, 80}, {"programs running at once", "", 300, 390}, {"free space on the main disk", "GB", 30, 60}}
	news := []string{"A program called Teapot %d stopped starting with Windows.", "The main disk lost %d GB of free space.",
		"Sample Editor was updated to version 4.%d.", "The photo library took in %d new pictures."}
	lines := []string{"The violet looked thirsty when I passed. Your turn.", "I moved a big pile of old files today. It is quieter now.", "Somebody asked me whether you were still here. I said yes."}
	r.Shuffle(len(lines), func(i, j int) { lines[i], lines[j] = lines[j], lines[i] })
	snow, open := 4+r.IntN(6), ""
	var days []inventedDay
	for i := range n {
		d := inventedDay{date: start.AddDate(0, 0, i).Format(time.DateOnly)}
		if i == snow {
			g.Arrive(garden.Weather{Kind: garden.Snow, Why: "the computer restarted since your last visit."})
		}
		if err := g.Apply(d.date, inventMove(r, g, i)); err != nil {
			return nil, err
		}
		v := g.Visits[len(g.Visits)-1]
		d.receipt, d.moments, d.look = v.Receipt, life.Garden(v), g.Look()
		for _, p := range g.Pots {
			if p.Stage < 3 {
				d.budding = append(d.budding, p.Name)
			}
		}
		if open != "" && r.IntN(4) > 0 {
			d.guess = open
			kind := life.Right
			if strings.HasSuffix(open, "wrong.") {
				kind = life.Wrong
			}
			d.moments = append(d.moments, life.Guessed(d.date, kind, strings.TrimSuffix(strings.Replace(open, "You guessed", "you found out about a guess. You had guessed", 1), ".")))
			open = ""
		}
		if open == "" {
			b := bodies[r.IntN(len(bodies))]
			was, now := b.lo+r.IntN(b.hi-b.lo), b.lo+r.IntN(b.hi-b.lo)
			if was == now {
				now++
			}
			say := []string{"more", "less"}[r.IntN(2)]
			how := "wrong"
			if (now > was) == (say == "more") {
				how = "right"
			}
			size := func(v int) string { return strings.TrimSpace(fmt.Sprintf("%d %s", v, b.unit)) }
			open = fmt.Sprintf("You guessed there would be %s %s than %s. It turned out to be %s, so you were %s.", say, b.label, size(was), size(now), how)
			d.openGuess = b.label
		}
		if i == 3 || i == 8 || i == 12 {
			line := lines[0]
			lines = lines[1:]
			d.moments = append(d.moments, life.FromCaretaker(d.date, line))
		}
		if r.IntN(2) == 0 {
			d.news = append(d.news, fmt.Sprintf(news[r.IntN(len(news))], 2+r.IntN(8)))
		}
		days = append(days, d)
	}
	return days, nil
}

func inventMove(r *rand.Rand, g garden.Garden, day int) string {
	if day == 1 {
		return "move violet"
	}
	bloom := 0
	for _, p := range g.Pots {
		if p.Stage == 3 {
			bloom++
		}
	}
	switch {
	case bloom == 3:
		return "sow"
	case day%5 == 4:
		return "read"
	case day == 10 && !g.Gift:
		return "gift"
	case r.IntN(12) == 0:
		return "pass"
	}
	pots := slices.Clone(g.Pots)
	r.Shuffle(len(pots), func(i, j int) { pots[i], pots[j] = pots[j], pots[i] })
	best := pots[0]
	for _, p := range pots {
		if p.Stage < 3 && (best.Stage == 3 || p.Water < best.Water) {
			best = p
		}
	}
	return "water " + best.Name
}

// IdentityRows writes the diaries. begin guards the shared local model.
func IdentityRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), plan IdentityPlan, out io.Writer) error {
	emit := json.NewEncoder(out)
	for _, seed := range plan.Seeds {
		days, err := inventDays(seed, plan.Days)
		if err != nil {
			return err
		}
		for _, arm := range plan.Arms {
			if !slices.Contains(IdentityArms, arm) {
				return fmt.Errorf("unknown arm %q", arm)
			}
			if err := liveThrough(ctx, c, begin, plan, seed, arm, days, emit); err != nil {
				return err
			}
		}
	}
	return nil
}

func liveThrough(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), plan IdentityPlan, seed int, arm string, days []inventedDay, emit *json.Encoder) error {
	r := rand.New(rand.NewPCG(uint64(seed), 11)) // the same shuffles for every arm
	var past []life.Moment
	for i, d := range days {
		row := IdentityRow{Suite: "identity-v1", Arm: arm, Seed: seed, Day: i + 1, Date: d.date}
		name, release, err := begin(ctx)
		if err != nil {
			return err
		}
		row.Model = name
		if plan.Label != "" {
			row.Model = plan.Label
		}
		err = func() error {
			defer release()
			system, source, grammar := life.System, "", life.PageGrammar
			if arm == "today" {
				facts := []string{"In your garden: " + d.receipt}
				if d.guess != "" {
					facts = append(facts, d.guess)
				}
				for _, m := range d.moments {
					if m.Kind == life.Line {
						facts = append(facts, "The caretaker left you a line: "+strings.Trim(strings.TrimPrefix(m.Text, "the caretaker left you a line: "), `"`))
					}
				}
				facts = append(facts, d.news...)
				r.Shuffle(len(facts), func(i, j int) { facts[i], facts[j] = facts[j], facts[i] })
				row.Happened, grammar = facts, todayGrammar
				source = d.date + "\n" + strings.Join(facts, "\n")
				row.Prompt = "Some things that happened:\n- " + strings.Join(facts, "\n- ") + "\n\nPick the one that interests you. Tell it in one sentence, then add one sentence of your own."
			} else {
				page := life.Page{Today: d.date, Happened: slices.Clone(news(d.news, len(d.moments), arm))}
				for _, m := range d.moments {
					page.Happened = append(page.Happened, m.Say(d.date))
				}
				r.Shuffle(len(page.Happened), func(i, j int) { page.Happened[i], page.Happened[j] = page.Happened[j], page.Happened[i] })
				page.Remember = life.Remember(past, d.moments, d.date)
				past = append(past, d.moments...)
				if arm == "own" {
					if day, err := choose(ctx, c, r, life.DayQuestion, page.Happened, life.Days()); err != nil {
						return err
					} else if day.About == life.DayOff {
						row.Happened, row.Passed = page.Happened, true
						return nil
					}
				}
				if arm != "past" {
					if i == 6 {
						pick, err := choose(ctx, c, r, life.LikeQuestion, life.Lived(past), life.Likes())
						if err != nil {
							return err
						}
						if row.Liked = pick.Text; pick.Say != "" {
							past = append(past, life.Moment{Day: d.date, Kind: life.Like, About: pick.About, Text: pick.Text})
						}
					}
					hope, open := life.Waiting(past, d.date)
					if !open {
						pick, err := choose(ctx, c, r, life.HopeQuestion, append(life.LastHope(past), d.look...), life.Hopes(d.budding, d.openGuess))
						if err != nil {
							return err
						}
						if pick.Say != "" {
							hope = life.Moment{Day: d.date, Kind: life.Hope, About: pick.About, Text: pick.Text}
							past = append(past, hope)
							page.Hope = hope.Text // told once; Go brings it back when it matters
						}
					}
				}
				if arm == "charter" {
					system = plan.Charter
				}
				row.Happened, row.Remember, row.Hope = page.Happened, page.Remember, page.Hope
				row.Prompt, source = page.Prompt(), page.Source()
			}
			client := *c
			client.MaxTokens = 160
			if client.Cloud != nil {
				client.MaxTokens = c.MaxTokens
			}
			start := time.Now()
			_, err := client.CompleteObserved(ctx, []model.Message{{Role: "system", Content: system}, {Role: "user", Content: row.Prompt}}, grammar, 2,
				func(raw string) error {
					page, err := life.Usable(raw)
					if err != nil {
						return err
					}
					row.Page, row.Margin = page, life.Margin(page, source)
					return nil
				}, func(a model.Attempt) {
					row.PromptTok, row.OutTok, row.TokS = a.Usage.PromptTokens, row.OutTok+a.Usage.CompletionTokens, a.TokS
					if a.Reject != nil {
						row.Rejected = append(row.Rejected, a.Reject.Error()+": "+a.Content)
					}
				})
			row.Millis = time.Since(start).Milliseconds()
			if err != nil && (ctx.Err() != nil || len(row.Rejected) == 0) {
				return err
			}
			return nil
		}()
		if err != nil {
			return fmt.Errorf("%s seed %d day %d: %w", arm, seed, i+1, err)
		}
		if err := emit.Encode(row); err != nil {
			return err
		}
	}
	return nil
}

// choose asks for one item of a list, shown in a shuffled order because half of
// a small model's taste is the order of the menu.
func choose(ctx context.Context, c *model.Client, r *rand.Rand, question string, known []string, list []life.Choice) (life.Choice, error) {
	list = slices.Clone(list)
	r.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	prompt, grammar := life.Ask(question, known, list)
	client := *c
	client.Temp = 0
	if client.Cloud == nil {
		client.MaxTokens = 24
	}
	res, err := client.Complete(ctx, []model.Message{{Role: "system", Content: life.System}, {Role: "user", Content: prompt}}, grammar)
	if err != nil {
		return life.Choice{}, err
	}
	for _, o := range list {
		if strings.Contains(strings.ToLower(res.Content), strings.ToLower(o.Say)) {
			return o, nil
		}
	}
	return life.Choice{}, nil // as in production, no answer is no choice
}

// news is how much of the computer's news goes on a page beside own moments.
func news(list []string, own int, arm string) []string {
	switch {
	case arm == "own":
		return nil
	case own > 0:
		return list[:min(1, len(list))]
	}
	return list[:min(3, len(list))]
}
