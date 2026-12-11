//go:build windows

package sensor

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/gpureview"
)

// Join the Windows adapter LUID to its vendor, then the per-process counters
// to the serving PID in Go. The PowerShell receives no variable arguments.
const gpuCounters = `
$ErrorActionPreference = 'Stop'
$vendor = @{}
Get-ChildItem 'HKLM:\SOFTWARE\Microsoft\DirectX' | Get-ItemProperty | ForEach-Object {
 if ($_.AdapterLuid -and $_.VendorId) { $vendor[([long]$_.AdapterLuid)] = $_.VendorId }
}
$servers = @(Get-Process -Name llama-server -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Id)
$values = @{}
foreach ($class in 'Win32_PerfFormattedData_GPUPerformanceCounters_GPUProcessMemory','Win32_PerfFormattedData_GPUPerformanceCounters_GPUEngine') {
 foreach ($row in (Get-CimInstance -ClassName $class)) {
  if ($row.Name -notmatch '^pid_(\d+)_luid_0x([0-9a-f]+)_0x([0-9a-f]+)_phys_') {continue}
  $owner = [int]$Matches[1]
  if ($owner -notin $servers) {continue}
  $luid = ([Convert]::ToInt64($Matches[2],16) -shl 32) -bor [Convert]::ToInt64($Matches[3],16)
  if (!$values.ContainsKey($owner)) {$values[$owner] = @{PID=$owner; Other=$null; Shared=$null}}
  if ($vendor[$luid] -eq 4318 -and $class -like '*Memory') {$values[$owner].Shared = [int]($row.SharedUsage / 1MB)}
  if ($vendor[$luid] -in 32902,4098 -and $class -like '*Engine') {
   $values[$owner].Other = [Math]::Max([int]$values[$owner].Other,[int]$row.UtilizationPercentage)
  }
 }
}
foreach ($proc in (Get-CimInstance Win32_PerfFormattedData_PerfProc_Process -Filter "Name LIKE 'llama-server%'")) {
 $owner = [int]$proc.IDProcess
 if ($values.ContainsKey($owner)) {$values[$owner].CPU=[int]$proc.PercentProcessorTime}
}
@{Available=[int]((Get-CimInstance Win32_OperatingSystem).FreePhysicalMemory / 1024); Rows=@($values.Values)} | ConvertTo-Json -Compress
`

func gpuInt(s string) *int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return nil
	}
	return &v
}

// ObserveGPU samples a bounded portion of one ordinary request. Slot checks
// bracket each pair of driver/Windows readings. Cancellation discards an
// incomplete sample rather than attributing unrelated activity to the request.
func ObserveGPU(ctx context.Context, base string, busy func(context.Context) (bool, error)) gpureview.Window {
	w := gpureview.Window{At: time.Now().UTC(), Placement: "Placement unconfirmed."}
	pid := endpointPID(base)
	if pid == 0 {
		return w
	}
	apps, err := runLiteral(ctx, "nvidia-smi", "--query-compute-apps=pid", "--format=csv,noheader,nounits")
	if err == nil {
		for _, line := range strings.Fields(apps) {
			if line == strconv.FormatUint(uint64(pid), 10) {
				w.Placement = "NVIDIA listed the process serving the endpoint."
				break
			}
		}
	}
	for len(w.Samples) < 4 && ctx.Err() == nil {
		before, e1 := busy(ctx)
		s := gpureview.Sample{}
		gpu, err := runLiteral(ctx, "nvidia-smi", "--query-gpu=utilization.gpu,temperature.gpu,memory.used,memory.total,clocks_event_reasons.hw_thermal_slowdown,clocks_event_reasons.sw_thermal_slowdown", "--format=csv,noheader,nounits")
		fields := strings.Split(firstLine(gpu), ",")
		if err == nil && len(fields) == 6 {
			s.CardPct, s.TempC, s.UsedMB, s.TotalMB = gpuInt(fields[0]), gpuInt(fields[1]), gpuInt(fields[2]), gpuInt(fields[3])
			s.ThermalLimit = strings.TrimSpace(fields[4]) == "Active" || strings.TrimSpace(fields[5]) == "Active"
		}
		const script = gpuCounters
		out, err := runLiteral(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
		var windows struct {
			Available *int
			Rows      []struct {
				PID                uint32
				Other, Shared, CPU *int
			}
		}
		if err == nil && json.Unmarshal([]byte(out), &windows) == nil {
			s.AvailableMB = windows.Available
			for _, r := range windows.Rows {
				if r.PID == pid {
					s.SharedMB, s.OtherEnginePct, s.CPUCorePct = r.Shared, r.Other, r.CPU
				}
			}
		}
		after, e2 := busy(ctx)
		if ctx.Err() != nil || endpointPID(base) != pid {
			break
		}
		s.Active = e1 == nil && e2 == nil && before && after
		s.At = time.Now().UTC()
		w.Samples = append(w.Samples, s)
		select {
		case <-ctx.Done():
			return w
		case <-time.After(time.Second):
		}
	}
	return w
}
