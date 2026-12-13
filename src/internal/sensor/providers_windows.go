package sensor

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32            = syscall.NewLazyDLL("kernel32.dll")
	procGetLogicalDrvs  = kernel32.NewProc("GetLogicalDriveStringsW")
	procGetDriveType    = kernel32.NewProc("GetDriveTypeW")
	procGetDiskFreeSpcE = kernel32.NewProc("GetDiskFreeSpaceExW")
)

const driveFixed = 3 // DRIVE_FIXED

func fixedDrives() ([]string, error) {
	buf := make([]uint16, 256)
	n, _, err := procGetLogicalDrvs.Call(uintptr(len(buf)),
		uintptr(unsafe.Pointer(&buf[0])))
	if n == 0 {
		return nil, fmt.Errorf("GetLogicalDriveStrings: %w", err)
	}
	var out []string
	// The result is a run of NUL-terminated strings ending in a double NUL.
	start := 0
	for i := 0; i < int(n); i++ {
		if buf[i] != 0 {
			continue
		}
		if i > start {
			root := syscall.UTF16ToString(buf[start:i])
			if driveType(root) == driveFixed {
				out = append(out, root)
			}
		}
		start = i + 1
	}
	return out, nil
}

func driveType(root string) uint32 {
	p, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return 0
	}
	t, _, _ := procGetDriveType.Call(uintptr(unsafe.Pointer(p)))
	return uint32(t)
}

// VolumeSpace is a volume's free and total bytes (root like `C:\`), for callers outside
// this package that need the same reading the disk sensor takes.
func VolumeSpace(root string) (free, total uint64, err error) { return diskFreeSpace(root) }

func diskFreeSpace(root string) (freeBytes, totalBytes uint64, err error) {
	p, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return 0, 0, err
	}
	var freeAvail, total, totalFree uint64
	r, _, e := procGetDiskFreeSpcE.Call(
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&freeAvail)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&totalFree)))
	if r == 0 {
		return 0, 0, e
	}
	// freeAvail (free to THIS user, quota-aware) is the honest number for
	// "can I write here", so it is what we report.
	return freeAvail, total, nil
}

// processNames lists running executables, from the Windows process table
// (no subprocess).
func processNames() ([]string, error) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(snap)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var names []string
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		names = append(names, syscall.UTF16ToString(e.ExeFile[:]))
	}
	return names, nil
}
