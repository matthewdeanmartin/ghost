package photos

import (
	"golang.org/x/sys/windows"
	"os"
	"strings"
	"syscall"
	"time"
)

// Deny concurrent writes while reading. Verify the opened handle's actual
// location too, in case a directory changed since resolving the pathname.
func openMedia(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	var buf [32768]uint16
	n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0)
	final := ""
	if err == nil && n < uint32(len(buf)) {
		final = windows.UTF16ToString(buf[:n])
	}
	final = strings.TrimPrefix(final, `\\?\`)
	if strings.HasPrefix(final, `UNC\`) {
		final = `\\` + final[4:]
	}
	if !strings.EqualFold(final, path) {
		windows.CloseHandle(h)
		return nil, os.ErrPermission
	}
	return os.NewFile(uintptr(h), path), nil
}
func creation(st os.FileInfo) time.Time {
	if fi, ok := st.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, fi.CreationTime.Nanoseconds())
	}
	return st.ModTime()
}
