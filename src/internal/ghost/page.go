package ghost

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
)

// THE GHOST'S PAGE. The local model writes a few sentences a day about something
// that happened to it. Go chooses what it is shown: what happened to the ghost since
// the last page, and the few older moments that belong with it. See package life.
// News of the computer is the caretaker's. Told that a drive had lost 36 GB, the
// ghost wrote what a relief it was to have the space.
//
// The charter is not shown either. In the identity bench it added words to read
// and no marks. Go still refuses a page that recites it.
//
// It is never shown its earlier pages. For ten days it was, and answered with
// one paragraph of its own old prose over and over.

// keepMoments records what happened to the ghost. Losing one costs a memory and
// nothing else.
func (g *Ghost) keepMoments(ctx context.Context, list ...life.Moment) {
	if g.IsSimulated() || len(list) == 0 {
		return
	}
	if err := g.Store.AddMoments(ctx, list...); err != nil {
		g.logf("moments: %v", err)
	}
}

// writePage asks for the page. A day when nothing happened to the ghost gets no
// page from the model. Given only disk figures it wrote a wrong report about
// them, and given nothing it writes about itself.
func (g *Ghost) writePage(ctx context.Context, journal diary.Diary) (reflect.Result, Byline, error) {
	var page reflect.Result
	entries, err := journal.Read()
	if err != nil {
		return page, Byline{}, err
	}
	var past, fresh []life.Moment
	if !g.IsSimulated() {
		if past, fresh, err = g.Store.Moments(ctx); err != nil {
			return page, Byline{}, err
		}
	}
	today := time.Now().Format(time.DateOnly)
	told := int64(0)
	if n := len(fresh); n > 0 {
		told = fresh[n-1].ID
		past, fresh = append(past, fresh[:max(0, n-4)]...), fresh[max(0, n-4):] // after a gap, the latest few
	}
	p := life.Page{Today: today}
	for _, m := range fresh {
		p.Happened = append(p.Happened, m.Say(today))
	}
	if len(p.Happened) == 0 {
		g.quietPage = true
		return page, Byline{}, errors.New("nothing happened to write about")
	}
	// A list always read in one order gets one kind of page.
	rand.Shuffle(len(p.Happened), func(i, j int) { p.Happened[i], p.Happened[j] = p.Happened[j], p.Happened[i] })
	p.Remember = life.Remember(past, fresh, today)
	if !g.IsSimulated() {
		p.Hope = g.newHope(ctx, append(past, fresh...), today)
	}
	raw, err := os.ReadFile(g.Cfg.BuddhaPath())
	if err != nil {
		return page, Byline{}, err
	}
	charter := strings.TrimSpace(g.Cfg.RenderCharter(string(raw)))
	client := *g.Model
	client.MaxTokens = min(client.MaxTokens, 160)
	msgs := []model.Message{{Role: "system", Content: life.System}, {Role: "user", Content: p.Prompt()}}
	_, by, err := g.completeWakingWith(ctx, &client, "reflection", msgs, life.PageGrammar, 2, func(raw string) error {
		page.Diary = strings.TrimSpace(raw)
		return life.Check(page.Diary, p.Source(), charter, pageBodies(entries))
	})
	if err == nil && told > 0 {
		if err := g.Store.ToldMoments(ctx, told); err != nil {
			g.logf("moments: %v", err)
		}
	}
	return page, by, err
}

// newHope lets the ghost pick something to look forward to when nothing is
// open. It is told of the choice once. Go brings it back when it is answered.
func (g *Ghost) newHope(ctx context.Context, all []life.Moment, today string) string {
	if _, open := life.Waiting(all, today); open {
		return ""
	}
	var budding []string
	if on, err := g.Store.FeatureEnabled(ctx, garden.Feature, true); err == nil && on {
		if state, err := g.Store.Garden(ctx); err == nil {
			for _, p := range state.Pots {
				if p.Stage < 3 {
					budding = append(budding, p.Name)
				}
			}
		}
	}
	guess := ""
	if list, err := g.Store.Guesses(ctx, 1); err == nil && len(list) == 1 && list[0].Outcome == "" {
		guess = list[0].Label
	}
	pick, ok := g.pick(ctx, life.HopeQuestion, life.Hopes(all, budding, guess))
	if !ok {
		return ""
	}
	g.keepMoments(ctx, life.Moment{Day: today, Kind: life.Hope, About: pick.About, Text: pick.Text})
	return pick.Text
}

// pick asks for one item of a list. The order is shuffled, because half of a
// small model's taste is the order of the menu.
func (g *Ghost) pick(ctx context.Context, question string, list []life.Choice) (life.Choice, bool) {
	if len(list) == 0 || g.Model == nil {
		return life.Choice{}, false
	}
	rand.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	prompt, grammar := life.Ask(question, list)
	client := *g.Model
	client.MaxTokens, client.Temp = 24, 0
	res, err := client.Complete(ctx, []model.Message{{Role: "system", Content: life.System}, {Role: "user", Content: prompt}}, grammar)
	if err != nil {
		g.logf("choice: %v", err)
		return life.Choice{}, false
	}
	for _, c := range list {
		if strings.TrimSpace(res.Content) == c.Say {
			return c, true
		}
	}
	return life.Choice{}, false
}

// lookBack is the week in the ghost's own words, from what Go counted.
func (g *Ghost) lookBack(ctx context.Context, since time.Time) (reflect.Reckoning, Byline, error) {
	var res reflect.Reckoning
	past, fresh, err := g.Store.Moments(ctx)
	if err != nil {
		return res, Byline{}, err
	}
	week := life.Week(append(past, fresh...), since.Local().Format(time.DateOnly))
	if len(week) < 3 {
		return res, Byline{}, errQuietWeek
	}
	raw, err := os.ReadFile(g.Cfg.BuddhaPath())
	if err != nil {
		return res, Byline{}, err
	}
	charter := strings.TrimSpace(g.Cfg.RenderCharter(string(raw)))
	like, ok := g.pick(ctx, life.LikeQuestion, life.Likes())
	if !ok {
		return res, Byline{}, errors.New("no favourite picked")
	}
	prompt := life.WeekPrompt(week, like.Text)
	client := *g.Model
	client.MaxTokens = min(client.MaxTokens, 160)
	_, by, err := g.completeWakingWith(ctx, &client, "reckoning", []model.Message{{Role: "system", Content: life.System}, {Role: "user", Content: prompt}}, life.PageGrammar, 2, func(raw string) error {
		res.Note = strings.TrimSpace(raw)
		return life.Check(res.Note, prompt, charter, nil)
	})
	if err != nil {
		return res, by, err
	}
	g.keepMoments(ctx, life.Moment{Day: time.Now().Format(time.DateOnly), Kind: life.Like, About: like.About, Text: like.Text})
	res.Digest = strings.Join(week, "\n") + "\n" + strings.ToUpper(like.Text[:1]) + like.Text[1:] + "."
	return res, by, nil
}

var errQuietWeek = errors.New("not enough happened to look back on")

// fullReflection says when the ghost gets its whole past in front of it: to
// answer a letter, when a hosted model speaks for it, and when an experiment
// asks for the old way.
func (g *Ghost) fullReflection(facts reflect.Facts) bool {
	return len(facts.Letters) > 0 || g.Model.Cloud != nil || g.Cfg.Reflection.Style == "full"
}

// pageDue says why no page is written this waking, or "". One a day: the other
// wakings are in the run record, and a diary is not a log.
func (g *Ghost) pageDue(ctx context.Context, answering bool) string {
	if g.AllTiers || answering {
		return ""
	}
	if g.plan.Done["reflection"] {
		return "today's page is written"
	}
	at, _, err := g.Store.LastJob(ctx, "reflection", "fallback")
	if err == nil && !at.IsZero() && at.Local().Format(time.DateOnly) == g.plan.Day() {
		return "today's page was left to Go"
	}
	return ""
}

func (g *Ghost) hasPages() bool {
	entries, err := g.Diary.Read()
	return err == nil && len(entries) > 0
}

// lastAuthor is who wrote the newest page, for the backup's commit.
func (g *Ghost) lastAuthor() string {
	entries, err := g.Diary.Read()
	if err != nil || len(entries) == 0 {
		return ""
	}
	name, ok := strings.CutPrefix(entries[0].Body, "Ghost (")
	if !ok {
		return ""
	}
	name, _, _ = strings.Cut(name, ",")
	return name
}

// pageBodies are the earlier pages as the ghost wrote them, newest first.
func pageBodies(entries []diary.Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Body)
	}
	return out
}
