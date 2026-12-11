package quiet

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Inbox proposes a topical arrangement for Downloads and the Desktop.
//
// THE PROBLEM, in the operator's words: "the bot could also sort the downloads
// topically, so i don't get chronological mess."
//
// Chronological is how a download folder arranges itself, and it is the one
// order that never helps: you remember what a file WAS, not when it arrived.
//
// WHY THIS PROPOSES RATHER THAN MOVES. A misplaced file is a lost file. It is
// still on disk, which makes it worse than a deletion in one specific way --
// nothing alerts you, and you discover it months later when you look for
// something that is not where you expect. So the job produces a manifest, the
// operator approves or declines it, and every entry records its origin so the
// whole arrangement can be reversed exactly.
//
// WHY CLASSIFICATION IS GO, NOT THE MODEL. Extension and filename shape are
// deterministic facts; asking a 2B model to decide that .iso is a disk image
// spends a generation to get a lookup table wrong occasionally. The model's
// job, in a later sprint, is the cases Go cannot do: naming a cluster of
// related PDFs, or reading an image. Go does what Go can do exactly.
type Inbox struct {
	// Dirs are the folders to arrange. Nothing outside them is ever read.
	Dirs []string
	// MinFiles is the floor below which arranging is not worth a letter.
	MinFiles int
	// NewWithin bounds freshness: a folder whose newest file is older than
	// this has not changed and the job does not wake.
	NewWithin time.Duration
	// Enabled is opt-in.
	Enabled bool
	// MaxMoves overrides the reviewability cap. Zero keeps it (a proposal a
	// person reads); S28's autonomous tidy, which nobody reviews move by
	// move, passes its own daily limit instead.
	MaxMoves int
	// Include filters candidates before grouping and applying the proposal cap.
	Include func(Move) bool
}

func (Inbox) Name() string { return "inbox_curation" }

func (i Inbox) Wakes() string {
	return "new files appearing in Downloads or on the Desktop since the last look"
}

// topic maps a file to a destination folder name.
//
// The categories are deliberately coarse. A taxonomy with thirty buckets needs
// a decision for every file and produces folders with one item in them, which
// is the chronological mess with extra directories. Seven buckets that are
// obvious beats thirty that are precise.
func topic(name string) (string, string) {
	ext := strings.ToLower(filepath.Ext(name))
	lower := strings.ToLower(name)
	switch ext {
	case ".exe", ".msi", ".msix", ".appx":
		return "installers", "a Windows installer"
	case ".zip", ".7z", ".rar", ".tar", ".gz", ".xz", ".tgz":
		return "archives", "a compressed archive"
	case ".iso", ".img", ".vhd", ".vhdx":
		return "disk-images", "a disk image"
	case ".pdf", ".epub", ".mobi", ".djvu":
		return "documents", "something to read"
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".svg", ".heic":
		return "images", "an image"
	case ".mp4", ".mkv", ".webm", ".mov", ".avi":
		return "video", "a video"
	case ".csv", ".tsv", ".json", ".xlsx", ".parquet", ".db", ".sqlite":
		return "data", "a data file"
	case ".gguf", ".safetensors", ".bin", ".onnx", ".pt":
		return "models", "a model weight file"
	case ".yml", ".yaml", ".toml", ".conf", ".ini":
		return "configs", "a configuration file"
	case ".ps1", ".sh", ".bat", ".cmd", ".py":
		return "scripts", "a script"
	}
	// A few filename shapes are more informative than the extension.
	switch {
	case strings.Contains(lower, "invoice"), strings.Contains(lower, "receipt"),
		strings.Contains(lower, "statement"):
		return "documents", "looks like a financial document by its name"
	case strings.Contains(lower, "resume"), strings.Contains(lower, "cv"):
		return "documents", "looks like a resume by its name"
	}
	return "", ""
}

// maxMovesPerProposal is the reviewability limit. See Run.
const maxMovesPerProposal = 40

type entry struct {
	path string
	name string
	mod  time.Time
	size int64
}

// scan lists regular files directly inside dir. It does NOT recurse: an
// already-organised subfolder is evidence of a decision the operator made, and
// descending into it to re-sort would overrule them.
func scan(dir string) ([]entry, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []entry
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		fi, serr := e.Info()
		if serr != nil {
			continue
		}
		n := e.Name()
		// Partial downloads are skipped: the file is still being written and
		// moving it would break the transfer.
		if strings.HasSuffix(n, ".crdownload") || strings.HasSuffix(n, ".part") ||
			strings.HasSuffix(n, ".tmp") || strings.HasPrefix(n, "~$") {
			continue
		}
		out = append(out, entry{
			path: filepath.Join(dir, n), name: n, mod: fi.ModTime(), size: fi.Size(),
		})
	}
	return out, nil
}

func (i Inbox) Fresh(ctx context.Context) (bool, string, error) {
	if !i.Enabled {
		return false, "disabled in config", nil
	}
	within := i.NewWithin
	if within <= 0 {
		within = 7 * 24 * time.Hour
	}
	newest := time.Time{}
	count := 0
	for _, d := range i.Dirs {
		es, err := scan(d)
		if err != nil {
			continue // a missing folder is not an error worth reporting
		}
		for _, e := range es {
			count++
			if e.mod.After(newest) {
				newest = e.mod
			}
		}
	}
	min := i.MinFiles
	if min <= 0 {
		min = 8
	}
	if count < min {
		return false, fmt.Sprintf("only %d loose files, under the %d floor", count, min), nil
	}
	if newest.IsZero() || time.Since(newest) > within {
		return false, fmt.Sprintf("nothing new in %.0f days", within.Hours()/24), nil
	}
	return true, fmt.Sprintf("%d loose files, newest %.1fh ago",
		count, time.Since(newest).Hours()), nil
}

func (i Inbox) Run(ctx context.Context) (Result, error) {
	started := time.Now()
	res := Result{Job: i.Name()}
	deferred := 0
	byTopic := map[string][]entry{}
	reasons := map[string]string{}
	unclassified := 0

	for _, d := range i.Dirs {
		es, err := scan(d)
		if err != nil {
			if i.Include != nil {
				return res, err
			}
			continue
		}
		for _, e := range es {
			t, why := topic(e.name)
			if t == "" {
				unclassified++
				continue
			}
			candidate := Move{From: e.path, To: filepath.Join(d, t, e.name), Reason: why}
			if i.Include != nil && !i.Include(candidate) {
				continue
			}
			byTopic[t] = append(byTopic[t], e)
			reasons[e.path] = why
		}
	}

	// A topic with one file does not justify a folder. This is the rule that
	// keeps the proposal from being a worse mess than the one it replaces.
	topics := make([]string, 0, len(byTopic))
	for t, es := range byTopic {
		if len(es) < 2 {
			unclassified += len(es)
			continue
		}
		topics = append(topics, t)
	}
	sort.Strings(topics)

	for _, t := range topics {
		es := byTopic[t]
		sort.Slice(es, func(a, b int) bool { return es[a].name < es[b].name })
		for _, e := range es {
			dest := filepath.Join(filepath.Dir(e.path), t, e.name)
			// A move onto an existing path is never proposed: the operator
			// approved an arrangement, not an overwrite. Collisions are left
			// alone and counted.
			if _, err := os.Stat(dest); err == nil {
				unclassified++
				continue
			}
			res.Moves = append(res.Moves, Move{
				From: e.path, To: dest, Reason: reasons[e.path],
			})
		}
	}

	// A PROPOSAL MUST BE REVIEWABLE, which caps it.
	//
	// The first live run proposed 355 moves across 459 loose files. That is
	// not a proposal, it is a demand for trust: nobody reads 355 lines before
	// clicking approve, so the operator either rubber-stamps it or declines
	// the whole thing, and both outcomes are worse than a smaller suggestion.
	//
	// So the cap is per-run and the remainder waits for the next calm day. The
	// largest groups go first -- they are the clearest wins and the ones whose
	// correctness is easiest to judge at a glance.
	// ROUND-ROBIN ACROSS TOPICS, not largest-group-first.
	//
	// The first version took the biggest group, which produced a proposal of
	// 40 files all labelled "documents". That answers "should these 40 PDFs
	// move?" when the question the operator is actually being asked is "is
	// this classification scheme right?" -- and that question needs to see the
	// scheme applied across topics.
	//
	// So the sample is spread. The operator judges the idea on a few files per
	// topic, and if the idea is sound the remainder follows on later days.
	limit := maxMovesPerProposal
	if i.MaxMoves > 0 {
		limit = i.MaxMoves
	}
	if len(res.Moves) > limit {
		groups := map[string][]Move{}
		var order []string
		for _, m := range res.Moves {
			d := filepath.Base(filepath.Dir(m.To))
			if _, seen := groups[d]; !seen {
				order = append(order, d)
			}
			groups[d] = append(groups[d], m)
		}
		sort.Strings(order)
		var spread []Move
		for len(spread) < limit {
			progressed := false
			for _, d := range order {
				if len(groups[d]) == 0 {
					continue
				}
				spread = append(spread, groups[d][0])
				groups[d] = groups[d][1:]
				progressed = true
				if len(spread) >= limit {
					break
				}
			}
			if !progressed {
				break
			}
		}
		deferred = len(res.Moves) - len(spread)
		res.Moves = spread
	}

	if len(res.Moves) == 0 {
		res.Why = fmt.Sprintf(
			"looked at %d loose files and found no group of two or more that share a "+
				"topic, so there is nothing worth rearranging", unclassified)
		res.Ran = time.Since(started)
		return res, nil
	}

	res.Why = fmt.Sprintf(
		"%d loose files fall into %d topics with at least two files each; %d are left "+
			"where they are, either one-of-a-kind or already present at the destination. "+
			"Nothing is deleted and every move records where it came from.",
		len(res.Moves), len(topics), unclassified)
	if deferred > 0 {
		res.Why += fmt.Sprintf(
			" A further %d moves are held back for a later day: a proposal longer "+
				"than %d entries cannot actually be reviewed, and an unreviewable "+
				"proposal is a demand for trust rather than a suggestion.",
			deferred, limit)
	}
	for _, t := range topics {
		n := 0
		for _, m := range res.Moves {
			if filepath.Base(filepath.Dir(m.To)) == t {
				n++
			}
		}
		if n > 0 {
			res.Notes = append(res.Notes, fmt.Sprintf("%s: %d files", t, n))
		}
	}
	res.Ran = time.Since(started)
	return res, nil
}
