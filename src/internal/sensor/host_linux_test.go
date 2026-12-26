package sensor

import (
	"context"
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxDeltas(t *testing.T) {
	a := "cpu 20 0 0 20 1 0 0 0"
	b := "cpu 50 0 0 30 1 0 0 0\nprocs_running 3"
	v := cpuDelta(a, b)
	if v == nil || v.BusyPercent != 75 || v.Runnable == nil || *v.Runnable != 3 || cpuDelta(a, a) != nil || cpuDelta(b, a) != nil || cpuDelta("", b) != nil {
		t.Fatal(v)
	}
	info := "MemTotal: 200 kB\nMemAvailable: 120 kB\nMemFree: 3 kB"
	old, new := swap("pswpin 3\npswpout 1"), swap("pswpin 4\npswpout 4")
	if m := memory(info, old, new); m.AvailableKiB != 120 || *m.SwapPages != 4 || memory(info, new, old).SwapPages != nil || memory("", nil, nil) != nil {
		t.Fatal(m)
	}
}
func TestLinuxFilesystems(t *testing.T) {
	h := LinuxHost{Home: "home", State: "state"}
	stat := func(path string, s *unix.Statfs_t) error {
		s.Bsize = 4096
		s.Bavail = 4
		s.Bfree = 9
		if path == "home" {
			s.Fsid.Val[0] = 1
			s.Files = 8
		}
		return nil
	}
	v := h.volumes(stat)
	if len(v) != 2 || v[0].AvailableBytes != 16384 || v[0].FreeInodes != nil || v[1].FreeInodes == nil || *v[1].FreeInodes != 0 {
		t.Fatal(v)
	}
	if h.volumes(func(string, *unix.Statfs_t) error { return errors.New("denied") }) != nil {
		t.Fatal("invented disk")
	}
}
func TestLinuxOptionalHeat(t *testing.T) {
	dir := t.TempDir()
	h := LinuxHost{Hwmon: dir, Proc: dir}
	d := filepath.Join(dir, "hwmon0")
	if err := os.Mkdir(d, 0700); err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string]string{"name": "coretemp", "temp1_label": "Package", "temp1_input": "45750", "temp2_input": "100000"} {
		if err := os.WriteFile(filepath.Join(d, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if got := h.temperatures(); len(got) != 1 || got["coretemp Package"] != 45.75 {
		t.Fatal(got)
	}
	pi := filepath.Join(dir, "hwmon1")
	if err := os.Mkdir(pi, 0700); err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string]string{"name": "cpu_thermal", "temp1_input": "44008"} {
		if err := os.WriteFile(filepath.Join(pi, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if got := h.temperatures(); len(got) != 2 || got["cpu_thermal"] != 44.008 {
		t.Fatal("a chip's only temperature was dropped", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := h.Sample(ctx); err == nil {
		t.Fatal("cancelled observation succeeded")
	}
}
