package web

// THE FILE SYSTEM MODULE (S39). What the ghost measures about each drive, and
// what it moved in Downloads. Not a file manager: one level of Downloads is
// listed, each folder's direct entries counted and capped, nothing recursed.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/tidy"
)

type DrivesPage struct {
	Drives   []Drive `json:"drives"`
	TakenAt  string  `json:"takenAt"`
	WarnGB   float64 `json:"warnGb"`
	CritGB   float64 `json:"critGb"`
	FillDays float64 `json:"fillDays"`
	JumpGB   float64 `json:"jumpGb"`
	// Space is where the space went: the newest scans (moved from the
	// sensors page).
	Space []SpaceScan `json:"space"`
}

// Drive is one volume. HasRate is false until 7 days of history; DaysToFull
// is 0 when the drive is not filling.
type Drive struct {
	Mount          string        `json:"mount"`
	TotalGB        float64       `json:"totalGb"`
	FreeGB         float64       `json:"freeGb"`
	Status         string        `json:"status"` // ok | low | critical
	HasRate        bool          `json:"hasRate"`
	MedianGBPerDay float64       `json:"medianGbPerDay"`
	Days           int           `json:"days"`
	DaysToFull     float64       `json:"daysToFull"`
	DayGB          float64       `json:"dayGb"` // since yesterday, + is used
	Series         []SeriesPoint `json:"series"`
	Skipped        string        `json:"skipped"` // why the ghost ignores it
}

type DownloadsPage struct {
	Enabled bool          `json:"enabled"`
	Dir     string        `json:"dir"`
	Folders []FolderCount `json:"folders"`
	Loose   int           `json:"loose"`
	Runs    []TidyRun     `json:"runs"`
}

type DesktopPage struct {
	Files             DownloadsPage `json:"files"`
	Mode              string        `json:"mode"`
	Preview           []MoveRow     `json:"preview"`
	LastPreviewAt     string        `json:"lastPreviewAt"`
	LastPreview       []MoveRow     `json:"lastPreview"`
	PreviewsRemaining int           `json:"previewsRemaining"`
}

type FolderCount struct {
	Name   string `json:"name"`
	Files  int    `json:"files"`
	Capped bool   `json:"capped"`
}

type TidyRun struct {
	RunID   string    `json:"runId"`
	At      string    `json:"at"`
	Moved   int       `json:"moved"`
	Undone  int       `json:"undone"`
	Folders []string  `json:"folders"`
	Undo    string    `json:"undo"` // "" when all undone
	Moves   []MoveRow `json:"moves"`
}

type MoveRow struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Undone bool   `json:"undone"`
}

// folderCap bounds the count of one folder's direct entries.
const folderCap = 1000

// movesShown bounds the moves listed per run.
const movesShown = 200

func (s *Server) v1Drives(r *http.Request) (any, error) {
	ctx := r.Context()
	t := s.Cfg.Thresholds
	p := DrivesPage{Drives: []Drive{}, WarnGB: t.DiskWarnFreeGB, CritGB: t.DiskCriticalFreeGB,
		FillDays: t.DiskFillDays, JumpGB: t.DiskJumpGB}
	space, err := s.spaceScans(ctx)
	if err != nil {
		return nil, err
	}
	p.Space = space
	raw, at, err := s.Store.LatestPayloadAt(ctx, "disk")
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	p.TakenAt = at
	var disk sensor.DiskPayload
	if err := json.Unmarshal(raw, &disk); err != nil {
		return nil, err
	}
	growth := map[string]sensor.GrowthPoint{}
	if graw, err := s.Store.LatestPayload(ctx, "disk_growth"); err == nil {
		var g sensor.DiskGrowthPayload
		if json.Unmarshal(graw, &g) == nil {
			for _, pt := range g.Points {
				growth[pt.Mount] = pt
			}
		}
	}
	series, err := s.freeGBByDay(ctx)
	if err != nil {
		return nil, err
	}
	for _, v := range disk.Volumes {
		d := Drive{Mount: v.Mount, TotalGB: round1(v.TotalGB), FreeGB: round1(v.FreeGB), Status: "ok",
			Series: series[v.Mount]}
		if d.Series == nil {
			d.Series = []SeriesPoint{}
		}
		switch {
		case v.FreeGB < t.DiskCriticalFreeGB:
			d.Status = "critical"
		case v.FreeGB < t.DiskWarnFreeGB:
			d.Status = "low"
		}
		if g, ok := growth[v.Mount]; ok {
			d.Days = g.Days
			d.DayGB = round1(g.DayPct / 100 * v.TotalGB)
			if g.Days >= 7 {
				d.HasRate = true
				if g.MedianPctPerDay > 0 {
					d.MedianGBPerDay = round2(g.MedianPctPerDay / 100 * v.TotalGB)
					d.DaysToFull = g.DaysToFull
				}
			}
		}
		p.Drives = append(p.Drives, d)
	}
	mounts := make([]string, 0, len(disk.Skipped))
	for m := range disk.Skipped {
		mounts = append(mounts, m)
	}
	sort.Strings(mounts)
	for _, m := range mounts {
		p.Drives = append(p.Drives, Drive{Mount: m, Skipped: disk.Skipped[m], Series: []SeriesPoint{}})
	}
	return p, nil
}

// freeGBByDay is each mount's free GB at the last reading of each UTC day,
// over 30 days.
func (s *Server) freeGBByDay(ctx context.Context) (map[string][]SeriesPoint, error) {
	charts, err := s.history(ctx, "disk", 30)
	if err != nil {
		return nil, err
	}
	out := map[string][]SeriesPoint{}
	for _, chart := range charts {
		var daily []SeriesPoint
		for _, point := range chart.Points {
			last := len(daily) - 1
			if last >= 0 && daily[last].At[:10] == point.At[:10] {
				daily[last] = point
			} else {
				daily = append(daily, point)
			}
		}
		out[chart.Label] = daily
	}
	return out, nil
}

func (s *Server) v1Downloads(r *http.Request) (any, error) {
	dir := s.Cfg.Tidy.Dir
	if dir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, "Downloads")
		}
	}
	return s.folderPage(r.Context(), dir, "Downloads", s.Cfg.Tidy.Enabled)
}

func (s *Server) v1Desktop(r *http.Request) (any, error) {
	cfg := s.Cfg.Desktop
	enabled := cfg.Mode == "auto" || cfg.Mode == "preview"
	p := DesktopPage{Mode: cfg.Mode, Preview: []MoveRow{}, LastPreview: []MoveRow{}, PreviewsRemaining: tidy.DesktopPreviews}
	if enabled && s.Cfg.IsCanary() {
		p.Mode = "preview"
	}
	ctx := r.Context()
	if enabled {
		filed, err := s.Store.DesktopFiled(ctx, cfg.Dir)
		if err != nil {
			return nil, err
		}
		moves, err := tidy.DesktopPlan(ctx, cfg.Dir, time.Now(), filed)
		if err != nil {
			return nil, err
		}
		for _, m := range moves {
			p.Preview = append(p.Preview, MoveRow{From: relTo(cfg.Dir, m.From), To: relTo(cfg.Dir, m.To)})
		}
		review, err := tidy.ReadDesktopReview(s.Cfg.RunDir(), cfg.Dir)
		if err != nil {
			return nil, err
		}
		if !review.PreviewAt.IsZero() {
			p.LastPreviewAt = review.PreviewAt.UTC().Format(time.RFC3339)
			for _, m := range review.Proposed {
				p.LastPreview = append(p.LastPreview, MoveRow{From: relTo(cfg.Dir, m.From), To: relTo(cfg.Dir, m.To)})
			}
		}
		p.PreviewsRemaining = tidy.DesktopPreviews - review.Previews
	}
	files, err := s.folderPage(ctx, cfg.Dir, "Desktop", enabled)
	p.Files = files
	return p, err
}

func (s *Server) folderPage(ctx context.Context, dir, area string, enabled bool) (DownloadsPage, error) {
	p := DownloadsPage{Enabled: enabled, Dir: profileRelative(dir), Folders: []FolderCount{}, Runs: []TidyRun{}}
	if ents, err := os.ReadDir(dir); err == nil {
		for _, e := range ents {
			if !e.IsDir() {
				p.Loose++
				continue
			}
			p.Folders = append(p.Folders, countFolder(filepath.Join(dir, e.Name()), e.Name()))
		}
	}
	since := time.Now().AddDate(0, 0, -30).UTC().Format(time.RFC3339)
	runs, err := s.Store.AreaMovesByRun(ctx, since, 100, area)
	if err != nil {
		return p, err
	}
	for _, rm := range runs {
		tr := TidyRun{RunID: rm.RunID, At: rm.Last, Moved: rm.Moved, Undone: rm.Undone, Folders: []string{}, Moves: []MoveRow{}}
		if rm.Undone < rm.Moved {
			tr.Undo = undoCommand(rm.RunID, s.Cfg.IsCanary(), area)
		}
		ms, err := s.Store.MovesOfRun(ctx, rm.RunID, area, movesShown)
		if err != nil {
			return p, err
		}
		seen := map[string]bool{}
		for _, m := range ms {
			to := relTo(dir, m.To)
			tr.Moves = append(tr.Moves, MoveRow{From: relTo(dir, m.From), To: to, Undone: m.Undone})
			if top := strings.SplitN(filepath.ToSlash(to), "/", 2)[0]; top != "" && !seen[top] && strings.Contains(filepath.ToSlash(to), "/") {
				seen[top] = true
				tr.Folders = append(tr.Folders, top)
			}
		}
		sort.Strings(tr.Folders)
		p.Runs = append(p.Runs, tr)
	}
	return p, nil
}

// countFolder counts a folder's DIRECT entries, files and folders alike,
// stopping at folderCap. It never descends.
func countFolder(path, name string) FolderCount {
	f := FolderCount{Name: name}
	d, err := os.Open(path)
	if err != nil {
		return f
	}
	defer d.Close()
	for f.Files <= folderCap {
		names, err := d.Readdirnames(100)
		f.Files += len(names)
		if err != nil {
			break
		}
	}
	if f.Files > folderCap {
		f.Files, f.Capped = folderCap, true
	}
	return f
}

// relTo shows a path relative to Downloads; a path outside it is shown by
// its base name only, never in full.
func relTo(dir, p string) string {
	rel, err := filepath.Rel(dir, p)
	if err != nil || strings.HasPrefix(rel, "..") {
		return filepath.Base(p)
	}
	return rel
}

func round1(f float64) float64 { return float64(int64(f*10+sign(f)*0.5)) / 10 }
func round2(f float64) float64 { return float64(int64(f*100+sign(f)*0.5)) / 100 }

func sign(f float64) float64 {
	if f < 0 {
		return -1
	}
	return 1
}
