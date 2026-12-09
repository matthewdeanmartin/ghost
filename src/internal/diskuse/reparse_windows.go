//go:build windows

package diskuse

import (
	"io/fs"
	"syscall"
)

// reparse reports a Windows reparse point: a symlink, a junction (the profile
// is full of them, and "Application Data" points back at its own parent), a
// mount point or a cloud placeholder. None is ever entered. Read from the
// file attributes, because how Go's mode bits describe junctions changed in
// Go 1.23 and this must not depend on which toolchain built it.
func reparse(fi fs.FileInfo) bool {
	if fi.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
		return true
	}
	if a, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return a.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
	}
	return false
}
