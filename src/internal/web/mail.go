package web

import (
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/mail"
)

// The mail page is DELIBERATELY NOT A MAIL CLIENT. The operator's instruction
// was "don't reinvent gmail, it should be pretty bare bones but readable" --
// so there is no threading, no search, no compose, no unread count, no
// pagination. A flat list of letters with their text, newest first. Every one
// of those omitted features would be a second implementation of something
// Thunderbird already does better, reading the same Maildir.
//
// READ-ONLY, and that is not an omission either: a page that could mark, move
// or delete would be a second writer to a spool Thunderbird also writes, and
// two writers to one Maildir is how it gets corrupted.

// Letter is one message in the Maildir.
type Letter struct {
	File    string
	Subject string
	Date    time.Time
	Body    string
	Folder  string
}

// Prefer the decoded plain-text part. Keep a malformed historical letter readable.
func splitMessage(raw string) (subject, body string) {
	if subject, body, err := mail.ReadLetter(raw); err == nil {
		return subject, body
	}
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	i := strings.Index(raw, "\n\n")
	head := raw
	if i >= 0 {
		head, body = raw[:i], strings.TrimSpace(raw[i+2:])
	}
	for _, line := range strings.Split(head, "\n") {
		if strings.HasPrefix(strings.ToLower(line), "subject:") {
			subject = strings.TrimSpace(line[len("subject:"):])
			break
		}
	}
	if subject == "" {
		subject = "(no subject)"
	}
	return subject, body
}
