package postoffice

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"strings"
	"time"
)

// smtp serves one SMTP session: enough of RFC 5321 for Thunderbird to hand
// over a message, and nothing that relays.
func (o *Office) smtp(c net.Conn) {
	tp := textproto.NewConn(c)
	say := func(code int, msg string) { tp.PrintfLine("%d %s", code, msg) }
	var from string
	var to []string
	mail := false
	reset := func() { from, to, mail = "", nil, false }
	c.SetDeadline(time.Now().Add(5 * time.Minute))
	say(220, "ghost post office, local delivery only")
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return
		}
		c.SetDeadline(time.Now().Add(5 * time.Minute))
		verb, arg, _ := strings.Cut(line, " ")
		switch strings.ToUpper(verb) {
		case "EHLO":
			tp.PrintfLine("250-ghost post office")
			tp.PrintfLine("250-SIZE %d", MaxMessage)
			tp.PrintfLine("250 8BITMIME")
		case "HELO":
			say(250, "ghost post office")
		case "MAIL":
			a, ok := pathArg(arg, "FROM:")
			if !ok {
				say(501, "syntax: MAIL FROM:<address>")
				continue
			}
			reset()
			from, mail = a, true
			say(250, "ok")
		case "RCPT":
			a, ok := pathArg(arg, "TO:")
			if !ok {
				say(501, "syntax: RCPT TO:<address>")
				continue
			}
			if !mail {
				say(503, "MAIL first")
				continue
			}
			if _, local := o.mailbox(a); !local {
				say(550, "this post office delivers only on this machine")
				continue
			}
			to = append(to, a)
			say(250, "ok")
		case "DATA":
			if len(to) == 0 {
				say(503, "no recipients")
				continue
			}
			say(354, "end with <CRLF>.<CRLF>")
			dr := tp.DotReader()
			body, err := io.ReadAll(io.LimitReader(dr, MaxMessage+1))
			if err != nil {
				return
			}
			if len(body) > MaxMessage {
				io.Copy(io.Discard, dr) // drain to the final dot
				say(552, "message larger than 10 MB")
				reset()
				continue
			}
			if err := o.deliverAll(from, to, body); err != nil {
				o.logf("post office: %v", err)
				say(451, "could not deliver; try again")
			} else {
				say(250, "delivered")
			}
			reset()
		case "RSET":
			reset()
			say(250, "ok")
		case "NOOP":
			say(250, "ok")
		case "QUIT":
			say(221, "bye")
			return
		default:
			say(502, "not implemented")
		}
	}
}

// deliverAll writes one copy per distinct mailbox, with a Received header.
func (o *Office) deliverAll(from string, to []string, body []byte) error {
	done := map[string]bool{}
	for _, a := range to {
		box, _ := o.mailbox(a)
		if done[box] {
			continue
		}
		done[box] = true
		var b bytes.Buffer
		fmt.Fprintf(&b, "Return-Path: <%s>\r\n", from)
		fmt.Fprintf(&b, "Received: by ghost post office for <%s>; %s\r\n", a, time.Now().Format(time.RFC1123Z))
		b.Write(crlf(body))
		if _, err := deliver(box, b.Bytes()); err != nil {
			return err
		}
	}
	return nil
}

// pathArg reads "FROM:<a@b> SIZE=1" or "TO:<a@b>" and returns a@b.
func pathArg(arg, prefix string) (string, bool) {
	if len(arg) < len(prefix) || !strings.EqualFold(arg[:len(prefix)], prefix) {
		return "", false
	}
	rest := strings.TrimSpace(arg[len(prefix):])
	if !strings.HasPrefix(rest, "<") {
		f := strings.Fields(rest)
		if len(f) == 0 {
			return "", false
		}
		return f[0], true
	}
	end := strings.Index(rest, ">")
	if end < 0 {
		return "", false
	}
	return rest[1:end], true
}
