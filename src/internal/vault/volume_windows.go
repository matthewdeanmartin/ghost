//go:build windows

package vault

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// MoveFile refuses to replace a destination even if it appeared after Lstat.
func publish(pending, path string) error {
	from, e := windows.UTF16PtrFromString(pending)
	if e != nil {
		return e
	}
	to, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return e
	}
	return windows.MoveFile(from, to)
}

func volumes() []Volume {
	out := []Volume{}
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return out
	}
	for i := 2; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		root := fmt.Sprintf("%c:\\", 'A'+i)
		ptr, _ := windows.UTF16PtrFromString(root)
		if windows.GetDriveType(ptr) != windows.DRIVE_REMOVABLE {
			continue
		}
		var serial uint32
		var free uint64
		if windows.GetVolumeInformation(ptr, nil, 0, &serial, nil, nil, nil, 0) != nil || serial == 0 {
			continue
		}
		if windows.GetDiskFreeSpaceEx(ptr, &free, nil, nil) != nil {
			continue
		}
		out = append(out, Volume{ID: fmt.Sprintf("%s-%08x", root[:1], serial), Drive: root[:2], FreeMiB: int(free >> 20), root: root, serial: serial})
	}
	return out
}
