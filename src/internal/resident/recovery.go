// Package resident asks Windows to run the existing model task after a
// confirmed outage. It never terminates a process or selects weights.
package resident

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
)

const cooldown = 15 * time.Minute

type RecoveryStatus struct {
	Enabled bool   `json:"enabled"`
	Attempt string `json:"attempt"`
	Outcome string `json:"outcome"`
}

func Enabled(c *config.Config) bool {
	return runtime.GOOS == "windows" && c.Realm == config.RealmProd && c.ManagedModel() && !c.Model.DisableRecovery &&
		strings.TrimSuffix(c.Model.BaseURL, "/") == "http://127.0.0.1:18800"
}
func file(c *config.Config) string { return filepath.Join(c.RunDir(), "model-recovery.json") }
func Status(c *config.Config) RecoveryStatus {
	var s RecoveryStatus
	if Enabled(c) {
		_ = marker.Read(file(c), &s)
		s.Enabled = true
	}
	return s
}

func refused(ctx context.Context) bool {
	return refusedAt(ctx, "127.0.0.1:18800")
}
func refusedAt(ctx context.Context, address string) bool {
	// Windows loopback refusal can take just over two seconds.
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(ctx, "tcp4", address)
	if err == nil {
		conn.Close()
		return false
	}
	// Winsock reports WSAECONNREFUSED (10061) as a native errno.
	return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.Errno(10061))
}

func start(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "schtasks.exe", "/Run", "/TN", "Ghost model server").Run()
}

// Wake asks Windows for the registered wake-up. A disabled task stays disabled,
// and one already running is left alone.
func Wake(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "schtasks.exe", "/Run", "/TN", "Ghost").Run()
}

type recovery struct {
	path     string
	down     func(context.Context) bool
	launch   func(context.Context) error
	ready    func(context.Context) bool
	interval time.Duration
}

func newRecovery(c *config.Config) recovery {
	probe := model.New(c.Model.BaseURL, c.Model.Name, 1, 0, 2*time.Second)
	return recovery{file(c), refused, start, func(ctx context.Context) bool {
		name, e := probe.LoadedModel(ctx)
		if e != nil || !strings.EqualFold(strings.TrimSuffix(name, ".gguf"), strings.TrimSuffix(c.Model.Name, ".gguf")) {
			return false
		}
		_, e = probe.ContextSize(ctx)
		return e == nil
	}, time.Second}
}

// Caller holds the shared machine lock across the probe, launch and verification.
func (r recovery) ensure(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	var last RecoveryStatus
	if err := marker.Read(r.path, &last); err == nil {
		at, e := time.Parse(time.RFC3339, last.Attempt)
		if e != nil || time.Since(at) < cooldown {
			return false
		}
	} else if !os.IsNotExist(err) {
		return false
	}
	if !r.down(ctx) {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	select {
	case <-ctx.Done():
		return false
	case <-time.After(r.interval):
	}
	if !r.down(ctx) || ctx.Err() != nil {
		return false
	}
	last = RecoveryStatus{Attempt: time.Now().UTC().Format(time.RFC3339), Outcome: "Start requested"}
	if marker.Write(r.path, last) != nil {
		return false
	}
	defer func() { _ = marker.Write(r.path, last) }()
	if r.launch(ctx) != nil {
		last.Outcome = "Windows could not start the registered task"
		return false
	}
	for {
		if r.ready(ctx) {
			last.Outcome = "Expected model and context verified"
			return true
		}
		select {
		case <-ctx.Done():
			last.Outcome = "Model readiness was not confirmed"
			return false
		case <-time.After(r.interval):
		}
	}
}

// Watch runs from the production admin heartbeat. Never queue behind a
// benchmark, photo job, chat or model switch.
func Watch(ctx context.Context, c *config.Config) {
	if !Enabled(c) || !refused(ctx) {
		return
	}
	watchIdle(c.LockDir(), func() { newRecovery(c).ensure(ctx) })
}

func watchIdle(dir string, check func()) {
	lock, err := runlock.Acquire(dir)
	if err != nil {
		return
	}
	defer lock.Release()
	check()
}

// Prepare protects a production wake, including a GPU loss during inference.
// Keep all benchmark and auxiliary clients independent of this policy.
func Prepare(ctx context.Context, c *config.Config, client *model.Client) {
	if !Enabled(c) || client == nil {
		return
	}
	r := newRecovery(c)
	r.ensure(ctx)
	client.Recover = r.ensure
}
