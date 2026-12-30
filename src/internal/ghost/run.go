// Package ghost orchestrates one wake-up: sense, judge, record, write.
package ghost

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/diskuse"
	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/fixture"
	"github.com/matthewdeanmartin/ghost/internal/gpureview"
	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/planner"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

type Ghost struct {
	preview    bool     // the case file is for a person to read; no rules have run
	testHelp   helpCall // offline tests replace the provider and credential check
	Scheduled  bool
	plan       planner.Plan
	Weekly     bool
	ObserveGPU func(context.Context, string, func(context.Context) (bool, error)) gpureview.Window
	Cfg        *config.Config
	Store      *store.Store
	Model      *model.Client
	Mail       *mail.Maildir
	AdminURL   string // Default local site for the run's realm, including its trailing slash.
	Source     sensor.Source
	Book       *runbook.Book
	Log        func(string, ...any)

	// Diary is the ghost's own record of what happened to it. Nil disables it.
	Diary *diary.Diary

	// Care stands in for the hired caretaker in tests. Nil asks the settings.
	Care caretaker.Mind

	// Hub is where cases and pen pal letters go. Nil keeps them on this computer.
	Hub *hub.Config
	// answered counts the agent's answers that came in this run for this end.
	answered int

	// Hand stands in for the caretaker's skilled work in tests, by job name.
	Hand func(job string) *model.Client

	// currentRun is the run id, so that judge() can attach a transcript to it.
	//
	// A field rather than a threaded parameter because judge() is already
	// four arguments deep and this is run-scoped state, not per-reading input.
	// Not exported: nothing outside this package should set it.
	currentRun string

	// atRest is set when a caretaker does the work, so the local model has none.
	atRest bool

	// quietPage is set when a day held nothing for the ghost to write about.
	quietPage bool
	// passed is set when the ghost was asked for a page and chose not to write.
	passed  bool
	testOff bool // offline tests have no Windows event log to ask

	// loaded is the model the server reported at the start of this run, and
	// voice is the prompt register in force. Both are run-scoped and stamped
	// on every waking and finding -- see byline.go.
	loaded string
	voice  voice.Voice

	// Quiet holds the quiet-time jobs. Nil means none are configured, which
	// is the default: these read more of the machine than fault detection
	// needs and are opt-in.
	Quiet       *quiet.Registry
	QuietForRun func(context.Context) *quiet.Registry

	// AllTiers bypasses tier scheduling: read every registered sensor.
	//
	// Set for a manual run (the operator asked for everything) and for a
	// replay (the fixture defines the sensor set). Deliberately NOT derived
	// from the trigger string -- see tierDue.
	AllTiers bool

	// Early is a wake-up that does not wait for its day (`ghost run --once
	// --early`). The operator: waiting 24 hours must not be part of
	// development, production or a smoke test. The clocks it treats as run
	// out are the ones that only PACE the ghost's own work: the daily tidy,
	// the daily quiet jobs, the daily backup push, the weekly reckoning.
	// It never overrides a promise to the operator: a decline, a rejection,
	// a suggestion cooldown, an expiry, or the budget on disk scans.
	Early bool

	// Simulated is set when replaying a fixture. Its presence watermarks the
	// letter subject, so a simulated letter can never be mistaken for an
	// observation -- the same discipline as the void/fail distinction.
	Simulated fixture.Manifest
	// StartDocker starts Docker Desktop (S26). Nil means the real launcher;
	// tests set it so nothing is started.
	StartDocker   func() error
	ComposeUp     func(dir string) error
	Git           func(ctx context.Context, dir, stdin string, env []string, args ...string) (string, error)
	GitHubBaseURL string
	// RestartDockerDesktop stands in for the real restart in tests.
	RestartDockerDesktop func() error
	// GitHubToken stands in for `gh auth token` in tests (nil: the real one).
	GitHubToken func(context.Context) (string, error)
}

// IsSimulated reports whether this run is a replay.
func (g *Ghost) IsSimulated() bool { return g.Simulated.Name != "" }

// taken pairs a reading with its stored row id, so a finding can point back at
// the exact measurement it was derived from -- the link the approval screen and
// the letter footer both depend on.
type taken struct {
	id int64
	r  sensor.Reading
}

// Outcome of one run, for the CLI's exit code.
type Outcome struct {
	RunID    string
	Readings int
	Findings int
	// Ruled counts findings the expert rules concluded with no model call;
	// they are included in Findings.
	Ruled   int
	Letters int
	Quiet   int
	// QuietJobs counts quiet-time jobs that ran; QuietNotes counts those that
	// had something to say. The gap between them is the useful number: it says
	// how often a job fired and found nothing, which is how you tell a
	// well-targeted trigger from one that fires on noise.
	QuietJobs  int
	QuietNotes int
	Voids      int
	SensorFail int
	Status     string // ok | partial | failed
	Note       string
}

func newRunID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return time.Now().UTC().Format("20060102T150405") + "-" + hex.EncodeToString(b)
}

// Run performs one wake-up.
//
// Order is deliberate: the run row is written FIRST, so a process killed
// mid-run is visible afterwards as outcome IS NULL rather than vanishing.
func (g *Ghost) Run(ctx context.Context, trigger string) (out Outcome, runErr error) {
	out = Outcome{RunID: newRunID(), Status: "failed"}
	began := time.Now()
	// Set before anything can judge, so a transcript can never be orphaned
	// from the run that produced it.
	g.currentRun = out.RunID
	// An unknown voice stops the run before anything is read. Falling back
	// silently would label a run as testing one register while it used
	// another -- the one mistake the voice registry exists to prevent.
	v, err := voice.Lookup(g.Cfg.Model.Voice)
	if err != nil {
		out.Note = err.Error()
		return out, err
	}
	g.voice = v
	if err := g.Store.StartRun(ctx, out.RunID, trigger); err != nil {
		return out, fmt.Errorf("start run: %w", err)
	}
	incomplete := false
	defer func() {
		if !g.IsSimulated() && out.Status != "failed" && (g.Weekly || g.Scheduled && g.digestRetry(ctx)) {
			path, err := g.reckon(ctx, out.RunID, g.Weekly)
			if path != "" {
				out.Letters++
				if out.Note == "weekly letter pending" {
					out.Note = "weekly letter delivered"
				}
			}
			if err != nil {
				incomplete = true
				g.logf("reckoning: %v", err)
				if path == "" {
					out.Note = "weekly work incomplete"
				}
			}
		}
		// Finish operational mail first. A slow catalogue cannot delay an alert.
		if g.Cfg.Books.Enabled && runErr == nil && ctx.Err() == nil && !g.IsSimulated() {
			if !g.Cfg.HasModel() || g.Weekly || g.plan.Optional(time.Now(), 15*time.Second) != "" {
				g.decision(ctx, "books", "deferred", "model disabled or reserved for other work")
			} else if why, sent, err := g.bookshelf(ctx); err != nil {
				g.decision(ctx, "books", "failed", "review incomplete")
				g.recordActivity(ctx, "books", "review incomplete")
				g.logf("bookshelf: %v", err)
			} else if !sent {
				state := "done"
				if strings.HasPrefix(why, "Next bookshelf") {
					state = "deferred"
				}
				g.decision(ctx, "books", state, why)
			} else {
				g.decision(ctx, "books", "done", "reading letter delivered")
				out.Letters++
				if out.Letters == 1 {
					out.Note = "reading letter delivered"
				}
			}
		}
		if runErr == nil {
			g.identityBackup(ctx)
		}
		if out.Status == "ok" && (out.SensorFail > 0 || out.Voids > 0 || incomplete) {
			out.Status = "partial"
			out.Note = "incomplete coverage. " + out.Note
		}
		if runErr == nil {
			g.visitGarden(ctx, out)
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if err := g.Store.EndRun(cleanup, out.RunID, out.Status, out.Note); err != nil {
			runErr = errors.Join(runErr, err)
		}

	}()

	g.plan = planner.Plan{Now: began}
	g.plan.Deadline, _ = ctx.Deadline()
	if !g.AllTiers {
		g.plan.Completed, err = g.Store.RunsToday(ctx)
		if err != nil {
			return out, err
		}
		g.plan.Done, err = g.Store.CompletedToday(ctx, g.plan.Day())
		if err != nil {
			return out, err
		}
	}
	// An all-tier replay or manual inspection never consumes scheduled work.
	period := g.plan.Day()
	if g.AllTiers {
		period = out.RunID
	}
	g.loaded, g.answered = "", 0
	if g.Cfg.HasModel() {
		g.loaded = g.loadedModel(ctx)
	}
	if err := g.Store.SetRunModel(ctx, out.RunID, g.loaded, g.voice.ID); err != nil {
		g.logf("record model: %v", err)
	}
	gap := g.observationGap(ctx, out.RunID)

	// Approved charter amendments first, so today's reflection reads the
	// charter as the operator approved it (S19). A replay never touches it.
	if !g.IsSimulated() {
		g.applyCharter(ctx)
		g.applyFilings(ctx, out.RunID)
	}

	// Receive new correspondence before discretionary mail reviews consult active pins.
	ack := g.readInbox(ctx, out.RunID)
	hubUp := g.syncHub(ctx, true)

	// ---- sense
	//
	// Everything registered for this run's tiers is read and STORED. Only the
	// readings Go flags as interesting go on to the model: fourteen sensors
	// times one generation each would be minutes of GPU for a letter saying
	// nothing happened. A quiet sensor is recorded in full, it just gets no
	// prose.
	sensors := g.Source.Sensors()
	var readings, perceived []taken
	var unread []sensor.Reading
	var observations []string
	asked := 0 // findings written by perception calls, for the reflection
	// spaceParts are disk_usage scans: Go's words, added to the letter as
	// they are. The model is not asked about them (S17).
	var spaceParts []string
	// Named quietSensors, not quiet: a local named quiet would shadow the
	// quiet PACKAGE inside this function, and the next person to write
	// quiet.Result here would get an incomprehensible error.
	var quietSensors []string
	for _, sn := range sensors {
		job := "sensor/" + sn.Name()
		why := g.tierDue(sn.Tier(), job)
		if !g.IsSimulated() && !g.Cfg.UsesSensor(sn.Name()) {
			why = "disabled by machine profile"
		}
		if why != "" {
			if _, err := g.Store.StartJob(ctx, out.RunID, job, period, "deferred", why); err != nil {
				return out, err
			}
			continue
		}
		attempt, err := g.Store.StartJob(ctx, out.RunID, job, period, "running", "")
		if err != nil {
			return out, err
		}
		r := sn.Read(ctx)
		id, err := g.Store.Observe(ctx, attempt, store.Reading{
			RunID: out.RunID, Sensor: r.Sensor, TakenAt: r.TakenAt,
			OK: r.OK, Err: r.Err, Payload: r.PayloadJSON(),
		})
		if err != nil {
			return out, fmt.Errorf("insert reading %s: %w", r.Sensor, err)
		}
		out.Readings++
		if !r.OK {
			out.SensorFail++
			g.logf("sensor %s FAILED: %s", r.Sensor, r.Err)
			// Recorded but not judged: there is nothing to interpret, and
			// asking the model to comment on absent data invites confabulation.
			unread = append(unread, r)
			continue
		}
		if du, ok := r.Payload.(sensor.DiskUsagePayload); ok {
			for _, s := range du.Scans {
				// Low space gets the existing letter attachment. An investigation
				// with ample headroom leaves its report in Drives for reference.
				if s.Reason == "" || float64(s.FreeBytes)/(1<<30) < g.Cfg.Thresholds.DiskWarnFreeGB {
					spaceParts = append(spaceParts, "disk_usage "+s.Mount+" (Go's scan, no model)\n"+indent(s.Report))
				}
				observations = append(observations, spaceObservation(s))
			}
		}
		perceived = append(perceived, taken{id, r})
	}

	// ---- conclude (S18)
	//
	// The rules read every perception of the run together and settle what
	// they can. Only what they leave, and Go flagged as interesting, goes to
	// the model. A rule may also speak for a reading that was quiet on its
	// own (a slow clock is nothing until the CPU is busy), and may settle a
	// reading as quiet (updates already said under the pending restart).
	all := make([]sensor.Reading, 0, len(perceived))
	for _, t := range perceived {
		all = append(all, t.r)
	}
	observations = append(diskObservations(all, g.Cfg.Thresholds.DiskWarnFreeGB), observations...)
	// Failed readings go in too: the facts know what could not be read.
	var tried []sensor.Reading
	tried = append(tried, all...)
	tried = append(tried, unread...)
	seen := expert.NewFacts(tried, expert.Limits{
		DiskWarnFreeGB: g.Cfg.Thresholds.DiskWarnFreeGB,
		DiskCritFreeGB: g.Cfg.Thresholds.DiskCriticalFreeGB,
		DiskFillDays:   g.Cfg.Thresholds.DiskFillDays,
		DiskJumpGB:     g.Cfg.Thresholds.DiskJumpGB,
	})
	verdicts := expert.Settle(seen)
	dockerStarted := false
	if !g.IsSimulated() && g.Cfg.HasDocker() {
		// Approved runbook acts that need this run's readings (S26).
		dockerStarted = g.applyStartDocker(ctx, all)
		g.applyRestartImmich(ctx, all)
		g.applyCalibre(ctx, all, restoreCalibre)
		g.applyRestartDockerDesktop(ctx, all)
	}
	// Did what the ghost did before this run work? (S42)
	ruled := g.checkOutcomes(ctx, out.RunID, began, perceived)
	outcomes := len(ruled)
	for _, t := range perceived {
		// Inventory is a diagnostic observation, without a health verdict.
		if _, ok := t.r.Payload.(inventory.Snapshot); ok {
			continue
		}
		c, settled := verdicts[t.r.Sensor]
		switch {
		case settled && !c.Quiet:
			ruled = append(ruled, ruledReading{t, c})
		// The graphics card is recorded and never mailed. In ten days it was
		// 28 letters, mostly about the ghost's own model running.
		case settled, !t.r.Interesting, t.r.Sensor == "model_gpu":
			quietSensors = append(quietSensors, t.r.Sensor)
		default:
			readings = append(readings, t)
		}
	}
	out.Quiet = len(quietSensors)
	if len(perceived) == 0 {
		out.Note = "no sensor produced a usable reading"
		return out, errors.New(out.Note)
	}

	g.casesFrom(ctx, perceived, verdicts)

	// ---- judge
	var letterParts []string
	var matters, named []matter
	mind := g.onDuty(ctx)
	worst := finding.SevInfo
	for _, rr := range ruled {
		c := rr.c
		fid, err := g.Store.InsertFinding(ctx, store.Finding{
			RunID: out.RunID, ReadingID: rr.t.id, Severity: c.Severity,
			Sensor: c.Sensor, Body: c.Says, Rule: c.Rule,
			Stance:   string(runbook.StanceFor(c.Severity, true)),
			Response: c.Response,
			Because:  strings.Join(c.Because, "; "),
		})
		if err != nil {
			return out, fmt.Errorf("insert finding: %w", err)
		}
		out.Findings++
		out.Ruled++
		if c.Rule == "docker.stopped" && c.Response == startDockerAction {
			if dockerStarted {
				c.Says += ". Go already started Docker Desktop this waking."
			} else {
				c.Says += g.startStoppedDocker(ctx, out.RunID, fid, all)
			}
		} else {
			c.Says += g.proposeFor(ctx, out.RunID, fid, c.Response)
		}
		observations = append(observations, c.Sensor+" ["+c.Severity+"]: "+c.Says+" (rule "+c.Rule+")")
		worst = worseOf(worst, c.Severity)
		letterParts = append(letterParts, renderRuled(c))
		matters = append(matters, matter{c.Sensor, c.Severity, c.Rule, c.Says})
	}
	named = append(named, matters...)
	if mind != nil {
		// With a caretaker in the house, the local model has no paperwork.
		for _, t := range readings {
			matters = append(matters, flagged(t))
			g.decision(ctx, "review/"+t.r.Sensor, "deferred", "left to the caretaker")
		}
		readings = nil
	}
	judged, quietReviews := len(readings), 0
	// Preserve enough of the outer deadline to deliver rule-based notices.
	deliveryReserve := 30 * time.Second
	if g.Weekly {
		deliveryReserve = 90 * time.Second
	}
	reviewCtx, stopReview := reserve(ctx, deliveryReserve)
	defer stopReview()
	if g.Cfg.HasModel() {
		g.warmUp(reviewCtx, g.loaded)
	}
	for _, t := range readings {
		// Step 2: what the rules left is judged with the whole picture.
		var look string
		if g.speaking().ID == voice.V4.ID {
			related := supportingReadings[t.r.Sensor]
			for _, w := range runbook.Workflows {
				if w.Sensor == t.r.Sensor {
					related = w.Related
					break
				}
			}
			look = expert.FocusedContext(seen, verdicts, t.r.Sensor, related)
		} else {
			look = expert.Context(seen, verdicts, t.r.Sensor)
		}
		if !g.Cfg.HasModel() || reviewCtx.Err() != nil {
			g.decision(ctx, "review/"+t.r.Sensor, "deferred", "model disabled or review budget exhausted")
			incomplete = true
			continue
		}
		res, usage, by, voided, err := g.judge(reviewCtx, t.r, gap, look)
		if err != nil {
			incomplete = true
			g.decision(ctx, "review/"+t.r.Sensor, "failed", "judgment unavailable")
			g.logf("judge %s: %v", t.r.Sensor, err)
			if voided {
				out.Voids++
			}
			out.Note = strings.TrimSpace(out.Note + " judge " + t.r.Sensor + " failed;")
			continue
		}
		if res.Quiet {
			g.decision(ctx, "review/"+t.r.Sensor, "done", "chose silence")
			quietReviews++
			quietSensors = append(quietSensors, t.r.Sensor)
			out.Quiet++
			continue
		}
		g.decision(ctx, "review/"+t.r.Sensor, "done", "finding")
		sev := res.Severity
		if res.IsRefusal {
			// A refusal is a real outcome worth recording and telling the
			// operator about. It is stored at info severity because the
			// machine state is not the problem -- the request was.
			sev = finding.SevInfo
		}
		fid, err := g.Store.InsertFinding(ctx, store.Finding{
			RunID: out.RunID, ReadingID: t.id, Severity: sev,
			Sensor: t.r.Sensor, Body: res.Body, Model: by.Model,
			WakingID: by.WakingID, Temp: by.Temp, Attempt: by.Attempt, Voice: by.Voice,
			PromptTok: usage.PromptTokens, OutTok: usage.CompletionTokens,
			Voided:   voided,
			Stance:   string(runbook.StanceFor(t.r.Severity, t.r.Interesting)),
			Response: res.Response,
			Because:  res.Because,
		})
		if err != nil {
			return out, fmt.Errorf("insert finding: %w", err)
		}
		// A worker bee that chose a remedy from the runbook gets the same
		// approval flow as a rule (2026-12-10).
		if !res.IsRefusal {
			res.Body += g.proposeFromModel(ctx, out.RunID, fid, res.Action)
		}
		out.Findings++
		asked++
		observations = append(observations, t.r.Sensor+" ["+sev+"]: "+res.Body+" (perception)")
		worst = worseOf(worst, sev)
		letterParts = append(letterParts, g.renderSection(t.r, res, by))
		named = append(named, matter{sensor: t.r.Sensor, severity: sev})
	}
	// After the findings, so "C: is low" is read before where the space went.
	letterParts = append(letterParts, spaceParts...)
	// AN ALL-CALM RUN SENDS NOTHING, UNLESS IT HAS SOMETHING TO SAY.
	//
	// The operator's point: "if everything about the computer says everything
	// is fine, maybe we don't even tell the bot 'hey 100% of everything is
	// fine' because it isn't actionable, unless they got a quiet time task."
	//
	// The model is ALREADY not consulted on a calm sensor -- an uninteresting
	// reading is recorded and skipped above, never sent. What remained was a
	// letter reading "Nothing crossed a threshold. 17 sensors read clean",
	// which costs the operator an interruption and tells them nothing they
	// could act on. Worse, it trains them to stop opening the ghost's mail,
	// so the one letter that matters arrives in a folder they skim.
	//
	// So a calm run with no suggestion writes NO letter. The run is still
	// recorded and visible in the admin site, which is where "it is working
	// and nothing is wrong" belongs -- a page you visit, not a message you
	// receive.
	//
	// THE HEARTBEAT EXISTS BECAUSE SILENCE IS AMBIGUOUS. A channel quiet for
	// weeks is indistinguishable from a channel that broke, and the operator
	// should not have to check whether the watchdog is alive. So after
	// heartbeat_days of silence one letter goes out regardless, saying only
	// that nothing has happened and when it last looked.
	// "Calm means the GPU is available and a day has passed." Findings do not
	// occupy the model once judging has finished.
	optionalCtx, stopOptional := reserve(ctx, 2*time.Minute)
	defer stopOptional()
	if why := g.plan.Optional(time.Now(), 2*time.Minute); why != "" {
		g.decision(ctx, "optional", "deferred", why)
	} else if !g.IsSimulated() {
		if g.QuietForRun != nil {
			g.Quiet = g.QuietForRun(ctx)
		}
		g.atRest = mind != nil
		g.runQuiet(optionalCtx, &out, &letterParts)
		for _, area := range []string{"Downloads", "Desktop"} {
			if !g.Cfg.HasModel() {
				g.decision(ctx, "filing", "deferred", "model disabled")
				break
			}
			hand := g.helper(ctx, "filing")
			if g.atRest && hand == nil && g.Model != nil && g.Model.Cloud == nil && advisor.Small(g.Model.Weights(ctx), g.loaded) {
				g.decision(ctx, "filing", "deferred", "hosted sorting is off in Settings")
				break
			}
			note, err := g.reviewFolder(optionalCtx, hand, out.RunID, area)
			if err != nil {
				g.decision(ctx, "filing/"+area, "failed", "review incomplete")
				g.logf("%s curation: %v", area, err)
				g.recordActivity(ctx, strings.ToLower(area), "review incomplete")
			}
			if note != "" {
				letterParts = append(letterParts, note)
			}
		}
	}

	// What the correspondent wrote (S33), read before the reflection sees the day.
	facts := reflect.Facts{
		Readings: out.Readings, Findings: out.Findings, Quiet: out.Quiet,
		Voids: out.Voids, SensorFail: out.SensorFail, Suggestions: out.QuietNotes,
		Worst: worst, Gap: gap, Lines: observations,
		Ruled: out.Ruled, Asked: asked, Letters: g.incomingLetters(ctx),
	}

	// ---- the ghost's round, before the caretaker so its case note is on the desk
	if m := g.makeRound(reviewCtx, out.RunID, perceived); m != nil {
		matters = append(matters, *m)
	}

	// ---- the caretaker, when somebody holds the job
	var care careOutcome
	held := false
	if mind == nil && !g.IsSimulated() {
		g.nobodyHome(ctx)
	} else if mind != nil {
		care = g.callCaretaker(reviewCtx, mind, out.RunID, matters)
		switch {
		case care.letter != "":
			letterParts = append([]string{care.letter}, letterParts...)
		case (care.visited || care.seen) && worst != finding.SevCritical:
			// The caretaker knows and chose quiet. Findings stay on the site.
			letterParts, held = nil, true
		case !care.visited && !care.seen:
			// Away or unreadable: Go says what it knows, as it would alone.
			incomplete = true
			for _, m := range matters {
				if m.rule == "" && m.severity != finding.SevInfo {
					letterParts = append(letterParts, fmt.Sprintf("%s [%s]\n  %s\n    (flagged by Go; the caretaker could not be reached)\n", m.sensor, strings.ToUpper(m.severity), m.says))
					named = append(named, m)
					worst = worseOf(worst, m.severity)
				}
			}
		}
		if care.visited {
			facts.Letters = nil // read and, where needed, answered
		}
	}

	// Cases go to the hub before the mail. A warning that the agent will read
	// there needs no letter. A critical one is always mailed. The call is made even
	// with no case to send, because what was just measured goes with it.
	g.syncHub(reviewCtx, hubUp)
	filed := false
	if !held && care.letter == "" && outcomes == 0 && len(letterParts) > 0 && worst != finding.SevCritical && g.resting(ctx) {
		letterParts, held, filed = nil, true, true
	}

	var note string
	var noteBy Byline
	var diaryErr error
	wrote := false
	reflectNow := func() {
		if g.Diary == nil {
			return
		}
		if why := g.pageDue(ctx, len(facts.Letters) > 0); why != "" {
			g.decision(ctx, "reflection", "deferred", why)
			return
		}
		note, noteBy, diaryErr = g.recordDay(reviewCtx, out, facts)
		wrote = diaryErr == nil
		switch {
		case diaryErr != nil:
			g.logf("diary: %v", diaryErr)
			g.decision(ctx, "reflection", "failed", "diary unavailable")
		case noteBy.Model != "":
			g.decision(ctx, "reflection", "done", "Ghost entry")
		case g.passed:
			g.decision(ctx, "reflection", "done", "Ghost chose not to write today")
		case !g.Cfg.HasModel() || !g.Cfg.Reflection.Enabled:
			g.decision(ctx, "reflection", "done", "Go record by profile")
		case g.quietPage:
			// Not done: something may happen to it later today.
			g.decision(ctx, "reflection", "deferred", "nothing new to write about")
		default:
			g.decision(ctx, "reflection", "fallback", "Go record after unavailable reflection")
			incomplete = true
		}
	}
	// Mail does not wait for the diary, with one exception: a letter from the
	// correspondent is answered in the note, so then the note comes first.
	answering := len(facts.Letters) > 0
	if answering {
		reflectNow()
	}
	backedUp := false
	// Backed up before the mail, so a slow model can never cost a backup, and
	// again after today's page so the page does not wait a day.
	if g.Diary != nil && g.hasPages() {
		if part := g.backup(reviewCtx, g.lastAuthor()); part != "" && !held {
			letterParts = append(letterParts, part)
		}
		backedUp = true
	}
	mailDay := func() error {
		if ack != "" {
			// A letter from the correspondent is answered with one, even on a calm day.
			letterParts = append([]string{ack}, letterParts...)
		}
		if !g.Weekly && g.Cfg.HasModel() && out.Findings == 0 && len(letterParts) == 0 && judged > quietReviews {
			out.Note = "no finding survived judging"
			return errors.New(out.Note)
		}

		// THE CONDITION INCLUDES letterParts, and that was a BUG I shipped and
		// caught one run later.
		//
		// Written as `if out.Findings == 0` alone, a quiet-time job that found 355
		// files worth rearranging had its letter thrown away -- the gate saw zero
		// findings and returned before delivering. My own comment four lines above
		// the job loop warned about precisely this ("discovering a useful
		// suggestion and then discarding it"), which is a good demonstration that
		// writing the hazard down is not the same as handling it.
		//
		// A day is silent when there is NOTHING TO SAY, not when there is no
		// fault. Those were the same condition until quiet-time jobs existed.
		if (out.Findings == 0 || held) && len(letterParts) == 0 {
			if incomplete || out.SensorFail > 0 || g.Weekly {
				out.Status = "ok"
				out.Note = "weekly letter pending"
				if incomplete || out.SensorFail > 0 {
					out.Status = "partial"
					out.Note = "incomplete coverage, see job records"
				}
				return nil
			}
			due, since := g.heartbeatDue(ctx)
			if !due {
				out.Status = "ok"
				out.Note = fmt.Sprintf("all calm, no letter (last letter %.1fh ago)", since.Hours())
				if held && out.Findings > 0 {
					out.Note = fmt.Sprintf("%d finding(s) known to the caretaker, no letter", out.Findings)
				}
				if filed {
					out.Note = fmt.Sprintf("%d finding(s) filed as cases, no letter", out.Findings)
				}
				g.logf("%s", out.Note)
				return nil
			}
			g.logf("all calm but %.0f days since the last letter: sending a heartbeat", since.Hours()/24)
			if filed {
				letterParts = append(letterParts, "What Go measured lately is in the cases your agent reads. This note exists\nonly so that silence is not mistaken for a broken watchdog.\n")
			} else if held && out.Findings > 0 {
				letterParts = append(letterParts, "The caretaker has looked every day and had nothing worth a letter. What Go\nmeasured in the meantime is on the site. This note exists only so that\nsilence is not mistaken for a broken watchdog.\n")
			} else {
				letterParts = append(letterParts, g.heartbeatNote(since, len(quietSensors)))
			}
		}

		// Reached only when a letter IS going out on an otherwise calm run --
		// i.e. the heartbeat above decided silence had gone on too long. The
		// summary of clean sensors is useful context THERE, and noise on its own.
		if out.Findings == 0 && care.letter == "" {
			letterParts = append(letterParts,
				fmt.Sprintf("No findings reported. %d quiet sensors: %s\n",
					len(quietSensors), strings.Join(quietSensors, ", ")))
		}
		if note != "" {
			var nb strings.Builder
			nb.WriteString(note + "\n")
			writeByline(&nb, noteBy)
			if ack != "" {
				// The acknowledgement stays first; the note, which may answer, next.
				letterParts = append([]string{ack, nb.String()}, letterParts[1:]...)
			} else {
				letterParts = append([]string{nb.String()}, letterParts...)
			}
		}
		table := facts
		table.Lines = nil // each one is already in the letter in full
		letterParts = append(letterParts, table.Table())
		path, err := g.deliver(ctx, out.RunID, worst, letterParts, subjectNames(worst, named, care.letter != ""), gap)
		if err != nil {
			g.decision(ctx, "mail", "failed", "delivery incomplete")
			out.Note = strings.TrimSpace(out.Note + " letter failed: " + err.Error())
			// FAILED, not partial. The ghost's one job is to deliver the letter; a
			// run that could not is a failure, however many sensors read fine.
			//
			// Keeping this as "partial" conflated it with the ordinary case below
			// (delivered, but some sensor could not read), which made "did this run
			// do its job?" unanswerable from the outcome column.
			out.Status = "failed"
			return err
		}
		out.Letters++
		g.decision(ctx, "mail", "done", "delivered")
		g.logf("letter -> %s", path)

		// Delivered. "partial" now means exactly one thing: the letter went out,
		// but some measurement is missing. Docker being switched off is an
		// environment fact, not a ghost failure, and on this machine it is the
		// PERMANENT state -- so treating partial as unsuccessful meant the ghost
		// reported "last successful run: never" after a dozen good runs.
		out.Status = "ok"
		if out.SensorFail > 0 || out.Voids > 0 {
			out.Status = "partial"
		}
		return nil
	}
	mailErr := mailDay()
	// Only Windows keeps the event log this asks.
	if g.Diary != nil && !g.Cfg.Machine.Full && reviewCtx.Err() == nil && !g.IsSimulated() && trigger != "sim" {
		if err := g.backfillDiary(reviewCtx, time.Now()); err != nil {
			g.logf("diary backfill: %v", err)
			incomplete = true
		}
	}
	// Its own time comes before its page, so today's bloom is on today's page.
	g.visitGarden(ctx, out)
	if !answering {
		reflectNow()
	}
	if wrote && (!answering || !backedUp) {
		g.backup(reviewCtx, g.lastAuthor())
	}
	g.wonder(ctx, verdicts)
	g.writePenPal(ctx)
	g.syncHub(ctx, false)
	if diaryErr != nil && mailErr == nil {
		out.Status = "partial"
		out.Note = diaryErr.Error()
	}
	return out, errors.Join(mailErr, diaryErr)
}

func (g *Ghost) recordActivity(ctx context.Context, job, activity string) {
	if g.Store != nil {
		if err := g.Store.RecordActivity(context.WithoutCancel(ctx), job, activity, 1); err != nil {
			g.logf("record %s activity: %v", job, err)
		}
	}
}

// observationGap reports how long the ghost was not watching. A gap is itself a
// fact about the machine -- "nothing observed for 62 hours" is real context for
// a disk that grew. It is NOT used to reconstruct the missed interval: there is
// no data for it, and inventing coverage is the confabulation the model is
// gated against.
func (g *Ghost) observationGap(ctx context.Context, runID string) time.Duration {
	last, ok, err := g.Store.LastCompletedRun(ctx, runID)
	if err != nil || !ok {
		return 0
	}
	return time.Since(last)
}

func worseOf(a, b string) string {
	rank := map[string]int{finding.SevInfo: 0, finding.SevWarning: 1, finding.SevCritical: 2}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func (g *Ghost) logf(format string, a ...any) {
	if g.Log != nil {
		g.Log(format, a...)
	}
}

// tierDue decides whether a tier runs this wake-up.
//
// Tier 0 every run keeps letters timely. Tier 2 at most daily keeps them short,
// which is a real constraint and not tidiness: the chosen model fails a brevity
// probe at 60 output tokens, so a twenty-sensor dump cannot be summarised well
// no matter how good the prompt is.
//
// A manual run does everything, because that is what a human asking for it
// wants to see.
// An empty reason admits the sensor.
func (g *Ghost) tierDue(t sensor.Tier, job string) string {
	return g.plan.Observe(job, t == sensor.Tier2, t == sensor.Tier1, t == sensor.OnDemand, g.AllTiers)
}

func (g *Ghost) decision(ctx context.Context, job, state, reason string) {
	if _, err := g.Store.StartJob(ctx, g.currentRun, job, g.plan.Day(), state, reason); err != nil {
		g.logf("job %s: %v", job, err)
	}
}

// Reserve part of a run for work that must survive a slow model.
func reserve(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if deadline, ok := ctx.Deadline(); ok {
		return context.WithDeadline(ctx, deadline.Add(-d))
	}
	return context.WithCancel(ctx)
}

func (g *Ghost) heartbeatDue(ctx context.Context) (bool, time.Duration) {
	days := g.Cfg.Schedule.HeartbeatDays
	if days <= 0 {
		days = 7
	}
	last, ok, err := g.Store.LastLetterAt(ctx)
	if err != nil || !ok {
		// Never sent one. The first run should introduce itself, so that a
		// freshly installed ghost is not silently indistinguishable from a
		// broken one.
		return true, 0
	}
	since := time.Since(last)
	return since >= time.Duration(days)*24*time.Hour, since
}

// heartbeatNote is written by Go, not the model.
//
// There is nothing here to interpret: it is a statement that nothing happened.
// Asking a model to phrase that invites it to invent significance, which is
// the confabulation risk at its purest -- and it would cost a generation to
// say less than this sentence.
func (g *Ghost) heartbeatNote(since time.Duration, quiet int) string {
	if since == 0 {
		return fmt.Sprintf(
			"The ghost is now watching. %d sensors read clean on this first run,\n"+
				"and nothing crossed a threshold. You will hear from it when something\n"+
				"does, or once a week to confirm it is still here.\n", quiet)
	}
	return fmt.Sprintf(
		"Still watching. Nothing has crossed a threshold in the %.0f days since\n"+
			"the last letter, across %d sensors reading clean. This note exists only\n"+
			"so that silence is not mistaken for a broken watchdog.\n",
		since.Hours()/24, quiet)
}

// quietNote renders a job result for the letter.
//
// WRITTEN BY GO, NOT THE MODEL, and for the same reason the heartbeat is: the
// job has already done the thinking, and its Why is a sentence it constructed
// from facts about this machine. Passing that through a 2B model to be
// rephrased can only lose precision -- and would invite it to add a
// justification the job never claimed.
//
// A job that proposes moves gets a COUNT and no file list. The list belongs on
// the approval page, where each entry can be inspected and the whole thing
// declined with one click; forty filenames in a letter is unreadable and
// cannot be acted on from a mail client anyway.
func (g *Ghost) quietNote(res quiet.Result) string {
	if res.Idea != nil {
		return res.Idea.Note() + "\n~ " + res.Byline
	}
	if len(res.Notes) == 0 && len(res.Moves) == 0 {
		// Nothing found is a valid outcome and must not be padded into a
		// sentence. This is the whole discipline of the calm-day gate applied
		// to the jobs themselves.
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s:\n", res.Job)
	fmt.Fprintf(&b, "  %s\n", res.Why)
	for _, n := range res.Notes {
		fmt.Fprintf(&b, "  - %s\n", n)
	}
	if len(res.Moves) > 0 {
		fmt.Fprintf(&b,
			"  %d moves are PROPOSED, not done. Nothing is deleted and every move\n"+
				"  records where it came from, so the whole arrangement can be undone.\n"+
				"  Approve or decline them on the admin site.\n", len(res.Moves))
	}
	return b.String()
}

// recordQuiet stores a job result so that what the letter claims is true.
//
// Moves become ONE proposal, not one per file. The operator is approving an
// arrangement; forty separate approvals for forty files in the same scheme is
// not more granular control, it is the same decision asked forty times, and
// after the fourth it is being answered without being read.
//
// The action is an allowlisted identifier and the file list lives in Params as
// JSON -- never a command string. Same rule as every other proposal: no model
// output and no path assembled at runtime ever reaches a shell.
func (g *Ghost) recordQuiet(ctx context.Context, runID string, res quiet.Result) error {
	if res.CandidateID != "" {
		return g.Store.OfferCandidate(ctx, runID, res.CandidateID, res.Notes[0])
	}
	if i := res.Idea; i != nil {
		return g.Store.OfferIdea(ctx, runID, store.Idea{Title: i.Title, Why: i.Why, Cost: i.Cost, Model: res.Model})
	}
	if len(res.Moves) == 0 {
		// Advisory notes carry no action, so there is nothing to approve and
		// nothing to store. The note still goes in the letter.
		return nil
	}
	params, err := json.Marshal(struct {
		Job   string       `json:"job"`
		Moves []quiet.Move `json:"moves"`
	}{res.Job, res.Moves})
	if err != nil {
		return err
	}
	_, err = g.Store.InsertProposal(ctx, store.Proposal{
		RunID:     runID,
		Kind:      "operator_action",
		Action:    "arrange_files",
		Params:    string(params),
		Rationale: res.Why,
		Sensor:    res.Job,
		Severity:  "info",
	})
	return err
}

func fallbackDiary(out Outcome, worst string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Woke, read %d sensors, judged %d.", out.Readings, out.Findings)
	if out.SensorFail > 0 {
		fmt.Fprintf(&b, " %d could not be read.", out.SensorFail)
	}
	if out.Findings > 0 {
		fmt.Fprintf(&b, " Worst was %s.", worst)
	}
	if out.QuietNotes > 0 {
		fmt.Fprintf(&b, " %d quiet-time suggestion(s).", out.QuietNotes)
	}
	if out.Voids > 0 {
		// Void is a MISSING measurement, not a wrong answer, and the diary
		// should say so -- otherwise a later reading of its own past treats a
		// gap as a judgement.
		fmt.Fprintf(&b, " %d judgement(s) returned nothing at all, which is a gap "+
			"in what I know rather than a verdict.", out.Voids)
	}
	return "Go record: " + b.String()
}

// spaceObservation is one disk_usage scan as a line for reflection: the
// biggest folder, and the biggest change since the last scan, if any. Paths
// are fenced, like every other name that came from outside the ghost.
func spaceObservation(s sensor.DiskScan) string {
	line := fmt.Sprintf("%s scanned for space: %s measured", fence(s.Mount), diskuse.Size(s.Result.Bytes))
	if s.Reason != "" {
		line += ". " + s.Reason
	}
	if s.Result.Stopped != "" {
		line += " Scan was partial."
	}
	if len(s.Result.Top) > 0 {
		d := s.Result.Top[0]
		for len(d.Children) > 0 && d.Children[0].Bytes*2 > d.Bytes {
			d = d.Children[0] // follow the folder holding most of its parent
		}
		line += fmt.Sprintf(" Large measured folder: %s (%s).", fence(d.Path), diskuse.Size(d.Bytes))
	}
	if len(s.Changes) > 0 {
		c := s.Changes[0]
		line += fmt.Sprintf("; since the last scan %s changed by %s", fence(c.Path), diskuse.Size(c.Delta))
	}
	return line
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n  ") + "\n"
}

// ruledReading is a reading the expert rules settled with something to say.
type ruledReading struct {
	t taken
	c expert.Conclusion
}

// renderRuled is a rule's finding in the letter: Go's words, so no byline,
// and under them the rule and the sensors it read, so "why does it say
// that?" has an answer in the letter itself.
func renderRuled(c expert.Conclusion) string {
	return fmt.Sprintf("%s [%s]\n  %s\n    (rule %s, from %s)\n",
		c.Sensor, strings.ToUpper(c.Severity), c.Says, c.Rule, strings.Join(c.Sources(), ", "))
}

// paced reports whether work paced by `every` may run now: its time has
// come, or this is an early wake-up.
func (g *Ghost) paced(last time.Time, every time.Duration) bool {
	return g.Early || time.Since(last) >= every
}
