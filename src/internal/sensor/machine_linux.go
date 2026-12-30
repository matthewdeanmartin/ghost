package sensor

import (
	"context"
	"path/filepath"
	"strconv"
)

// Machine is what the agent at the hub is told about a Linux computer, beside
// the readings every observation takes.
func (h House) Machine() []Sensor {
	return []Sensor{
		houseSensor{"uptime", Tier0, func(context.Context) Reading { return h.uptime() }},
		Smart{},
		houseSensor{BatteryHealth{}.Name(), Tier2, func(context.Context) Reading {
			return ok(BatteryHealth{}.Name(), linuxBattery("/sys/class/power_supply"), "info", false)
		}},
		houseSensor{ServiceList{}.Name(), Tier1, h.serviceList},
	}
}

// linuxBattery adds up the batteries. The kernel gives energy or charge, and
// the share is the same either way.
func linuxBattery(dir string) BatteryHealthPayload {
	number := func(paths ...string) float64 {
		for _, p := range paths {
			if n, err := strconv.ParseFloat(readSmall(p), 64); err == nil {
				return n
			}
		}
		return 0
	}
	list, _ := filepath.Glob(filepath.Join(dir, "BAT*"))
	if len(list) == 0 {
		return BatteryHealthPayload{}
	}
	var full, design, cycles float64
	for _, b := range list {
		full += number(filepath.Join(b, "energy_full"), filepath.Join(b, "charge_full"))
		design += number(filepath.Join(b, "energy_full_design"), filepath.Join(b, "charge_full_design"))
		cycles = max(cycles, number(filepath.Join(b, "cycle_count")))
	}
	return batteryHealth(full, design, int(cycles))
}

func (h House) serviceList(ctx context.Context) Reading {
	name := ServiceList{}.Name()
	p := ServiceListPayload{Services: []ServiceInfo{}}
	// Without ss the ports are missing and the services are still worth having.
	sockets, _ := runLiteral(ctx, "ss", "-Hltnp")
	p.Services = append(p.Services, listening(socketTable(sockets))...)
	units, err := runLiteral(ctx, "systemctl", "list-units", "--type=service", "--all", "--output=json")
	if err != nil {
		return Fail(name, err)
	}
	files, err := runLiteral(ctx, "systemctl", "list-unit-files", "--type=service", "--output=json")
	if err != nil {
		return Fail(name, err)
	}
	list, idle, err := systemdServices("service", units, files)
	if err != nil {
		return Fail(name, err)
	}
	p.Services, p.Idle = append(p.Services, list...), idle
	// An account with no manager of its own has no services either.
	units, err = runLiteral(ctx, "systemctl", "--user", "list-units", "--type=service", "--all", "--output=json")
	if err == nil {
		files, err = runLiteral(ctx, "systemctl", "--user", "list-unit-files", "--type=service", "--output=json")
	}
	if err == nil {
		if list, idle, err = systemdServices("user service", units, files); err == nil {
			p.Services, p.Idle = append(p.Services, list...), p.Idle+idle
		}
	}
	return ok(name, p, "info", false)
}
