//go:build windows

package sensor

import (
	"context"
	"unsafe"
)

func init() { Register(Battery{}) }

type BatteryPayload struct {
	HasBattery   bool   `json:"has_battery"`
	OnAC         bool   `json:"on_ac"`
	PercentLeft  int    `json:"percent_left"`
	Charging     bool   `json:"charging"`
	SecondsLeft  int    `json:"seconds_left,omitempty"`
	SaverEnabled bool   `json:"battery_saver_enabled"`
	Note         string `json:"note,omitempty"`
}

const BatteryWarnPct = 10

type Battery struct{}

func (Battery) Name() string { return "battery" }
func (Battery) Tier() Tier   { return Tier0 }

type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

var procGetSystemPowerStatus = kernel32.NewProc("GetSystemPowerStatus")

func (b Battery) Read(ctx context.Context) Reading {
	var st systemPowerStatus
	r, _, err := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&st)))
	if r == 0 {
		return Fail(b.Name(), err)
	}
	p := BatteryPayload{
		OnAC:         st.ACLineStatus == 1,
		HasBattery:   st.BatteryFlag != 128, // 128 = no system battery
		Charging:     st.BatteryFlag&8 != 0,
		SaverEnabled: st.SystemStatusFlag == 1,
	}
	if st.BatteryLifePercent <= 100 {
		p.PercentLeft = int(st.BatteryLifePercent)
	} else {
		p.PercentLeft = -1 // 255 means unknown; -1 is honest, 255 is a lie
	}
	if st.BatteryLifeTime != 0xFFFFFFFF {
		p.SecondsLeft = int(st.BatteryLifeTime)
	}
	// Cycle count is NOT exposed by this API and is frequently unavailable on
	// consumer hardware even via WMI. Saying so is better than reporting 0,
	// which reads as a brand-new battery.
	p.Note = "cycle count and design-capacity wear are not exposed by GetSystemPowerStatus"
	sev, interesting := p.Classify()
	return ok(b.Name(), p, sev, interesting)
}

func (p BatteryPayload) Classify() (string, bool) {
	if !p.HasBattery {
		return "info", false
	}
	if !p.OnAC && p.PercentLeft >= 0 && p.PercentLeft <= BatteryWarnPct {
		return "warning", true
	}
	return "info", false
}
