//go:build !windows

package sensor

import (
	"context"
	"errors"
)

// A Linux installation reads these through House.Machine.

func (b BatteryHealth) Read(context.Context) Reading {
	return Fail(b.Name(), errors.New("not measured on this computer"))
}
func (h HardwareErrors) Read(context.Context) Reading {
	return Fail(h.Name(), errors.New("not measured on this computer"))
}
func nvmeHealth(string) (NVMeHealth, bool) { return NVMeHealth{}, false }

func (s ServiceList) Read(context.Context) Reading {
	return Fail(s.Name(), errors.New("not measured on this computer"))
}
