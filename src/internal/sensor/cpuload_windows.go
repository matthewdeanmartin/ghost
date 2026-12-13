package sensor

import (
	"context"
	"syscall"
	"time"
	"unsafe"
)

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
