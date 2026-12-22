package ghost

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
)

func (g *Ghost) AskIdea(ctx context.Context, system, user string, accept func(string) error) (string, string, error) {
	_, by, err := g.completeWaking(ctx, "lab_idea", []model.Message{{Role: "system", Content: system}, {Role: "user", Content: user}}, quiet.IdeaGrammar, 1, accept)
	return by.Model, by.Short(), err
}
func (g *Ghost) runQuiet(ctx context.Context, out *Outcome, parts *[]string) {
	if g.Quiet == nil || g.IsSimulated() {
		return
	}
	path := filepath.Join(g.Cfg.RunDir(), "quiet.json")
	last := map[string]time.Time{}
	if err := marker.Read(path, &last); err != nil && !os.IsNotExist(err) {
		g.logf("quiet: %v", err)
		return
	}
	if last == nil {
		last = map[string]time.Time{}
	}
	unavailable := ""
	if g.Model == nil || g.loaded == "" || strings.HasSuffix(g.loaded, " (unverified)") {
		unavailable = "not run, the model is not loaded"
	} else if busy, err := g.Model.SlotBusy(ctx); err != nil || busy {
		unavailable = "not run, the model is busy"
	}
	if unavailable == "" && g.atRest {
		unavailable = "not run, the bees have no duties while a caretaker is here"
	}
	p := g.plan
	p.Now = time.Now()
	// Prefer jobs that have waited longest, even with a one-job limit.
	jobs := slices.Clone(g.Quiet.Jobs())
	for _, j := range jobs {
		done, _, err := g.Store.LastJob(ctx, "quiet/"+j.Name(), "done")
		if err != nil {
			g.logf("quiet history: %v", err)
			return
		}
		if done.After(last[j.Name()]) {
			last[j.Name()] = done
		}
	}
	slices.SortStableFunc(jobs, func(a, b quiet.Job) int { return last[a.Name()].Compare(last[b.Name()]) })
	registry := quiet.NewRegistry(jobs...)
	registry.MaxPerRun = g.Quiet.MaxPerRun
	due := registry.Select(ctx, func(j quiet.Job) string {
		if unavailable != "" && j.Name() != "lab_suggestion" {
			return unavailable
		}
		failed, _, err := g.Store.LastJob(ctx, "quiet/"+j.Name(), "failed")
		if err != nil {
			return "job history unavailable"
		}
		return p.Quiet(last[j.Name()], failed, g.Early)
	}, func(j quiet.Job, due bool, reason string) {
		g.logf("quiet: %s: %s", j.Name(), reason)
		if !due {
			g.decision(ctx, "quiet/"+j.Name(), "deferred", reason)
		}
	})
	for _, job := range due {
		id, e := g.Store.StartJob(ctx, out.RunID, "quiet/"+job.Name(), g.plan.Day(), "running", "")
		if e != nil {
			g.logf("quiet: %v", e)
			return
		}
		res, err := job.Run(ctx)
		if err == nil {
			err = g.recordQuiet(ctx, out.RunID, res)
		}
		if err != nil {
			if e := g.Store.FinishJob(ctx, id, "failed", "retry after an hour"); e != nil {
				g.logf("quiet receipt: %v", e)
			}
			if job.Name() == "lab_idea" {
				g.logf("quiet: lab_idea: refused (%s)", err)
			} else {
				g.logf("quiet: %s failed, ignored (%v)", job.Name(), err)
			}
			continue
		}
		out.QuietJobs++
		if e := g.Store.FinishJob(ctx, id, "done", "reviewed"); e != nil {
			g.logf("quiet receipt: %v", e)
		}
		last[job.Name()] = time.Now().UTC()
		if e := marker.Write(path, last); e != nil {
			g.logf("quiet: %s", e)
		}
		if note := g.quietNote(res); note != "" {
			*parts = append(*parts, note)
			out.QuietNotes++
		}
	}
}
