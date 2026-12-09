package diskuse

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Change is one folder or system file that grew or shrank between scans.
type Change struct {
	Path  string `json:"path"`
	From  int64  `json:"from"`
	To    int64  `json:"to"`
	Delta int64  `json:"delta"`
}

// minChange is the smallest change worth a line: below it, a change is
// the normal churn of caches and logs.
const minChange = 512 << 20

// Grew compares two scans of the same root. Only folders both scans reported
// are compared: a folder missing from the earlier scan's top list was not
// measured on its own then, so its growth is unknown, not "all of it".
//
// A folder whose growth is mostly one child's is left out in favour of the
// child: "Temp grew 30 GB" beats "Users, AppData, Local and Temp each grew
// 30 GB".
func Grew(prev, cur Result) []Change {
	if !strings.EqualFold(filepath.Clean(prev.Root), filepath.Clean(cur.Root)) {
		return nil
	}
	before := map[string]int64{}
	flatten(prev.Top, before)
	for _, f := range prev.System {
		before[f.Name] = f.Bytes
	}
	now := map[string]int64{}
	flatten(cur.Top, now)
	for _, f := range cur.System {
		now[f.Name] = f.Bytes
	}
	var cs []Change
	for p, to := range now {
		from, seen := before[p]
		if !seen {
			continue
		}
		if d := to - from; d >= minChange || d <= -minChange {
			cs = append(cs, Change{Path: p, From: from, To: to, Delta: d})
		}
	}
	var out []Change
	for _, c := range cs {
		explained := false
		for _, o := range cs {
			if o.Path != c.Path && strings.HasPrefix(strings.ToLower(o.Path), strings.ToLower(c.Path)+string(filepath.Separator)) &&
				float64(o.Delta) >= 0.8*float64(c.Delta) && c.Delta > 0 {
				explained = true
				break
			}
		}
		if !explained {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Delta > out[j].Delta })
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

func flatten(ds []Dir, into map[string]int64) {
	for _, d := range ds {
		into[d.Path] = d.Bytes
		flatten(d.Children, into)
	}
}

// Size is a byte count for a person: "40.0 GB", "512 MB".
func Size(b int64) string {
	switch {
	case b >= 1<<30 || b <= -(1<<30):
		return fmt.Sprintf("%.1f GB", float64(b)/(1<<30))
	case b >= 1<<20 || b <= -(1<<20):
		return fmt.Sprintf("%.0f MB", float64(b)/(1<<20))
	default:
		return fmt.Sprintf("%d KB", b>>10)
	}
}

// Report is the scan in plain text: the letter's section and the CLI's
// output. Go's words throughout; no model is involved. prev, if not nil, is
// the previous scan of the same root.
func Report(cur Result, prev *Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Where the space is on %s (%s measured in %.0f s", cur.Root, Size(cur.Bytes), float64(cur.TookMs)/1000)
	if cur.VolumeUsed > 0 {
		fmt.Fprintf(&b, "; the volume uses %s", Size(cur.VolumeUsed))
	}
	b.WriteString("):\n")
	// A folder under 2% of everything measured is not where the space went,
	// and is left out so the list stays readable.
	floor := cur.Bytes / 50
	var tree func(ds []Dir, indent string, full bool)
	tree = func(ds []Dir, indent string, full bool) {
		for _, d := range ds {
			if d.Bytes < floor {
				continue
			}
			name := d.Path
			if !full {
				name = filepath.Base(d.Path)
			}
			fmt.Fprintf(&b, "%s%-*s %9s\n", indent, max(1, 44-len(indent)), name, Size(d.Bytes))
			tree(d.Children, indent+"  ", false)
		}
	}
	tree(cur.Top, "  ", true)

	if len(cur.System) > 0 {
		changed := prev == nil
		was := map[string]int64{}
		if prev != nil {
			for _, f := range prev.System {
				was[f.Name] = f.Bytes
			}
		}
		var fs []string
		for _, f := range cur.System {
			s := f.Name + " " + Size(f.Bytes)
			if old, ok := was[f.Name]; ok && abs(f.Bytes-old) >= minChange {
				s += " (was " + Size(old) + ")"
				changed = true
			}
			fs = append(fs, s)
		}
		// Measured every time, mentioned only the first time or when one
		// changed: the operator does not want them relitigated.
		if changed {
			fmt.Fprintf(&b, "System files: %s.\n", strings.Join(fs, ", "))
		}
	}
	if prev != nil {
		cs := Grew(*prev, cur)
		when := prev.At.Local().Format("Jan 2 15:04")
		if len(cs) == 0 {
			fmt.Fprintf(&b, "Nothing measured changed by more than %s since the last scan (%s).\n", Size(minChange), when)
		} else {
			fmt.Fprintf(&b, "Changed since the last scan (%s):\n", when)
			for _, c := range cs {
				sign := "+"
				if c.Delta < 0 {
					sign = ""
				}
				fmt.Fprintf(&b, "  %-42s %s%s (%s -> %s)\n", c.Path, sign, Size(c.Delta), Size(c.From), Size(c.To))
			}
		}
	} else {
		b.WriteString("No earlier scan to compare with: this is where the space is, not what changed.\n")
	}
	var notes []string
	if n := len(cur.Skipped); n > 0 {
		notes = append(notes, fmt.Sprintf("%d off-limits folder(s) not entered (system folders, other users)", n))
	}
	if cur.Unreadable > 0 {
		n := fmt.Sprintf("%d folder(s) could not be read", cur.Unreadable)
		if len(cur.UnreadablePaths) > 0 {
			n += " (" + strings.Join(cur.UnreadablePaths, ", ")
			if cur.Unreadable > len(cur.UnreadablePaths) {
				n += ", ..."
			}
			n += ")"
		}
		notes = append(notes, n)
	}
	if cur.TooDeep > 0 {
		notes = append(notes, fmt.Sprintf("%d folder(s) past the depth limit", cur.TooDeep))
	}
	if cur.Stopped != "" {
		notes = append(notes, "PARTIAL: stopped at the "+map[string]string{
			"time": "time limit", "entries": "entry limit", "cancelled": "caller's request"}[cur.Stopped]+
			", so every total is a lower bound")
	}
	if len(notes) > 0 {
		fmt.Fprintf(&b, "Not counted: %s.\n", strings.Join(notes, "; "))
	}
	// The gap is not a mystery to solve: it is mostly the folders deliberately
	// not entered. Said once, so a reader does not hunt for it.
	if gap := cur.VolumeUsed - cur.Bytes; cur.VolumeUsed > 0 && gap >= minChange {
		fmt.Fprintf(&b, "The other %s is in folders not entered or not readable (Windows, Program Files, restore points) and in file-system overhead.\n", Size(gap))
	}
	return b.String()
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
