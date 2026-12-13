//go:build !windows

package runlock

import (
	"errors"
	"os"
	"syscall"
)

// openExclusive uses flock on non-Windows. The ghost targets Windows, but
// keeping this file means the package (and its tests) build on a dev machine
// or in CI on Linux.
func openExclusive(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrHeld
		}
		return nil, err
	}
	return f, nil
}
