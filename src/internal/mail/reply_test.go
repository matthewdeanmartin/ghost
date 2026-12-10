package mail

import (
	"strings"
	"testing"
)

func TestAThunderbirdReplyKeepsOnlyWhatWasWritten(t *testing.T) {
	raw := "Message-ID: <m1@ghost.localhost>\r\nIn-Reply-To: <letter-1@ghost>\r\nFrom: Owner <You@example.invalid>\r\n" +
		"To: ghost@localhost\r\nSubject: Re: [ghost] the week\r\nDate: Thu, 10 Dec 2026 12:00:00 -0500\r\n" +
		"Content-Type: text/plain; charset=UTF-8; format=flowed\r\n\r\n" +
		"Thanks, the disk is fine.\r\nWatch the GPU.\r\n\r\nOn 12/10/2026 11:00 AM, ghost wrote:\r\n> I am worried\r\n> about C:\r\n\r\n-- \r\nsig\r\n"
	r, err := ParseReply([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if r.Body != "Thanks, the disk is fine.\nWatch the GPU." || r.From != "you@example.invalid" ||
		r.MessageID != "m1@ghost.localhost" || r.InReplyTo != "letter-1@ghost" || r.Subject != "Re: [ghost] the week" || r.Date.IsZero() {
		t.Errorf("%+v", r)
	}
}

func TestHTMLIsTextAndAttachmentsAreNotRead(t *testing.T) {
	raw := "From: you@example.invalid\r\nSubject: =?UTF-8?Q?caf=C3=A9?=\r\nContent-Type: multipart/mixed; boundary=X\r\n\r\n" +
		"--X\r\nContent-Type: multipart/alternative; boundary=Y\r\n\r\n" +
		"--Y\r\nContent-Type: text/html\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n<p>Hello &amp; good=\r\nbye</p><blockquote>old letter</blockquote>\r\n--Y--\r\n" +
		"--X\r\nContent-Type: text/plain\r\nContent-Disposition: attachment; filename=a.txt\r\n\r\nSECRET\r\n--X--\r\n"
	r, err := ParseReply([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if r.Body != "Hello & goodbye" || r.Subject != "café" {
		t.Errorf("%+v", r)
	}
}

func TestAReplyIsCapped(t *testing.T) {
	r, _ := ParseReply([]byte("From: you@example.invalid\r\n\r\n" + strings.Repeat("é", 5000)))
	if !strings.HasSuffix(r.Body, "[cut at 4,000 characters]") || len([]rune(r.Body)) != 4000+len(" [cut at 4,000 characters]") {
		t.Errorf("len %d", len([]rune(r.Body)))
	}
}
