//go:build windows

package vault

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows may return the on-disk spelling of a temp directory.
// Reject reparse points even when the target differs only by case.
func samePath(resolved, path string) bool {
	// EvalSymlinks also expands Windows short names. Require the same
	// file identity for aliases, then still check every component of the
	// original path for junctions and other redirections.
	if !strings.EqualFold(resolved, path) {
		original, err := os.Lstat(path)
		if err != nil {
			return false
		}
		target, err := os.Lstat(resolved)
		if err != nil || !os.SameFile(original, target) {
			return false
		}
	}
	for {
		p, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return false
		}
		attr, err := windows.GetFileAttributes(p)
		if err != nil || attr&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return false
		}
		parent := filepath.Dir(path)
		if parent == path {
			return true
		}
		path = parent
	}
}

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
		var free, total uint64
		if windows.GetVolumeInformation(ptr, nil, 0, &serial, nil, nil, nil, 0) != nil || serial == 0 {
			continue
		}
		if windows.GetDiskFreeSpaceEx(ptr, &free, &total, nil) != nil {
			continue
		}
		out = append(out, Volume{capacity: total, ID: fmt.Sprintf("%s-%08x", root[:1], serial), Drive: root[:2], FreeMiB: int(free >> 20), root: root, serial: serial})
	}
	return out
}

func householdRoots() []sourceRoot {
	var roots []sourceRoot
	for _, x := range []struct {
		name string
		id   *windows.KNOWNFOLDERID
	}{
		{"Desktop", windows.FOLDERID_Desktop}, {"Downloads", windows.FOLDERID_Downloads}, {"Documents", windows.FOLDERID_Documents}, {"Pictures", windows.FOLDERID_Pictures}} {
		path, err := windows.KnownFolderPath(x.id, 0)
		if err != nil || strings.HasPrefix(path, "\\\\") {
			path = ""
		}
		roots = append(roots, sourceRoot{x.name, path})
	}
	return roots
}
func available(st os.FileInfo) bool {
	data, ok := st.Sys().(*syscall.Win32FileAttributeData)
	return ok && data.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_OFFLINE|windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_SYSTEM|0x40000|0x400000) == 0
}

func protect(b []byte) ([]byte, error)   { return dpapi(b, true) }
func unprotect(b []byte) ([]byte, error) { return dpapi(b, false) }
func dpapi(b []byte, seal bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("missing secret")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var e error
	if seal {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if e != nil {
		return nil, e
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	raw := unsafe.Slice(out.Data, out.Size)
	defer clear(raw)
	return append([]byte(nil), raw...), nil
}
