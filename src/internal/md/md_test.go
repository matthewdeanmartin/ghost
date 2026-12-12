package md

import (
	"regexp"
	"strings"
	"testing"
)

func TestRenderBasics(t *testing.T) {
	cases := map[string]string{
		"# Who you are":  "<h3>Who you are</h3>",
		"- one\n- two":   "<ul><li>one</li><li>two</li></ul>",
		"1. one\n2. two": "<ol><li>one</li><li>two</li></ol>",
		"2. two\n   description\n4. four\n   <other>": `<ol><li value="2">two<br>description</li><li value="4">four<br>&lt;other&gt;</li></ol>`,
		"1. one\n1. two":                     "<ol><li>one</li><li>two</li></ol>",
		"line one\nline two":                 "<p>line one<br>line two</p>",
		"**bold** and *em* and `x<y`":        "<p><strong>bold</strong> and <em>em</em> and <code>x&lt;y</code></p>",
		"looked          3.2 hours":          "<pre>looked          3.2 hours</pre>",
		"> quoted":                           "<blockquote><p>quoted</p></blockquote>",
		"see [runs](/runs)":                  `<p>see <a href="/runs">runs</a></p>`,
		"see [x](https://example.invalid/a)": "<p>see x (https://example.invalid/a)</p>",
		"```\n<b>kept</b>\n```":              "<pre class=\"code\">&lt;b&gt;kept&lt;/b&gt;\n</pre>",
		"a **wrapped\nbold** b":              "<p>a <strong>wrapped<br>bold</strong> b</p>",
		"**`days.md`** grows":                "<p><strong><code>days.md</code></strong> grows</p>",
		"[`x`](/runs)":                       `<p><a href="/runs"><code>x</code></a></p>`,
		"[a](/r`x`)":                         "<p>[a](/r<code>x</code>)</p>",
		"forged \x011\x02 code":              "<p>forged 1 code</p>",
		"---":                                "<hr>",
		"<script>alert(1)</script>":          "<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>",
		"[x](javascript:alert(1))":           "<p>x (javascript:alert(1))</p>",
		"[x](//evil.invalid/a)":              "<p>x (//evil.invalid/a)</p>",
	}
	for in, want := range cases {
		if got := string(Render(in)); !strings.Contains(got, want) {
			t.Errorf("Render(%q)\n got  %s\n want %s", in, got, want)
		}
	}
}

func TestPrettyFields(t *testing.T) {
	got := string(Pretty("because: C: is low\nseverity: warning\nsensor: disk\nfinding: C: has 8% free."))
	if !strings.Contains(got, `<table class="kv">`) || !strings.Contains(got, "<th>severity</th><td>warning</td>") {
		t.Fatal(got)
	}
	// Prose that merely starts with a key is not a field table.
	if strings.Contains(string(Pretty("note: one line only")), "<table") {
		t.Fatal("a single key line became a table")
	}
	if strings.Contains(string(Pretty("hello\nnote: x\ndiary: y")), "<table") {
		t.Fatal("text before the first key became a table")
	}
}

func TestOversizeFallsBackToRaw(t *testing.T) {
	big := strings.Repeat("<b>x</b>\n", MaxInput/8)
	got := string(Render(big))
	if !strings.HasPrefix(got, "<pre>&lt;b&gt;") {
		t.Fatal("oversize input not shown raw")
	}
}

var (
	reTag   = regexp.MustCompile(`<[^>]*>`)
	allowed = regexp.MustCompile(`^</?(p|br|h[3-6]|ul|ol|li|pre|code|strong|em|blockquote|hr|table|tr|th|td)>$|^<li value="[0-9]{1,4}">$|^<pre class="code">$|^<table class="kv">$|^<a href="/[^"<>]*">$|^</a>$`)
)

// checkSafe is the property: only this package's tags, and no stray '<' or
// '>' in the text between them.
func checkSafe(t *testing.T, in, out string) {
	for _, tag := range reTag.FindAllString(out, -1) {
		if !allowed.MatchString(tag) {
			t.Fatalf("input %q produced tag %q", in, tag)
		}
		if strings.HasPrefix(tag, `<a href="//`) {
			t.Fatalf("input %q produced an off-site link %q", in, tag)
		}
	}
	if text := reTag.ReplaceAllString(out, ""); strings.ContainsAny(text, "<>") {
		t.Fatalf("input %q left a raw angle bracket in text: %q", in, text)
	}
}

func FuzzRender(f *testing.F) {
	for _, s := range []string{"# h", "- a\n- b", "**x** *y* `z`", "<img src=x onerror=1>", "[a](/b\"onclick=x)",
		"```\n<x>", "> q\n> r", "a   b", "because: x\nseverity: y", "\x00\xff", "[a](/b)[c](d)**e`f`g**"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkSafe(t, s, string(Render(s)))
		checkSafe(t, s, string(Pretty(s)))
	})
}
