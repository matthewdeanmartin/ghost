package sensor

func init() { Register(Uptime{}) }

type UptimePayload struct {
	OS            string  `json:"os,omitempty"`
	UptimeHours   float64 `json:"uptime_hours"`
	BootTime      string  `json:"boot_time"`
	PendingReboot bool    `json:"pending_reboot"`
	// RebootReasons names which signal fired, so the letter can say WHY a
	// reboot is pending rather than just asserting it.
	RebootReasons []string `json:"reboot_reasons,omitempty"`
}

type Uptime struct{}

func (Uptime) Name() string { return "uptime" }
func (Uptime) Tier() Tier   { return Tier0 }

func (p UptimePayload) Classify() (string, bool) {
	return "info", false
}
