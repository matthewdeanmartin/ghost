package sensor

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/watch"
)

// House is the Linux source for the whole waking. Every reading is unelevated
// and read-only. The one file it writes is its own census of devices.
type House struct {
	Host           LinuxHost
	WarnGB, CritGB float64
}

func (h House) Sensors() []Sensor {
	// One sample serves the four host readings, as it takes a quarter second.
	host := sync.OnceValue(func() map[string]any {
		out := map[string]any{}
		samples, err := h.Host.Sample(context.Background())
		if err != nil {
			return out
		}
		for _, s := range samples {
			if s.Value != nil {
				out[s.Name] = s.Value
			}
		}
		return out
	})
	of := func(name string, grade func(any) Graded) Sensor {
		return houseSensor{name, Tier0, func(context.Context) Reading {
			v := host()[name]
			if v == nil {
				return Fail(name, fmt.Errorf("not measured on this computer"))
			}
			return graded(name, grade(v))
		}}
	}
	run := func(name string, tier Tier, read func(context.Context) (Graded, error)) Sensor {
		return houseSensor{name, tier, func(ctx context.Context) Reading {
			g, err := read(ctx)
			if err != nil {
				return Fail(name, err)
			}
			return graded(name, g)
		}}
	}
	return []Sensor{
		of("linux_cpu", h.cpu), of("linux_memory", h.memory), of("linux_disk", h.disk), of("linux_thermal", h.heat),
		houseSensor{"uptime", Tier0, func(context.Context) Reading { return h.uptime() }},
		run("linux_services", Tier0, h.services), run("linux_log", Tier0, h.log), run("linux_logins", Tier0, h.logins),
		run("linux_home", Tier0, h.home), run("linux_watch", Tier0, h.watch), run("linux_updates", Tier2, h.updates),
	}
}

type houseSensor struct {
	name string
	tier Tier
	read func(context.Context) Reading
}

func (s houseSensor) Name() string                     { return s.name }
func (s houseSensor) Tier() Tier                       { return s.tier }
func (s houseSensor) Read(ctx context.Context) Reading { return s.read(ctx) }

func (h House) cpu(v any) Graded {
	c := v.(LinuxCPU)
	return Graded{Value: c, Line: fmt.Sprintf("The processor was %.0f%% busy during the sample", c.BusyPercent), More: h.programs()}
}

func (h House) memory(v any) Graded {
	m := v.(LinuxMemory)
	g := Graded{Value: m, Line: fmt.Sprintf("%.0f of %.0f MiB of memory available", float64(m.AvailableKiB)/1024, float64(m.TotalKiB)/1024), More: h.programs()}
	if m.AvailableKiB*10 < m.TotalKiB && m.SwapPages != nil && *m.SwapPages > 0 {
		g.Severity, g.Says = finding.SevWarning, g.Line+", and it is swapping"
	}
	return g
}

// programs are the largest by memory, from procfs.
func (h House) programs() []string {
	type prog struct {
		name string
		kib  uint64
	}
	var list []prog
	paths, _ := filepath.Glob(filepath.Join(h.Host.Proc, "[0-9]*", "status"))
	for _, p := range paths {
		text := readSmall(p)
		if rss := count(text, "VmRSS:"); rss != nil {
			name, _, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(text, "Name:")), "\n")
			list = append(list, prog{strings.TrimSpace(name), *rss})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].kib > list[j].kib })
	var out []string
	for _, p := range list[:min(12, len(list))] {
		out = append(out, fmt.Sprintf("%s holds %.0f MiB of memory", p.name, float64(p.kib)/1024))
	}
	return append(out, fmt.Sprintf("%d programs are running", len(list)))
}

func (h House) disk(v any) Graded {
	g := Graded{Value: v, Severity: finding.SevInfo}
	var line []string
	for _, d := range v.([]LinuxVolume) {
		gb := float64(d.AvailableBytes) / (1 << 30)
		line = append(line, fmt.Sprintf("%.1f GiB free on the %s filesystem", gb, d.Role))
		switch {
		case d.FreeInodes != nil && *d.FreeInodes == 0:
			g.Severity, g.Says = finding.SevCritical, "The "+d.Role+" filesystem has no room for another file: no inodes are left"
		case gb < h.CritGB:
			g.Severity, g.Says = finding.SevCritical, fmt.Sprintf("The %s filesystem has %.1f GiB left", d.Role, gb)
		case gb < h.WarnGB && g.Severity != finding.SevCritical:
			g.Severity, g.Says = finding.SevWarning, fmt.Sprintf("The %s filesystem is down to %.1f GiB", d.Role, gb)
		}
	}
	g.Line = strings.Join(line, ", ")
	return g
}

func (h House) heat(v any) Graded {
	g := Graded{Value: v}
	var line []string
	temps := v.(map[string]float64)
	for _, label := range sortedKeys(temps) {
		c := temps[label]
		line = append(line, fmt.Sprintf("%s at %.0f °C", label, c))
		if c >= 80 { // where a Pi starts to slow itself down
			g.Severity, g.Says = finding.SevWarning, fmt.Sprintf("%s reads %.0f °C, hot enough for the processor to slow itself down", label, c)
		}
	}
	g.Line = strings.Join(line, ", ")
	return g
}

func (h House) uptime() Reading {
	up, err := strconv.ParseFloat(strings.Fields(readSmall(filepath.Join(h.Host.Proc, "uptime")) + " x")[0], 64)
	if err != nil {
		return Fail("uptime", fmt.Errorf("no uptime"))
	}
	p := UptimePayload{UptimeHours: float64(int(up/360)) / 10, BootTime: time.Now().Add(-time.Duration(up) * time.Second).Format(time.RFC3339)}
	if found, _ := filepath.Glob("/run/reboot-required"); len(found) > 0 {
		p.PendingReboot, p.RebootReasons = true, []string{"package update"}
	}
	return ok("uptime", p, finding.SevInfo, false)
}

func (h House) services(ctx context.Context) (Graded, error) {
	var all []FailedUnit
	add := func(scope, out string, err error) error {
		if err != nil {
			return err
		}
		var list []FailedUnit
		if err := json.Unmarshal([]byte(out), &list); err != nil {
			return err
		}
		for _, u := range list {
			u.Scope = scope
			all = append(all, u)
		}
		return nil
	}
	out, err := runLiteral(ctx, "systemctl", "list-units", "--failed", "--output=json")
	if err = add("system", out, err); err != nil {
		return Graded{}, err
	}
	out, err = runLiteral(ctx, "systemctl", "--user", "list-units", "--failed", "--output=json")
	if err = add("user", out, err); err != nil {
		return Graded{}, err
	}
	return gradeServices(all), nil
}

func (h House) log(ctx context.Context) (Graded, error) {
	out, err := runLiteral(ctx, "journalctl", "-q", "--no-pager", "-p", "3", "--since=-24h", "-n", "3000", "-o", "json", "--output-fields=MESSAGE,SYSLOG_IDENTIFIER")
	if err != nil {
		return Graded{}, err
	}
	return gradeLog(journal(out)), nil
}

func (h House) logins(ctx context.Context) (Graded, error) {
	out, err := runLiteral(ctx, "journalctl", "-q", "--no-pager", "_COMM=sshd", "_COMM=sshd-session", "_COMM=sshd-auth", "--since=-24h", "-n", "5000", "-o", "json", "--output-fields=MESSAGE,SYSLOG_IDENTIFIER")
	if err != nil {
		return Graded{}, err
	}
	var own []netip.Prefix
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			own = append(own, p.Masked())
		}
	}
	return gradeLogins(journal(out), own), nil
}

func (h House) updates(ctx context.Context) (Graded, error) {
	// -s only works it out. Nothing is downloaded or installed.
	out, err := runLiteral(ctx, "apt-get", "-s", "-o", "Debug::NoLocking=true", "upgrade")
	if err != nil {
		return Graded{}, err
	}
	return gradeUpdates(out), nil
}

func (h House) watch(context.Context) (Graded, error) {
	var l watch.Log
	if err := marker.Read(watch.Path(h.Host.State), &l); err != nil {
		return Graded{}, fmt.Errorf("the watch has not reported yet")
	}
	return gradeWatch(l, time.Now()), nil
}

// Route is the way out of the house: this computer's address and the router's.
func Route(ctx context.Context) (self, router netip.Addr, dev string, err error) {
	out, err := runLiteral(ctx, "ip", "-j", "-4", "route", "show", "default")
	if err != nil {
		return
	}
	var routes []struct{ Gateway, Dev, Prefsrc string }
	if json.Unmarshal([]byte(out), &routes) != nil || len(routes) == 0 {
		err = fmt.Errorf("no route out of this network")
		return
	}
	dev = routes[0].Dev
	self, _ = netip.ParseAddr(routes[0].Prefsrc)
	router, err = netip.ParseAddr(routes[0].Gateway)
	return
}

// home asks every address on this network who is there, the way any device does
// before it speaks to another. One empty datagram each, to the discard port, on
// a private network of at most 254. No port is scanned.
func (h House) home(ctx context.Context) (Graded, error) {
	self, router, dev, err := Route(ctx)
	if err != nil {
		return Graded{}, err
	}
	if !self.Is4() || !self.IsPrivate() || !router.IsPrivate() {
		return Graded{}, fmt.Errorf("not a home network")
	}
	bytes := self.As4()
	for i := 1; i < 255; i++ {
		bytes[3] = byte(i)
		to := netip.AddrPortFrom(netip.AddrFrom4(bytes), 9)
		if to.Addr() == self {
			continue
		}
		if c, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(to)); err == nil {
			c.Write(nil)
			c.Close()
		}
		if i%32 == 0 {
			time.Sleep(50 * time.Millisecond)
		}
	}
	select {
	case <-ctx.Done():
		return Graded{}, ctx.Err()
	case <-time.After(3 * time.Second):
	}
	out, err := runLiteral(ctx, "ip", "-j", "-4", "neigh")
	if err != nil {
		return Graded{}, err
	}
	now, err := neighbours(out, dev)
	if err != nil {
		return Graded{}, err
	}
	var wg sync.WaitGroup
	for i := range now {
		wg.Add(1)
		go func() { // the router knows most names
			defer wg.Done()
			c, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			if names, err := net.DefaultResolver.LookupAddr(c, now[i].IP); err == nil && len(names) > 0 {
				now[i].Name, _, _ = strings.Cut(names[0], ".")
			}
		}()
	}
	wg.Wait()
	path := filepath.Join(h.Host.State, "devices.json")
	var known []Device
	_ = marker.Read(path, &known)
	at := time.Now().UTC().Truncate(time.Second)
	all, fresh := meet(known, now, at)
	if err := marker.Write(path, all); err != nil {
		return Graded{}, err
	}
	return gradeHome(all, fresh, at), nil
}

func neighbours(out, dev string) ([]Device, error) {
	var rows []struct {
		Dst, Dev, Lladdr string
		State            []string
	}
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		return nil, err
	}
	list := []Device{}
	for _, r := range rows {
		// STALE can be hours old. These three answered just now.
		live := false
		for _, s := range r.State {
			live = live || s == "REACHABLE" || s == "DELAY" || s == "PROBE"
		}
		if live && r.Dev == dev && len(r.Lladdr) == 17 {
			list = append(list, Device{MAC: strings.ToLower(r.Lladdr), IP: r.Dst})
		}
	}
	return list, nil
}
