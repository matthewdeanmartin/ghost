package sensor

import (
	"context"
	"encoding/json"
	"strconv"
	"syscall"
)

func init() { Register(HardwareErrors{}) }

const ioctlStorageQueryProperty = 0x002d1400

// nvmeHealth asks one disk for its health log. Opening it with no access rights
// allows questions about the device and neither reads nor writes its contents.
func nvmeHealth(disk string) (NVMeHealth, bool) {
	n, err := strconv.ParseUint(disk, 10, 16)
	if err != nil {
		return NVMeHealth{}, false
	}
	path, err := syscall.UTF16PtrFromString(`\\.\PhysicalDrive` + strconv.FormatUint(n, 10))
	if err != nil {
		return NVMeHealth{}, false
	}
	f, err := syscall.CreateFile(path, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return NVMeHealth{}, false
	}
	defer syscall.CloseHandle(f)
	in, out := nvmeRequest(), make([]byte, 4096)
	var got uint32
	if err := syscall.DeviceIoControl(f, ioctlStorageQueryProperty, &in[0], uint32(len(in)), &out[0], uint32(len(out)), &got, nil); err != nil {
		return NVMeHealth{}, false // not an NVMe drive, or its driver won't pass this on
	}
	return parseNVMe(out[:min(int(got), len(out))])
}

// Read counts what the hardware reported to Windows as errors. One of these can
// be harmless, so it is a fact for whoever looks closer and never a warning.
func (h HardwareErrors) Read(ctx context.Context) Reading {
	const script = `$t=(Get-Date).AddDays(-30);$o=(Get-WinEvent -LogName System -Oldest -MaxEvents 1 -ErrorAction Stop).TimeCreated;if($o -gt $t){$t=$o};` +
		`try{$n=@(Get-WinEvent -FilterHashtable @{LogName='System';ProviderName='Microsoft-Windows-WHEA-Logger';StartTime=$t} -ErrorAction Stop).Count}` +
		`catch{if($_.FullyQualifiedErrorId -notlike 'NoMatchingEventsFound,*'){throw};$n=0};` +
		`ConvertTo-Json -Compress @{since=$t.ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ');events=$n}`
	out, err := runLiteral(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	if err != nil {
		return Fail(h.Name(), err)
	}
	var p HardwareErrorsPayload
	if err := json.Unmarshal([]byte(out), &p); err != nil || p.Since == "" {
		return Fail(h.Name(), err)
	}
	return ok(h.Name(), p, "info", false)
}
