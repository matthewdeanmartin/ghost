//go:build !windows

package sensor

import (
	"context"
	"errors"
	"github.com/matthewdeanmartin/ghost/internal/gpureview"
)

// Portable fixture decoding must never make a missing live probe look healthy.
var errWindowsProbe = errors.New("live provider requires Windows")

func processNames() ([]string, error)              { return nil, errWindowsProbe }
func fixedDrives() ([]string, error)               { return nil, errWindowsProbe }
func VolumeSpace(string) (uint64, uint64, error)   { return 0, 0, errWindowsProbe }
func diskFreeSpace(string) (uint64, uint64, error) { return 0, 0, errWindowsProbe }
func (s Uptime) Read(context.Context) Reading      { return Fail(s.Name(), errWindowsProbe) }
func (s Thermal) Read(context.Context) Reading     { return Fail(s.Name(), errWindowsProbe) }
func (s Memory) Read(context.Context) Reading      { return Fail(s.Name(), errWindowsProbe) }
func (s Battery) Read(context.Context) Reading     { return Fail(s.Name(), errWindowsProbe) }
func (s CPULoad) Read(context.Context) Reading     { return Fail(s.Name(), errWindowsProbe) }
func (s ModelGPU) Read(context.Context) Reading    { return Fail(s.Name(), errWindowsProbe) }
func (s Startup) Read(context.Context) Reading     { return Fail(s.Name(), errWindowsProbe) }
func ObserveGPU(context.Context, string, func(context.Context) (bool, error)) gpureview.Window {
	return gpureview.Window{}
}
