package sensor

func init() { Register(Thermal{}) }

// ThermalPayload reports a THROTTLING PROXY, not a temperature.
//
// Actual CPU temperature on Windows comes from MSAcpi_ThermalZoneTemperature,
// which REQUIRES ELEVATION and therefore will always fail for this ghost
// (CONTRIBUTING.md safety rule #2). Rather than pretend, this sensor measures what it
// can see unelevated: current clock against maximum clock. The bench observed
// 1,706 of 2,208 MHz during a long generation run, which is exactly the signal
// worth catching -- sustained throttling means heat.
type ThermalPayload struct {
	CurrentMHz        uint32  `json:"current_mhz"`
	MaxMHz            uint32  `json:"max_mhz"`
	ClockRatioPct     float64 `json:"clock_ratio_pct"`
	TempAvailable     bool    `json:"temperature_available"`
	TempUnavailReason string  `json:"temperature_unavailable_reason,omitempty"`
}

type Thermal struct{}

func (Thermal) Name() string { return "thermal" }
func (Thermal) Tier() Tier   { return Tier1 }

func (p ThermalPayload) Classify() (string, bool) {
	return "info", false
}
