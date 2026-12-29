package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/watch"
)

// platformSensors swaps the Windows readings for the ones this computer has.
func platformSensors(c *config.Config) {
	if !c.Machine.Full {
		return
	}
	home, _ := os.UserHomeDir()
	sensor.Only(sensor.House{WarnGB: c.Thresholds.DiskWarnFreeGB, CritGB: c.Thresholds.DiskCriticalFreeGB,
		Host: sensor.LinuxHost{Proc: "/proc", Hwmon: "/sys/class/hwmon", Home: home, State: c.StateDir}}.Sensors())
}

// watchHouse keeps the night watch: the router, the way out, looking up names,
// and whatever the operator listed.
func watchHouse(ctx context.Context, c *config.Config) {
	if !c.Machine.Full || c.IsCanary() {
		return
	}
	logf := func(f string, a ...any) { fmt.Printf(f+"\n", a...) }
	targets := []watch.Target{
		{Name: "the internet", URL: "tcp://1.1.1.1:443", Also: []string{"tcp://9.9.9.9:443"}},
		{Name: "looking up names", URL: "tcp://one.one.one.one:443", Also: []string{"tcp://dns.quad9.net:443"}},
	}
	for { // Wi-Fi can come up after this does
		_, router, _, err := sensor.Route(ctx)
		if err == nil {
			at := func(port string) string { return "tcp://" + net.JoinHostPort(router.String(), port) }
			targets = append([]watch.Target{{Name: "the router", URL: at("53"), Also: []string{at("443"), at("80")}}}, targets...)
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
	watch.Run(ctx, watch.Path(c.StateDir), append(targets, c.Watch...), logf)
}
