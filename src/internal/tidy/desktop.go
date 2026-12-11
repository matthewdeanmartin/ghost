package tidy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
)

const desktopAge = 14 * 24 * time.Hour
const DesktopPreviews = 2

// DesktopReview belongs to one root and realm. Changing folders starts a fresh preview period.
type DesktopReview struct {
	Root      string
	Checked   time.Time
	Proposed  []quiet.Move
	PreviewAt time.Time
	Previews  int
}

func ReadDesktopReview(runDir, root string) (DesktopReview, error) {
	var review DesktopReview
	err := marker.Read(filepath.Join(runDir, "desktop-tidy.json"), &review)
	if err != nil && !os.IsNotExist(err) {
		return DesktopReview{}, err
	}
	if !strings.EqualFold(review.Root, filepath.Clean(root)) {
		return DesktopReview{Root: filepath.Clean(root)}, nil
	}
	return review, nil
}
func (r DesktopReview) Save(runDir string) error {
	return marker.Write(filepath.Join(runDir, "desktop-tidy.json"), r)
}
func desktopAllowed(path string, filed map[string]bool) bool {
	name := strings.ToLower(filepath.Base(path))
	ext := filepath.Ext(name)
	return !reserved(name) && ext != ".lnk" && ext != ".url" && !filed[name]
}

// DesktopPlan uses the same eligibility checks for the website and scheduled job.
func DesktopPlan(ctx context.Context, dir string, now time.Time, filed map[string]bool) ([]quiet.Move, error) {
	root, err := resolve(dir, "Desktop")
	if err != nil {
		return nil, errors.New("the configured Desktop folder could not be resolved")
	}
	if !strings.EqualFold(root, filepath.Clean(dir)) {
		return nil, errors.New("Desktop has a redirected ancestor")
	}
	planner := quiet.Inbox{Dirs: []string{root}, Include: func(m quiet.Move) bool {
		if !desktopAllowed(m.From, filed) {
			return false
		}
		why, _ := checkMove(root, m, now, desktopAge, 1)
		return why == ""
	}}
	plan, err := planner.Run(ctx)
	return plan.Moves, err
}

// FileDesktop rechecks after planning. Only Go's fixed topic map produces move paths.
func FileDesktop(dir string, moves []quiet.Move, now time.Time, filed map[string]bool, record func(string, string) error) ([]Outcome, error) {
	root, err := resolve(dir, "Desktop")
	if err != nil || !strings.EqualFold(root, filepath.Clean(dir)) {
		return nil, errors.New("cannot resolve Desktop")
	}
	var results []Outcome
	for _, m := range moves {
		if !desktopAllowed(m.From, filed) {
			continue
		}
		why, stop := applyOne(root, m, now, desktopAge, 1, moveFile, record)
		results = append(results, Outcome{From: m.From, To: m.To, Done: why == "", Why: why})
		if stop {
			break
		}
	}
	return results, nil
}
