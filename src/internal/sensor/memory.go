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
	// CommitMB is the process's private committed memory: what it holds
	// against the system commit limit. It is the number that matters for
	// exhaustion, and it can dwarf the working set. On 2026-12-09 OpenConsole
	// had a 2.2 GB working set and 70 GB committed.
	CommitMB float64 `json:"commit_mb"`
}

type MemoryPayload struct {
	TotalGB     float64 `json:"total_gb"`
	AvailableGB float64 `json:"available_gb"`
	UsedPct     float64 `json:"used_pct"` // computed here, never by the model
	CommitGB    float64 `json:"commit_gb"`
	CommitTotal float64 `json:"commit_limit_gb"`
	CommitPct   float64 `json:"commit_pct"` // computed here, never by the model
	// TopProcesses is capped at 5. The prompt budget is 2048 tokens and the
	// model fails a brevity probe at 60 output tokens -- a 300-process dump
	// cannot produce a readable letter.
	TopProcesses []ProcMem `json:"top_processes"`
}

const CommitWarnPct = 90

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
	if st.TotalPageFile > 0 {
		used := st.TotalPageFile - st.AvailPageFile
		p.CommitPct = math.Round(float64(used)/float64(st.TotalPageFile)*1000) / 10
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
			CommitMB:  math.Round(float64(pmc.PagefileUsage)/(1024*1024)*10) / 10,
		})
	}
	// Ranked by COMMIT, not working set. Ranked by working set, the process
	// that took the machine down on 2026-12-09 sat at the top of the list
	// looking like a 2 GB process while holding 70 GB.
	sort.Slice(out, func(i, j int) bool { return out[i].CommitMB > out[j].CommitMB })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// Classify is the Go-side severity floor. See disk.go for why thresholds live
// in Go and not in the prompt.
//
// COMMIT IS JUDGED, NOT ONLY PHYSICAL RAM. Added after 2026-12-09, when the
// ghost recorded commit at 67.9 of 71.1 GB (95%) at 08:41 and 69.8 of 71.1 GB
// (98%) at 09:00, filed both readings as quiet because RAM was 58% and 66%
// used, and the machine died of commit exhaustion at 09:06. Physical RAM can
// look comfortable while the commit limit is gone: when it is, nothing can
// allocate, new processes fail to start, and the graphics stack goes with
// them.
func (p MemoryPayload) Classify() (string, bool) {
	switch {
	case p.UsedPct >= 95, p.CommitPct >= 97:
		return "critical", true
	case p.UsedPct >= 85, p.CommitPct >= CommitWarnPct:
		return "warning", true
	}
	return "info", false
}
