// Package runlock stops two ghosts running at once.
//
// Two concurrent runs would double-send letters and interleave writes.
//
// The lock is an OS-HELD FILE HANDLE, not a "file exists" flag. That
// distinction is the whole point: a crashed or killed ghost leaves a flag file
// behind forever and the ghost never runs again, whereas Windows releases a
// handle when the process dies, including on taskkill /F.
package runlock

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrHeld means another run is in progress. This is NOT an error condition for
// the caller to report as a failure: the scheduler overlapping itself is normal
// and the right response is to exit 0 quietly.
var ErrHeld = errors.New("another ghost run is in progress")

type Lock struct {
	f    *os.File
	path string
}

// Acquire takes an exclusive lock on <dir>/ghost.lock.
func Acquire(dir string) (*Lock, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("runlock: mkdir: %w", err)
	}
	path := filepath.Join(dir, "ghost.lock")
	f, err := openExclusive(path)
	if err != nil {
		if errors.Is(err, ErrHeld) {
			return nil, ErrHeld
		}
		return nil, fmt.Errorf("runlock: %w", err)
	}
	// Content is advisory only -- never read to decide whether the lock is
	// held. It exists so a human looking at the file learns something.
	f.Truncate(0)
	fmt.Fprintf(f, "pid %d\n", os.Getpid())
	return &Lock{f: f, path: path}, nil
}

// Release closes the handle. The file is left in place deliberately: deleting
// it races with another process opening it.
func (l *Lock) Release() error {
	if l == nil || l.f == nil {
		return nil
	}
	return l.f.Close()
}

func (l *Lock) Path() string { return l.path }
