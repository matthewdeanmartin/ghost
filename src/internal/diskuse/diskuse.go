// Package diskuse answers "where did the space go?" for one folder tree: the
// ghost's own small WinDirStat (S17).
//
// IT IS BOUNDED, ALWAYS. On 2026-12-09 an unbounded recursive scan of the
// user profile, run from an agent's shell, took the laptop down: the console
// host grew to 70 GB of commit, the page file grew on C:, and C: filled. So:
//
//   - every scan has a depth limit, an entry limit and a time limit, and stops
//     at the first one it reaches, saying which;
//   - it keeps running totals, never a list of every file: memory is bounded
//     by the depth and the number of folders it reports, not by the tree;
//   - it never follows a symlink, junction or cloud placeholder (reparse);
//   - it never enters an off-limits folder (Offlimits): the system's own
//     folders, which nobody is going to delete anything from.
//
// It only reads names and sizes. It opens no file and changes nothing.
package diskuse

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Options bound a scan. Zero values take the defaults.
type Options struct {
	MaxDepth   int           // deepest folder level entered below the root (default 24)
	ShowDepth  int           // folder levels reported below the root (default 6)
	TopN       int           // largest children kept per reported folder (default 5)
	MaxEntries int           // files and folders examined (default 5,000,000)
	MaxTime    time.Duration // wall time (default 60 s)
	Workers    int           // folders listed at once (default 4)
	// Skip reports an off-limits folder, which is not entered. Nil: none.
	Skip func(path string) bool
}

func (o Options) withDefaults() Options {
	if o.MaxDepth <= 0 {
		o.MaxDepth = 24
	}
	// Six levels reach C:\Users\me\AppData\Local\<app>\<cache>, which is
	// where space usually goes. At most 5^6 folders are kept, and the report
	// prints only the ones that matter.
	if o.ShowDepth <= 0 {
		o.ShowDepth = 6
	}
	if o.TopN <= 0 {
		o.TopN = 5
	}
	if o.MaxEntries <= 0 {
		o.MaxEntries = 5_000_000
	}
	if o.MaxTime <= 0 {
		o.MaxTime = 60 * time.Second
	}
	if o.Workers <= 0 {
		o.Workers = 4
	}
	if o.Skip == nil {
		o.Skip = func(string) bool { return false }
	}
	return o
}

// Dir is one folder's total, with its largest children down to ShowDepth.
type Dir struct {
	Path     string `json:"path"`
	Bytes    int64  `json:"bytes"`
	Files    int    `json:"files"`
	Children []Dir  `json:"children,omitempty"`
}

// File is one of the fixed system files at a volume root.
type File struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// Result is one scan.
type Result struct {
	Root  string    `json:"root"`
	At    time.Time `json:"at"`
	Bytes int64     `json:"bytes"` // everything measured: not the volume's used space
	// VolumeUsed is the volume's used space, set by the caller when it scans
	// a whole volume, so the report can say how much it could not account for.
	VolumeUsed int64    `json:"volume_used,omitempty"`
	Top        []Dir    `json:"top"`
	System     []File   `json:"system,omitempty"`
	Skipped    []string `json:"skipped,omitempty"` // off-limits folders not entered
	Unreadable int      `json:"unreadable"`        // folders that could not be listed
	// UnreadablePaths names the first few, so "not counted" can be checked.
	UnreadablePaths []string `json:"unreadable_paths,omitempty"`
	TooDeep         int      `json:"too_deep"` // folders past MaxDepth, not entered
	Entries         int      `json:"entries"`
	// Stopped is why the scan ended early: "time", "entries" or "cancelled".
	// Empty: it finished, and the totals are complete.
	Stopped string `json:"stopped,omitempty"`
	TookMs  int64  `json:"took_ms"`
}

// systemFiles are measured at a volume root and reported in one line: they
// are what they are, and the operator decided they are not relitigated on
// every scan (they are called out only when one changes size).
// maxNamed caps the folders named in a list of exceptions.
const maxNamed = 10

var systemFiles = map[string]bool{"pagefile.sys": true, "hiberfil.sys": true, "swapfile.sys": true}

// now is the clock, a variable so a test can make time pass: a test tree is
// scanned inside one tick of the Windows clock, where no budget can expire.
var now = time.Now

// walker is shared by the scan's workers. Listing folders is I/O-bound, so a
// few workers measure several times faster than one; the pool is fixed, so a
// scan never has more than Workers listings in flight.
type walker struct {
	o        Options
	ctx      context.Context
	deadline time.Time
	sem      chan struct{}
	entries  atomic.Int64
	halted   atomic.Bool

	mu sync.Mutex // guards r's lists and counters other than Entries
	r  *Result
}

// Scan measures root. It always returns a Result, partial if a budget ran out.
func Scan(ctx context.Context, root string, o Options) Result {
	o = o.withDefaults()
	start := time.Now()
	r := Result{Root: root, At: time.Now().UTC()}
	w := &walker{o: o, ctx: ctx, deadline: start.Add(o.MaxTime), r: &r, sem: make(chan struct{}, o.Workers)}
	d := w.dir(root, 0)
	r.Bytes, r.Top = d.Bytes, d.Children
	// The entry that tripped the budget was counted but not examined.
	r.Entries = int(min(w.entries.Load(), int64(o.MaxEntries)))
	sort.Slice(r.System, func(i, j int) bool { return r.System[i].Bytes > r.System[j].Bytes })
	r.TookMs = time.Since(start).Milliseconds()
	return r
}

// tick counts one entry and reports whether the scan must stop. The clock
// and the context are read every 256 entries, not on each one.
func (w *walker) tick() bool {
	if w.halted.Load() {
		return true
	}
	n := w.entries.Add(1)
	switch {
	case n > int64(w.o.MaxEntries):
		w.halt("entries")
	case n%256 == 1 && w.ctx.Err() != nil:
		w.halt("cancelled")
	// Not After: the Windows clock is coarse, and "now" can equal the start.
	case n%256 == 1 && !now().Before(w.deadline):
		w.halt("time")
	}
	return w.halted.Load()
}

func (w *walker) halt(why string) {
	w.mu.Lock()
	if w.r.Stopped == "" {
		w.r.Stopped = why
	}
	w.mu.Unlock()
	w.halted.Store(true)
}

func (w *walker) note(f func(r *Result)) {
	w.mu.Lock()
	f(w.r)
	w.mu.Unlock()
}

// dir measures one folder: its files first, which is cheap and means a scan
// cut short still has every root file (the pagefile sorts after "Users"),
// then its subfolders, on a free worker when there is one.
func (w *walker) dir(path string, depth int) Dir {
	d := Dir{Path: path}
	ents, err := os.ReadDir(path)
	if err != nil {
		w.note(func(r *Result) {
			r.Unreadable++
			if len(r.UnreadablePaths) < maxNamed {
				r.UnreadablePaths = append(r.UnreadablePaths, path)
			}
		})
		return d
	}
	var subs []string
	for _, e := range ents {
		if w.tick() {
			break
		}
		fi, err := e.Info()
		if err != nil || reparse(fi) {
			continue
		}
		p := filepath.Join(path, e.Name())
		if fi.IsDir() {
			subs = append(subs, p)
			continue
		}
		d.Bytes += fi.Size()
		d.Files++
		if depth == 0 && systemFiles[strings.ToLower(e.Name())] {
			f := File{Name: e.Name(), Bytes: fi.Size()}
			w.note(func(r *Result) { r.System = append(r.System, f) })
		}
	}
	kids := make([]Dir, len(subs))
	var wg sync.WaitGroup
	for i, p := range subs {
		if w.halted.Load() {
			break
		}
		if w.o.Skip(p) {
			w.note(func(r *Result) { r.Skipped = append(r.Skipped, p) })
			continue
		}
		if depth+1 > w.o.MaxDepth {
			w.note(func(r *Result) { r.TooDeep++ })
			continue
		}
		select {
		case w.sem <- struct{}{}:
			wg.Add(1)
			go func(i int, p string) {
				defer func() { <-w.sem; wg.Done() }()
				kids[i] = w.dir(p, depth+1)
			}(i, p)
		default:
			kids[i] = w.dir(p, depth+1)
		}
	}
	wg.Wait()
	var keep []Dir
	for _, c := range kids {
		d.Bytes += c.Bytes
		d.Files += c.Files
		if depth < w.o.ShowDepth && c.Path != "" {
			keep = append(keep, c)
		}
	}
	sort.Slice(keep, func(i, j int) bool { return keep[i].Bytes > keep[j].Bytes })
	if len(keep) > w.o.TopN {
		keep = keep[:w.o.TopN]
	}
	// Folders too small to matter are not kept, so the list stays about where
	// the space is rather than about every folder that exists.
	for len(keep) > 0 && keep[len(keep)-1].Bytes < 1<<20 {
		keep = keep[:len(keep)-1]
	}
	d.Children = keep
	return d
}

// Offlimits is the folders a scan of a Windows volume never enters. They are
// the operator's list (2026-12-09): "some folders should be off limits to
// checking e.g. the windows/system folders, just don't look, we ain't deleting
// that". Other users' profiles are not the ghost's business either.
//
// volume is the scan's volume root ("C:\"); home is the current user's
// profile, which is the one profile that IS scanned.
func Offlimits(volume, home string) func(string) bool {
	vol := strings.ToLower(filepath.Clean(volume))
	under := func(rel ...string) string { return strings.ToLower(filepath.Join(append([]string{vol}, rel...)...)) }
	never := map[string]bool{}
	for _, rel := range [][]string{
		{"Windows"}, {"Program Files"}, {"Program Files (x86)"}, {"ProgramData", "Microsoft"},
		{"System Volume Information"}, {"$Recycle.Bin"}, {"Recovery"}, {"$WinREAgent"},
		{"$SysReset"}, {"$Windows.~BT"}, {"$Windows.~WS"}, {"Config.Msi"},
	} {
		never[under(rel...)] = true
	}
	users := under("Users")
	own := strings.ToLower(filepath.Clean(home))
	return func(p string) bool {
		lp := strings.ToLower(filepath.Clean(p))
		if never[lp] {
			return true
		}
		// A folder directly under \Users that is not this user's, and not
		// Public (shared, and a classic place for big downloads), is someone
		// else's profile.
		if filepath.Dir(lp) == users && lp != own && filepath.Base(lp) != "public" {
			return true
		}
		return false
	}
}
