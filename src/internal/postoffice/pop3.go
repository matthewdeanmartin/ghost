package postoffice

import (
	"bytes"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// popLimit is the most messages one POP3 session lists: the newest.
const popLimit = 2000

type popMsg struct {
	uid  string
	path string
	size int64
}

// pop3 serves one POP3 session (RFC 1939) on the correspondent's mailbox. It never
// deletes: DELE is answered and the file stays, because the mailbox is the
// record the admin site shows. Thunderbird is set to leave mail on the server.
func (o *Office) pop3(c net.Conn) {
	tp := textproto.NewConn(c)
	ok := func(msg string) { tp.PrintfLine("+OK %s", msg) }
	bad := func(msg string) { tp.PrintfLine("-ERR %s", msg) }
	var user string
	var msgs []popMsg
	authed := false
	c.SetDeadline(time.Now().Add(5 * time.Minute))
	ok("ghost post office")
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return
		}
		c.SetDeadline(time.Now().Add(5 * time.Minute))
		f := strings.Fields(line)
		if len(f) == 0 {
			bad("empty command")
			continue
		}
		verb := strings.ToUpper(f[0])
		if !authed {
			switch verb {
			case "CAPA":
				ok("capabilities")
				for _, c := range []string{"USER", "UIDL", "TOP"} {
					tp.PrintfLine("%s", c)
				}
				tp.PrintfLine(".")
			case "USER":
				if len(f) == 2 && o.isReader(f[1]) {
					user = f[1]
					ok("send any password: this post office knows you by your Windows user")
				} else {
					bad("use the configured correspondence account")
				}
			case "PASS":
				if user == "" {
					bad("USER first")
					continue
				}
				msgs, err = listBox(o.RecipientBox)
				if err != nil {
					o.logf("post office: %v", err)
					bad("mailbox unreadable")
					continue
				}
				authed = true
				ok(strconv.Itoa(len(msgs)) + " messages")
			case "QUIT":
				ok("bye")
				return
			default:
				bad("log in first")
			}
			continue
		}
		n, has := msgArg(f, len(msgs))
		switch verb {
		case "STAT":
			var total int64
			for _, m := range msgs {
				total += m.size
			}
			ok(strconv.Itoa(len(msgs)) + " " + strconv.FormatInt(total, 10))
		case "LIST", "UIDL":
			field := func(i int) string {
				if verb == "UIDL" {
					return msgs[i].uid
				}
				return strconv.FormatInt(msgs[i].size, 10)
			}
			if len(f) > 1 {
				if !has {
					bad("no such message")
					continue
				}
				ok(strconv.Itoa(n+1) + " " + field(n))
				continue
			}
			ok("list follows")
			for i := range msgs {
				tp.PrintfLine("%d %s", i+1, field(i))
			}
			tp.PrintfLine(".")
		case "RETR", "TOP":
			if !has {
				bad("no such message")
				continue
			}
			b, err := os.ReadFile(msgs[n].path)
			if err != nil {
				bad("message unreadable")
				continue
			}
			if verb == "TOP" {
				lines := -1
				if len(f) == 3 {
					lines, _ = strconv.Atoi(f[2])
				}
				b = top(b, lines)
			}
			ok("message follows")
			w := tp.DotWriter()
			w.Write(bytes.ReplaceAll(crlf(b), []byte("\r\n"), []byte("\n")))
			w.Close()
		case "DELE":
			if !has {
				bad("no such message")
				continue
			}
			ok("kept: this post office does not delete")
		case "NOOP", "RSET":
			ok("")
		case "QUIT":
			ok("bye")
			return
		default:
			bad("not implemented")
		}
	}
}

func (o *Office) isReader(u string) bool {
	return strings.EqualFold(u, "reader") || strings.EqualFold(u, "owner") || (u != "" && strings.EqualFold(u, o.Recipient))
}

// msgArg reads a 1-based message number from f[1].
func msgArg(f []string, n int) (int, bool) {
	if len(f) < 2 {
		return 0, false
	}
	i, err := strconv.Atoi(f[1])
	if err != nil || i < 1 || i > n {
		return 0, false
	}
	return i - 1, true
}

// listBox lists new/ and cur/, oldest first by name, at most popLimit.
func listBox(root string) ([]popMsg, error) {
	var out []popMsg
	for _, d := range []string{"new", "cur"} {
		ents, err := os.ReadDir(filepath.Join(root, d))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			p := filepath.Join(root, d, e.Name())
			b, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			// Maildir info after ':' (never on Windows) is not part of the id.
			uid, _, _ := strings.Cut(e.Name(), ":")
			out = append(out, popMsg{uid: uid, path: p, size: int64(len(crlf(b)))})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].uid < out[j].uid })
	if len(out) > popLimit {
		out = out[len(out)-popLimit:]
	}
	return out, nil
}

// top returns the headers, the blank line and the first n body lines; n < 0
// means the whole message.
func top(b []byte, n int) []byte {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	head, body, found := bytes.Cut(b, []byte("\n\n"))
	if !found || n < 0 {
		return b
	}
	lines := bytes.SplitAfter(body, []byte("\n"))
	if n < len(lines) {
		lines = lines[:n]
	}
	return append(append(head, '\n', '\n'), bytes.Join(lines, nil)...)
}
