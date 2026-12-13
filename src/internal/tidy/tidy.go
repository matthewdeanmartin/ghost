// Package tidy applies the Downloads planner's checked, reversible moves.
package tidy

import (
	"errors"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Outcome struct {
	From, To string
	Done     bool
	Why      string
}

const (
	unresolved = "the Downloads folder could not be resolved"
	indirect   = "not a file directly in Downloads"
	irregular  = "not a plain file"
	escape     = "would leave Downloads"
	depth      = "deeper than three folders"
	link       = "a folder on the way is a link"
	occupied   = "something is already there"
)

func SafetyRefusal(why string) bool {
	switch why {
	case indirect, irregular, escape, depth, link, "would leave the file where it is":
		return true
	}
	return false
}
func Apply(root string, moves []quiet.Move, now time.Time, minAge time.Duration, max int, move func(string, string) error) []Outcome {
	return Recorded(root, moves, now, minAge, max, move, nil)
}

// Recorded keeps the directory handles pinned through both the move and its journal write.
func Recorded(root string, moves []quiet.Move, now time.Time, minAge time.Duration, max int, move func(string, string) error, record func(string, string) error) []Outcome {
	root, rootErr := resolve(root, "Downloads")
	if move == nil {
		move = moveFile
	}
	var results []Outcome
	for _, m := range moves {
		o := Outcome{From: m.From, To: m.To}
		stop := false
		if rootErr != nil {
			o.Why = unresolved
		} else {
			o.Why, stop = applyOne(root, m, now, minAge, max, move, record)
		}
		o.Done = o.Why == ""
		results = append(results, o)
		if o.Done {
			max--
		}
		if stop {
			break
		}
	}
	return results
}

func resolve(root, area string) (string, error) {
	if !filepath.IsAbs(root) || !strings.EqualFold(filepath.Base(root), area) {
		return "", errors.New(unresolved)
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New(unresolved)
	}
	// Keep the caller's spelling for relative containment checks. Windows
	// expands short names in EvalSymlinks even when no link was traversed.
	clean := filepath.Clean(root)
	for dir := clean; ; dir = filepath.Dir(dir) {
		fi, err := os.Lstat(dir)
		if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return "", errors.New(unresolved)
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	resolved, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", err
	}
	target, err := os.Stat(resolved)
	if err != nil || !os.SameFile(info, target) {
		return "", errors.New(unresolved)
	}
	return clean, nil
}
func reserved(name string) bool {
	n := strings.ToLower(name)
	if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "~$") || n == "desktop.ini" || n == "thumbs.db" {
		return true
	}
	switch filepath.Ext(n) {
	case ".crdownload", ".part", ".partial", ".download", ".tmp":
		return true
	}
	return false
}
func destination(root, to string) ([]string, string) {
	rel, err := filepath.Rel(root, to)
	if err != nil || !filepath.IsLocal(rel) || rel == "." || strings.HasPrefix(rel, "..") {
		return nil, escape
	}
	parts := strings.Split(rel, string(filepath.Separator))
	for _, p := range parts {
		if strings.Contains(p, ":") || strings.TrimRight(p, ". ") != p {
			return nil, escape
		}
	}
	switch len(parts) - 1 {
	case 0:
		return nil, "would leave the file where it is"
	case 1, 2, 3:
		return parts[:len(parts)-1], ""
	}
	return nil, depth
}

// Pin each ancestor before examining the next. A concurrent rename or junction
// substitution must not redirect the path between checking and moving it.
func folders(root string, parts []string, create bool) (func(), string) {
	var handles []func()
	release := func() {
		for i := len(handles) - 1; i >= 0; i-- {
			handles[i]()
		}
	}
	dir := root
	for i := 0; i <= len(parts); i++ {
		if i > 0 {
			dir = filepath.Join(dir, parts[i-1])
		}
		close, err := pinDirectory(dir)
		if os.IsNotExist(err) && create && i > 0 {
			if mk := os.Mkdir(dir, 0755); mk != nil && !os.IsExist(mk) {
				release()
				return nil, "the move failed: " + mk.Error()
			}
			close, err = pinDirectory(dir)
		}
		if err != nil {
			release()
			return nil, link
		}
		handles = append(handles, close)
	}
	return release, ""
}
func absent(path string) bool { _, err := os.Lstat(path); return os.IsNotExist(err) }
func applyOne(root string, m quiet.Move, now time.Time, minAge time.Duration, max int, move, record func(string, string) error) (string, bool) {
	return applyReviewed(root, m, now, minAge, max, nil, move, record)
}

func applyReviewed(root string, m quiet.Move, now time.Time, minAge time.Duration, max int, verify func(string) error, move, record func(string, string) error) (string, bool) {
	why, parts := checkMove(root, m, now, minAge, max)
	if why != "" {
		return why, false
	}
	from, to := filepath.Clean(m.From), filepath.Clean(m.To)
	if verify != nil {
		if err := verify(from); err != nil {
			return err.Error(), false
		}
	}
	release, why := folders(root, parts, true)
	if why != "" {
		return why, false
	}
	defer release()
	return journalMove(from, to, move, record)
}
func checkMove(root string, m quiet.Move, now time.Time, minAge time.Duration, max int) (string, []string) {
	from, to := filepath.Clean(m.From), filepath.Clean(m.To)
	if rel, err := filepath.Rel(root, filepath.Dir(from)); err != nil || rel != "." {
		return indirect, nil
	}
	if strings.Contains(filepath.Base(from), ":") {
		return irregular, nil
	}
	fi, err := os.Lstat(from)
	if err != nil || !fi.Mode().IsRegular() {
		return irregular, nil
	}
	if reserved(fi.Name()) {
		return "a partial download or a system file", nil
	}
	if now.Sub(fi.ModTime()) < minAge {
		return "changed too recently", nil
	}
	parts, why := destination(root, to)
	if why != "" {
		return why, nil
	}
	// Check existing ancestors before spending any of the day's budget or creating a folder.
	dir := root
	for _, part := range parts {
		dir = filepath.Join(dir, part)
		fi, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			break
		}
		if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return link, nil
		}
	}
	if !absent(to) {
		return occupied, nil
	}
	if max <= 0 {
		return "today's limit reached", nil
	}
	return "", parts
}
func journalMove(from, to string, move, record func(string, string) error) (string, bool) {
	if err := move(from, to); err != nil {
		return "the move failed: " + err.Error(), false
	}
	if record != nil {
		if err := record(from, to); err != nil {
			if back := move(to, from); back != nil {
				err = fmt.Errorf("%w; putting back %s also failed: %v", err, to, back)
			}
			return "the move failed: " + err.Error(), true
		}
	}
	return "", false
}
func Undo(root, from, to string, record func(string, string) error) string {
	return UndoArea("Downloads", root, from, to, record)
}

func UndoArea(area, root, from, to string, record func(string, string) error) string {
	if area != "Downloads" && area != "Desktop" {
		return "unknown tidy area"
	}
	root, err := resolve(root, area)
	if err != nil {
		return "the move failed: the " + area + " folder could not be resolved"
	}
	return undoResolved(root, from, to, record)
}

// MovePicture uses the same pinned directories and no-replace move as Downloads.
// The caller supplies the resolved Pictures root and a destination selected in Go.
func MovePicture(root, from, to string) string {
	why, _ := applyOne(root, quiet.Move{From: from, To: to}, time.Now(), 0, 1, moveFile, nil)
	return why
}

// UndoPicture applies the same containment and collision checks to the reverse move.
func UndoPicture(root, from, to string) string {
	return undoResolved(root, from, to, nil)
}

func undoResolved(root, from, to string, record func(string, string) error) string {
	rel, err := filepath.Rel(root, filepath.Dir(from))
	if err != nil || rel != "." {
		return "the move failed: " + indirect
	}
	parts, why := destination(root, to)
	if why != "" {
		return "the move failed: " + why
	}
	if absent(to) {
		return "it is no longer there"
	}
	release, why := folders(root, parts, false)
	if why != "" {
		return "the move failed: " + why
	}
	defer release()
	fi, err := os.Lstat(to)
	if err != nil || !fi.Mode().IsRegular() {
		return "the move failed: " + irregular
	}
	if !absent(from) {
		return "something is already at " + from
	}
	why, _ = journalMove(to, from, moveFile, record)
	return why
}
