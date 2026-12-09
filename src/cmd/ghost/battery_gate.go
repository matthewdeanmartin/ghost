package main

import (
	"context"
	"fmt"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// batteryGate decides whether to observe while unplugged.
//
// The operator's policy: run on battery, but only above 40%. Task Scheduler
// can only express "never on battery", which is too blunt -- the operator
// travels, and a ghost that goes blind for an unplugged trip loses exactly the
// history its disk-growth sensor needs. So the task permits battery runs and
// this makes the call.
//
// THREE THINGS THIS DELIBERATELY DOES NOT DO:
//
//   - It does not consult the model. This is arithmetic and a threshold, which
//     is Go's job everywhere else in this program and is no different here.
//   - It does not fail the run. Declining to observe on low battery is a
//     correct decision, not an error, so it exits 0. A scheduler that saw
//     failures here would start reporting a broken task every time the laptop
//     was unplugged.
//   - It does not run if the battery cannot be read. A machine whose charge is
//     unknown is treated as fine to run: refusing on a missing MEASUREMENT
//     would mean a desktop, or any box with a flaky battery sensor, silently
//     never observed. Compare the void-vs-wrong distinction: absent data is
//     not bad news.
func batteryGate(ctx context.Context, cfg *config.Config) (ok bool, why string) {
	floor := cfg.Schedule.MinBatteryPct
	if floor <= 0 {
		return true, "" // check disabled
	}
	r := sensor.Battery{}.Read(ctx)
	if !r.OK {
		return true, "" // unknown charge is not bad news
	}
	// Payload is already a typed value, as judge.go's type switch shows; a
	// failed assertion means the sensor changed shape, which is a reason to
	// run and let the normal path report it, not to skip silently.
	p, ok2 := r.Payload.(sensor.BatteryPayload)
	if !ok2 {
		return true, ""
	}
	return shouldRunOnBattery(p, floor)
}

// shouldRunOnBattery is the decision, split out so it can be tested without
// unplugging the laptop. The live path only supplies the reading.
func shouldRunOnBattery(p sensor.BatteryPayload, floor int) (bool, string) {
	if floor <= 0 {
		return true, ""
	}
	if !p.HasBattery || p.OnAC {
		return true, "" // plugged in, or nothing to worry about
	}
	if p.PercentLeft < floor {
		return false, fmt.Sprintf(
			"on battery at %d%%, below the %d%% floor; skipping this observation",
			p.PercentLeft, floor)
	}
	return true, ""
}
