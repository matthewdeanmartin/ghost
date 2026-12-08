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
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type Ghost struct {
	Cfg    *config.Config
	Store  *store.Store
	Model  *model.Client
	Mail   *mail.Maildir
	Source sensor.Source
	Log    func(string, ...any)
}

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
	sensors := g.Source.Sensors()
	var readings []taken
	for _, s := range sensors {
		if s.Tier() != sensor.Tier0 && trigger != "manual" {
			// Tier routing lives here. S3 widens this; S1 has only Tier 0.
			continue
		}
		r := s.Read(ctx)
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
			// A failed sensor is recorded but not sent to the model: there is
			// nothing to judge, and asking the model to comment on absent data
			// is an invitation to confabulate.
			continue
		}
		readings = append(readings, taken{id, r})
	}
	if len(readings) == 0 {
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
			Voided: voided,
		}); err != nil {
			return out, fmt.Errorf("insert finding: %w", err)
		}
		out.Findings++
		worst = worseOf(worst, sev)
		letterParts = append(letterParts, g.renderSection(t.r, res))
	}
	if out.Findings == 0 {
		out.Note = "no finding survived judging"
		return out, errors.New(out.Note)
	}

	// ---- write
	path, err := g.deliver(ctx, out.RunID, worst, letterParts, readings, gap)
	if err != nil {
		out.Note = strings.TrimSpace(out.Note + " letter failed: " + err.Error())
		out.Status = "partial"
		return out, err
	}
	out.Letters = 1
	g.logf("letter -> %s", path)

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
