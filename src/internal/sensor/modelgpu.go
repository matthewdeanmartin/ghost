//go:build windows

package sensor

import (
	"context"
	"net"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/matthewdeanmartin/ghost/internal/gpureview"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/winauth"
)

func init() { Register(ModelGPU{}) }

// ModelGPU relates the configured listener to the driver process list and
// carries measurements from the latest observed model request.
type ModelGPU struct{ BaseURL, RunDir string }

type ModelGPUPayload struct {
	// GPU is the NVIDIA card's name, as nvidia-smi reports it.
	GPU         string `json:"gpu"`
	VRAMUsedMB  int    `json:"vram_used_mb"`
	VRAMTotalMB int    `json:"vram_total_mb"`
	// ServerRunning is whether any llama-server.exe process exists at all.
	ServerRunning bool              `json:"server_running"`
	EndpointPID   uint32            `json:"endpoint_pid,omitempty"`
	Window        *gpureview.Window `json:"workload,omitempty"`
	Reviewed      bool              `json:"workload_reviewed,omitempty"`
	// OnNVIDIA on new rows means the configured listener PID appeared in the driver list.
	OnNVIDIA bool `json:"on_nvidia"`
	// Process counts are inventory, independent of endpoint placement.
	ServerPIDs []uint32 `json:"server_pids,omitempty"`
	NVIDIAPIDs []uint32 `json:"nvidia_pids,omitempty"`
}

func (ModelGPU) Name() string { return "model_gpu" }
func (ModelGPU) Tier() Tier   { return Tier0 }

func (m ModelGPU) Read(ctx context.Context) Reading {
	p := ModelGPUPayload{ServerPIDs: pidsNamed("llama-server.exe")}
	p.ServerRunning = len(p.ServerPIDs) > 0
	p.EndpointPID = endpointPID(m.BaseURL)
	if m.RunDir != "" {
		var w gpureview.Window
		if err := marker.Read(filepath.Join(m.RunDir, "gpu-workload.json"), &w); err == nil && time.Since(w.At) >= 0 && time.Since(w.At) < 24*time.Hour {
			p.Window = &w
			var reviewed time.Time
			p.Reviewed = marker.Read(filepath.Join(m.RunDir, "gpu-reviewed.json"), &reviewed) == nil && reviewed.Equal(w.At)
		}
	}

	gpu, err := runLiteral(ctx, "nvidia-smi",
		"--query-gpu=name,memory.used,memory.total", "--format=csv,noheader,nounits")
	if err == nil {
		if f := strings.Split(firstLine(gpu), ","); len(f) == 3 {
			p.GPU = strings.TrimSpace(f[0])
			p.VRAMUsedMB, _ = strconv.Atoi(strings.TrimSpace(f[1]))
			p.VRAMTotalMB, _ = strconv.Atoi(strings.TrimSpace(f[2]))
		}
	}
	apps, err := runLiteral(ctx, "nvidia-smi",
		"--query-compute-apps=pid", "--format=csv,noheader,nounits")
	if err == nil {
		for _, field := range strings.Fields(apps) {
			if pid, err := strconv.ParseUint(field, 10, 32); err == nil && slices.Contains(p.ServerPIDs, uint32(pid)) {
				p.NVIDIAPIDs = append(p.NVIDIAPIDs, uint32(pid))
			}
		}
	}
	p.OnNVIDIA = p.EndpointPID != 0 && slices.Contains(p.NVIDIAPIDs, p.EndpointPID)
	sev, interesting := p.Classify()
	return ok(m.Name(), p, sev, interesting)
}

func (p ModelGPUPayload) Classify() (string, bool) {
	return "info", !p.Reviewed && p.Window != nil && len(p.Window.Signals()) > 0
}

func endpointPID(base string) uint32 {
	u, err := url.Parse(base)
	if err != nil {
		return 0
	}
	ip := net.ParseIP(u.Hostname())
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		return 0
	}
	pid, _ := winauth.ListenerPID(ip, port)
	return pid
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

// pidsNamed lists processes with this executable name that an unelevated
// caller can open. llama-server runs as the operator, so it is always visible.
func pidsNamed(exe string) []uint32 {
	pids := make([]uint32, 2048)
	var needed uint32
	r, _, _ := procEnumProcesses.Call(
		uintptr(unsafe.Pointer(&pids[0])),
		uintptr(len(pids)*4),
		uintptr(unsafe.Pointer(&needed)))
	if r == 0 {
		return nil
	}
	count := int(needed) / 4
	if count > len(pids) {
		count = len(pids)
	}
	var out []uint32
	buf := make([]uint16, 260)
	for _, pid := range pids[:count] {
		if pid == 0 {
			continue
		}
		h, err := openProcessQuery(pid)
		if err != nil {
			continue
		}
		nr, _, _ := procGetModuleBaseNm.Call(uintptr(h), 0,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		closeHandle(h)
		if nr > 0 && strings.EqualFold(utf16ToString(buf[:nr]), exe) {
			out = append(out, pid)
		}
	}
	return out
}
