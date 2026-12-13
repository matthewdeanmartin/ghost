package sensor

import (
	"context"
	"fmt"
	"math"
	"unsafe"
)

type processorPowerInformation struct {
	Number           uint32
	MaxMhz           uint32
	CurrentMhz       uint32
	MhzLimit         uint32
	MaxIdleState     uint32
	CurrentIdleState uint32
}

var (
	powrprof                   = newLazyDLL("powrprof.dll")
	procCallNtPowerInformation = powrprof.NewProc("CallNtPowerInformation")
)

const processorInformation = 11

func (th Thermal) Read(ctx context.Context) Reading {
	n := numCPU()
	buf := make([]processorPowerInformation, n)
	size := uint32(unsafe.Sizeof(processorPowerInformation{})) * uint32(n)
	r, _, _ := procCallNtPowerInformation.Call(
		uintptr(processorInformation), 0, 0,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(size))
	if r != 0 { // STATUS_SUCCESS is 0
		return Fail(th.Name(), fmt.Errorf("CallNtPowerInformation returned 0x%x", r))
	}
	var cur, max uint32
	for _, c := range buf {
		if c.CurrentMhz > cur {
			cur = c.CurrentMhz
		}
		if c.MaxMhz > max {
			max = c.MaxMhz
		}
	}
	p := ThermalPayload{
		CurrentMHz: cur, MaxMHz: max,
		TempAvailable: false,
		TempUnavailReason: "MSAcpi_ThermalZoneTemperature requires elevation; " +
			"the ghost never elevates. Clock ratio is used as a throttling proxy.",
	}
	if max > 0 {
		p.ClockRatioPct = math.Round(float64(cur)/float64(max)*1000) / 10
	}
	sev, interesting := p.Classify()
	return ok(th.Name(), p, sev, interesting)
}

var procGetActiveProcessorCount = kernel32.NewProc("GetActiveProcessorCount")

func numCPU() int {
	n, _, _ := procGetActiveProcessorCount.Call(0xFFFF) // ALL_PROCESSOR_GROUPS
	if n < 1 {
		return 1
	}
	return int(n)
}

// Classify. A single low reading is meaningless -- an idle CPU clocks down on
// purpose, and reporting that as a fault would be a false alarm every six
// hours. Only a HIGH ratio is informative here, and only as context.
