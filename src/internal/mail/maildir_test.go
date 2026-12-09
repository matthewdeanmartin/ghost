package mail

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const crlf2 = "\r\n\r\n"

func TestDeliverIsAtomic(t *testing.T) {
	root := t.TempDir()
	md := New(root)
	p, err := md.Deliver(Letter{
		MessageID: "abc@ghost.localhost", From: "ghost@localhost",
		To: "someone@example.invalid", Subject: "[ghost] info - disk",
		Date: time.Now(), Body: "all volumes healthy.\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Must land in new/, not tmp/.
	if filepath.Base(filepath.Dir(p)) != "new" {
		t.Fatalf("delivered to %s, want .../new/", p)
	}
	// tmp/ must be empty afterwards: a leftover there means a half-written
	// message could be read by Thunderbird.
	ents, _ := os.ReadDir(filepath.Join(root, "tmp"))
	if len(ents) != 0 {
		t.Fatalf("tmp/ not cleaned: %d entries", len(ents))
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		"Message-ID: <abc@ghost.localhost>",
		"Content-Type: text/plain; charset=utf-8",
		"Auto-Submitted: auto-generated",
		crlf2,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
}

// Header injection. A header value reaches us from sensor data -- a volume
// label today, an SSID in S3 -- which is attacker-controllable text. A newline
// in it would forge headers or start the body early.
func TestHeaderInjectionIsStripped(t *testing.T) {
	md := New(t.TempDir())
	p, err := md.Deliver(Letter{
		MessageID: "x@ghost.localhost", From: "ghost@localhost",
		To:      "someone@example.invalid",
		Subject: "disk\r\nBcc: attacker@example.invalid\r\n\r\nInjected body",
		Date:    time.Now(), Body: "real body\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	sep := strings.Index(s, crlf2)
	if sep < 0 {
		t.Fatal("no header/body separator")
	}
	head, body := s[:sep], s[sep+4:]

	// The property that matters is NOT "the string Bcc: is absent" -- the
	// sanitizer flattens the injection onto the Subject line, so that text
	// legitimately survives as inert subject content. What must be impossible
	// is a NEW HEADER LINE. So assert on line starts, not on substrings.
	if n := countPrefix(head, "Bcc"); n != 0 {
		t.Errorf("%d forged Bcc header lines", n)
	}
	if n := countPrefix(head, "To: "); n != 1 {
		t.Errorf("%d To: headers, want exactly 1", n)
	}
	if n := countPrefix(head, "Subject: "); n != 1 {
		t.Errorf("%d Subject: headers, want exactly 1", n)
	}
	// And the injected text must not have started the body early.
	if strings.Contains(body, "Injected body") {
		t.Error("injected text reached the body")
	}
	if !strings.Contains(body, "real body") {
		t.Error("real body lost")
	}
}

func countPrefix(head, prefix string) int {
	n := 0
	for _, line := range strings.Split(head, "\r\n") {
		if strings.HasPrefix(line, prefix) {
			n++
		}
	}
	return n
}

// The filename must not leak the real hostname: this repo is public and a
// hostname is an operator trace (CONTRIBUTING.md).
func TestUniqueNameCarriesNoHostname(t *testing.T) {
	md := New(t.TempDir())
	if md.Host != "ghost" {
		t.Fatalf("Host = %q; must be a fixed non-identifying token", md.Host)
	}
	host, _ := os.Hostname()
	p, err := md.Deliver(Letter{MessageID: "y@ghost.localhost", Date: time.Now(), Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if host != "" && strings.Contains(filepath.Base(p), host) {
		t.Fatalf("filename %q contains the real hostname", filepath.Base(p))
	}
}

func TestDeliverTwiceGivesDistinctFiles(t *testing.T) {
	md := New(t.TempDir())
	a, err := md.Deliver(Letter{MessageID: "a@g", Date: time.Now(), Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := md.Deliver(Letter{MessageID: "b@g", Date: time.Now(), Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two letters collided on one filename")
	}
}
