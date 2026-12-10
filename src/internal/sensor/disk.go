//go:build windows

package sensor

import (
	"context"
	"fmt"
	"math"
	"strings"
	"syscall"
	"unsafe"
)

func init() { Register(Disk{}) }

type Volume struct {
	Mount   string  `json:"mount"` // "C:"
	TotalGB float64 `json:"total_gb"`
	FreeGB  float64 `json:"free_gb"`
	UsedGB  float64 `json:"used_gb"`
	// UsedPct is computed HERE, in Go, on purpose.
	//
	// models/FINDINGS.md section 1: no model in the field that clears the
	// hallucination gate also computes (512-47)/512 reliably; the chosen model
	// answered "53". The model's job is to JUDGE and PHRASE. It never
	// calculates. Every derived number reaches the prompt already finished.
	UsedPct float64 `json:"used_pct"`
	FreePct float64 `json:"free_pct"`
}

type DiskPayload struct {
	Volumes []Volume `json:"volumes"`
	// Skipped records volumes deliberately not measured, mount -> reason.
	Skipped map[string]string `json:"skipped,omitempty"`
}

type Disk struct {
	// Skip holds mounts the operator has declared known-dead, mount -> reason.
	// Set by Configure(); empty in the default registered instance so `ghost
	// probe disk` with no config still shows everything.
	Skip map[string]string
	// Thresholds, pushed in by Configure. Zero means use the built-in default,
	// so a Disk{} built in a test is still useful.
	//
	// IN GB, NOT PERCENT (operator, 2026-12-10): "67GB isn't low, that's
	// like an ocean of empty space ... like saying a mansion is small because
	// it takes up only a small % of Texas." Low is what Windows needs to keep
	// working -- a feature update wants about 20 GB -- whatever the drive's size.
	WarnFreeGB float64
	CritFreeGB float64
}

func (d Disk) warn() float64 {
	if d.WarnFreeGB == 0 {
		return 20
	}
	return d.WarnFreeGB
}
func (d Disk) crit() float64 {
	if d.CritFreeGB == 0 {
		return 5
	}
	return d.CritFreeGB
}

func (Disk) Name() string { return "disk" }
func (Disk) Tier() Tier   { return Tier0 }

var (
	kernel32            = syscall.NewLazyDLL("kernel32.dll")
	procGetLogicalDrvs  = kernel32.NewProc("GetLogicalDriveStringsW")
	procGetDriveType    = kernel32.NewProc("GetDriveTypeW")
	procGetDiskFreeSpcE = kernel32.NewProc("GetDiskFreeSpaceExW")
)

const driveFixed = 3 // DRIVE_FIXED

func (d Disk) Read(ctx context.Context) Reading {
	mounts, err := fixedDrives()
	if err != nil {
		return Fail(d.Name(), err)
	}
	p := DiskPayload{Volumes: []Volume{}, Skipped: map[string]string{}}
	var firstErr error
	for _, m := range mounts {
		if ctx.Err() != nil {
			return Fail(d.Name(), ctx.Err())
		}
		letter := strings.TrimSuffix(m, `\`)
		if why, ok := d.Skip[letter]; ok {
			// Recorded, not silently dropped: the operator should be able to
			// see in the raw payload that a volume was deliberately skipped,
			// rather than wonder why D: vanished from the report.
			p.Skipped[letter] = why
			continue
		}
		free, total, err := diskFreeSpace(m)
		if err != nil {
			// One unreadable volume must not lose the others. A BitLocker
			// volume that is locked, or a drive that just went away, is normal.
			if firstErr == nil {
				firstErr = fmt.Errorf("%s: %w", m, err)
			}
			continue
		}
		if total == 0 {
			continue
		}
		used := total - free
		gb := func(b uint64) float64 {
			return math.Round(float64(b)/(1024*1024*1024)*10) / 10
		}
		pct := func(b uint64) float64 {
			return math.Round(float64(b)/float64(total)*1000) / 10
		}
		p.Volumes = append(p.Volumes, Volume{
			Mount:   strings.TrimSuffix(m, `\`),
			TotalGB: gb(total), FreeGB: gb(free), UsedGB: gb(used),
			UsedPct: pct(used), FreePct: pct(free),
		})
	}
	sev, below := p.Classify(d.warn(), d.crit())
	r := ok(d.Name(), p, sev, len(below) > 0)
	if len(p.Volumes) == 0 {
		return Fail(d.Name(), fmt.Errorf("no readable fixed volumes (%v)", firstErr))
	}
	if firstErr != nil {
		// Partial success is reported as success WITH an error note, because
		// the volumes we did read are real data. Silently dropping the note
		// would hide a volume disappearing.
		r.Err = "some volumes unreadable: " + firstErr.Error()
	}
	return r
}

func fixedDrives() ([]string, error) {
	buf := make([]uint16, 256)
	n, _, err := procGetLogicalDrvs.Call(uintptr(len(buf)),
		uintptr(unsafe.Pointer(&buf[0])))
	if n == 0 {
		return nil, fmt.Errorf("GetLogicalDriveStrings: %w", err)
	}
	var out []string
	// The result is a run of NUL-terminated strings ending in a double NUL.
	start := 0
	for i := 0; i < int(n); i++ {
		if buf[i] != 0 {
			continue
		}
		if i > start {
			root := syscall.UTF16ToString(buf[start:i])
			if driveType(root) == driveFixed {
				out = append(out, root)
			}
		}
		start = i + 1
	}
	return out, nil
}

func driveType(root string) uint32 {
	p, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return 0
	}
	t, _, _ := procGetDriveType.Call(uintptr(unsafe.Pointer(p)))
	return uint32(t)
}

// VolumeSpace is a volume's free and total bytes (root like `C:\`), for callers outside
// this package that need the same reading the disk sensor takes.
func VolumeSpace(root string) (free, total uint64, err error) { return diskFreeSpace(root) }

func diskFreeSpace(root string) (freeBytes, totalBytes uint64, err error) {
	p, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return 0, 0, err
	}
	var freeAvail, total, totalFree uint64
	r, _, e := procGetDiskFreeSpcE.Call(
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&freeAvail)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&totalFree)))
	if r == 0 {
		return 0, 0, e
	}
	// freeAvail (free to THIS user, quota-aware) is the honest number for
	// "can I write here", so it is what we report.
	return freeAvail, total, nil
}

// Classify turns measured numbers into a severity WITHOUT the model. Threshold
// logic is Go's job; judgement and phrasing are the model's. This also means a
// model that goes haywire cannot invent a crisis -- the severity floor is
// computed from the reading.
func (p DiskPayload) Classify(warnFreeGB, critFreeGB float64) (severity string, interesting []Volume) {
	severity = "info"
	for _, v := range p.Volumes {
		switch {
		case v.FreeGB < critFreeGB:
			severity = "critical"
			interesting = append(interesting, v)
		case v.FreeGB < warnFreeGB:
			if severity != "critical" {
				severity = "warning"
			}
			interesting = append(interesting, v)
		}
	}
	return severity, interesting
}
