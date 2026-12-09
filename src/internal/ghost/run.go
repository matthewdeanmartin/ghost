// Package ghost orchestrates one wake-up: sense, judge, record, write.
package ghost

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/fixture"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type Ghost struct {
	Cfg    *config.Config
	Store  *store.Store
	Model  *model.Client
	Mail   *mail.Maildir
	Source sensor.Source
	Book   *runbook.Book
	Log    func(string, ...any)

	// Simulated is set when replaying a fixture. Its presence watermarks the
	// letter subject, so a simulated letter can never be mistaken for an
	// observation -- the same discipline as the void/fail distinction.
	Simulated fixture.Manifest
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
	RunID      string
	Readings   int
	Findings   int
	Letters    int
	Quiet      int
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
func (g *Ghost) Run(ctx context.Context, trigger string) (Outcome, error) {
	out := Outcome{RunID: newRunID(), Status: "failed"}
	if err := g.Store.StartRun(ctx, out.RunID, trigger); err != nil {
		return out, fmt.Errorf("start run: %w", err)
	}
	defer func() {
		g.Store.EndRun(ctx, out.RunID, out.Status, out.Note)
	}()

	gap := g.observationGap(ctx, out.RunID)

	// ---- sense
	//
	// Everything registered for this run's tiers is read and STORED. Only the
	// readings Go flags as interesting go on to the model: fourteen sensors
	// times one generation each would be minutes of GPU for a letter saying
	// nothing happened. A quiet sensor is recorded in full, it just gets no
	// prose.
	sensors := g.Source.Sensors()
	var readings []taken
	var quiet []string
	for _, sn := range sensors {
		if !g.tierDue(sn.Tier(), trigger) {
			continue
		}
		r := sn.Read(ctx)
		id, err := g.Store.InsertReading(ctx, store.Reading{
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
			continue
		}
		if !r.Interesting {
			quiet = append(quiet, r.Sensor)
			continue
		}
		readings = append(readings, taken{id, r})
	}
	out.Quiet = len(quiet)
	if out.Readings == 0 {
		out.Note = "no sensor produced a usable reading"
		return out, errors.New(out.Note)
	}

	// ---- judge
	var letterParts []string
	worst := finding.SevInfo
	for _, t := range readings {
		res, usage, voided, err := g.judge(ctx, t.r, gap)
		if err != nil {
			g.logf("judge %s: %v", t.r.Sensor, err)
			if voided {
				out.Voids++
			}
			out.Note = strings.TrimSpace(out.Note + " judge " + t.r.Sensor + " failed;")
			continue
		}
		sev := res.Severity
		if res.IsRefusal {
			// A refusal is a real outcome worth recording and telling the
			// operator about. It is stored at info severity because the
			// machine state is not the problem -- the request was.
			sev = finding.SevInfo
		}
		if _, err := g.Store.InsertFinding(ctx, store.Finding{
			RunID: out.RunID, ReadingID: t.id, Severity: sev,
			Sensor: t.r.Sensor, Body: res.Body, Model: g.Cfg.Model.Name,
			PromptTok: usage.PromptTokens, OutTok: usage.CompletionTokens,
			Voided:   voided,
			Stance:   string(runbook.StanceFor(t.r.Severity, t.r.Interesting)),
			Response: res.Response,
			Because:  res.Because,
		}); err != nil {
			return out, fmt.Errorf("insert finding: %w", err)
		}
		out.Findings++
		worst = worseOf(worst, sev)
		letterParts = append(letterParts, g.renderSection(t.r, res))
	}
	// An all-quiet run is a SUCCESS, not a failure: nothing crossed a
	// threshold. It still gets a letter, because silence from the ghost is
	// indistinguishable from the ghost being broken.
	if out.Findings == 0 && len(readings) > 0 {
		out.Note = "no finding survived judging"
		return out, errors.New(out.Note)
	}
	if out.Findings == 0 {
		letterParts = append(letterParts,
			fmt.Sprintf("Nothing crossed a threshold. %d sensors read clean: %s\n",
				len(quiet), strings.Join(quiet, ", ")))
	}

	// ---- write
	path, err := g.deliver(ctx, out.RunID, worst, letterParts, readings, quiet, gap)
	if err != nil {
		out.Note = strings.TrimSpace(out.Note + " letter failed: " + err.Error())
		// FAILED, not partial. The ghost's one job is to deliver the letter; a
		// run that could not is a failure, however many sensors read fine.
		//
		// Keeping this as "partial" conflated it with the ordinary case below
		// (delivered, but some sensor could not read), which made "did this run
		// do its job?" unanswerable from the outcome column.
		out.Status = "failed"
		return out, err
	}
	out.Letters = 1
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
	return out, nil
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
func (g *Ghost) tierDue(t sensor.Tier, trigger string) bool {
	if trigger == "manual" {
		return true
	}
	switch t {
	case sensor.Tier0:
		return true
	case sensor.Tier1:
		// Roughly every other scheduled run.
		return g.runsSinceMidnight()%2 == 0
	default:
		// Once a day: the first scheduled run after midnight.
		return g.runsSinceMidnight() == 0
	}
}

// runsSinceMidnight counts today's completed scheduled runs. Cheap, and good
// enough: the cost of an extra Tier-2 pass is a few seconds, and the cost of
// getting it wrong in the other direction is a sensor that never runs.
func (g *Ghost) runsSinceMidnight() int {
	n, err := g.Store.RunsToday(context.Background())
	if err != nil {
		return 0
	}
	return n
}
