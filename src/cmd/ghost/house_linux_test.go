package main

import (
	"context"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func TestFullLinuxHandsOnOnlyItsCommands(t *testing.T) {
	no := false
	c := config.Default()
	c.Machine.Profile, c.Machine.Full, c.Machine.Docker = "local", true, &no
	c.Model.BaseURL, c.Realm = "http://127.0.0.1:18800", config.RealmProd
	c.ProdStateDir = t.TempDir()
	c.StateDir = c.ProdStateDir
	for _, args := range [][]string{{"serve", "--prod"}, {"run", "--prod", "--opportunity"}, {"caretaker", "hire"}, {"hub", "sync"}} {
		if code, err := linuxCommand(context.Background(), c, args); code != handOn || err != nil {
			t.Fatal(args, code, err)
		}
	}
	for _, args := range [][]string{{"schedule", "install"}, {"tidy"}, {"run", "--prod --once"}, {"backup"}} {
		if code, err := linuxCommand(context.Background(), c, args); code != exitConfig || err == nil {
			t.Fatal(args, code, err)
		}
	}
	c.UseCanary()
	if code, err := linuxCommand(context.Background(), c, []string{"serve", "--prod"}); code != exitConfig || err == nil {
		t.Fatal("a canary took production", code)
	}
}

func TestFullLinuxHasNoWindowsReadings(t *testing.T) {
	c := config.Default()
	c.Machine.Full, c.StateDir = true, t.TempDir()
	platformSensors(c)
	if _, ok := sensor.Get("battery"); ok {
		t.Fatal("a Windows reading stayed")
	}
	if len(sensor.Names()) != 14 {
		t.Fatal(sensor.Names())
	}
}

func TestSiteProxyRefusesToStartWithoutAPassword(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	c := config.Default()
	if p, err := siteProxy(c); p != nil || err != nil {
		t.Fatal("a proxy nobody asked for", p, err)
	}
	c.Site.ProxyUser, c.Site.URL = "nobody", "https://house.local/"
	if _, err := siteProxy(c); err == nil {
		t.Fatal("no password")
	}
	if err := newSitePassword(); err != nil {
		t.Fatal(err)
	}
	if p, err := siteProxy(c); err != nil || p.Host != "house.local" {
		t.Fatal(p, err)
	}
	c.Site.ProxyUser = "root"
	if _, err := siteProxy(c); err == nil {
		t.Fatal("root is not a proxy account")
	}
}
