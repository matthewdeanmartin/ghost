package sensor

import (
	"github.com/matthewdeanmartin/ghost/internal/gpureview"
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

func (p ModelGPUPayload) Classify() (string, bool) {
	return "info", !p.Reviewed && p.Window != nil && len(p.Window.Signals()) > 0
}
