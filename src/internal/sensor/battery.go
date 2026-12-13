package sensor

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

func (p BatteryPayload) Classify() (string, bool) {
	if !p.HasBattery {
		return "info", false
	}
	if !p.OnAC && p.PercentLeft >= 0 && p.PercentLeft <= BatteryWarnPct {
		return "warning", true
	}
	return "info", false
}
