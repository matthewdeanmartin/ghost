package sensor

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
)

func init() { Register(Smart{}) }

// Smart is what the drives say about their own health. Reading SMART itself
// needs an administrator, but both systems pass on a verdict to anybody:
// Windows in Get-PhysicalDisk, Linux through udisks. An NVMe drive on Windows
// also hands over its whole health log (nvme.go).
type Smart struct{}

type SmartPayload struct {
	Available bool         `json:"available"`
	Reason    string       `json:"reason,omitempty"`
	Drives    []SmartDrive `json:"drives,omitempty"`
}

type SmartDrive struct {
	Model      string `json:"model"`
	Assessment string `json:"assessment"`
	// NVMe is the drive's own account, when it gives one.
	NVMe *NVMeHealth `json:"nvme,omitempty"`
}

func (Smart) Name() string { return "smart" }
func (Smart) Tier() Tier   { return Tier2 }

// noVerdict is a drive that does not report. A memory card never does.
const noVerdict = "reports nothing about its health"

// Read says why when it has nothing, because a silent reading would pass for
// healthy drives.
func (s Smart) Read(ctx context.Context) Reading {
	var drives []SmartDrive
	var out string
	var err error
	if runtime.GOOS == "windows" {
		const script = `Get-PhysicalDisk | Where-Object BusType -ne 'File Backed Virtual' | Select-Object DeviceId,FriendlyName,HealthStatus | ConvertTo-Json -Compress`
		out, err = runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", script)
		if err == nil {
			drives, err = windowsDrives(out, nvmeHealth)
		}
	} else {
		out, err = runLiteral(ctx, "udisksctl", "dump")
		drives = udisksDrives(out)
	}
	p := SmartPayload{Drives: drives}
	for _, d := range drives {
		p.Available = p.Available || d.Assessment != noVerdict
	}
	switch {
	case err != nil:
		p.Reason = "drive health could not be read: " + err.Error()
	case !p.Available:
		p.Reason = "no drive here reports its health"
	}
	sev, interesting := p.Classify()
	return ok(s.Name(), p, sev, interesting)
}

func (p SmartPayload) Classify() (string, bool) {
	sev := "info"
	for _, d := range p.Drives {
		a := strings.ToLower(d.Assessment)
		switch {
		case strings.Contains(a, "fail"), strings.Contains(a, "unhealthy"):
			return "critical", true
		case strings.Contains(a, "warning"):
			sev = "warning"
		}
	}
	return sev, sev != "info"
}

// log fetches the health log of one disk number.
func windowsDrives(out string, log func(disk string) (NVMeHealth, bool)) ([]SmartDrive, error) {
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, nil
	}
	if strings.HasPrefix(out, "{") {
		out = "[" + out + "]" // a single drive serialises unwrapped
	}
	var rows []struct{ DeviceID, FriendlyName, HealthStatus string }
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		return nil, err
	}
	var list []SmartDrive
	for _, r := range rows {
		d := SmartDrive{Model: strings.TrimSpace(r.FriendlyName), Assessment: r.HealthStatus}
		if d.Assessment == "" || d.Assessment == "Unknown" {
			d.Assessment = noVerdict
		}
		if h, ok := log(r.DeviceID); ok {
			d.NVMe = &h
			if d.Assessment == noVerdict {
				d.Assessment = h.say()
			} else {
				d.Assessment += ". " + h.say()
			}
		}
		list = append(list, d)
	}
	return list, nil
}

// udisksDrives reads the drive objects of "udisksctl dump".
func udisksDrives(out string) []SmartDrive {
	var list []SmartDrive
	var said map[string]string
	finish := func() {
		if said == nil {
			return
		}
		d := SmartDrive{Model: said["Model"], Assessment: noVerdict}
		if d.Model == "" {
			d.Model = "unnamed drive"
		}
		updated, asked := said["SmartUpdated"]
		switch {
		case !asked: // no SMART on this kind of drive
		case said["SmartFailing"] == "true":
			d.Assessment = "SMART predicts a failure"
		case said["SmartCriticalWarning"] != "":
			d.Assessment = "SMART critical warning: " + said["SmartCriticalWarning"]
		case updated != "0" && updated != "":
			d.Assessment = "SMART passed"
		}
		list = append(list, d)
		said = nil
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "/") {
			finish()
			if strings.HasPrefix(line, "/org/freedesktop/UDisks2/drives/") {
				said = map[string]string{}
			}
		} else if key, value, ok := strings.Cut(strings.TrimSpace(line), ":"); ok && said != nil {
			said[key] = strings.TrimSpace(value)
		}
	}
	finish()
	return list
}
