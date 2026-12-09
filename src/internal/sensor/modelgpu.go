//go:build windows

package sensor

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"
)

func init() { Register(ModelGPU{}) }

// ModelGPU answers one question every run, from outside the model server:
// is llama-server actually on the NVIDIA card?
//
// WHY THIS EXISTS. The operator's suspicion: "sometimes the ghost runs on the
// wrong GPU." This laptop has two. The Intel UHD 630 drives the screen; the
// GTX 1050 Ti is the 4 GB card every constant in this repo was measured on.
// start-model.sh pins `--device Vulkan1`, which is a POSITION, and Vulkan's
// order is driver enumeration order -- a driver update can swap them, and
// then the model silently lands on the display GPU with "16 GB" of shared
// system RAM. Nothing would fail. The numbers would just stop meaning what
// they say.
//
// start-model.sh now refuses a non-NVIDIA device at launch. This sensor is
// the other half: objective evidence, recorded on every run, from nvidia-smi
// -- the driver's own list of processes on the card. The two checks are
// independent, so one being bypassed or wrong does not hide the other.
//
// Fixed literal arguments only (safety rule #1). Reading the NVIDIA process
// list needs no elevation (safety rule #2).
type ModelGPU struct{}

type ModelGPUPayload struct {
	// GPU is the NVIDIA card's name, as nvidia-smi reports it.
	GPU         string `json:"gpu"`
	VRAMUsedMB  int    `json:"vram_used_mb"`
	VRAMTotalMB int    `json:"vram_total_mb"`
	// ServerRunning is whether any llama-server.exe process exists at all.
	ServerRunning bool `json:"server_running"`
	// OnNVIDIA is whether nvidia-smi lists a llama-server process on the card.
	OnNVIDIA bool `json:"on_nvidia"`
	// ServerPIDs and NVIDIAPIDs are kept so a mismatch can be explained: a
	// second server on the wrong card is a different fault from one server on
	// the wrong card.
	ServerPIDs []uint32 `json:"server_pids,omitempty"`
	NVIDIAPIDs []uint32 `json:"nvidia_pids,omitempty"`
}

func (ModelGPU) Name() string { return "model_gpu" }
func (ModelGPU) Tier() Tier   { return Tier0 }

func (m ModelGPU) Read(ctx context.Context) Reading {
	p := ModelGPUPayload{ServerPIDs: pidsNamed("llama-server.exe")}
	p.ServerRunning = len(p.ServerPIDs) > 0

	gpu, err := runLiteral(ctx, "nvidia-smi",
		"--query-gpu=name,memory.used,memory.total", "--format=csv,noheader,nounits")
	if err != nil {
		// No driver tool means no evidence. Reported as a failed reading, not
		// as "probably fine": absence of evidence is not evidence here.
		return Fail(m.Name(), err)
	}
	if f := strings.Split(firstLine(gpu), ","); len(f) == 3 {
		p.GPU = strings.TrimSpace(f[0])
		p.VRAMUsedMB, _ = strconv.Atoi(strings.TrimSpace(f[1]))
		p.VRAMTotalMB, _ = strconv.Atoi(strings.TrimSpace(f[2]))
	}

	apps, err := runLiteral(ctx, "nvidia-smi",
		"--query-compute-apps=pid,process_name", "--format=csv,noheader")
	if err != nil {
		return Fail(m.Name(), err)
	}
	for _, line := range strings.Split(apps, "\n") {
		f := strings.SplitN(line, ",", 2)
		if len(f) != 2 {
			continue
		}
		// Basename only: the full path contains a user directory and this
		// payload is stored and may be shown (CONTRIBUTING.md, public repo).
		if !strings.EqualFold(filepath.Base(strings.TrimSpace(f[1])), "llama-server.exe") {
			continue
		}
		if pid, err := strconv.ParseUint(strings.TrimSpace(f[0]), 10, 32); err == nil {
			p.NVIDIAPIDs = append(p.NVIDIAPIDs, uint32(pid))
		}
	}
	p.OnNVIDIA = len(p.NVIDIAPIDs) > 0
	sev, interesting := p.Classify()
	return ok(m.Name(), p, sev, interesting)
}

// Classify: a server that is running and is NOT on the NVIDIA card is
// critical. Every measurement it makes is on the wrong hardware, and it is
// sharing the GPU that draws the screen.
//
// A server that is not running at all is quiet HERE. That is an operational
// dependency reported by doctor and by the run itself (DESIGN.md, "One model,
// resident"), not a GPU fault.
func (p ModelGPUPayload) Classify() (string, bool) {
	if !p.ServerRunning {
		return "info", false
	}
	if !p.OnNVIDIA {
		return "critical", true
	}
	// Every running server must be on the card. Two servers, one on the
	// wrong GPU, is still a wrong-GPU server.
	if len(p.ServerPIDs) > len(p.NVIDIAPIDs) {
		return "critical", true
	}
	return "info", false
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
