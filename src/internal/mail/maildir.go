// Package mail writes the ghost's letters as files Thunderbird can read.
//
// There is no SMTP, no server, no port, no daemon and no credential. The ghost
// writes RFC-5322 messages into a Maildir tree and Thunderbird picks them up as
// a Local Folder. A pleasant consequence: the ghost physically cannot send mail
// off the machine, which the charter forbids anyway.
//
// OPERATOR SETUP, ONE TIME: Thunderbird must be using the Maildir store BEFORE
// the local account is created --
//
//	Config Editor -> mail.serverDefaultStoreContractID
//	              -> @mozilla.org/msgstore/maildirstore;1
//
// An account created while mbox was the default will ignore new files forever.
// This is the most likely cause of "the ghost does not work" when the ghost is
// working perfectly.
package mail

import (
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

type Letter struct {
	MessageID string // without angle brackets
	From      string
	To        string
	Subject   string
	Date      time.Time
	Body      string
}

// Bytes renders the message. CRLF line endings, as RFC 5322 requires.
func (l Letter) Bytes() []byte {
	var b strings.Builder
	w := func(k, v string) {
		b.WriteString(k)
		b.WriteString(": ")
		b.WriteString(sanitizeHeader(v))
		b.WriteString("\r\n")
	}
	// Date carries the real local offset. A UTC-stamped letter displays at the
	// wrong time in Thunderbird, which makes a 3am disk alert look like noon.
	w("Date", l.Date.Format(time.RFC1123Z))
	w("From", l.From)
	w("To", l.To)
	w("Subject", l.Subject)
	w("Message-ID", "<"+strings.Trim(l.MessageID, "<>")+">")
	w("MIME-Version", "1.0")
	w("Content-Type", "text/plain; charset=utf-8")
	w("Content-Transfer-Encoding", "8bit")
	// Marks the letter as automatic so a mail client does not offer to reply
	// and so filters can act on it.
	w("Auto-Submitted", "auto-generated")
	w("X-Ghost-Generated", "1")
	b.WriteString("\r\n")
	body := strings.ReplaceAll(l.Body, "\r\n", "\n")
	b.WriteString(strings.ReplaceAll(body, "\n", "\r\n"))
	if !strings.HasSuffix(b.String(), "\r\n") {
		b.WriteString("\r\n")
	}
	return []byte(b.String())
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
	tmpPath := filepath.Join(m.Root, "tmp", unique)
	newPath := filepath.Join(m.Root, "new", unique)

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", fmt.Errorf("maildir: create tmp: %w", err)
	}
	data := l.Bytes()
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
