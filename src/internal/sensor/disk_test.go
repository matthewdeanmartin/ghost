//go:build windows

package sensor

import (
	"context"
	"math"
	"testing"
)

// The arithmetic the model is NOT allowed to do. models/FINDINGS.md section 1:
// the chosen model answered "53" to (512-47)/512.
func TestUsedPctArithmetic(t *testing.T) {
	r := Disk{}.Read(context.Background())
	if !r.OK {
		t.Skip("no readable fixed volume:", r.Err)
	}
	p := r.Payload.(DiskPayload)
	if len(p.Volumes) == 0 {
		t.Fatal("OK but no volumes")
	}
	for _, v := range p.Volumes {
		if v.TotalGB <= 0 {
			t.Errorf("%s: total %.1f", v.Mount, v.TotalGB)
		}
		if sum := v.UsedPct + v.FreePct; math.Abs(sum-100) > 0.3 {
			t.Errorf("%s: used%%+free%% = %.2f, want 100", v.Mount, sum)
		}
		if v.FreeGB > v.TotalGB {
			t.Errorf("%s: free %.1f > total %.1f", v.Mount, v.FreeGB, v.TotalGB)
		}
		if v.UsedPct < 0 || v.UsedPct > 100 {
			t.Errorf("%s: used%% = %.1f", v.Mount, v.UsedPct)
		}
	}
}

func TestClassifyFloor(t *testing.T) {
	p := DiskPayload{Volumes: []Volume{
		{Mount: "C:", FreeGB: 67, FreePct: 14.5}, {Mount: "D:", FreeGB: 12}, {Mount: "E:", FreeGB: 3},
	}}
	sev, interesting := p.Classify(20, 5)
	if sev != "critical" {
		t.Errorf("sev = %q, want critical", sev)
	}
	if len(interesting) != 2 {
		t.Errorf("interesting = %d, want 2", len(interesting))
	}
	// A healthy machine must not produce a warning. A ghost that cries wolf
	// every six hours gets ignored, which is the same as not running.
	healthy := DiskPayload{Volumes: []Volume{{Mount: "C:", FreeGB: 60, FreePct: 13}}}
	if sev, _ := healthy.Classify(20, 5); sev != "info" {
		t.Errorf("healthy machine got %q", sev)
	}
}
