package sensor

import "unsafe"

// ServerMemory reports physical and endpoint process memory in MiB.
// An empty endpoint queries only the host. Never enumerate unrelated processes.
func ServerMemory(base string) (total, available, resident, peak int) {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	if ok, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st))); ok != 0 {
		total, available = int(st.TotalPhys>>20), int(st.AvailPhys>>20)
	}
	if base == "" {
		return
	}
	pid := endpointPID(base)
	if pid == 0 {
		return
	}
	h, err := openProcessQuery(pid)
	if err != nil {
		return
	}
	defer closeHandle(h)
	var pm processMemoryCounters
	pm.cb = uint32(unsafe.Sizeof(pm))
	if ok, _, _ := procGetProcMemInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&pm)), uintptr(pm.cb)); ok != 0 {
		resident, peak = int(pm.WorkingSetSize>>20), int(pm.PeakWorkingSetSize>>20)
	}
	return
}
