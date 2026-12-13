package main

import (
	"context"
	"encoding/json"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestLinuxBoundary(t *testing.T) {
	ctx := context.Background()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer srv.Close()
	cfg := config.Default()
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg.ProdStateDir = filepath.Join(home, "state")
	cfg.Model.BaseURL = srv.URL
	if code, _ := linuxCommand(ctx, cfg, []string{"run", "--once"}); code != exitConfig {
		t.Fatal("implicit laptop")
	}
	cfg.Machine.Profile = "go-only"
	yes := true
	cfg.Machine.Docker = &yes
	if code, _ := linuxCommand(ctx, cfg, []string{"run", "--once"}); code != exitConfig {
		t.Fatal("docker jobs")
	}
	cfg.Machine.Docker = nil
	for _, args := range [][]string{{"run"}, {"run", "--prod"}, {"serve", "--canary", "--same-user=false"}, {"schedule", "install"}, {"tidy", "undo"}, {"chat"}, {"run --once"}} {
		if code, _ := linuxCommand(ctx, cfg, args); code != exitConfig {
			t.Fatal(args)
		}
	}
	if files, _ := os.ReadDir(home); len(files) > 0 {
		t.Fatal("created files before validation")
	}
	cfg.UseCanary()
	h := sensor.LinuxHost{Home: home, State: cfg.StateDir, Proc: home, Hwmon: home}
	lock, e := runlock.Acquire(cfg.RunDir())
	if e != nil {
		t.Fatal(e)
	}
	if code, e := observeLinux(ctx, cfg, h, true); code != 0 || e != nil {
		t.Fatal(code, e)
	}
	lock.Release()
	if _, e = os.Stat(cfg.DBPath()); !os.IsNotExist(e) {
		t.Fatal("contended run changed state")
	}
	if code, e := observeLinux(ctx, cfg, h, true); code != exitPartial || e != nil {
		t.Fatal(code, e)
	}
	for range 2 {
		if code, e := linuxCommand(ctx, cfg, []string{"run", "--canary", "--opportunity"}); code != 0 || e != nil {
			t.Fatal(code, e)
		}
	}
	st, e := store.Open(cfg.DBPath())
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	rows, e := st.SensorReadings(ctx, "linux_cpu", 10)
	if e != nil || len(rows) != 2 || !rows[0].OK || rows[1].OK {
		t.Fatal(rows, e)
	}
	if _, e = os.Stat(cfg.ProdStateDir); !os.IsNotExist(e) || calls.Load() != 0 {
		t.Fatal("production or model touched")
	}
}
func TestLinuxWarnings(t *testing.T) {
	c := config.Default()
	n := uint64(4)
	m := sensor.LinuxMemory{TotalKiB: 100, AvailableKiB: 5, SwapPages: &n}
	data, _ := json.Marshal(m)
	prev := []store.ReadingRow{{OK: true, Payload: data}}
	if s, _ := linuxVerdict(c, m, nil); s != "" {
		t.Fatal("one sample")
	}
	if s, _ := linuxVerdict(c, m, prev); s != "warning" {
		t.Fatal("paging")
	}
	m.AvailableKiB = 55
	if s, _ := linuxVerdict(c, m, prev); s != "info" {
		t.Fatal("recovery")
	}
	for _, v := range []any{sensor.LinuxCPU{BusyPercent: 100}, map[string]float64{"Package": 95}, nil} {
		if s, _ := linuxVerdict(c, v, nil); s != "" {
			t.Fatal("unexpected warning")
		}
	}
	zero := uint64(0)
	if s, _ := linuxVerdict(c, []sensor.LinuxVolume{{Role: "root", AvailableBytes: 60 << 30, FreeInodes: &zero}}, nil); s != "critical" {
		t.Fatal("inodes")
	}
}
