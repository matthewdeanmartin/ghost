package ghost

import (
	"context"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// CASES. Go opens one for each warning, keeps it up to date, and marks it fixed
// when it measures that the trouble is gone. The ghost, the caretaker and the
// agent at the hub can add to it. No rung can stop another from being heard.

const (
	// comesBack is how soon a fixed trouble that returns is the same case.
	comesBack = 7 * 24 * time.Hour
	// lately is how recently the agent must have read cases for a warning to
	// rest there without a letter.
	lately = 3 * 24 * time.Hour
)

const askGo = "Go measures it and the rule no longer applies."

func sevRank(s string) int {
	return map[string]int{finding.SevWarning: 1, finding.SevCritical: 2}[s]
}

// casesFrom files what this waking concluded and settles what has gone away.
func (g *Ghost) casesFrom(ctx context.Context, perceived []taken, verdicts map[string]expert.Conclusion) {
	if g.IsSimulated() {
		return
	}
	for _, t := range perceived {
		name := t.r.Sensor
		if name == "model_gpu" || name == "disk_usage" { // never news, and a scan is not a state
			continue
		}
		if p, ok := t.r.Payload.(sensor.SmartPayload); ok && !p.Available {
			continue // a drive that could not be asked has not recovered
		}
		c, settled := verdicts[name]
		switch {
		case settled && c.Quiet:
			continue // another reading speaks for it, so nothing is known here
		case settled && c.Severity != finding.SevInfo:
		case !settled && t.r.Interesting && t.r.Severity != finding.SevInfo:
			c = expert.Conclusion{Rule: "flagged", Sensor: name, Severity: t.r.Severity, Says: expert.Brief(t.r)}
		default:
			if err := g.settle(ctx, name); err != nil {
				g.logf("cases: %v", err)
			}
			continue
		}
		if err := g.raise(ctx, c); err != nil {
			g.logf("cases: %v", err)
		}
	}
}

func (g *Ghost) raise(ctx context.Context, c expert.Conclusion) error {
	k := store.HouseCase{Key: c.Sensor + "/" + c.Rule, Title: headline(c.Says), Severity: c.Severity, Status: store.CaseOpen, WaitingOn: g.firstStop(),
		OpenedBy: "go", Summary: c.Says, Evidence: c.Because, FixedWhen: askGo}
	if spec, ok := runbook.Spec(c.Response); ok && c.Response != "describe_only" {
		k.NextStep = spec.Summary
	}
	was, found, err := g.Store.LastCase(ctx, k.Key)
	if err != nil {
		return err
	}
	worse := sevRank(k.Severity) > sevRank(was.Severity)
	switch {
	case !found:
		return g.Store.SaveCase(ctx, &k)
	case was.Status == store.CaseClosed && was.GoneAt == "" && !worse:
		return nil // somebody decided to leave this
	case was.Status == store.CaseClosed && was.GoneAt != "", was.Status == store.CaseFixed && !since(was.UpdatedAt, comesBack):
		return g.Store.SaveCase(ctx, &k)
	}
	var said []store.CaseComment
	say := func(s string) { said = append(said, store.CaseComment{Author: "go", Body: s}) }
	reopen := func() { was.Status, was.WaitingOn, was.SnoozeUntil, was.Reason = store.CaseOpen, g.firstStop(), "", "" }
	switch {
	case was.Status == store.CaseFixed:
		say("It is back: " + k.Summary)
		reopen()
	case worse:
		say("It has gone from " + was.Severity + " to " + k.Severity + ": " + k.Summary)
		reopen()
	case was.Status == store.CaseSnoozed && was.SnoozeUntil <= time.Now().UTC().Format(time.RFC3339):
		reopen()
	case was.Summary == k.Summary && was.Severity == k.Severity && slices.Equal(was.Evidence, k.Evidence):
		return nil
	}
	was.Title, was.Severity, was.Summary, was.Evidence, was.NextStep = k.Title, k.Severity, k.Summary, k.Evidence, k.NextStep
	return g.Store.SaveCase(ctx, &was, said...)
}

// settle closes Go's cases about a sensor that was read and has nothing to say.
func (g *Ghost) settle(ctx context.Context, sensor string) error {
	list, err := g.Store.GoCases(ctx, sensor)
	if err != nil {
		return err
	}
	for _, c := range list {
		if c.Status == store.CaseClosed {
			c.GoneAt = time.Now().UTC().Format(time.RFC3339)
			err = g.Store.SaveCase(ctx, &c)
		} else {
			c.Status, c.SnoozeUntil, c.Reason = store.CaseFixed, "", "Go measured it again and the trouble is gone."
			err = g.Store.SaveCase(ctx, &c, store.CaseComment{Author: "go", Body: c.Reason})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// firstStop is who a new case waits on.
func (g *Ghost) firstStop() string {
	if g.Hub != nil {
		return store.ForAgent
	}
	return store.ForPerson
}

func since(ts string, d time.Duration) bool {
	at, err := time.Parse(time.RFC3339, ts)
	return err == nil && time.Since(at) < d
}

func headline(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if first, _, ok := strings.Cut(s, ". "); ok {
		s = first
	}
	return cut(strings.TrimSuffix(s, "."), 140)
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// syncHub tells the hub what changed here and keeps what the agent said. first
// calls even with nothing to send, to ask for the post. A hub that is down costs
// a few seconds and nothing else: what was not sent goes next time. It reports
// whether the hub answered.
func (g *Ghost) syncHub(ctx context.Context, first bool) bool {
	if g.Hub == nil || g.IsSimulated() {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err := g.SyncHub(ctx, first); err != nil {
		g.logf("hub: %v", err)
		if err := g.Store.HubProblem(context.WithoutCancel(ctx), err.Error()); err != nil {
			g.logf("hub: %v", err)
		}
		return false
	}
	return true
}

// SyncHub talks to the hub until both ends agree.
func (g *Ghost) SyncHub(ctx context.Context, first bool) error {
	if err := g.Store.AimHub(ctx, g.Hub.URL+" "+g.Hub.Machine); err != nil {
		return err
	}
	for i := 0; i < 10; i++ {
		u, err := g.Store.Unsent(ctx)
		if err != nil {
			return err
		}
		if u.Empty() && !first {
			return nil
		}
		first = false
		var about *hub.Profile
		if i == 0 {
			p := g.Profile(ctx)
			about = &p
		}
		r, err := g.Hub.Send(ctx, release(), "The ghost here is "+g.Cfg.ShortName()+", on "+g.Cfg.HardwareName()+".", about, u)
		if err != nil {
			return err
		}
		if err := g.Store.Sent(ctx, u, r.AgentSeen); err != nil {
			return err
		}
		if err := g.takeIn(ctx, r); err != nil {
			return err
		}
	}
	return nil // the rest goes next time
}

// takeIn keeps the agent's answers and letters. Each is kept once.
func (g *Ghost) takeIn(ctx context.Context, r hub.Reply) error {
	for _, a := range r.Answers {
		if have, err := g.Store.HasComment(ctx, a.ID); err != nil || have {
			if err != nil {
				return err
			}
			continue
		}
		c, err := g.Store.Case(ctx, a.Number)
		if err != nil {
			// The hub remembers a case from before this database. It stays there.
			g.logf("hub: an answer to case %d, which is not here", a.Number)
			continue
		}
		body := strings.TrimSpace(cut(a.Body, 4000))
		// What Go measured as fixed stays fixed. Otherwise the agent's word on the
		// case stands. The database refuses a state that is not one of the four.
		if c.Status != store.CaseFixed {
			c.Status, c.WaitingOn, c.SnoozeUntil, c.Reason = a.Status, a.WaitingOn, a.SnoozeUntil, ""
			if a.Status == store.CaseClosed {
				c.Reason = cut(body, 400)
			}
		}
		if err := g.Store.SaveCase(ctx, &c, store.CaseComment{ID: a.ID, Author: store.Agent, Body: body, At: a.At}); err != nil {
			return err
		}
		if c.Status == store.CaseOpen && c.WaitingOn == store.ForMachine {
			g.answered++
		}
	}
	for _, l := range r.Letters {
		body := strings.Join(strings.Fields(cut(l.Body, 1200)), " ")
		fresh, err := g.Store.AddPenLetter(ctx, store.PenLetter{ID: l.ID, Author: store.Agent, Body: body, At: l.At})
		if err != nil {
			return err
		}
		if fresh && body != "" {
			g.keepMoments(ctx, life.FromPenPal(time.Now().Format(time.DateOnly), g.Hub.Agent, body))
		}
	}
	return nil
}

// Commit is set by builds made outside the repository.
var Commit string

func release() string {
	if len(Commit) >= 12 {
		return Commit[:12]
	}
	if b, ok := debug.ReadBuildInfo(); ok {
		for _, s := range b.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 12 {
				return s.Value[:12]
			}
		}
	}
	return "unknown"
}

// nobodyHome tells the agent when its question reaches a computer where nobody
// can read it, so it doesn't wait for an answer.
func (g *Ghost) nobodyHome(ctx context.Context) {
	list, err := g.Store.OpenCases(ctx)
	if err != nil {
		g.logf("cases: %v", err)
		return
	}
	for _, c := range list {
		if c.Status != store.CaseOpen || c.WaitingOn != store.ForMachine {
			continue
		}
		c.WaitingOn = store.ForAgent
		if err := g.Store.SaveCase(ctx, &c, store.CaseComment{Author: "go", Body: "No caretaker is on duty at this computer, so nobody here can read an answer. Go keeps measuring. Anything else is for the person or for you."}); err != nil {
			g.logf("cases: %v", err)
		}
	}
}

// resting says a warning can wait in its case without a letter, because the
// agent reads them.
func (g *Ghost) resting(ctx context.Context) bool {
	if g.Hub == nil || g.IsSimulated() {
		return false
	}
	h, err := g.Store.HubState(ctx)
	if err != nil || !h.AgentAround(time.Now(), lately) {
		return false
	}
	u, err := g.Store.Unsent(ctx)
	return err == nil && len(u.Cases) == 0
}

const openCases = "Cases"

// caseLines puts the cases in the caretaker's file.
func (g *Ghost) caseLines(ctx context.Context, c *caretaker.Case, now time.Time, missing func(string, error)) {
	if g.Hub == nil {
		c.Add(openCases, "No agent reads cases from this computer. They are a list for you and the person.")
	} else {
		line := "Cases go to " + g.Hub.Agent + ", an agent that can research a problem and tell the person."
		h, err := g.Store.HubState(ctx)
		missing(openCases, err)
		seen, err := time.Parse(time.RFC3339, h.AgentSeen)
		switch {
		case err != nil:
			line += " " + g.Hub.Agent + " has not read any yet."
		default:
			line += " " + g.Hub.Agent + " last read them " + seen.Local().Format("Mon Jan 2 15:04") + "."
		}
		if h.Problem != "" {
			line += " The last call to the hub failed: " + h.Problem + "."
		}
		c.Add(openCases, line)
	}
	list, err := g.Store.RecentCases(ctx, 40)
	missing(openCases, err)
	n := 0
	for _, k := range list {
		live := k.Status == store.CaseOpen || k.Status == store.CaseSnoozed
		if !live && !since(k.UpdatedAt, comesBack) {
			continue
		}
		if live {
			c.Cases = append(c.Cases, k.ID)
			n++
		}
		state := k.Status
		if k.Status == store.CaseOpen {
			state += ", waiting on " + map[string]string{store.ForAgent: "the agent", store.ForPerson: "the person", store.ForMachine: "you"}[k.WaitingOn]
		} else if k.Status == store.CaseSnoozed {
			state += " until " + k.SnoozeUntil[:min(10, len(k.SnoozeUntil))]
		}
		line := fmt.Sprintf("Case %d [%s], %s, opened by %s: %s", k.ID, k.Severity, state, k.OpenedBy, clip(k.Summary, 600))
		if live && k.FixedWhen != "" {
			line += " Fixed when: " + k.FixedWhen
		}
		c.Add(openCases, line)
		for _, m := range k.Comments[max(0, len(k.Comments)-8):] {
			who := m.Author
			if who == store.Agent && g.Hub != nil {
				who = g.Hub.Agent
			}
			c.Add(openCases, fmt.Sprintf("On case %d, %s wrote: %s", k.ID, who, clip(m.Body, 2000)))
		}
	}
	if err == nil && n == 0 {
		c.Add(openCases, "No case is open.")
	}
}

// keepCases does what the caretaker decided about cases, and returns what was
// not done.
func (g *Ghost) keepCases(ctx context.Context, r caretaker.Reply) (dropped []string) {
	for _, m := range r.Cases {
		next := m.Next
		if next == store.ForAgent && g.Hub == nil {
			next = store.ForPerson
		}
		said := store.CaseComment{Author: "caretaker", Body: m.Says}
		var c store.HouseCase
		var err error
		if m.Case == 0 {
			c = store.HouseCase{Key: "caretaker/" + store.NewID(), Title: headline(m.Title), Severity: finding.SevInfo, Status: store.CaseOpen, WaitingOn: next,
				OpenedBy: "caretaker", Summary: m.Says, FixedWhen: "The caretaker or the agent closes it."}
			err = g.Store.SaveCase(ctx, &c)
		} else if c, err = g.Store.Case(ctx, m.Case); err == nil {
			switch {
			case next != caretaker.CloseCase:
				c.Status, c.WaitingOn, c.SnoozeUntil = store.CaseOpen, next, ""
			case c.OpenedBy == "go":
				dropped = append(dropped, fmt.Sprintf("Case %d stays open, because Go opened it and closes it when the trouble is gone. What you said is on it.", c.ID))
			default:
				c.Status, c.Reason = store.CaseClosed, cut(m.Says, 400)
			}
			err = g.Store.SaveCase(ctx, &c, said)
		}
		if err != nil {
			dropped = append(dropped, fmt.Sprintf("A line on a case was not kept (%v): %s", err, m.Says))
		}
	}
	return dropped
}

// ghostRaises opens a case in the ghost's own name.
func (g *Ghost) ghostRaises(ctx context.Context, key, title, body string) {
	if g.IsSimulated() {
		return
	}
	said := store.CaseComment{Author: "ghost", Body: body}
	was, found, err := g.Store.LastCase(ctx, key)
	if err == nil && found && (was.Status == store.CaseOpen || was.Status == store.CaseSnoozed) {
		err = g.Store.SaveCase(ctx, &was, said)
	} else if err == nil {
		err = g.Store.SaveCase(ctx, &store.HouseCase{Key: key, Title: title, Severity: finding.SevInfo, Status: store.CaseOpen, WaitingOn: g.firstStop(),
			OpenedBy: "ghost", Summary: body, FixedWhen: "The caretaker or the agent closes it."})
	}
	if err != nil {
		g.logf("cases: %v", err)
	}
}

// wonder lets the ghost ask about one of the small things nobody else would
// mention. Each can be asked about once.
func (g *Ghost) wonder(ctx context.Context, verdicts map[string]expert.Conclusion) {
	const job = "wonder"
	if g.Hub == nil || g.Cfg.Machine.Full || g.plan.Done[job] || !g.mayPlay(ctx) {
		return
	}
	var known []string
	list := []life.Choice{{Say: "nothing today"}}
	for _, name := range sorted(verdicts) {
		c := verdicts[name]
		if c.Quiet || c.Severity != finding.SevInfo || c.Says == "" {
			continue
		}
		if _, asked, err := g.Store.LastCase(ctx, "ghost/"+name); err != nil || asked {
			continue
		}
		say := strings.ReplaceAll(name, "_", " ")
		known = append(known, upperFirst(say)+": "+clip(c.Says, 240))
		list = append(list, life.Choice{Say: say, About: name})
	}
	if len(known) == 0 {
		return
	}
	turn, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	c, ok := g.pick(turn, g.Hub.Agent+" is good with computers and will look into one thing for you, if you ask. None of these is urgent, and asking for nothing is fine. What would you ask about?", known, list)
	if !ok {
		g.decision(ctx, job, "deferred", "no answer")
		return
	}
	if c.About == "" {
		g.decision(ctx, job, "done", "nothing to ask today")
		return
	}
	g.ghostRaises(ctx, "ghost/"+c.About, "The ghost asks about "+c.Say, verdicts[c.About].Says)
	g.keepMoments(ctx, life.Moment{Day: g.plan.Day(), Kind: "ask", About: penPal, Text: "you asked " + g.Hub.Agent + " about " + c.Say})
	g.decision(ctx, job, "done", "asked about "+c.Say)
}

const penPal = "pen pal"

// writePenPal gives the ghost a chance to write to its pen pal once a day.
func (g *Ghost) writePenPal(ctx context.Context) {
	const job = "pen_pal"
	if g.Hub == nil || g.plan.Done[job] || !g.mayPlay(ctx) {
		return
	}
	turn, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	letters, err := g.Store.PenLetters(turn, 20)
	if err != nil {
		g.logf("pen pal: %v", err)
		return
	}
	past, fresh, err := g.Store.Moments(turn)
	if err != nil {
		g.logf("pen pal: %v", err)
		return
	}
	today := g.plan.Day()
	p := life.PenPage{Today: today, To: g.Hub.Agent}
	from := time.Now().AddDate(0, 0, -7).Format(time.DateOnly)
	for _, l := range letters { // newest first
		at, err := time.Parse(time.RFC3339, l.At)
		if err != nil {
			continue
		}
		if l.Author == store.Agent {
			if p.Unanswered == 0 {
				p.Theirs = l.Body
			}
			break
		}
		if p.Unanswered == 0 {
			from = max(from, at.Local().AddDate(0, 0, 1).Format(time.DateOnly))
		}
		p.Unanswered++
	}
	for _, m := range append(past, fresh...) {
		if m.Day >= from && m.About != penPal && m.Kind != life.Hope && m.Kind != life.Like {
			p.News = append(p.News, m.Say(today))
		}
	}
	p.News = p.News[max(0, len(p.News)-5):]
	if p.Theirs == "" && len(p.News) == 0 {
		g.decision(ctx, job, "deferred", "no news to write about")
		return
	}
	c, ok := g.pick(turn, "Do you feel like writing to your pen pal "+p.To+" today?", p.Known(), []life.Choice{{Say: "write a letter", About: "write"}, {Say: "not today"}})
	if !ok || c.About == "" {
		state := "done"
		if !ok {
			state = "deferred"
		}
		g.decision(ctx, job, state, "no letter today")
		return
	}
	client := *g.Model
	client.MaxTokens = min(client.MaxTokens, 160)
	var body string
	_, _, err = g.completeWakingWith(turn, &client, job, []model.Message{{Role: "system", Content: g.character()}, {Role: "user", Content: p.Prompt()}}, life.PageGrammar, 2, func(raw string) error {
		var err error
		body, err = life.Usable(raw)
		return err
	})
	if err == nil {
		_, err = g.Store.AddPenLetter(ctx, store.PenLetter{Author: "ghost", Body: body})
	}
	if err != nil {
		g.decision(ctx, job, "deferred", "no letter came of it")
		g.logf("pen pal: %v", err)
		return
	}
	g.keepMoments(ctx, life.Moment{Day: today, Kind: "wrote", About: penPal, Text: "you wrote to your pen pal " + p.To})
	g.decision(ctx, job, "done", "wrote a letter")
}
