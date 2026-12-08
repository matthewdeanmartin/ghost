//go:build windows

package sensor

import (
	"context"
	"math"
	"sort"
	"unsafe"
)

func init() { Register(Memory{}) }

type ProcMem struct {
	Name      string  `json:"name"`
	PID       uint32  `json:"pid"`
	WorkingMB float64 `json:"working_mb"`
}

type MemoryPayload struct {
	TotalGB     float64 `json:"total_gb"`
	AvailableGB float64 `json:"available_gb"`
	UsedPct     float64 `json:"used_pct"` // computed here, never by the model
	CommitGB    float64 `json:"commit_gb"`
	CommitTotal float64 `json:"commit_limit_gb"`
	// TopProcesses is capped at 5. The prompt budget is 2048 tokens and the
	// model fails a brevity probe at 60 output tokens -- a 300-process dump
	// cannot produce a readable letter.
	TopProcesses []ProcMem `json:"top_processes"`
}

type Memory struct{}

func (Memory) Name() string { return "memory" }
func (Memory) Tier() Tier   { return Tier0 }

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")

func (m Memory) Read(ctx context.Context) Reading {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	r, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st)))
	if r == 0 {
		return Fail(m.Name(), err)
	}
	gb := func(b uint64) float64 {
		return math.Round(float64(b)/(1024*1024*1024)*10) / 10
	}
	p := MemoryPayload{
		TotalGB:     gb(st.TotalPhys),
		AvailableGB: gb(st.AvailPhys),
		UsedPct:     float64(st.MemoryLoad),
		CommitGB:    gb(st.TotalPageFile - st.AvailPageFile),
		CommitTotal: gb(st.TotalPageFile),
	}
	p.TopProcesses = topProcesses(5)
	sev, interesting := p.Classify()
	return ok(m.Name(), p, sev, interesting)
}

var (
	psapi               = newLazyDLL("psapi.dll")
	procEnumProcesses   = psapi.NewProc("EnumProcesses")
	procGetProcMemInfo  = psapi.NewProc("GetProcessMemoryInfo")
	procGetModuleBaseNm = psapi.NewProc("GetModuleBaseNameW")
)

type processMemoryCounters struct {
	cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

// topProcesses is best-effort by design. Most processes on a Windows box are
// not readable by an unelevated caller, and that is FINE: the ghost is
// unelevated by charter. A process we cannot open is skipped, not an error.
func topProcesses(n int) []ProcMem {
	pids := make([]uint32, 1024)
	var needed uint32
	r, _, _ := procEnumProcesses.Call(
		uintptr(unsafe.Pointer(&pids[0])),
		uintptr(len(pids)*4),
		uintptr(unsafe.Pointer(&needed)))
	if r == 0 {
		return nil
	}
	count := int(needed) / 4
	if count > len(pids) {
		count = len(pids)
	}
	var out []ProcMem
	for i := 0; i < count; i++ {
		pid := pids[i]
		if pid == 0 {
			continue
		}
		h, err := openProcessQuery(pid)
		if err != nil {
			continue // unelevated: expected for most PIDs
		}
		var pmc processMemoryCounters
		pmc.cb = uint32(unsafe.Sizeof(pmc))
		ok, _, _ := procGetProcMemInfo.Call(uintptr(h),
			uintptr(unsafe.Pointer(&pmc)), uintptr(pmc.cb))
		name := ""
		buf := make([]uint16, 260)
		if nr, _, _ := procGetModuleBaseNm.Call(uintptr(h), 0,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); nr > 0 {
			name = utf16ToString(buf[:nr])
		}
		closeHandle(h)
		if ok == 0 || name == "" {
			continue
		}
		out = append(out, ProcMem{
			Name: name, PID: pid,
			WorkingMB: math.Round(float64(pmc.WorkingSetSize)/(1024*1024)*10) / 10,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].WorkingMB > out[j].WorkingMB })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// Classify is the Go-side severity floor. See disk.go for why thresholds live
// in Go and not in the prompt.
func (p MemoryPayload) Classify() (string, bool) {
	switch {
	case p.UsedPct >= 95:
		return "critical", true
	case p.UsedPct >= 85:
		return "warning", true
	}
	return "info", false
}
