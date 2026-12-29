package web

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Historical payloads can be read without installing their live OS probes.
// The detail table and history use the same units and omit missing values.
var observationRules = map[string]string{
	"linux_cpu":     "Processor activity during a short sample. Busy cores alone do not trigger a warning.",
	"linux_memory":  "Two samples below 10% available memory with paging trigger a warning.",
	"linux_disk":    "Check space writable by this account and report exhausted inodes.",
	"linux_thermal": "Record identified temperatures at each observation. A single hot sample does not trigger a warning.",
}

// houseRules explain the readings of a full Linux installation.
var houseRules = map[string]string{
	"linux_services": "A failed systemd service is a warning, for the system and for the ghost's own user.",
	"linux_log":      "Storage errors from the kernel are critical. Low voltage and running out of memory are warnings. Everything else waits for the ghost's round.",
	"linux_logins":   "A login from outside the house is critical. Twenty refused tries in a day is a warning.",
	"linux_home":     "A device never seen before is noted once. Full hardware addresses stay in the state folder.",
	"linux_watch":    "The site asks each address every 20 minutes, and checks a miss again a minute later. An outage of five minutes or more is a warning, told once after it ends. So is a certificate with under 21 days left.",
	"linux_updates":  "Waiting security fixes are noted. Nothing is installed.",
}

func observationValues(name string, raw []byte, emit func(string, string, float64)) {
	switch name {
	case "linux_cpu":
		var p struct{ BusyPercent *float64 }
		if json.Unmarshal(raw, &p) == nil && p.BusyPercent != nil {
			emit("Processor busy", "%", *p.BusyPercent)
		}
	case "linux_memory":
		var p struct{ AvailableKiB *float64 }
		if json.Unmarshal(raw, &p) == nil && p.AvailableKiB != nil {
			emit("Available memory", "GiB", *p.AvailableKiB/(1<<20))
		}
	case "linux_disk":
		var volumes []struct {
			Role           string
			AvailableBytes *float64
		}
		if json.Unmarshal(raw, &volumes) == nil {
			for _, v := range volumes {
				if v.Role != "" && v.AvailableBytes != nil {
					emit(v.Role+" free", "GiB", *v.AvailableBytes/(1<<30))
				}
			}
		}
	case "linux_thermal":
		var readings map[string]*float64
		if json.Unmarshal(raw, &readings) == nil {
			for label, v := range readings {
				if label != "" && v != nil {
					emit(label, "°C", *v)
				}
			}
		}
	}
}

func observationSummary(name string, raw []byte) string {
	var parts []string
	observationValues(name, raw, func(label, unit string, v float64) {
		parts = append(parts, fmt.Sprintf("%s %.1f %s", label, v, unit))
	})
	sort.Strings(parts)
	return strings.Join(parts, " · ")
}
