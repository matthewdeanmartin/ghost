//go:build windows

package runlock

import (
	"os"
	"syscall"
)

// openExclusive opens the lock file with dwShareMode = 0, so no other process
// can open it at all until this handle closes.
//
// Deliberately NOT using LockFileEx: a share-mode-0 CreateFile is simpler and
// the handle release on process death is exactly the semantics wanted.
func openExclusive(path string) (*os.File, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(
		p,
		syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		0, // share with nobody
		nil,
		syscall.OPEN_ALWAYS,
		syscall.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		// ERROR_SHARING_VIOLATION (32) is the expected "someone else has it".
		if errno, ok := err.(syscall.Errno); ok && errno == 32 {
			return nil, ErrHeld
		}
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}
