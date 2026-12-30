package sensor

import (
	"encoding/json"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// WHAT THIS COMPUTER IS FOR SOMEBODY WHO CAN'T SEE IT. The agent at the hub asks
// what runs here and whether the hardware is worn. None of it is a warning.

// ---- battery wear

type BatteryHealth struct{}

func (BatteryHealth) Name() string { return "battery_health" }
func (BatteryHealth) Tier() Tier   { return Tier2 }

type BatteryHealthPayload struct {
	HasBattery bool `json:"has_battery"`
	// HealthPct is what a full charge holds now, as a share of what it held new.
	// 0 when the battery does not say.
	HealthPct int `json:"health_pct,omitempty"`
	Cycles    int `json:"cycles,omitempty"`
}

func batteryHealth(full, design float64, cycles int) BatteryHealthPayload {
	p := BatteryHealthPayload{HasBattery: true, Cycles: max(0, cycles)}
	if full > 0 && design > 0 {
		p.HealthPct = int(100*full/design + 0.5)
	}
	if p.HealthPct > 130 { // the two figures are not in the same unit
		p.HealthPct = 0
	}
	return p
}

// ---- hardware errors

type HardwareErrors struct{}

func (HardwareErrors) Name() string { return "hardware_errors" }
func (HardwareErrors) Tier() Tier   { return Tier2 }

// HardwareErrorsPayload counts events from Windows' hardware error log. Since is
// 30 days ago, or the oldest event kept if that is later.
type HardwareErrorsPayload struct {
	Since  string `json:"since"`
	Events int    `json:"events"`
}

// ---- services

type ServiceList struct{}

func (ServiceList) Name() string { return "service_list" }
func (ServiceList) Tier() Tier   { return Tier1 }

type ServiceInfo struct {
	Name  string   `json:"name"`
	Kind  string   `json:"kind"`
	State string   `json:"state"`
	Ports []string `json:"ports,omitempty"`
}

type ServiceListPayload struct {
	Services []ServiceInfo `json:"services"`
	// Idle are installed, stopped, and not set to start.
	Idle int `json:"idle"`
}

const (
	svcRunning = "running"
	svcFailed  = "failed"
	svcWaiting = "set to start, not running"
)

// Listener is one TCP port that a program accepts connections on.
type Listener struct {
	Name, Addr string
	Port       int
}

// portsOf words each port once. "network" means the program accepts connections
// from outside this computer. A firewall may still refuse them, and only the
// router knows whether the internet can reach it.
func portsOf(list []Listener) []string {
	open := map[int]bool{}
	for _, l := range list {
		addr, _, _ := strings.Cut(strings.Trim(l.Addr, "[]"), "%")
		a, err := netip.ParseAddr(addr)
		open[l.Port] = open[l.Port] || err != nil || !a.Unmap().IsLoopback()
	}
	var ports []int
	for p := range open {
		ports = append(ports, p)
	}
	slices.Sort(ports)
	var out []string
	for _, p := range ports {
		where := "this computer only"
		if open[p] {
			where = "network"
		}
		out = append(out, strconv.Itoa(p)+" "+where)
	}
	return out
}

// Ports from here up are handed out for a moment and say nothing about a service.
const passingPorts = 49152

// listening is one entry for each program that has a port open.
func listening(list []Listener) []ServiceInfo {
	by := map[string][]Listener{}
	for _, l := range list {
		if l.Port <= 0 || l.Port >= passingPorts {
			continue
		}
		if l.Name == "" {
			l.Name = "a program of another account"
		}
		by[l.Name] = append(by[l.Name], l)
	}
	var out []ServiceInfo
	for _, name := range sortedKeys(by) {
		out = append(out, ServiceInfo{Name: name, Kind: "program", State: svcRunning, Ports: portsOf(by[name])})
	}
	return out
}

// dockerPorts reads the Ports column of "docker ps". A port that is not
// published reaches nobody outside its container.
func dockerPorts(s string) []Listener {
	var out []Listener
	for _, part := range strings.Split(s, ",") {
		host, _, published := strings.Cut(strings.TrimSpace(part), "->")
		i := strings.LastIndex(host, ":")
		if !published || i < 0 {
			continue
		}
		from, to, _ := strings.Cut(host[i+1:], "-")
		first, err := strconv.Atoi(from)
		if err != nil {
			continue
		}
		last, err := strconv.Atoi(to)
		if err != nil {
			last = first
		}
		for p := first; p <= min(last, first+20); p++ {
			out = append(out, Listener{Addr: host[:i], Port: p})
		}
	}
	return out
}

// windowsServices reads the script in machine_windows.go.
func windowsServices(out string) (ServiceListPayload, error) {
	var raw struct {
		Services []struct{ DisplayName, State, StartMode string }
		Ports    []Listener
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return ServiceListPayload{}, err
	}
	p := ServiceListPayload{Services: listening(raw.Ports)}
	seen := map[string]bool{}
	for _, s := range raw.Services {
		if s.State == "Running" || s.StartMode == "Auto" { // two can share a name
			if seen[s.DisplayName+s.State] {
				continue
			}
			seen[s.DisplayName+s.State] = true
		}
		switch {
		case s.State == "Running":
			p.Services = append(p.Services, ServiceInfo{Name: s.DisplayName, Kind: "service", State: svcRunning})
		case s.StartMode == "Auto":
			p.Services = append(p.Services, ServiceInfo{Name: s.DisplayName, Kind: "service", State: svcWaiting})
		default:
			p.Idle++
		}
	}
	return p, nil
}

// systemdServices puts together what systemd has loaded and what is enabled.
func systemdServices(kind, units, files string) (list []ServiceInfo, idle int, err error) {
	var loaded []struct{ Unit, Active, Sub string }
	var installed []struct {
		File  string `json:"unit_file"`
		State string `json:"state"`
	}
	if err = json.Unmarshal([]byte(units), &loaded); err != nil {
		return
	}
	if err = json.Unmarshal([]byte(files), &installed); err != nil {
		return
	}
	add := func(unit, state string) {
		for _, own := range []string{"systemd-", "user@", "user-runtime-dir@", "getty@", "dbus"} {
			if strings.HasPrefix(unit, own) && state != svcFailed {
				return // the system's own, on every Linux computer
			}
		}
		list = append(list, ServiceInfo{Name: strings.TrimSuffix(unit, ".service"), Kind: kind, State: state})
	}
	// A unit that did its work and ended is neither broken nor idle.
	settled := map[string]bool{}
	for _, u := range loaded {
		switch {
		case u.Active == "failed":
			add(u.Unit, svcFailed)
		case u.Sub == "running":
			add(u.Unit, svcRunning)
		case u.Active == "activating":
			add(u.Unit, "starting ("+u.Sub+")")
		case u.Active != "active":
			continue
		}
		settled[u.Unit] = true
	}
	for _, f := range installed {
		switch {
		case settled[f.File], strings.Contains(f.File, "@."):
		case f.State == "enabled":
			add(f.File, svcWaiting)
		case f.State == "disabled":
			idle++
		}
	}
	return
}

// socketTable reads "ss -Hltnp". It names only this account's programs.
func socketTable(out string) []Listener {
	var list []Listener
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 5 {
			continue
		}
		i := strings.LastIndex(f[3], ":")
		if i < 0 {
			continue
		}
		port, err := strconv.Atoi(f[3][i+1:])
		if err != nil {
			continue
		}
		l := Listener{Addr: f[3][:i], Port: port}
		if _, after, ok := strings.Cut(line, `users:(("`); ok {
			l.Name, _, _ = strings.Cut(after, `"`)
		}
		list = append(list, l)
	}
	return list
}

func osName(release string) string {
	for _, line := range strings.Split(release, "\n") {
		if v, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return "Linux"
}
