package sensor

import (
	"math"
	"time"
)

func init() { Register(CPULoad{}) }

// CPULoadPayload is how busy the processor was over a short sample (S18).
//
// A perception with no opinion: it is never interesting on its own. It exists
// so the rules can read the clock ratio in context. A slow clock on an idle
// machine is power saving; a slow clock on a busy one is the machine holding
// itself back, which is the throttling the thermal sensor is a proxy for.
type CPULoadPayload struct {
	BusyPct  float64 `json:"busy_pct"`
	SampleMs int     `json:"sample_ms"`
}

type CPULoad struct {
	// Sample is how long to watch; zero means one second.
	Sample time.Duration
}

func (CPULoad) Name() string { return "cpu_load" }
func (CPULoad) Tier() Tier   { return Tier1 }

func busyPct(idle, total uint64) float64 {
	if total == 0 || idle > total {
		return 0
	}
	return math.Round(float64(total-idle)/float64(total)*1000) / 10
}
