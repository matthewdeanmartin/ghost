//go:build windows

package sensor

import "testing"

// The two memory readings the ghost took before the machine died on
// 2026-12-09, taken from the store verbatim. Both were filed as quiet. Neither
// may be quiet again.
func TestCommitExhaustionIsNotQuiet(t *testing.T) {
	cases := []struct {
		name string
		p    MemoryPayload
		sev  string
	}{
		{"08:41, 95% commit", MemoryPayload{UsedPct: 58, CommitGB: 67.9, CommitTotal: 71.1, CommitPct: 95.5}, "warning"},
		{"09:00, 98% commit", MemoryPayload{UsedPct: 66, CommitGB: 69.8, CommitTotal: 71.1, CommitPct: 98.2}, "critical"},
	}
	for _, c := range cases {
		sev, interesting := c.p.Classify()
		if !interesting || sev != c.sev {
			t.Errorf("%s: got %s interesting=%t, want %s and interesting", c.name, sev, interesting, c.sev)
		}
	}
	if _, interesting := (MemoryPayload{UsedPct: 40, CommitPct: 50}).Classify(); interesting {
		t.Error("an ordinary reading was judged interesting")
	}
}

func TestModelGPUClassify(t *testing.T) {
	cases := []struct {
		name        string
		p           ModelGPUPayload
		sev         string
		interesting bool
	}{
		{"on the card", ModelGPUPayload{ServerRunning: true, OnNVIDIA: true, ServerPIDs: []uint32{1}, NVIDIAPIDs: []uint32{1}}, "info", false},
		{"placement unconfirmed", ModelGPUPayload{ServerRunning: true, ServerPIDs: []uint32{1}}, "info", false},
		{"unrelated process counts", ModelGPUPayload{ServerRunning: true, OnNVIDIA: true, ServerPIDs: []uint32{1, 2}, NVIDIAPIDs: []uint32{1}}, "info", false},
		// Down is an operational dependency, reported elsewhere, not a GPU fault.
		{"server down", ModelGPUPayload{}, "info", false},
	}
	for _, c := range cases {
		sev, interesting := c.p.Classify()
		if sev != c.sev || interesting != c.interesting {
			t.Errorf("%s: got %s/%t, want %s/%t", c.name, sev, interesting, c.sev, c.interesting)
		}
	}
}

func TestBusyPct(t *testing.T) {
	for _, c := range []struct {
		idle, total uint64
		want        float64
	}{{0, 0, 0}, {100, 100, 0}, {25, 100, 75}, {0, 100, 100}, {200, 100, 0}} {
		if got := busyPct(c.idle, c.total); got != c.want {
			t.Errorf("busyPct(%d, %d) = %v, want %v", c.idle, c.total, got, c.want)
		}
	}
}
