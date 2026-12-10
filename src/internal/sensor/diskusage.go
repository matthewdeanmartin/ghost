package sensor

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diskuse"
)

// DiskUsage says WHERE the space went on a volume that is running low (S17).
//
// The disk sensor already says THAT a volume is low; on 2026-12-09 it said so
// correctly twice, and the letters were still useless, because nobody could
// tell from them what had filled C:. This sensor answers that, in Go's words:
// a bounded scan (internal/diskuse) of each low volume, compared with the
// previous scan of it.
//
// IT IS A PERCEPTION, NOT A JUDGEMENT. It is never Interesting, so the model
// is never asked about it; Go's report goes into the letter as it is. A scan
// costs a minute or two of disk listing, so it runs only on a low volume, and
// at most once a day per volume unless free space keeps falling.
type DiskUsage struct {
	WarnFreeGB float64           // a volume with less free than this is scanned (Configure)
	Skip       map[string]string // volumes the operator declared known-dead
	Home       string            // the one user profile that is scanned
	// Last returns the most recent stored payload that has scans, nil if none.
	// Nil Last: no comparison and no cooldown. (Only the latest is consulted:
	// if C: and E: are low on different days, the older one's comparison is
	// lost. Both low at once, the usual case, scan together.)
	Last func(ctx context.Context) (*DiskUsagePayload, error)
	// Options override the scan budget; zero is diskuse's defaults with a
	// three-minute ceiling.
	Options diskuse.Options
}

// DiskScan is one volume's scan and how it compares with the one before.
type DiskScan struct {
	Mount     string           `json:"mount"`
	FreeBytes int64            `json:"free_bytes"`
	Result    diskuse.Result   `json:"result"`
	Changes   []diskuse.Change `json:"changes,omitempty"`
	PrevAt    *time.Time       `json:"prev_at,omitempty"`
	Report    string           `json:"report"` // Go's words, for the letter and the site
}

type DiskUsagePayload struct {
	Scans []DiskScan `json:"scans,omitempty"`
	// Notes say why a low volume was not scanned this time, or that none is low.
	Notes []string `json:"notes,omitempty"`
}

const (
	// A low volume is rescanned after a day, or sooner if it has lost this
	// much more space since its last scan.
	rescanAfter = 24 * time.Hour
	rescanDrop  = 2 << 30
)

func init() { Register(DiskUsage{}) }

func (DiskUsage) Name() string { return "disk_usage" }

// Tier0: it decides for itself, cheaply, whether there is anything to do.
func (DiskUsage) Tier() Tier { return Tier0 }

func (d DiskUsage) warn() float64 {
	if d.WarnFreeGB == 0 {
		return 20
	}
	return d.WarnFreeGB
}

func (d DiskUsage) Read(ctx context.Context) Reading {
	mounts, err := fixedDrives()
	if err != nil {
		return Fail(d.Name(), err)
	}
	var prev *DiskUsagePayload
	if d.Last != nil {
		if prev, err = d.Last(ctx); err != nil {
			return Fail(d.Name(), err)
		}
	}
	p := DiskUsagePayload{}
	for _, root := range mounts {
		letter := strings.TrimSuffix(root, `\`)
		if _, skip := d.Skip[letter]; skip {
			continue
		}
		free, total, err := diskFreeSpace(root)
		if err != nil || total == 0 || float64(free)/(1<<30) >= d.warn() {
			continue
		}
		last := prev.scanOf(letter)
		if why := notDue(last, int64(free), time.Now()); why != "" {
			p.Notes = append(p.Notes, letter+" is low, but "+why)
			continue
		}
		o := d.Options
		if o.MaxTime == 0 {
			o.MaxTime = 3 * time.Minute
		}
		o.Skip = diskuse.Offlimits(root, d.Home)
		r := diskuse.Scan(ctx, root, o)
		r.VolumeUsed = int64(total - free)
		s := DiskScan{Mount: letter, FreeBytes: int64(free), Result: r}
		var before *diskuse.Result
		if last != nil {
			before = &last.Result
			at := last.Result.At
			s.PrevAt = &at
			s.Changes = diskuse.Grew(last.Result, r)
		}
		s.Report = diskuse.Report(r, before)
		p.Scans = append(p.Scans, s)
	}
	if len(p.Scans) == 0 && len(p.Notes) == 0 {
		p.Notes = []string{"no volume has under " + trimPct(d.warn()) + " GB free: nothing to scan"}
	}
	return ok(d.Name(), p, "info", false)
}

// notDue says why a low volume need not be rescanned yet, or "" if it is due.
func notDue(last *DiskScan, free int64, now time.Time) string {
	if last == nil || now.Sub(last.Result.At) >= rescanAfter || last.FreeBytes-free >= rescanDrop {
		return ""
	}
	return "was scanned at " + last.Result.At.Local().Format("Jan 2 15:04") +
		" and has not lost 2 GB more since: not rescanned"
}

func (p *DiskUsagePayload) scanOf(mount string) *DiskScan {
	if p == nil {
		return nil
	}
	for i := range p.Scans {
		if strings.EqualFold(p.Scans[i].Mount, mount) {
			return &p.Scans[i]
		}
	}
	return nil
}

func trimPct(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
