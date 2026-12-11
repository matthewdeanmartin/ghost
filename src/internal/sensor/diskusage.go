package sensor

import (
	"context"
	"fmt"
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
// costs a minute or two of disk listing. Low space or a measured large loss
// triggers a scan, at most once a day per volume unless free space keeps falling.
type DiskUsage struct {
	JumpGB     float64
	PeakFreeGB func(context.Context, time.Time, time.Time) (map[string]float64, error)
	WarnFreeGB float64           // a volume with less free than this is scanned (Configure)
	Skip       map[string]string // volumes the operator declared known-dead
	Home       string            // the one user profile that is scanned
	// Last supplies the most recent scan for each drive, across wakings.
	Last func(ctx context.Context) (*DiskUsagePayload, error)
	// Options override the scan budget; zero is diskuse's defaults with a
	// three-minute ceiling.
	Options diskuse.Options
}

// DiskScan is one volume's scan and how it compares with the one before.
type DiskScan struct {
	Reason    string           `json:"reason,omitempty"`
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
	now := time.Now()
	var peak map[string]float64
	if d.PeakFreeGB != nil {
		peak, err = d.PeakFreeGB(ctx, now.Add(-24*time.Hour), now)
		if err != nil {
			p.Notes = append(p.Notes, "Recent free-space history unavailable.")
		}
	}
	for _, root := range mounts {
		letter := strings.TrimSuffix(root, `\`)
		if _, skip := d.Skip[letter]; skip {
			continue
		}
		free, total, err := diskFreeSpace(root)
		if err != nil || total == 0 {
			continue
		}
		reason := d.scanReason(float64(free)/(1<<30), peak[letter])
		if reason == "" {
			continue
		}
		last := prev.scanOf(letter)
		if why := notDue(last, int64(free), time.Now()); why != "" {
			p.Notes = append(p.Notes, letter+" "+why)
			continue
		}
		o := d.Options
		if o.MaxTime == 0 {
			o.MaxTime = 3 * time.Minute
		}
		o.Skip = diskuse.Offlimits(root, d.Home)
		r := diskuse.Scan(ctx, root, o)
		r.VolumeUsed = int64(total - free)
		s := DiskScan{Mount: letter, Reason: reason, FreeBytes: int64(free), Result: r}
		var before *diskuse.Result
		if last != nil {
			before = &last.Result
			at := last.Result.At
			s.PrevAt = &at
			s.Changes = diskuse.Grew(last.Result, r)
		}
		s.Report = reason + "\n" + diskuse.Report(r, before)
		p.Scans = append(p.Scans, s)
	}
	if len(p.Scans) == 0 && len(p.Notes) == 0 {
		p.Notes = []string{"No volume met a space-scan condition."}
	}
	return ok(d.Name(), p, "info", false)
}

func (d DiskUsage) scanReason(free, peak float64) string {
	if free < d.warn() {
		return "Free space is below " + trimPct(d.warn()) + " GB."
	}
	if d.JumpGB > 0 && peak-free >= d.JumpGB {
		return fmt.Sprintf("Free space fell from %.1f GB to %.1f GB within 24 hours.", peak, free)
	}
	return ""
}

// notDue says why a volume need not be rescanned yet, or "" if it is due.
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
