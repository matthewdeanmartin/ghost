package sensor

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

func (p MemoryPayload) Classify() (string, bool) {
	switch {
	case p.UsedPct >= 95, p.CommitPct >= 97:
		return "critical", true
	case p.UsedPct >= 85, p.CommitPct >= CommitWarnPct:
		return "warning", true
	}
	return "info", false
}
