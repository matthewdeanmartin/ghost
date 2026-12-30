package sensor

// Linux observation is intentionally independent of the Windows live registry.
// In particular Linux swap counters are not Windows commit measurements.
import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

type LinuxVolume struct {
	Role           string
	AvailableBytes uint64
	TotalBytes     uint64  `json:",omitempty"`
	FreeInodes     *uint64 `json:",omitempty"`
}
type LinuxMemory struct {
	TotalKiB, AvailableKiB uint64
	SwapPages              *uint64 `json:",omitempty"`
}
type LinuxCPU struct {
	BusyPercent   float64
	Runnable      *uint64  `json:",omitempty"`
	PressureAvg10 *float64 `json:",omitempty"`
}
type LinuxSample struct {
	Name     string
	Value    any
	Optional bool
}
type LinuxHost struct{ Proc, Hwmon, Home, State string }

func readSmall(path string) string {
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(b) > 65536 {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func count(text, key string) *uint64 {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == key {
			n, e := strconv.ParseUint(fields[1], 10, 64)
			if e == nil {
				return &n
			}
		}
	}
	return nil
}
func swap(text string) *uint64 {
	in, out := count(text, "pswpin"), count(text, "pswpout")
	if in == nil || out == nil {
		return nil
	}
	n := *in + *out
	return &n
}
func cpuDelta(a, b string) *LinuxCPU {
	before := strings.Fields(strings.SplitN(a, "\n", 2)[0])
	after := strings.Fields(strings.SplitN(b, "\n", 2)[0])
	if len(before) < 9 || len(after) < 9 || before[0] != "cpu" || after[0] != "cpu" {
		return nil
	}
	var total, idle uint64
	for i := 1; i <= 8; i++ {
		x, e := strconv.ParseUint(before[i], 10, 64)
		y, f := strconv.ParseUint(after[i], 10, 64)
		if e != nil || f != nil || y < x {
			return nil
		}
		total += y - x
		if i == 4 || i == 5 {
			idle += y - x
		}
	}
	if total == 0 {
		return nil
	}
	return &LinuxCPU{BusyPercent: 100 * float64(total-idle) / float64(total), Runnable: count(b, "procs_running")}
}
func memory(text string, old, new *uint64) *LinuxMemory {
	total, avail := count(text, "MemTotal:"), count(text, "MemAvailable:")
	if total == nil || avail == nil || *total == 0 || *avail > *total {
		return nil
	}
	m := &LinuxMemory{TotalKiB: *total, AvailableKiB: *avail}
	if old != nil && new != nil && *new >= *old {
		delta := *new - *old
		m.SwapPages = &delta
	}
	return m
}
func (h LinuxHost) volumes(stat func(string, *unix.Statfs_t) error) []LinuxVolume {
	seen := map[unix.Fsid]bool{}
	var result []LinuxVolume
	for _, p := range []struct{ role, path string }{{"root", "/"}, {"home", h.Home}, {"state", h.State}} {
		var s unix.Statfs_t
		if p.path == "" || stat(p.path, &s) != nil || s.Bsize <= 0 {
			return nil
		}
		if seen[s.Fsid] {
			continue
		}
		seen[s.Fsid] = true
		v := LinuxVolume{Role: p.role, AvailableBytes: s.Bavail * uint64(s.Bsize), TotalBytes: s.Blocks * uint64(s.Bsize)}
		if s.Files > 0 {
			free := s.Ffree
			v.FreeInodes = &free
		}
		result = append(result, v)
	}
	return result
}
func (h LinuxHost) temperatures() map[string]float64 {
	out := map[string]float64{}
	paths, _ := filepath.Glob(filepath.Join(h.Hwmon, "hwmon*", "temp*_input"))
	inputs := map[string]int{}
	for _, path := range paths {
		inputs[filepath.Dir(path)]++
	}
	for _, path := range paths[:min(64, len(paths))] {
		chip := readSmall(filepath.Join(filepath.Dir(path), "name"))
		label := readSmall(strings.TrimSuffix(path, "_input") + "_label")
		key := chip + " " + label
		// A Raspberry Pi has one unlabelled reading, on a chip named cpu_thermal.
		// The chip's name says what it is. Among several, an unlabelled one is a guess.
		if label == "" && inputs[filepath.Dir(path)] == 1 {
			key = chip
		} else if label == "" {
			continue
		}
		if chip == "" || len(chip)+len(label) > 80 || strings.ContainsAny(chip+label, "/\r\n") {
			continue
		}
		n, e := strconv.Atoi(readSmall(path))
		if e == nil && n >= -40000 && n <= 160000 {
			if prev, ok := out[key]; !ok || float64(n)/1000 > prev {
				out[key] = float64(n) / 1000
			}
		}
	}
	return out
}
func (h LinuxHost) Sample(ctx context.Context) ([]LinuxSample, error) {
	read := func(name string) string { return readSmall(filepath.Join(h.Proc, name)) }
	before, old := read("stat"), swap(read("vmstat"))
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(250 * time.Millisecond):
	}
	samples := []LinuxSample{{Name: "linux_cpu"}, {Name: "linux_memory"}, {Name: "linux_disk"}, {Name: "linux_thermal", Optional: true}}
	if cpu := cpuDelta(before, read("stat")); cpu != nil {
		var psi float64
		if n, _ := fmt.Sscanf(read("pressure/cpu"), "some avg10=%f", &psi); n == 1 && psi >= 0 && psi <= 100 {
			cpu.PressureAvg10 = &psi
		}
		samples[0].Value = *cpu
	}
	if m := memory(read("meminfo"), old, swap(read("vmstat"))); m != nil {
		samples[1].Value = *m
	}
	if v := h.volumes(unix.Statfs); len(v) > 0 {
		samples[2].Value = v
	}
	if t := h.temperatures(); len(t) > 0 {
		samples[3].Value = t
	}
	return samples, ctx.Err()
}
