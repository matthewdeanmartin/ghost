// Package md renders the small part of Markdown the ghost's text actually
// uses: prompts, model answers, the charter, the diary, letters. Stdlib only.
//
// ROBUSTNESS FIRST, because the input is written by a 2B model, by Go, and by
// a person editing a file, and some of it will be weird:
//
//   - ESCAPE EVERYTHING. Every byte of input text is HTML-escaped before any
//     markup is added. Raw HTML in the input is shown as text, never parsed.
//     The only tags in the output are the ones this package writes.
//   - NO EXTERNAL REFERENCES. Links render as anchors only for site-relative
//     paths ("/runs"); anything else is shown as text. No images. The admin
//     site's CSP forbids loading anything anyway; this keeps the page honest
//     about it rather than rendering broken links.
//   - DEGRADE TO TEXT. Anything not recognised is a paragraph line. Lines are
//     kept as lines (<br>), because most of this text is line-oriented plain
//     text, and joining lines Markdown-style would scramble it.
//   - COLUMNS STAY COLUMNS. A line with a run of 3+ spaces, or indented by 2+,
//     is preformatted: the letters and fact tables are aligned with spaces.
//   - BOUNDED. Input over MaxInput, or a panic, falls back to one escaped
//     <pre> block. A fuzz test holds the "never panics, never emits an
//     unknown tag" property.
//   - The raw text is always available beside the rendering (the template's
//     "raw" popup), so a bad rendering can never hide what was actually said.
package md

import (
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strconv"
	"strings"
)

// MaxInput is the largest text rendered; larger text is shown raw.
const MaxInput = 512 << 10

// Render returns safe HTML for src.
func Render(src string) (out template.HTML) {
	defer func() {
		if recover() != nil {
			out = pre(src)
		}
	}()
	if len(src) > MaxInput {
		return pre(src)
	}
	return template.HTML(render(src))
}

// Pretty is Render, except that text made only of "key: value" lines -- the
// shape every perception and reflection answer has -- becomes a small table,
// which is how a person would want to read it.
func Pretty(src string) template.HTML {
	if rows, ok := fields(src); ok {
		var b strings.Builder
		b.WriteString(`<table class="kv">`)
		for _, r := range rows {
			b.WriteString(`<tr><th>`)
			b.WriteString(html.EscapeString(r[0]))
			b.WriteString(`</th><td>`)
			b.WriteString(inline(r[1]))
			b.WriteString(`</td></tr>`)
		}
		b.WriteString(`</table>`)
		return template.HTML(b.String())
	}
	return Render(src)
}

func pre(src string) template.HTML {
	return template.HTML("<pre>" + html.EscapeString(src) + "</pre>")
}

var reKey = regexp.MustCompile(`^([a-z][a-z_]{0,23}):\s?(.*)$`)

// fields recognises 2-12 "key: value" lines, each key used once, with
// continuation lines folded into the previous value.
func fields(src string) ([][2]string, bool) {
	var rows [][2]string
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(src), "\n") {
		line = strings.TrimRight(line, "\r ")
		if line == "" {
			continue
		}
		m := reKey.FindStringSubmatch(line)
		switch {
		case m != nil && !seen[m[1]]:
			seen[m[1]] = true
			rows = append(rows, [2]string{m[1], m[2]})
		case len(rows) > 0:
			rows[len(rows)-1][1] += " " + strings.TrimSpace(line)
		default:
			return nil, false
		}
	}
	return rows, len(rows) >= 2 && len(rows) <= 12
}

var (
	reHeading = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	reBullet  = regexp.MustCompile(`^[-*+]\s+(.*)$`)
	reOrdered = regexp.MustCompile(`^(\d{1,4})[.)]\s+(.*)$`)
	reRule    = regexp.MustCompile(`^(-{3,}|\*{3,}|_{3,}|={3,})\s*$`)
	reColumns = regexp.MustCompile(`\S {3,}\S`)
)

// render is a line-by-line state machine. Each block kind closes before
// another opens; there is no nesting, so there is nothing to unbalance.
func render(src string) string {
	var b strings.Builder
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	state := "" // "", "p", "ul", "ol", "pre", "quote", "fence"
	// Paragraph and quote lines are collected and marked up TOGETHER, so
	// **bold** that wraps onto the next line still pairs up. The line
	// breaks are kept, as <br>.
	var nextOrdinal int
	var para []string
	flushPara := func() {
		if len(para) > 0 {
			b.WriteString(strings.ReplaceAll(inline(strings.Join(para, "\n")), "\n", "<br>"))
			para = para[:0]
		}
	}
	closeBlock := func() {
		switch state {
		case "p", "quote":
			flushPara()
			if state == "p" {
				b.WriteString("</p>")
			} else {
				b.WriteString("</p></blockquote>")
			}
		case "ul":
			b.WriteString("</ul>")
		case "ol":
			b.WriteString("</li></ol>")
		case "pre", "fence":
			b.WriteString("</pre>")
		}
		state = ""
	}
	open := func(s, tag string) {
		if state != s {
			closeBlock()
			b.WriteString(tag)
			state = s
			return
		}
		if s == "pre" {
			b.WriteString("\n")
		}
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if state == "fence" {
			if strings.HasPrefix(trimmed, "```") {
				closeBlock()
				continue
			}
			b.WriteString(html.EscapeString(line))
			b.WriteString("\n")
			continue
		}
		switch {
		case strings.HasPrefix(trimmed, "```"):
			closeBlock()
			b.WriteString(`<pre class="code">`)
			state = "fence"
		case trimmed == "":
			closeBlock()
		case state == "ol" && (strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t")):
			b.WriteString("<br>" + inline(trimmed))
		case strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t") || reColumns.MatchString(line):
			open("pre", "<pre>")
			b.WriteString(html.EscapeString(line))
		case reRule.MatchString(trimmed):
			closeBlock()
			b.WriteString("<hr>")
		case reHeading.MatchString(trimmed):
			closeBlock()
			m := reHeading.FindStringSubmatch(trimmed)
			// Page headings are h1/h2; text headings start at h3.
			lvl := string(rune('0' + min(len(m[1])+2, 6)))
			b.WriteString("<h" + lvl + ">" + inline(m[2]) + "</h" + lvl + ">")
		case reBullet.MatchString(trimmed):
			open("ul", "<ul>")
			b.WriteString("<li>" + inline(reBullet.FindStringSubmatch(trimmed)[1]) + "</li>")
		case reOrdered.MatchString(trimmed):
			m := reOrdered.FindStringSubmatch(trimmed)
			ordinal, _ := strconv.Atoi(m[1])
			if state == "ol" {
				// Markdown authors often use 1. for each consecutive item.
				if ordinal == 1 {
					ordinal = nextOrdinal
				}
				b.WriteString("</li>")
			} else {
				open("ol", "<ol>")
				nextOrdinal = 1
			}
			if ordinal == nextOrdinal {
				b.WriteString("<li>")
			} else {
				fmt.Fprintf(&b, "<li value=\"%d\">", ordinal)
			}
			b.WriteString(inline(m[2]))
			nextOrdinal = ordinal + 1
		case strings.HasPrefix(trimmed, ">"):
			open("quote", "<blockquote><p>")
			para = append(para, strings.TrimSpace(strings.TrimLeft(trimmed, ">")))
		default:
			open("p", "<p>")
			para = append(para, trimmed)
		}
	}
	closeBlock()
	return b.String()
}

var (
	reCode   = regexp.MustCompile("`([^`]+)`")
	reStrong = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	reEm     = regexp.MustCompile(`(^|[\s(])\*([^*\s][^*]*)\*`)
	reLink   = regexp.MustCompile("\\[([^\\]]+)\\]\\(([^)\\s<>\x01\x02]+)\\)")
)

// inline escapes, then marks up.
//
// Code spans are swapped for placeholders first, so nothing inside them is
// interpreted but markup AROUND them (**`days.md`**) still pairs up. The
// placeholder bytes are stripped from the input beforehand, so input cannot
// forge one, and the link pattern refuses them inside a URL, so a code span
// can never be substituted into an href.
func inline(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\x01' || r == '\x02' {
			return -1
		}
		return r
	}, s)
	var codes []string
	s = reCode.ReplaceAllStringFunc(s, func(m string) string {
		codes = append(codes, m[1:len(m)-1])
		return "\x01" + strconv.Itoa(len(codes)-1) + "\x02"
	})
	out := spans(html.EscapeString(s))
	return rePlace.ReplaceAllStringFunc(out, func(m string) string {
		n, err := strconv.Atoi(m[1 : len(m)-1])
		if err != nil || n >= len(codes) {
			return ""
		}
		return "<code>" + html.EscapeString(codes[n]) + "</code>"
	})
}

var rePlace = regexp.MustCompile("\x01[0-9]+\x02")

func spans(esc string) string {
	// Emphasis FIRST, links second, and a URL may not contain '<' or '>'.
	// The other order let emphasis markers inside a URL put an <em> tag
	// inside the href attribute (found by FuzzRender: "[0](/(*)0*").
	esc = reStrong.ReplaceAllString(esc, "<strong>$1</strong>")
	esc = reEm.ReplaceAllString(esc, "$1<em>$2</em>")
	return reLink.ReplaceAllStringFunc(esc, func(m string) string {
		g := reLink.FindStringSubmatch(m)
		// g[2] is already escaped. Only a site path becomes a link, and not
		// a protocol-relative "//host" one.
		if strings.HasPrefix(g[2], "/") && !strings.HasPrefix(g[2], "//") {
			return `<a href="` + g[2] + `">` + g[1] + `</a>`
		}
		return g[1] + " (" + g[2] + ")"
	})
}
