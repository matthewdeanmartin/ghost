package vault

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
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
	if copyFiles {
		writer, e := v.writer()
		if e != nil {
			return e
		}
		defer writer.Release()
	}
	lock, err := runlock.Acquire(v.local("vault-lock"))
	if err != nil {
		return err
	}
	defer lock.Release()
	return v.batch(ctx, copyFiles, scheduled, advise, roots, &workset{})
}

type workset struct {
	files                  []candidate
	scanned, limited, more bool
	copied, remaining      int
}

// A manual run scans once. Recheck the source and destination for each
// transfer, and commit receipts after every bounded set of writes.
func (v Vault) batch(ctx context.Context, copyFiles, scheduled bool, advise Adviser, roots []sourceRoot, work *workset) error {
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
	l.Coverage = Coverage{Revision: randomID(), Scanned: now.Format(time.RFC3339), ExcludeArchives: l.ExcludeArchives}
	groups := map[string]*FileGroup{}
	if !work.scanned {
		for _, root := range roots {
			list, limited := inventory(ctx, root)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			work.limited = work.limited || limited
			work.files = append(work.files, list...)
		}
		sort.Slice(work.files, func(i, j int) bool { return work.files[i].name() < work.files[j].name() })
	}
	l.Limited = work.limited
	work.more = false
	files := work.files
	var dir string
	var drive Volume
	k, registration := v.binding()
	if registration == nil && k.Key == "" {
		drive, dir, _ = v.device(k)
	}
	if copyFiles && dir != "" && v.profile.Repo != "" {
		if s := v.Status(); s.Problem != "" || s.LastCheck == "" || s.Result == "failed" {
			return errors.New("verify identity before household files")
		}
	}
	if copyFiles && dir == "" && !scheduled {
		return errors.New("connect the enrolled drive")
	}
	version := now.Format("2006-01-02_150405") + "-" + randomID()[:8]
	budget := int64(32 << 20)
	encrypted := v.profile.Protection == "password"
	if encrypted && copyFiles && dir != "" && v.password == "" {
		return invalidArchive
	}
	high := func(c candidate) bool {
		id := fmt.Sprintf("%x", sha256.Sum256([]byte(c.name())))
		value := l.Priorities[id]
		if value == "" || value == "inherit" {
			if c.root.name != "Downloads" && l.Choices["category:"+category(c.rel)] == "high" {
				return true
			}
			value = l.Priorities[c.group]
		}
		return value == "high"
	}
	if !work.scanned {
		sort.SliceStable(files, func(i, j int) bool {
			a, b := files[i], files[j]
			if high(a) != high(b) {
				return high(a)
			}
			return a.modified < b.modified
		})
		work.scanned = true
	}
	var batch []candidate
	type position struct {
		group *FileGroup
		index int
	}
	var positions []position
	blocked := false

	space := int64(drive.FreeMiB-v.reserve()) << 20
	if encrypted {
		space -= 2 << 20
	}
	copied := 0
	signatures := map[string]*strings.Builder{}
	// Do not read the same USB directory entry for every member of a batch.
	archives := map[string]int64{}
	for _, c := range files {
		if l.ExcludeArchives && archivePath(c.rel) {
			continue
		}
		g := groups[c.group]
		if g == nil {
			g = &FileGroup{Policy: l.Choices["category:"+category(c.rel)], Priority: l.Priorities[c.group], ID: c.group, Folder: c.root.name, Kind: category(c.rel), Choice: l.Choices[c.group]}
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
		g.Items = append(g.Items, BackupItem{Modified: c.modified, Priority: l.Priorities[id], Proposed: c.proposed(), ID: id, Name: c.rel, Bytes: c.size, Choice: choice})
		item := &g.Items[len(g.Items)-1]
		choice = g.effective(choice)
		saved := l.Saved[c.name()]
		covered := c.covered("", saved)
		if covered && dir != "" {
			if encrypted {
				size, known := archives[saved.Version]
				if !known {
					path := filepath.Join(dir, saved.Version)
					st, err := os.Lstat(path)
					if err == nil && st.Mode().IsRegular() && secure(path) {
						size = st.Size()
					}
					archives[saved.Version] = size
				}
				covered = size > 0 && size == saved.ArchiveSize
			} else {
				covered = c.covered(dir, saved)
			}
		}
		if covered && saved.Epoch == v.profile.Epoch {
			item.Saved = true
			g.Saved++
			continue
		}
		if saved.Version != "" {
			item.Reason = "Older or missing copy"
		}
		if c.size > householdLimit {
			g.Oversize++
		}
		if choice != "include" {
			continue
		}
		isHigh := high(c)
		if !isHigh && v.profile.Priority == "high" {
			item.Reason = "Outside priority limit"
			continue
		}
		cost := c.size + 128<<10
		if c.size > householdLimit {
			item.Reason = "Over file limit"
		} else if !isHigh && blocked {
			item.Reason = "Waiting for high priority"
		} else if dir == "" {
			item.Reason = "Drive unavailable"
		} else if cost > space {
			item.Reason = "Insufficient space"
		} else if copied >= 24 || copied > 0 && c.size > budget {
			work.more = true
			item.Reason = "Next batch"
		}
		if item.Reason != "" && item.Reason != "Older or missing copy" {
			if isHigh {
				blocked = true
			}
			l.Skipped++
			l.SkippedBytes += c.size
			continue
		}
		budget -= c.size
		space -= cost
		copied++
		l.NextBytes += cost
		if !copyFiles {
			item.Reason = "Ready"
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !filepath.IsAbs(c.root.path) || !(Vault{state: c.root.path}).independent(drive) || !v.fits(k, dir, cost) {
			l.Problem = "Source overlap, low space or changed drive."
			dir = ""
			continue
		}
		if encrypted {
			batch = append(batch, c)
			positions = append(positions, position{g, len(g.Items) - 1})
			continue
		}
		if err := c.copy(ctx, dir, version, func() error { return v.checkDevice(k, dir) }); err != nil {
			item.Reason = "Copy failed"
			l.Problem = "Some copies failed or changed during transfer."
			if isHigh {
				blocked = true
			}
			continue
		}
		work.copied++
		item.Saved = true
		item.Reason = ""
		g.Saved++
		l.Saved[c.name()] = savedFile{Size: c.size, Modified: c.modified, Version: version}
	}
	if len(batch) > 0 {
		name, err := v.encryptedBatch(ctx, k, dir, batch)
		if err != nil {
			l.Problem = "Encrypted batch could not be verified."
		} else {
			st, e := os.Stat(filepath.Join(dir, name))
			if e != nil {
				return e
			}
			for i, c := range batch {
				pos := positions[i]
				item := &pos.group.Items[pos.index]
				work.copied++
				item.Saved = true
				item.Reason = ""
				pos.group.Saved++
				l.Saved[c.name()] = savedFile{Size: c.size, Modified: c.modified, Version: name, Epoch: v.profile.Epoch, ArchiveSize: st.Size()}
			}
		}
	}
	if encrypted && l.NextBytes > 0 {
		l.NextBytes += 2 << 20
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
		if advise != nil && g.effective("") == "review" && g.Saved < g.Count && g.Advice == "" && ctx.Err() == nil {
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
	work.remaining = l.Skipped
	if l.Problem != "" {
		return errors.New(l.Problem)
	}
	return ctx.Err()
}
