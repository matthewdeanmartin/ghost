//go:build windows

package sensor

import (
	"context"
	"math"
	"time"

	"golang.org/x/sys/windows/registry"
)

func init() { Register(Uptime{}) }

type UptimePayload struct {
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

var procGetTickCount64 = kernel32.NewProc("GetTickCount64")

func (u Uptime) Read(ctx context.Context) Reading {
	ms, _, _ := procGetTickCount64.Call()
	up := time.Duration(ms) * time.Millisecond
	p := UptimePayload{
		UptimeHours: math.Round(up.Hours()*10) / 10,
		BootTime:    time.Now().Add(-up).Format(time.RFC3339),
	}
	p.RebootReasons = pendingRebootReasons()
	p.PendingReboot = len(p.RebootReasons) > 0
	sev, interesting := p.Classify()
	return ok(u.Name(), p, sev, interesting)
}

// pendingRebootReasons reads the documented registry signals. All reads are
// READ-ONLY and unelevated; a key we cannot open is simply not a signal.
func pendingRebootReasons() []string {
	var out []string
	check := func(root registry.Key, path, label string, valueName string) {
		k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
		if err != nil {
			return
		}
		defer k.Close()
		if valueName == "" {
			// Key existence is the signal.
			out = append(out, label)
			return
		}
		if _, _, err := k.GetStringsValue(valueName); err == nil {
			out = append(out, label)
			return
		}
		if _, _, err := k.GetStringValue(valueName); err == nil {
			out = append(out, label)
		}
	}
	check(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending`,
		"component servicing", "")
	check(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired`,
		"windows update", "")
	check(registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Control\Session Manager`,
		"pending file rename", "PendingFileRenameOperations")
	return out
}

// Classify: uptime alone is not a problem. A pending reboot that has been
// pending a long time is, because it means updates are not finishing.
func (p UptimePayload) Classify() (string, bool) {
	if p.PendingReboot && p.UptimeHours > 72 {
		return "warning", true
	}
	if p.PendingReboot {
		return "info", true
	}
	return "info", false
}
