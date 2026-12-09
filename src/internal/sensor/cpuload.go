//go:build windows

package sensor

import (
	"context"
	"math"
	"syscall"
	"time"
	"unsafe"
)

func init() { Register(CPULoad{}) }

// CPULoadPayload is how busy the processor was over a short sample (S18).
//
// A perception with no opinion: it is never interesting on its own. It exists
// so the rules can read the clock ratio in context. A slow clock on an idle
// machine is power saving; a slow clock on a busy one is the machine holding
// itself back, which is the throttling the thermal sensor is a proxy for.
type CPULoadPayload struct {
	BusyPct  float64 `json:"busy_pct"`
	SampleMs int     `json:"sample_ms"`
}

type CPULoad struct {
	// Sample is how long to watch; zero means one second.
	Sample time.Duration
}

func (CPULoad) Name() string { return "cpu_load" }
func (CPULoad) Tier() Tier   { return Tier1 }

var procGetSystemTimes = kernel32.NewProc("GetSystemTimes")

func systemTimes() (idle, kernel, user uint64, err error) {
	var i, k, u syscall.Filetime
	r, _, e := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if r == 0 {
		return 0, 0, 0, e
	}
	ft := func(f syscall.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
	return ft(i), ft(k), ft(u), nil
}

func (c CPULoad) Read(ctx context.Context) Reading {
	sample := c.Sample
	if sample <= 0 {
		sample = time.Second
	}
	i0, k0, u0, err := systemTimes()
	if err != nil {
		return Fail(c.Name(), err)
	}
	select {
	case <-ctx.Done():
		return Fail(c.Name(), ctx.Err())
	case <-time.After(sample):
	}
	i1, k1, u1, err := systemTimes()
	if err != nil {
		return Fail(c.Name(), err)
	}
	return ok(c.Name(), CPULoadPayload{BusyPct: busyPct(i1-i0, (k1-k0)+(u1-u0)), SampleMs: int(sample.Milliseconds())}, "info", false)
}

// busyPct: kernel time INCLUDES idle time, so total is kernel+user and busy
// is total minus idle.
func busyPct(idle, total uint64) float64 {
	if total == 0 || idle > total {
		return 0
	}
	return math.Round(float64(total-idle)/float64(total)*1000) / 10
}
