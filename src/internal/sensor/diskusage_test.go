package sensor

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diskuse"
)

func TestDiskUsageRescansOnlyWhenDue(t *testing.T) {
	now := time.Now()
	last := &DiskScan{Mount: "C:", FreeBytes: 10 << 30, Result: diskuse.Result{At: now.Add(-2 * time.Hour)}}
	if notDue(nil, 1<<30, now) != "" {
		t.Error("never scanned, but not due")
	}
	if notDue(last, 9<<30, now) == "" {
		t.Error("scanned two hours ago and only 1 GB lower: rescanned anyway")
	}
	if notDue(last, 7<<30, now) != "" {
		t.Error("3 GB more lost since the last scan, but not rescanned")
	}
	if notDue(last, 10<<30, now.Add(23*time.Hour)) != "" {
		t.Error("a day after the last scan, but not rescanned")
	}
}

func TestSpaceScanNeedsLowHeadroomOrMeasuredLoss(t *testing.T) {
	d := DiskUsage{WarnFreeGB: 20, JumpGB: 20}
	for _, tc := range []struct {
		free, peak float64
		scan       bool
	}{
		{67.7, 68, false}, {67.7, 0, false}, {67.7, 90, true}, {19, 0, true}, {80, 60, false},
	} {
		if reason := d.scanReason(tc.free, tc.peak); (reason != "") != tc.scan {
			t.Fatal(tc, reason)
		}
	}
}

// A volume above the threshold is never scanned: Read must be cheap on the
// normal day. Threshold 0.001 GB free: no real volume is that full.
func TestDiskUsageDoesNothingOnAHealthyVolume(t *testing.T) {
	r := DiskUsage{WarnFreeGB: 0.001}.Read(context.Background())
	p, ok := r.Payload.(DiskUsagePayload)
	if runtime.GOOS != "windows" {
		if r.OK || r.Interesting {
			t.Fatal("unsupported Windows disk scan succeeded")
		}
		return
	}
	if !r.OK || !ok || len(p.Scans) != 0 || r.Interesting {
		t.Fatalf("%+v", r)
	}
}

func TestDiskUsageRevivesAsUnjudged(t *testing.T) {
	r, err := Revive("disk_usage", []byte(`{"scans":[{"mount":"C:","report":"Where the space is"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := r.Payload.(DiskUsagePayload); !ok || len(p.Scans) != 1 || r.Interesting {
		t.Errorf("%+v", r)
	}
}
