package resident

import (
	"context"
	"errors"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"net"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRecovery(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		first, second, launchOK, ready bool
		starts                         int
	}{
		{"occupied", false, false, true, true, 0}, {"came back", true, false, true, true, 0}, {"task missing", true, true, false, false, 1}, {"verified", true, true, true, true, 1}, {"slow", true, true, true, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			probes, starts, checks := 0, 0, 0
			r := recovery{path: filepath.Join(t.TempDir(), "recovery.json"), interval: time.Millisecond,
				down: func(context.Context) bool {
					probes++
					if probes == 1 {
						return tc.first
					}
					return tc.second
				},
				launch: func(context.Context) error {
					starts++
					if !tc.launchOK {
						return errors.New("missing")
					}
					return nil
				},
				ready: func(context.Context) bool {
					checks++
					if !tc.ready {
						cancel()
					}
					return tc.ready && checks >= 2
				}}
			if got := r.ensure(ctx); got != (tc.starts == 1 && tc.launchOK && tc.ready) || starts != tc.starts {
				t.Fatal(got, starts)
			}
			if tc.starts > 0 {
				var s RecoveryStatus
				if err := marker.Read(r.path, &s); err != nil || s.Attempt == "" || s.Outcome == "Start requested" {
					t.Fatal(s, err)
				}
				if r.ensure(context.Background()) || starts != 1 {
					t.Fatal("repeated launch within cooldown")
				}
			}
		})
	}
}

func TestRecoveryScope(t *testing.T) {
	c := config.Default()
	c.Realm = config.RealmProd
	if Enabled(c) != (runtime.GOOS == "windows") {
		t.Fatal("platform")
	}
	for _, change := range []func(*config.Config){
		func(v *config.Config) { v.Realm = config.RealmCanary },
		func(v *config.Config) { v.Machine.Profile = "local" },
		func(v *config.Config) { v.Machine.Profile = "go-only" },
		func(v *config.Config) { v.Model.BaseURL = "http://127.0.0.1:18802" },
		func(v *config.Config) { v.Model.DisableRecovery = true },
	} {
		v := *c
		change(&v)
		if Enabled(&v) {
			t.Fatal("unexpected scope")
		}
	}
}

// Exercise native Winsock errors without touching the real model port.
func TestRecoveryLoopbackRefusal(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	ctx := context.Background()
	occupied := refusedAt(ctx, address)
	if err = listener.Close(); err != nil {
		t.Fatal(err)
	}
	if occupied || !refusedAt(ctx, address) {
		t.Fatal("expected only closed listener to be refused")
	}
}

func TestWatchSkipsHeldModelLock(t *testing.T) {
	dir := t.TempDir()
	lock, err := runlock.Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	check := func() { calls++ }
	watchIdle(dir, check)
	lock.Release()
	if calls != 0 {
		t.Fatal("checked during benchmark or model switch")
	}
	watchIdle(dir, check)
	if calls != 1 {
		t.Fatal("did not resume")
	}
}
