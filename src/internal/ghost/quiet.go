package ghost

import (
	"context"
	"os"
	"path/filepath"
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
	due, logs := g.Quiet.DueWhen(ctx, func(j quiet.Job) string {
		if unavailable != "" {
			return unavailable
		}
		if elapsed := time.Since(last[j.Name()]); !g.paced(last[j.Name()], 24*time.Hour) {
			return "not run, last ran " + elapsed.Round(time.Second).String() + " ago"
		}
		return ""
	})
	for _, line := range logs {
		g.logf("quiet: %s", line)
	}
	for _, job := range due {
		res, err := job.Run(ctx)
		last[job.Name()] = time.Now().UTC()
		if e := marker.Write(path, last); e != nil {
			g.logf("quiet: %s", e)
			return
		}
		if err != nil {
			if job.Name() == "lab_idea" {
				g.logf("quiet: lab_idea: refused (%s)", err)
			} else {
				g.logf("quiet: %s failed, ignored (%v)", job.Name(), err)
			}
			continue
		}
		out.QuietJobs++
		if err := g.recordQuiet(ctx, out.RunID, res); err != nil {
			g.logf("quiet: %s: refused (%v)", job.Name(), err)
			continue
		}
		if note := g.quietNote(res); note != "" {
			*parts = append(*parts, note)
			out.QuietNotes++
		}
	}
}
