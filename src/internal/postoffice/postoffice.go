// Package postoffice is the ghost's mail server: SMTP in, POP3 out, on
// 127.0.0.1 only, for the processes of one Windows user (S46).
//
// It exists because Thunderbird cannot read a Maildir another program writes
// (tested 2026-12-10, spec/sprints/S46-post-office.md). It delivers only to
// mailboxes on this machine and holds no code that dials out: the ghost still
// cannot send mail off the machine.
//
// Every mailbox is a Maildir. The correspondent's is the one the ghost has always
// written letters into; the ghost's own is where the correspondent's replies land
// (S33).
package postoffice

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/web"
)

// MaxMessage is the largest message SMTP accepts.
const MaxMessage = 10 << 20

// GhostAddress is the ghost's own address: the From of every letter.
const GhostAddress = "ghost@localhost"

// Office is one post office: production's or the canary's.
type Office struct {
	Recipient    string // the recipient's address ($GHOST_RECIPIENT)
	RecipientBox string // Maildir root: letters sent to the recipient
	GhostBox     string // Maildir root: incoming letters to Ghost
	// Check vets each connection before the greeting; nil admits everyone
	// (tests only). In production it is the same-user peer check.
	Check func(local, remote net.Addr) error
	Logf  func(format string, a ...any)
}

func (o *Office) logf(f string, a ...any) {
	if o.Logf != nil {
		o.Logf(f, a...)
	}
}

// mailbox maps a recipient address to a Maildir root.
func (o *Office) mailbox(addr string) (string, bool) {
	a := strings.ToLower(strings.TrimSpace(addr))
	switch {
	case a == "":
		return "", false
	case a == strings.ToLower(o.Recipient), a == "reader@localhost", a == "owner@localhost":
		return o.RecipientBox, true
	case a == GhostAddress:
		return o.GhostBox, true
	}
	return "", false
}

// Start binds SMTP and POP3 on 127.0.0.1 and serves them in the background
// until ctx is done. A port that cannot be bound is returned at once; the
// caller decides whether that is fatal.
func (o *Office) Start(ctx context.Context, smtpPort, popPort int) error {
	for _, box := range []string{o.RecipientBox, o.GhostBox} {
		if err := ensure(box); err != nil {
			return err
		}
	}
	// The host is the site's compiled-in constant, never config or a flag.
	sl, err := net.Listen("tcp", net.JoinHostPort(web.Loopback, strconv.Itoa(smtpPort)))
	if err != nil {
		return fmt.Errorf("post office: smtp: %w", err)
	}
	pl, err := net.Listen("tcp", net.JoinHostPort(web.Loopback, strconv.Itoa(popPort)))
	if err != nil {
		sl.Close()
		return fmt.Errorf("post office: pop3: %w", err)
	}
	go func() { <-ctx.Done(); sl.Close(); pl.Close() }()
	go o.accept(sl, o.smtp)
	go o.accept(pl, o.pop3)
	return nil
}

func (o *Office) accept(ln net.Listener, serve func(net.Conn)) {
	for {
		c, err := ln.Accept()
		if err != nil {
			if !errors.Is(err, net.ErrClosed) {
				o.logf("post office: %v", err)
			}
			return
		}
		go func() {
			defer c.Close()
			if o.Check != nil {
				if err := o.Check(c.LocalAddr(), c.RemoteAddr()); err != nil {
					o.logf("post office: refused %s: %v", c.RemoteAddr(), err)
					return
				}
			}
			serve(c)
		}()
	}
}

func ensure(root string) error {
	for _, d := range []string{"tmp", "new", "cur"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o700); err != nil {
			return fmt.Errorf("post office: %w", err)
		}
	}
	return nil
}

var seq atomic.Int64

// deliver writes a message into a Maildir: tmp/ first, then a rename into
// new/, so a reader never sees half a message.
func deliver(root string, msg []byte) (string, error) {
	if err := ensure(root); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%d.%d_%d.postoffice", time.Now().Unix(), os.Getpid(), seq.Add(1))
	tmp := filepath.Join(root, "tmp", name)
	if err := os.WriteFile(tmp, msg, 0o600); err != nil {
		return "", err
	}
	dst := filepath.Join(root, "new", name)
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return dst, nil
}

// crlf normalises line endings to CRLF.
func crlf(b []byte) []byte {
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	return []byte(strings.ReplaceAll(s, "\n", "\r\n"))
}
