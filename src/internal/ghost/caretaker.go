package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// THE CARETAKER'S VISIT. A capable model reads everything the house recorded,
// decides whether the person should hear about it, and leaves notes for the
// next visit. Go still measures, still owns severity, and still sends a
// critical notice itself if the caretaker is away or says nothing.

// onDuty returns the caretaker, or nil when nobody holds the job.
func (g *Ghost) onDuty(ctx context.Context) caretaker.Mind {
	if g.IsSimulated() || g.Store == nil {
		return nil
	}
	if g.Care != nil {
		return g.Care
	}
	mind, why := advisor.Caretaker(ctx, g.Cfg, g.Store)
	if mind == nil {
		if p, err := g.Store.CaretakerPolicy(ctx); err == nil && p.Hired {
			g.decision(ctx, "caretaker", "deferred", why)
		}
	}
	return mind
}

// matter is something Go concluded or flagged this waking.
type matter struct{ sensor, severity, rule, says string }

func (m matter) key() string { return m.sensor + "/" + m.severity + "/" + m.rule }

// visitDue says why the caretaker should look now, or "" to leave them be.
// Once a day, and sooner for something new or for a letter to answer.
func (g *Ghost) visitDue(last []store.CaretakerVisit, matters []matter, letters int, now time.Time) string {
	if len(last) == 0 {
		return "first visit"
	}
	if g.Early {
		return "asked to look now"
	}
	if letters > 0 {
		return "a letter to answer"
	}
	for _, m := range matters {
		if m.severity != finding.SevInfo && !slices.Contains(last[0].Saw, m.key()) {
			return "something new: " + m.sensor
		}
	}
	at, err := time.Parse(time.RFC3339, last[0].At)
	if err != nil || at.Local().Format(time.DateOnly) != now.Local().Format(time.DateOnly) {
		return "daily visit"
	}
	return ""
}

// refused opens the reason a reply was unusable, in the job record.
const refused = "reply refused: "

type careOutcome struct {
	visited bool // a checked reply arrived
	seen    bool // nothing here is news to the caretaker
	letter  string
}

func (g *Ghost) callCaretaker(ctx context.Context, mind caretaker.Mind, runID string, matters []matter) careOutcome {
	last, err := g.Store.CaretakerVisits(ctx, 14)
	if err != nil {
		g.decision(ctx, "caretaker", "failed", "notebook unavailable")
		return careOutcome{}
	}
	// Mail that came in since the last visit. Anything older was in that case file.
	letters := 0
	if replies, err := g.Store.Replies(ctx, 10); err == nil && len(last) > 0 {
		for _, r := range replies {
			if r.Accepted && r.RunID == runID {
				letters++
			}
		}
	}
	why := g.visitDue(last, matters, letters, time.Now())
	if why == "" && g.answered > 0 {
		why = "an answer from the agent"
	}
	if why == "" {
		g.decision(ctx, "caretaker", "deferred", "visited today and nothing is new")
		return careOutcome{seen: true}
	}
	charter, err := caretaker.Charter(g.Cfg.StateDir, g.Cfg.Machine.Full)
	if err != nil {
		g.decision(ctx, "caretaker", "failed", "charter unavailable")
		g.logf("caretaker: %v", err)
		return careOutcome{}
	}
	file, offers := g.CaseFile(ctx, last, matters)
	// Kept so another model can sit the same day later. A lost copy is no reason
	// to miss the visit.
	if err := caretaker.SaveCase(g.Cfg.StateDir, runID, charter, file, offers); err != nil {
		g.logf("caretaker: case not kept: %v", err)
	}
	answer, err := mind(ctx, caretaker.Question{Charter: charter, Case: file.String(), Schema: caretaker.Schema(offers)})
	if err != nil {
		g.decision(ctx, "caretaker", "failed", err.Error())
		g.logf("caretaker: %v", err)
		return careOutcome{}
	}
	reply, err := caretaker.Parse(answer.Text, file, offers)
	if err != nil {
		g.decision(ctx, "caretaker", "failed", refused+err.Error())
		g.logf("caretaker: reply refused: %v; it began %q", err, clip(answer.Text, 200))
		return careOutcome{}
	}
	saw := []string{}
	for _, m := range matters {
		saw = append(saw, m.key())
	}
	made := []store.Offer{}
	for _, o := range reply.Offers {
		created, err := g.Store.RequestService(ctx, runID, 0, o.Action, "The caretaker asks: "+o.Why, false)
		if err != nil {
			g.logf("caretaker: request not filed: %v", err)
			reply.Dropped = append(reply.Dropped, o.Action+" could not be put to the person: "+err.Error()+".")
		}
		if created {
			made = append(made, o)
		}
	}
	// Before the page is saved, so the page can say what was not kept. The same
	// words are kept only once, so a visit that is repeated repeats nothing.
	reply.Dropped = append(reply.Dropped, g.keepMemories(ctx, runID, answer.Model, reply)...)
	reply.Dropped = append(reply.Dropped, g.keepCases(ctx, reply)...)
	for _, d := range reply.Dropped {
		g.logf("caretaker: %s", d)
	}
	visit := store.CaretakerVisit{Dropped: reply.Dropped, RunID: runID, Model: answer.Model, Facts: file.Len(), Letter: reply.Letter, Claims: reply.Resolve(file),
		Offers: made, Notebook: reply.Notebook, Watch: reply.Watch, ForGhost: reply.ForGhost, Saw: saw}
	if err := g.Store.AddCaretakerVisit(ctx, visit); err != nil {
		// Without a notebook page the next waking would ask and pay again.
		g.decision(ctx, "caretaker", "failed", "notebook page not saved")
		g.logf("caretaker: %v", err)
		return careOutcome{}
	}
	if line := strings.TrimSpace(reply.ForGhost); line != "" {
		g.keepMoments(ctx, life.FromCaretaker(g.plan.Day(), line))
	}
	out := careOutcome{visited: true}
	state := "looked, and stayed quiet"
	if reply.Undecided() {
		// Nobody chose quiet, so Go speaks for itself below.
		out.visited, state = false, "looked, and left no letter to send"
	} else if reply.Write {
		out.letter = reply.Render(file, answer.Model)
		state = "wrote a letter"
		// Marks incoming mail as answered, and shows on the overview.
		if err := g.Store.AddDayNote(ctx, store.DayNote{RunID: runID, Body: reply.Letter, Model: answer.Model, Voice: "caretaker"}); err != nil {
			g.logf("caretaker: %v", err)
		}
	}
	g.decision(ctx, "caretaker", "done", why+"; "+state)
	return out
}

// keepMemories puts away first, so a full memory can take something new. A
// memory that cannot be kept does not undo the visit. It returns what was not
// done, for the caretaker to read next time.
func (g *Ghost) keepMemories(ctx context.Context, runID, by string, r caretaker.Reply) (dropped []string) {
	for _, id := range r.Forget {
		if err := g.Store.PutAway(ctx, id, by); err != nil {
			dropped = append(dropped, fmt.Sprintf("Memory %d was not put away: %v.", id, err))
		}
	}
	for _, m := range r.Remember {
		if err := g.Store.Remember(ctx, store.CaretakerMemory{About: m.About, Body: m.Text, By: by, RunID: runID}); err != nil {
			dropped = append(dropped, fmt.Sprintf("A memory was not kept (%v): %s", err, m.Text))
		}
	}
	return dropped
}

// careOffers are the repairs a caretaker may ask for. Each one is checked again
// against a fresh reading after a person approves it.
func (g *Ghost) careOffers() []string {
	if !g.Cfg.HasDocker() {
		return nil
	}
	out := []string{startDockerAction, restartDockerDesktopAction, "restart_calibre_web"}
	if g.Cfg.Immich.Dir != "" {
		out = append(out, "restart_immich")
	}
	return slices.DeleteFunc(out, func(id string) bool { ok, _ := runbook.MayGhostPerform(id); return !ok })
}

// CaseFile gathers everything the house has recorded into numbered lines. A
// part that cannot be read says so: a gap the caretaker cannot see is worse
// than one they can.
func (g *Ghost) CaseFile(ctx context.Context, last []store.CaretakerVisit, matters []matter) (*caretaker.Case, []string) {
	c := &caretaker.Case{}
	now := time.Now()
	missing := func(area string, err error) {
		if err != nil {
			c.Add(area, "Could not be read: "+err.Error())
		}
	}
	day := func(ts string) string {
		if t, err := time.Parse(time.RFC3339, ts); err == nil {
			return t.Local().Format("Mon Jan 2 15:04")
		}
		return ts
	}

	const house = "The house today"
	c.Add(house, "It is "+now.Format("Monday January 2, 2006, 15:04")+".")
	c.Add(house, fmt.Sprintf("The computer is %s. The ghost's name is %s. The person here is called %s.", g.Cfg.HardwareName(), g.Cfg.ShortName(), g.Cfg.Correspondent()))
	local := g.loaded
	if local == "" {
		local = "not answering"
	}
	c.Add(house, "The ghost, bees and zombies run on: "+local+".")
	if e, err := g.Store.Expenses(ctx, now); err == nil {
		c.Add(house, fmt.Sprintf("Hosted models have cost $%.4f of this year's $%.2f.", e.Year, e.Cap))
	}
	t := g.Cfg.Thresholds
	c.Add(house, fmt.Sprintf("Go's disk rules now: under %.0f GB free is a warning, under %.0f GB is critical. Above that, a warning if the usual daily rate fills the disk within %.0f days, or if one day takes %.0f GB. Older diary pages may quote older rules.",
		t.DiskWarnFreeGB, t.DiskCriticalFreeGB, t.DiskFillDays, t.DiskJumpGB))

	const kept = "What you remember"
	memories, err := g.Store.CaretakerMemories(ctx, false)
	missing(kept, err)
	about := map[string]string{"self": "about yourself", "person": "about the person", "house": "about the house", "ghost": "about the ghost"}
	for _, subject := range store.MemoryAbout {
		for _, m := range memories {
			if m.About == subject {
				by := "by " + m.By
				if m.By == "you" {
					by = "written by the person"
				}
				c.Memories = append(c.Memories, m.ID)
				c.Add(kept, fmt.Sprintf("Memory %d, %s, %s, %s: %s", m.ID, about[subject], day(m.At), by, m.Body))
			}
		}
	}
	if err == nil {
		c.Add(kept, fmt.Sprintf("%d of %d memories in use.", len(memories), store.MaxCaretakerMemories))
	}

	const now_ = "What Go concludes right now"
	for _, m := range matters {
		line := fmt.Sprintf("%s [%s]: %s", m.sensor, m.severity, m.says)
		if m.rule != "" {
			line += " (rule " + m.rule + ")"
		} else {
			line += " (flagged; no rule settles it)"
		}
		c.Add(now_, line)
	}
	if g.preview {
		c.Add(now_, "This is a preview. The rules run during a wake-up, and what they say goes here.")
	} else if len(matters) == 0 {
		c.Add(now_, "No rule has anything to say.")
	}

	g.caseLines(ctx, c, now, missing)

	since := now.AddDate(0, 0, -7)
	if len(last) > 0 {
		if at, err := time.Parse(time.RFC3339, last[0].At); err == nil {
			since = at
		}
	}
	list, from, err := g.Store.Changed(ctx, since, now)
	what := "What changed since " + from.Local().Format("Mon Jan 2 15:04")
	missing(what, err)
	for i, ch := range list {
		if i == 60 {
			c.Add(what, fmt.Sprintf("%d smaller changes are left out.", len(list)-60))
			break
		}
		c.Add(what, ch.Text)
	}
	if err == nil && len(list) == 0 {
		c.Add(what, "Nothing the ghost compares is different.")
	}

	const gauges = "The newest reading of every gauge"
	snap, err := g.Store.SnapshotAt(ctx, now)
	missing(gauges, err)
	for _, name := range sorted(snap) {
		c.Add(gauges, fmt.Sprintf("%s, %s: %s", name, snap[name].At.Local().Format("Mon Jan 2 15:04"), clip(string(snap[name].Payload), 3000)))
	}

	const past = "Findings already on record, newest first"
	rows, err := g.Store.Findings(ctx, 40, "", "")
	missing(past, err)
	// The same finding every six hours is one fact with a count.
	type tally struct {
		row   store.FindingRow
		times int
	}
	var tallies []*tally
	for _, f := range rows {
		if f.RunID == g.currentRun {
			continue
		}
		i := slices.IndexFunc(tallies, func(t *tally) bool {
			return t.row.Sensor == f.Sensor && t.row.Rule == f.Rule && t.row.Severity == f.Severity
		})
		if i >= 0 {
			tallies[i].times++
			continue
		}
		tallies = append(tallies, &tally{f, 1})
	}
	for _, t := range tallies {
		by := "rule " + t.row.Rule
		if t.row.Rule == "" {
			by = "zombie on " + t.row.Model
		}
		c.Add(past, fmt.Sprintf("%s, %s [%s] by %s, %d time(s) lately: %s", day(t.row.CreatedAt), t.row.Sensor, t.row.Severity, by, t.times, clip(t.row.Body, 400)))
	}

	g.ghostCase(ctx, c, now, missing)

	const bees = "The bees and zombies"
	wakings, err := g.Store.Wakings(ctx, 25)
	missing(bees, err)
	for _, w := range wakings {
		took := "unfinished"
		if !w.Ended.IsZero() {
			took = w.Ended.Sub(w.Started).Round(time.Second).String()
		}
		c.Add(bees, fmt.Sprintf("%s: asked about %s, %d attempt(s), %s.", w.Started.Local().Format("Mon Jan 2 15:04"), w.Sensor, w.Attempts, took))
	}
	if refused, err := g.Store.RetryStats(ctx, now.AddDate(0, 0, -14)); err == nil {
		for _, why := range sorted(refused) {
			c.Add(bees, fmt.Sprintf("In two weeks, %d answer(s): %s.", refused[why], why))
		}
	}

	const work = "The harness itself"
	runs, err := g.Store.Runs(ctx, 14, "")
	missing(work, err)
	for _, r := range runs {
		if r.EndedAt != "" {
			c.Add(work, fmt.Sprintf("%s: %s, %d readings, %d findings, %d letters. %s", day(r.StartedAt), r.Outcome, r.Readings, r.Findings, r.Letters, r.Note))
		}
	}
	plan, err := g.Store.LatestPlan(ctx)
	missing(work, err)
	for _, j := range plan {
		if !strings.HasPrefix(j.Job, "sensor/") {
			c.Add(work, fmt.Sprintf("Job %s: %s. %s", j.Job, j.State, j.Reason))
		}
	}

	const asked = "What was asked for, and what the person decided"
	props, err := g.Store.Proposals(ctx, false, 20)
	missing(asked, err)
	for _, p := range props {
		state := p.Decision
		if state == "" {
			state = "no answer yet"
		}
		if p.DoneAt != "" {
			state += ", then: " + p.DoneNote
		}
		c.Add(asked, fmt.Sprintf("%s: %s. %s Decision: %s", day(p.CreatedAt), p.Action, clip(p.Rationale, 240), state))
	}

	const post = "Letters"
	sent, err := g.Store.RecentLetters(ctx, 15)
	missing(post, err)
	for _, l := range sent {
		c.Add(post, "Sent "+l.CreatedAt.Local().Format("Mon Jan 2 15:04")+": "+l.Subject)
	}
	replies, err := g.Store.Replies(ctx, 10)
	missing(post, err)
	for _, r := range replies {
		if r.Accepted {
			c.Add(post, fmt.Sprintf("Received %s, %q: %s", day(r.ReceivedAt), r.Subject, clip(r.Body, 2000)))
		}
	}
	if len(replies) == 0 {
		c.Add(post, "No reply has arrived.")
	}
	if pins, err := g.Store.ActiveMessages(ctx, now, g.Cfg.Correspondent(), "reflection"); err == nil {
		for _, p := range pins {
			c.Add(post, fmt.Sprintf("Pinned by %s: %q", p.Sender, clip(p.Body, 500)))
		}
	}

	offers := g.careOffers()
	const repairs = "Repairs you can ask for"
	for _, id := range offers {
		spec, _ := runbook.Spec(id)
		state, err := g.Store.ServiceRequestState(ctx, id, false)
		if err != nil || state == "" {
			state = "Not asked for at the moment."
		}
		c.Add(repairs, id+": "+spec.Summary+". "+state)
	}
	if len(offers) == 0 {
		c.Add(repairs, "None on this computer.")
	}

	const book = "Your notebook, newest page first"
	for i, v := range last {
		page := day(v.At) + ", by " + v.Model + ": " + v.Notebook
		if len(v.Watch) > 0 {
			page += " Watching: " + strings.Join(v.Watch, "; ") + "."
		}
		if v.Letter == "" {
			page += " No letter was sent."
		} else if i < 4 {
			page += " The letter said: " + clip(v.Letter, 4000)
		} else {
			page += " A letter was sent."
		}
		if v.ForGhost != "" {
			page += " Left for the ghost: " + v.ForGhost
		}
		if len(v.Dropped) > 0 && i < 4 {
			page += " Go could not use all of that reply: " + strings.Join(v.Dropped, " ")
		}
		c.Add(book, page)
	}
	if len(last) == 0 {
		c.Add(book, "The notebook is empty. This is the first visit.")
	}
	if at, why, err := g.Store.LastDecision(ctx, "caretaker", "failed"); err == nil && strings.HasPrefix(why, refused) &&
		(len(last) == 0 || at.UTC().Format(time.RFC3339) >= last[0].At) {
		c.Add(book, "The reply on "+at.Local().Format("Mon Jan 2 15:04")+" could not be used at all: "+strings.TrimPrefix(why, refused)+". Nothing in it reached anybody.")
	}
	return c, offers
}

// ghostCase is the ghost's own life: its charter, diary, digest, reminders,
// garden and game.
func (g *Ghost) ghostCase(ctx context.Context, c *caretaker.Case, now time.Time, missing func(string, error)) {
	const area = "The ghost"
	if raw, err := os.ReadFile(g.Cfg.BuddhaPath()); err == nil {
		c.Add(area, "Its charter: "+clip(g.Cfg.RenderCharter(string(raw)), 6000))
	} else {
		missing(area, err)
	}
	if born, err := g.Store.Born(ctx); err == nil && !born.IsZero() {
		c.Add(area, "This ghost moved in on "+born.Local().Format("Monday, January 2, 2006")+". The one before is archived, and this one knows nothing of it. It inherited the garden.")
	}
	past, fresh, err := g.Store.Moments(ctx)
	missing(area, err)
	if h, open := life.Waiting(append(past, fresh...), now.Local().Format(time.DateOnly)); open {
		c.Add(area, "It is looking forward to this: to "+h.Text+".")
	}
	if g.Diary != nil {
		entries, err := g.Diary.Read()
		missing(area, err)
		for i, e := range entries {
			if i == 14 {
				break
			}
			c.Add(area, "Diary, "+e.At.Local().Format("Mon Jan 2 15:04")+": "+clip(e.Body, 700))
		}
	}
	if raw, err := os.ReadFile(filepath.Join(g.Cfg.StateDir, "digest.md")); err == nil {
		c.Add(area, "Its last weekly digest: "+clip(string(raw), 2500))
	}
	notes, err := g.Store.NotesToSelf(ctx, false, 10)
	missing(area, err)
	for _, n := range notes {
		c.Add(area, "A reminder it left itself: "+clip(n.Body, 300))
	}
	if garden, err := g.Store.Garden(ctx); err == nil {
		var pots []string
		for _, p := range garden.Pots {
			pots = append(pots, fmt.Sprintf("%s stage %d of 3, water %d", p.Name, p.Stage, p.Water))
		}
		c.Add(area, "Its garden: "+garden.Pin(now)+" Pots: "+strings.Join(pots, "; ")+".")
	}
}

func sorted[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// clip keeps one long record from crowding out the rest, and says it did.
func clip(s string, n int) string {
	if json.Valid([]byte(s)) {
		s = strings.TrimSpace(s)
	} else {
		s = strings.Join(strings.Fields(s), " ")
	}
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + fmt.Sprintf(" … (%d more characters)", len(r)-n)
	}
	return s
}

// flagged is a reading Go found interesting and no rule settled.
func flagged(t taken) matter {
	return matter{sensor: t.r.Sensor, severity: t.r.Severity, says: expert.Brief(t.r)}
}

// CaretakerPreview is the case file as it would be sent now, for a person to
// read. It calls nothing.
func (g *Ghost) CaretakerPreview(ctx context.Context) (charter, file string, err error) {
	charter, c, _, err := g.previewCase(ctx)
	if err != nil {
		return "", "", err
	}
	return charter, c.String(), nil
}

// KeepCase saves today's case file for the interview, for a house that has had
// no visits yet.
func (g *Ghost) KeepCase(ctx context.Context) error {
	charter, c, offers, err := g.previewCase(ctx)
	if err != nil {
		return err
	}
	return caretaker.SaveCase(g.Cfg.StateDir, "preview", charter, c, offers)
}

func (g *Ghost) previewCase(ctx context.Context) (charter string, c *caretaker.Case, offers []string, err error) {
	if charter, err = caretaker.Charter(g.Cfg.StateDir, g.Cfg.Machine.Full); err != nil {
		return "", nil, nil, err
	}
	last, err := g.Store.CaretakerVisits(ctx, 14)
	if err != nil {
		return "", nil, nil, err
	}
	g.preview = true
	defer func() { g.preview = false }()
	c, offers = g.CaseFile(ctx, last, nil)
	return charter, c, offers, nil
}
