package postoffice

import (
	"context"
	"errors"
	"net"
	"net/smtp"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/mail"
)

func office(t *testing.T) (*Office, string, string) {
	t.Helper()
	d := t.TempDir()
	o := &Office{Recipient: "You@example.invalid", RecipientBox: filepath.Join(d, "mail"), GhostBox: filepath.Join(d, "inbox")}
	return o, serve(t, o, o.smtp), serve(t, o, o.pop3)
}

func serve(t *testing.T, o *Office, f func(net.Conn)) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	for _, b := range []string{o.RecipientBox, o.GhostBox} {
		ensure(b)
	}
	go o.accept(ln, f)
	return ln.Addr().String()
}

func files(t *testing.T, root string) []string {
	t.Helper()
	ents, _ := os.ReadDir(filepath.Join(root, "new"))
	var out []string
	for _, e := range ents {
		b, _ := os.ReadFile(filepath.Join(root, "new", e.Name()))
		out = append(out, string(b))
	}
	return out
}

func TestSMTPDeliversOnlyOnThisMachine(t *testing.T) {
	o, sa, _ := office(t)
	msg := "From: you@example.invalid\r\nTo: ghost@localhost\r\nSubject: hi\r\n\r\nline one\r\n.starts with a dot\r\n"
	if err := smtp.SendMail(sa, nil, "you@example.invalid", []string{"ghost@localhost"}, []byte(msg)); err != nil {
		t.Fatal(err)
	}
	got := files(t, o.GhostBox)
	if len(got) != 1 || !strings.HasSuffix(got[0], msg) || !strings.HasPrefix(got[0], "Return-Path: <you@example.invalid>\r\nReceived: by ghost post office") {
		t.Fatalf("ghost's inbox: %q", got)
	}
	if err := smtp.SendMail(sa, nil, "you@example.invalid", []string{"you@example.invalid"}, []byte(msg)); err != nil {
		t.Fatal(err)
	}
	if len(files(t, o.RecipientBox)) != 1 {
		t.Error("the owner's copy is missing")
	}
	err := smtp.SendMail(sa, nil, "you@example.invalid", []string{"someone@example.invalid"}, []byte(msg))
	var pe *textproto.Error
	if !errors.As(err, &pe) || pe.Code != 550 {
		t.Errorf("a foreign recipient: %v", err)
	}
}

func TestSMTPRefusesAnOversizeMessage(t *testing.T) {
	o, sa, _ := office(t)
	big := "Subject: big\r\n\r\n" + strings.Repeat("x", MaxMessage+10) + "\r\n"
	err := smtp.SendMail(sa, nil, "a@localhost", []string{GhostAddress}, []byte(big))
	var pe *textproto.Error
	if !errors.As(err, &pe) || pe.Code != 552 {
		t.Errorf("oversize: %v", err)
	}
	if len(files(t, o.GhostBox)) != 0 {
		t.Error("delivered anyway")
	}
}

func pop(t *testing.T, addr string) *textproto.Conn {
	t.Helper()
	c, err := textproto.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.ReadLine()
	return c
}

func cmd(t *testing.T, c *textproto.Conn, line string) string {
	t.Helper()
	c.PrintfLine("%s", line)
	r, err := c.ReadLine()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPOP3ServesTheOwnersLettersAndKeepsThem(t *testing.T) {
	o, _, pa := office(t)
	letter := "From: ghost@localhost\r\nSubject: hello\r\n\r\nfirst\r\n.dot line\r\nlast\r\n"
	p, _ := deliver(o.RecipientBox, []byte(letter))
	c := pop(t, pa)
	if r := cmd(t, c, "USER stranger"); !strings.HasPrefix(r, "-ERR") {
		t.Errorf("stranger: %s", r)
	}
	cmd(t, c, "USER owner")
	if r := cmd(t, c, "PASS anything"); r != "+OK 1 messages" {
		t.Fatalf("pass: %s", r)
	}
	if r := cmd(t, c, "UIDL 1"); r != "+OK 1 "+filepath.Base(p) {
		t.Errorf("uidl: %s", r)
	}
	if r := cmd(t, c, "LIST 1"); r != "+OK 1 "+itoa(len(letter)) {
		t.Errorf("list: %s", r)
	}
	cmd(t, c, "RETR 1")
	body, err := c.ReadDotBytes()
	if err != nil || string(body) != strings.ReplaceAll(letter, "\r\n", "\n") {
		t.Errorf("retr: %q %v", body, err)
	}
	cmd(t, c, "TOP 1 1")
	head, _ := c.ReadDotBytes()
	if string(head) != "From: ghost@localhost\nSubject: hello\n\nfirst\n" {
		t.Errorf("top: %q", head)
	}
	if r := cmd(t, c, "DELE 1"); !strings.HasPrefix(r, "+OK") {
		t.Errorf("dele: %s", r)
	}
	cmd(t, c, "QUIT")
	if _, err := os.Stat(p); err != nil {
		t.Error("DELE removed the letter")
	}
}

func TestReaderFetchesMultipartGhostLetter(t *testing.T) {
	o, _, addr := office(t)
	_, err := mail.New(o.RecipientBox).Deliver(mail.Letter{From: "Ghost <ghost@localhost>", To: o.Recipient, Subject: "[ghost] test letter", MessageID: "example@localhost", Date: time.Now(), Body: "A note.\n.dotted line"})
	if err != nil {
		t.Fatal(err)
	}
	client := pop(t, addr)
	cmd(t, client, "USER reader")
	if line := cmd(t, client, "PASS example"); line != "+OK 1 messages" {
		t.Fatal(line)
	}
	if line := cmd(t, client, "RETR 1"); !strings.HasPrefix(line, "+OK") {
		t.Fatal(line)
	}
	raw, err := client.ReadDotBytes()
	if err != nil {
		t.Fatal(err)
	}
	subject, text, err := mail.ReadLetter(string(raw))
	if err != nil || subject != "[unit test] [ghost] test letter" || !strings.Contains(text, "\n.dotted line") || !strings.Contains(text, "How to respond") || !strings.Contains(string(raw), "text/html; charset=utf-8") {
		t.Fatal(subject, text, err)
	}
}

func TestARefusedPeerGetsNoGreeting(t *testing.T) {
	o, _, _ := office(t)
	o.Check = func(net.Addr, net.Addr) error { return errors.New("another user") }
	addr := serve(t, o, o.pop3)
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	b := make([]byte, 10)
	if n, _ := c.Read(b); n != 0 {
		t.Errorf("greeted a refused peer: %q", b[:n])
	}
}

func TestStartServesOnLoopback(t *testing.T) {
	o, _, _ := office(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	sp := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	ln, _ = net.Listen("tcp", "127.0.0.1:0")
	pp := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	if err := o.Start(ctx, sp, pp); err != nil {
		t.Fatal(err)
	}
	c := pop(t, net.JoinHostPort("127.0.0.1", itoa(pp)))
	if r := cmd(t, c, "QUIT"); r != "+OK bye" {
		t.Error(r)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestReaderLoginAndMailboxCompatibility(t *testing.T) {
	o := Office{Recipient: "alex@example.invalid", RecipientBox: "out", GhostBox: "in"}
	for _, alias := range []string{"reader", "owner", "ALEX@example.invalid"} {
		if !o.isReader(alias) {
			t.Fatal(alias)
		}
	}
	for _, addr := range []string{"reader@localhost", "owner@localhost", "ALEX@example.invalid"} {
		if dir, ok := o.mailbox(addr); !ok || dir != "out" {
			t.Fatal(addr)
		}
	}
	if o.isReader("someone") || o.isReader("") {
		t.Fatal("unknown mailbox")
	}
}
