package mail

import (
	"bytes"
	"encoding/base64"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	netmail "net/mail"
	"regexp"
	"strings"
	"time"
)

// MaxReplyBody caps what is kept of a reply, in characters (GHOST.md §12).
const MaxReplyBody = 4000

// Reply is what S33 keeps of a message to the ghost: text only.
type Reply struct {
	MessageID string
	InReplyTo string
	From      string // the bare address, lower case
	Subject   string
	Date      time.Time // zero if absent
	Body      string    // what the sender wrote: no quoting, no HTML, capped
}

// ParseReply reads a message as data. Attachments are never parsed: only the
// first text/plain part is read, or text/html reduced to text when there is
// no plain part.
func ParseReply(raw []byte) (Reply, error) {
	m, err := netmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return Reply{}, err
	}
	dec := new(mime.WordDecoder)
	head := func(k string) string {
		v := m.Header.Get(k)
		if d, err := dec.DecodeHeader(v); err == nil {
			v = d
		}
		return strings.TrimSpace(v)
	}
	r := Reply{
		MessageID: strings.Trim(head("Message-Id"), "<> "),
		InReplyTo: strings.Trim(head("In-Reply-To"), "<> "),
		Subject:   head("Subject"),
	}
	if a, err := netmail.ParseAddress(head("From")); err == nil {
		r.From = strings.ToLower(a.Address)
	}
	if d, err := m.Header.Date(); err == nil {
		r.Date = d
	}
	text, isHTML := body(m.Header.Get("Content-Type"), m.Header.Get("Content-Transfer-Encoding"), m.Body, 0, 1<<20)
	if isHTML {
		text = htmlText(text)
	}
	r.Body = cap4000(ownWords(text))
	return r, nil
}

// ReadLetter returns the complete display text for the mail page, including
// signatures and quoted lines. Reply cleanup is only for incoming correspondence.
func ReadLetter(raw string) (string, string, error) {
	m, err := netmail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		return "", "", err
	}
	subject := m.Header.Get("Subject")
	if decoded, err := new(mime.WordDecoder).DecodeHeader(subject); err == nil {
		subject = decoded
	}
	if strings.TrimSpace(subject) == "" {
		subject = "(no subject)"
	}
	t, isHTML := body(m.Header.Get("Content-Type"), m.Header.Get("Content-Transfer-Encoding"), m.Body, 0, int64(len(raw)))
	if isHTML {
		t = htmlText(t)
	}
	return subject, strings.TrimSpace(strings.ReplaceAll(t, "\r\n", "\n")), nil
}

// body finds the text of a message or part. depth bounds nesting.
func body(ctype, cte string, rd io.Reader, depth int, limit int64) (string, bool) {
	mt, params, err := mime.ParseMediaType(ctype)
	if ctype == "" || err != nil {
		mt = "text/plain"
	}
	switch {
	case strings.HasPrefix(mt, "multipart/") && depth < 4:
		mr := multipart.NewReader(rd, params["boundary"])
		var htmlPart string
		for {
			p, err := mr.NextPart()
			if err != nil {
				break
			}
			if strings.HasPrefix(strings.ToLower(p.Header.Get("Content-Disposition")), "attachment") {
				continue // never parsed
			}
			t, isHTML := body(p.Header.Get("Content-Type"), p.Header.Get("Content-Transfer-Encoding"), p, depth+1, limit)
			if t == "" {
				continue
			}
			if !isHTML {
				return t, false
			}
			if htmlPart == "" {
				htmlPart = t
			}
		}
		return htmlPart, htmlPart != ""
	case mt == "text/plain", mt == "text/html":
		b, _ := io.ReadAll(io.LimitReader(decode(cte, rd), limit))
		return string(b), mt == "text/html"
	}
	return "", false
}

func decode(cte string, rd io.Reader) io.Reader {
	switch strings.ToLower(strings.TrimSpace(cte)) {
	case "quoted-printable":
		return quotedprintable.NewReader(rd)
	case "base64":
		return base64.NewDecoder(base64.StdEncoding, rd)
	}
	return rd
}

var (
	reBlock = regexp.MustCompile(`(?is)<(script|style|blockquote)\b.*?</(script|style|blockquote)>`)
	reBreak = regexp.MustCompile(`(?i)<\s*(br|/p|/div|/li)\s*/?>`)
	reTag   = regexp.MustCompile(`<[^>]*>`)
)

// htmlText reduces HTML to text. Quoted blocks go: Thunderbird quotes the
// letter being answered in a blockquote.
func htmlText(s string) string {
	s = reBlock.ReplaceAllString(s, "")
	s = reBreak.ReplaceAllString(s, "\n")
	return html.UnescapeString(reTag.ReplaceAllString(s, ""))
}

// ownWords drops quoted lines, the "On ... wrote:" line that introduces them,
// and a signature after "-- ".
func ownWords(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var keep []string
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if l == "-- " || t == "--" {
			break
		}
		if strings.HasPrefix(t, ">") {
			continue
		}
		if strings.HasSuffix(t, "wrote:") && nextQuoted(lines[i+1:]) {
			continue
		}
		keep = append(keep, strings.TrimRight(l, " \t"))
	}
	return strings.TrimSpace(strings.Join(keep, "\n"))
}

func nextQuoted(rest []string) bool {
	for _, l := range rest {
		if t := strings.TrimSpace(l); t != "" {
			return strings.HasPrefix(t, ">")
		}
	}
	return true // "wrote:" at the end: the quote was stripped as HTML
}

func cap4000(s string) string {
	r := []rune(s)
	if len(r) > MaxReplyBody {
		return string(r[:MaxReplyBody]) + " [cut at 4,000 characters]"
	}
	return s
}
