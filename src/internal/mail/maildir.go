// Package mail writes the ghost's letters as files Thunderbird can read.
//
// The ghost writes RFC-5322 messages into a Maildir tree. Thunderbird does NOT
// read that tree (tested 2026-12-10: it reads only a folder's cur/ and misses
// files added after it indexes a folder); it fetches the letters over POP3
// from the post office (internal/postoffice, S46), which serves this same
// Maildir. The post office delivers only on this machine: the ghost still
// cannot send mail off it, which the charter forbids anyway.
package mail

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Maildir struct {
	Root string // .../mail
	// Host is the literal token used in unique filenames. It is NOT the real
	// hostname: a hostname is an operator trace and this repo is public
	// (CONTRIBUTING.md). "ghost" is deliberate, not a placeholder to fill in.
	Host string
}

func New(root string) *Maildir {
	return &Maildir{Root: root, Host: "ghost"}
}

// Ensure creates tmp/, new/ and cur/.
func (m *Maildir) Ensure() error {
	for _, d := range []string{"tmp", "new", "cur"} {
		if err := os.MkdirAll(filepath.Join(m.Root, d), 0o700); err != nil {
			return fmt.Errorf("maildir: %w", err)
		}
	}
	return nil
}

// sanitizeHeader strips CR and LF from a header value.
//
// This is header-injection defence. A header value reaches this function from
// sensor data -- a volume label, eventually an SSID -- which is
// attacker-controllable text. A newline in it would let that text forge
// additional headers or start the body early. Folding is not attempted; a long
// subject is simply long.
func sanitizeHeader(v string) string {
	v = strings.ReplaceAll(v, "\r", " ")
	v = strings.ReplaceAll(v, "\n", " ")
	return strings.TrimSpace(v)
}

var counter int

// Deliver writes the letter atomically and returns the path in new/.
//
// THE PROTOCOL MATTERS. Write to tmp/, fsync, rename into new/. Writing
// straight into new/ lets Thunderbird read a half-written message -- the
// failure is rare, intermittent, and looks like a corrupt mailbox.
func (m *Maildir) Deliver(l Letter) (string, error) {
	if err := m.Ensure(); err != nil {
		return "", err
	}
	counter++
	unique := fmt.Sprintf("%d.%d_%d.%s", time.Now().Unix(), os.Getpid(), counter, m.Host)
	data, err := l.Bytes()
	if err != nil {
		return "", err
	}
	return m.publish(unique, data)
}

// PublishQueued retries the same exact bytes under the same opaque name.
// The run lock serializes writers and our POP server retains delivered files.
func (m *Maildir) PublishQueued(id string, data []byte) (string, error) {
	if err := m.Ensure(); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%x.ghost", sha256.Sum256([]byte(id)))
	for _, dir := range []string{"new", "cur"} {
		p := filepath.Join(m.Root, dir, name)
		existing, e := os.ReadFile(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		if !bytes.Equal(existing, data) {
			return "", fmt.Errorf("conflicting delivery for queued message")
		}
		return p, nil
	}
	return m.publish(name, data)
}
func (m *Maildir) publish(unique string, data []byte) (string, error) {
	tmpPath := filepath.Join(m.Root, "tmp", unique)
	newPath := filepath.Join(m.Root, "new", unique)

	f, err := os.CreateTemp(filepath.Dir(tmpPath), "letter-*")
	if err != nil {
		return "", fmt.Errorf("maildir: create tmp: %w", err)
	}
	tmpPath = f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return "", fmt.Errorf("maildir: write: %w", err)
	}
	// fsync before the rename. Without it a power loss can leave a
	// zero-length file in new/, which is a visible empty letter.
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return "", fmt.Errorf("maildir: fsync: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("maildir: close: %w", err)
	}
	// Rename within one filesystem is atomic: the file appears in new/ whole
	// or not at all. On Windows this is MoveFileEx, which is atomic for a
	// same-volume move onto a non-existent target.
	if err := os.Rename(tmpPath, newPath); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("maildir: rename into new/: %w", err)
	}
	return newPath, nil
}
