package vault

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
)

type Adviser func(context.Context, FileGroup) string

// Automatic review runs at most once per hour, independent of the once-daily
// identity snapshot. A missing drive still permits a coverage review.
func (v Vault) Household(ctx context.Context, copyFiles, scheduled bool, advise Adviser) error {
	return v.household(ctx, copyFiles, scheduled, advise, householdRoots())
}
func (v Vault) household(ctx context.Context, copyFiles, scheduled bool, advise Adviser, roots []sourceRoot) error {
	lock, err := runlock.Acquire(v.local("vault-lock"))
	if err != nil {
		return err
	}
	defer lock.Release()
	l, err := v.ledger()
	if err != nil {
		return err
	}
	last, _ := time.Parse(time.RFC3339, l.Scanned)
	if scheduled && time.Since(last) < time.Hour {
		return nil
	}
	now := time.Now().UTC()
	old := map[string]FileGroup{}
	for _, g := range l.Groups {
		old[g.ID] = g
	}
	l.Coverage = Coverage{Scanned: now.Format(time.RFC3339), ExcludeArchives: l.ExcludeArchives}
	groups := map[string]*FileGroup{}
	var files []candidate
	for _, root := range roots {
		list, limited := inventory(ctx, root)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		l.Limited = l.Limited || limited
		files = append(files, list...)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name() < files[j].name() })
	var dir string
	var drive Volume
	k, registration := v.binding()
	if registration == nil && k.Key == "" {
		drive, dir, _ = v.device(k)
	}
	if copyFiles && dir == "" && !scheduled {
		return errors.New("connect the enrolled readable drive")
	}
	version := now.Format("2006-01-02_150405") + "-" + randomID()[:8]
	budget := int64(32 << 20)
	space := int64(drive.FreeMiB-16) << 20
	copied := 0
	signatures := map[string]*strings.Builder{}
	for _, c := range files {
		if l.ExcludeArchives && archivePath(c.rel) {
			continue
		}
		g := groups[c.group]
		if g == nil {
			g = &FileGroup{ID: c.group, Folder: c.root.name, Kind: category(c.rel), Choice: l.Choices[c.group]}
			if g.Choice == "" {
				g.Choice = "review"
			}
			groups[c.group] = g
			signatures[c.group] = new(strings.Builder)
		}
		fmt.Fprintf(signatures[c.group], "%q %d %d\n", c.rel, c.size, c.modified)
		g.Count++
		g.Bytes += c.size
		id := fmt.Sprintf("%x", sha256.Sum256([]byte(c.name())))
		choice := l.Choices[id]
		g.Items = append(g.Items, BackupItem{ID: id, Name: c.rel, Bytes: c.size, Choice: choice})
		item := &g.Items[len(g.Items)-1]
		if choice == "" || choice == "review" {
			choice = g.Choice
		}
		if c.size > householdLimit {
			g.Oversize++
			continue
		}
		if c.covered(dir, l.Saved[c.name()]) {
			item.Saved = true
			g.Saved++
			continue
		}
		if !copyFiles || choice != "include" || dir == "" || copied >= 24 || copied > 0 && c.size > budget || ctx.Err() != nil {
			continue
		}
		if space < c.size {
			l.Problem = "Insufficient space with 16 MiB reserved. Older copies are retained."
			continue
		}
		if !filepath.IsAbs(c.root.path) || !(Vault{state: c.root.path}).independent(drive) || v.checkDevice(k, dir) != nil {
			l.Problem = "Source overlaps the backup or the drive changed."
			dir = ""
			continue
		}
		// Charge attempts too, including a failed verification.
		budget -= c.size
		space -= c.size
		copied++
		if err := c.copy(ctx, dir, version); err != nil {
			l.Problem = "Some copies failed or changed during transfer. They remain pending."
			continue
		}
		item.Saved = true
		l.Saved[c.name()] = savedFile{c.size, c.modified, version}
		g.Saved++
	}
	for id, g := range groups {
		fingerprint := fmt.Sprintf("%x", sha256.Sum256([]byte(signatures[id].String())))
		if fingerprint == l.Fingerprints[id] && old[id].Saved == g.Saved {
			g.Advice = old[id].Advice
		}
		l.Fingerprints[id] = fingerprint
		l.Groups = append(l.Groups, *g)
	}
	sort.Slice(l.Groups, func(i, j int) bool { return l.Groups[i].ID < l.Groups[j].ID })
	// Review high-value originals first, then the remaining unclassified groups.
	order := make([]int, len(l.Groups))
	for i := range order {
		order[i] = i
	}
	score := func(g FileGroup) int {
		switch g.Kind {
		case "Likely personal records", "Editable artwork", "Likely personal archives":
			return 2
		case "Screenshots":
			return 0
		}
		return 1
	}
	sort.SliceStable(order, func(i, j int) bool { return score(l.Groups[order[i]]) > score(l.Groups[order[j]]) })
	for _, i := range order {
		g := l.Groups[i]
		if advise != nil && g.Choice == "review" && g.Saved < g.Count && g.Advice == "" && ctx.Err() == nil {
			g.Items = nil
			switch a := advise(ctx, g); a {
			case "protect", "ask", "replaceable":
				l.Groups[i].Advice = a
			}
			break
		}
	}
	if err := marker.Write(v.local(ledgerFile), l); err != nil {
		return err
	}
	if l.Problem != "" {
		return errors.New(l.Problem)
	}
	return ctx.Err()
}
