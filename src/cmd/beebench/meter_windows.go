package main

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Only query the designated server. The counters span all its threads.
func openMeter(pid uint32) (meter, func(), error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return nil, nil, err
	}
	closeMeter := func() { windows.CloseHandle(h) }
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	cycles := kernel.NewProc("QueryProcessCycleTime")
	memory := kernel.NewProc("K32GetProcessMemoryInfo")
	var ram struct {
		Length, Load uint32
		Total        uint64
		Other        [6]uint64
	}
	ram.Length = uint32(unsafe.Sizeof(ram))
	if ok, _, err := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&ram))); ok == 0 {
		closeMeter()
		return nil, nil, err
	}
	return func() (serverCost, error) {
		var cost serverCost
		// PROCESS_MEMORY_COUNTERS, including unused SIZE_T fields.
		var mem struct {
			Size, Faults uint32
			Peak         uintptr
			Other        [7]uintptr
		}
		mem.Size = uint32(unsafe.Sizeof(mem))
		if ok, _, err := memory.Call(uintptr(h), uintptr(unsafe.Pointer(&mem)), uintptr(mem.Size)); ok == 0 {
			return cost, err
		}
		cost.PeakWorkingSetBytes = uint64(mem.Peak)
		if cost.PeakWorkingSetBytes > ram.Total/3 {
			return cost, errors.New("server peak working set exceeded one third of physical RAM")
		}
		if ok, _, err := cycles.Call(uintptr(h), uintptr(unsafe.Pointer(&cost.Cycles))); ok == 0 {
			return cost, err
		}
		return cost, nil
	}, closeMeter, nil
}
