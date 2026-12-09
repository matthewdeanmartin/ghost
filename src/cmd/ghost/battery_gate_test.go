package main

import (
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func TestBatteryGate(t *testing.T) {
	cases := []struct {
		name  string
		p     sensor.BatteryPayload
		floor int
		run   bool
	}{
		// The operator's policy: run on battery, but only above 40%.
		{"on battery above the floor",
			sensor.BatteryPayload{HasBattery: true, OnAC: false, PercentLeft: 70}, 40, true},
		{"on battery below the floor",
			sensor.BatteryPayload{HasBattery: true, OnAC: false, PercentLeft: 12}, 40, false},
		{"exactly at the floor runs -- the floor is a minimum, not an exclusion",
			sensor.BatteryPayload{HasBattery: true, OnAC: false, PercentLeft: 40}, 40, true},

		// Plugged in: charge is irrelevant, even at 2%, because it is rising.
		{"on AC at low charge still runs",
			sensor.BatteryPayload{HasBattery: true, OnAC: true, PercentLeft: 2}, 40, true},

		// A desktop must not be gated by a battery it does not have.
		{"no battery at all",
			sensor.BatteryPayload{HasBattery: false}, 40, true},

		// floor 0 disables the policy entirely.
		{"floor of zero disables the check",
			sensor.BatteryPayload{HasBattery: true, OnAC: false, PercentLeft: 1}, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, why := shouldRunOnBattery(c.p, c.floor)
			if got != c.run {
				t.Errorf("run=%v want %v (why=%q)", got, c.run, why)
			}
			if !got && why == "" {
				t.Error("declined without saying why; the operator must be able to tell this from a crash")
			}
		})
	}
}
