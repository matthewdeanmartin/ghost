package sensor

import (
	"context"
	"golang.org/x/sys/windows/registry"
	"math"
	"time"
)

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

// The last boot doesn't date the pending restart. Keep both as observations
// for the operator's next maintenance window.
