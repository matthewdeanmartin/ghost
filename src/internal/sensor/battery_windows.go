package sensor

import (
	"context"
	"unsafe"
)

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
