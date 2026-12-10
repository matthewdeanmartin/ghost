package ghost

import (
	"context"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/tidy"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (g *Ghost) tidyDownloads(ctx context.Context, run string) string {
	cfg := g.Cfg.Tidy
	if !cfg.Enabled || g.IsSimulated() {
		return ""
	}
	if ok, _ := runbook.MayBeAutonomous("tidy_downloads"); !ok {
		return ""
	}
	now := time.Now().UTC()
	path := filepath.Join(g.Cfg.RunDir(), "tidy.json")
	var last time.Time
	if err := marker.Read(path, &last); err != nil && !os.IsNotExist(err) {
		g.logf("tidy: %v", err)
		return ""
	}
	if !g.paced(last, 24*time.Hour) {
		return ""
	}
	if err := marker.Write(path, now); err != nil {
		g.logf("tidy: %v", err)
		return ""
	}
	plan, err := (quiet.Inbox{Dirs: []string{cfg.Dir}, MaxMoves: cfg.MaxMoves}).Run(ctx)
	if err != nil {
		g.logf("tidy: %v", err)
		return ""
	}
	results := tidy.Recorded(cfg.Dir, plan.Moves, now, time.Duration(cfg.MinAgeHours)*time.Hour, cfg.MaxMoves, nil, func(from, to string) error { return g.Store.RecordMove(ctx, run, from, to, 0) })
	var names []string
	seen := map[string]bool{}
	count, refused := 0, 0
	for _, r := range results {
		if r.Done {
			count++
			folder, _ := filepath.Rel(cfg.Dir, filepath.Dir(r.To))
			if !seen[folder] {
				names = append(names, folder)
				seen[folder] = true
			}
		} else if tidy.SafetyRefusal(r.Why) {
			refused++
			g.logf("tidy: %s: %s", r.From, r.Why)
		} else if strings.HasPrefix(r.Why, "the move failed:") {
			g.logf("tidy: %s: %s", r.From, r.Why)
		}
	}
	if count == 0 {
		return ""
	}
	sort.Strings(names)
	note := fmt.Sprintf("I tidied Downloads: moved %d file(s) into %s.\nTo put them back: ghost tidy undo --run %s", count, strings.Join(names, ", "), run)
	if refused > 0 {
		note += fmt.Sprintf("\n%d planned move(s) were refused by the safety checks; the run's log lists them.", refused)
	}
	return note
}
