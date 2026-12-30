package sensor

import (
	"context"
	"encoding/json"
)

func init() {
	Register(BatteryHealth{})
	Register(ServiceList{})
}

// Read asks for the charge the battery holds now and the charge it was sold
// with. Neither needs an administrator. CapacityMultiplier is left alone: on the
// ThinkPad here it is 10, and DesignCapacity has it applied already.
func (b BatteryHealth) Read(ctx context.Context) Reading {
	const script = `$q=@{ErrorAction='SilentlyContinue'};` +
		`$f=(Get-CimInstance -Namespace root/wmi -ClassName BatteryFullChargedCapacity @q | Measure-Object FullChargedCapacity -Sum).Sum;` +
		`$d=(Get-CimInstance Win32_PortableBattery @q | Measure-Object DesignCapacity -Sum).Sum;` +
		`$c=(Get-CimInstance -Namespace root/wmi -ClassName BatteryCycleCount @q | Measure-Object CycleCount -Maximum).Maximum;` +
		`ConvertTo-Json -Compress @{here=[bool](Get-CimInstance Win32_Battery @q);full=[double]$f;design=[double]$d;cycles=[int]$c}`
	out, err := runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	if err != nil {
		return Fail(b.Name(), err)
	}
	var raw struct {
		Here         bool
		Full, Design float64
		Cycles       int
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return Fail(b.Name(), err)
	}
	p := BatteryHealthPayload{}
	if raw.Here {
		p = batteryHealth(raw.Full, raw.Design, raw.Cycles)
	}
	return ok(b.Name(), p, "info", false)
}

// Read lists services that did not come with Windows, and who listens on TCP.
// Windows has about 300 of its own, and they would bury the few that matter.
func (s ServiceList) Read(ctx context.Context) Reading {
	const script = `$s=@(Get-CimInstance Win32_Service | Where-Object { $_.PathName -and $_.PathName -notmatch '\\Windows\\' } | Select-Object DisplayName,State,StartMode);` +
		`$p=@(Get-NetTCPConnection -State Listen | ForEach-Object { [pscustomobject]@{Name=(Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue).ProcessName;Addr=$_.LocalAddress;Port=$_.LocalPort} });` +
		`ConvertTo-Json -Compress -Depth 3 @{services=$s;ports=$p}`
	out, err := runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	if err != nil {
		return Fail(s.Name(), err)
	}
	p, err := windowsServices(out)
	if err != nil {
		return Fail(s.Name(), err)
	}
	return ok(s.Name(), p, "info", false)
}
