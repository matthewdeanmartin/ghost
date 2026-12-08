// Package runlog appends one line per event to a rotating text file.
//
// The ghost runs unattended, so a failure that only ever appeared on stdout is
// a failure nobody sees. This is the file to read first when a scheduled run
// goes wrong and `ghost doctor` looks healthy.
package runlog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	maxBytes = 5 << 20 // rotate at 5 MB
	keep     = 3       // ghost.log, .1, .2
)

type Logger struct {
	mu   sync.Mutex
	path string
	f    *os.File
	tee  bool // also write to stdout, for interactive runs
}

func Open(dir string, tee bool) (*Logger, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	l := &Logger{path: filepath.Join(dir, "ghost.log"), tee: tee}
	if err := l.reopen(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Logger) reopen() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	l.f = f
	return nil
}

// rotate is checked on write rather than on open, because a long-lived process
// could otherwise grow one file without bound. The ghost is short-lived, but
// the admin site (S5) will not be.
func (l *Logger) rotateIfBig() {
	st, err := l.f.Stat()
	if err != nil || st.Size() < maxBytes {
		return
	}
	l.f.Close()
	// Shift ghost.log.1 -> .2, .log -> .1, dropping the oldest.
	for i := keep - 1; i >= 1; i-- {
		os.Rename(fmt.Sprintf("%s.%d", l.path, i), fmt.Sprintf("%s.%d", l.path, i+1))
	}
	os.Rename(l.path, l.path+".1")
	l.reopen()
}

// Logf writes one timestamped line. Newlines in the message are flattened so
// one event is always one line -- a log a human greps is worth more than a log
// that preserves a model's paragraph breaks.
func (l *Logger) Logf(format string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := strings.ReplaceAll(fmt.Sprintf(format, a...), "\n", " ")
	line := time.Now().UTC().Format(time.RFC3339) + " " + msg + "\n"
	if l.f != nil {
		l.rotateIfBig()
		l.f.WriteString(line)
	}
	if l.tee {
		fmt.Print("  " + msg + "\n")
	}
}

func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	return l.f.Close()
}
