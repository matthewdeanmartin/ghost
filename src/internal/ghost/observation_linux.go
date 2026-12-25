package ghost

import (
	"context"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// RecordObservation uses the same charter, history, bylines and validation as
// a normal waking without dispatching any Windows tasks or sending mail.
// The caller already holds the model lock and owns the open run.
func (g *Ghost) RecordObservation(ctx context.Context, facts reflect.Facts) (Byline, error) {
	v, err := voice.Lookup(g.Cfg.Model.Voice)
	if err != nil {
		return Byline{}, err
	}
	g.voice, g.currentRun = v, facts.RunID
	g.loaded = g.loadedModel(ctx)
	if err := g.Store.SetRunModel(ctx, facts.RunID, g.loaded, v.ID); err != nil {
		return Byline{}, err
	}
	last, ok, err := g.Store.LastCompletedRun(ctx, facts.RunID)
	if err != nil {
		return Byline{}, err
	}
	if ok {
		facts.Gap = time.Since(last)
	}
	out := Outcome{RunID: facts.RunID, Readings: facts.Readings, Findings: facts.Findings, SensorFail: facts.SensorFail}
	_, by, err := g.recordDay(ctx, out, facts)
	return by, err
}

// NothingToWrite reports a day without a page by design: nothing happened to the
// ghost, or it chose to leave the day blank. Neither is a failed reflection.
func (g *Ghost) NothingToWrite() bool { return g.quietPage || g.passed }
