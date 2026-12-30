package sensor

import (
	"encoding/json"
	"github.com/matthewdeanmartin/ghost/internal/inventory"
)

// revivePayload decodes a recorded payload into its concrete type and re-runs
// that type's Classify.
//
// This switch is the one place a new sensor must be added for replay to work.
// A sensor missing from here still replays -- as a generic reading with no
// severity -- which is why the default case does not error: a fixture that
// exercises thirteen sensors should not be useless because the fourteenth is
// new. The `ok=false` case for an unknown TYPE would be a lie; no verdict is
// the truth.
func revivePayload(name string, raw []byte, s Sensor) (Reading, error) {
	switch s.(type) {
	case Calibre:
		var p CalibrePayload
		err := json.Unmarshal(raw, &p)
		return ok(name, p, "info", false), err
	case Immich:
		var p ImmichPayload
		err := json.Unmarshal(raw, &p)
		return ok(name, p, "info", false), err
	case ImmichRelease:
		var p ImmichReleasePayload
		err := json.Unmarshal(raw, &p)
		return ok(name, p, "info", false), err
	case Disk:
		var p DiskPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		d := s.(Disk)
		sev, below := p.Classify(d.warn(), d.crit())
		return ok(name, p, sev, len(below) > 0), nil
	case ModelGPU:
		var p ModelGPUPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Memory:
		var p MemoryPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Uptime:
		var p UptimePayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Battery:
		var p BatteryPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Thermal:
		var p ThermalPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case CPULoad:
		var p CPULoadPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		return ok(name, p, "info", false), nil
	case DiskUsage:
		// A perception, never judged: replayed for its record, not a verdict.
		var p DiskUsagePayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		return ok(name, p, "info", false), nil
	case DiskGrowth:
		var p DiskGrowthPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify(s.(DiskGrowth).horizon())
		return ok(name, p, sev, in), nil
	case DockerCPU:
		var p DockerCPUPayload
		err := json.Unmarshal(raw, &p)
		return ok(name, p, "info", p.interesting()), err
	case DockerState:
		var p DockerStatePayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case DockerDisk:
		var p DockerDiskPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Firewall:
		var p FirewallPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Defender:
		var p DefenderPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case WingetOutdated:
		var p WingetPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Smart:
		var p SmartPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case BatteryHealth:
		var p BatteryHealthPayload
		err := json.Unmarshal(raw, &p)
		return ok(name, p, "info", false), err
	case HardwareErrors:
		var p HardwareErrorsPayload
		err := json.Unmarshal(raw, &p)
		return ok(name, p, "info", false), err
	case ServiceList:
		var p ServiceListPayload
		err := json.Unmarshal(raw, &p)
		return ok(name, p, "info", false), err
	case NetworkProfiles:
		var p NetworkPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Startup:
		var p StartupPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case Appx:
		var p AppxPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		sev, in := p.Classify()
		return ok(name, p, sev, in), nil
	case UpdatesPending:
		var p UpdatesPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return Reading{}, err
		}
		return ok(name, p, "info", p.Count > 0), nil
	case ComposeInventory:
		var p inventory.Snapshot
		err := json.Unmarshal(raw, &p)
		if p.Project != s.(ComposeInventory).Project {
			p.Unknown = "recorded project does not match sensor"
		}
		return ok(name, p, "info", false), err
	}
	// Unknown type: replay the raw payload with no verdict.
	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return Reading{}, err
	}
	return ok(name, generic, "info", false), nil
}
