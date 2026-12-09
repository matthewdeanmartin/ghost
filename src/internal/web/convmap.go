package web

import (
	"fmt"
	"html"
	"html/template"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

// THE CONVERSATION MAP: a drawing of who said what to whom, above the text.
//
// Inline SVG drawn by Go, which the Angular UI shows through its one
// sanitizer bypass (the goMap pipe). Go draws it because the operator decided
// (S16) that the drawing stays on the side that owns the data. Every label in a map is written by Go from stored fields: sensor
// names, attempt numbers, temperatures, refusal kinds, token counts. No model
// text is ever drawn, so nothing a model says can end up inside the SVG; and
// every label is escaped anyway.
//
// Colour says who authored a box, the same rule as the bylines:
//
//	go      grey-blue   assembled or decided by Go
//	ok      green       the model's answer, accepted
//	bad     amber       the model's answer, refused (and why)
//	void    grey dashed the model returned nothing
//	out     outline     what came of it: a finding, a diary entry, a letter

type mnode struct {
	id    string
	kind  string // go, ok, bad, void, out
	lines []string
	href  string
}

type medge struct {
	from, to string
	label    string
}

const (
	nodeW   = 176
	colGap  = 70
	rowGap  = 14
	lineH   = 15
	padTop  = 18
	marginX = 10
)

func nodeH(n mnode) int { return padTop + lineH*len(n.lines) }

// flowSVG lays columns out left to right, nodes top to bottom, and draws
// edges as curves from the right side of one box to the left side of another.
func flowSVG(title string, cols [][]mnode, edges []medge) template.HTML {
	type box struct{ x, y, h int }
	pos := map[string]box{}
	height := 0
	for c, col := range cols {
		y := 10
		for _, n := range col {
			h := nodeH(n)
			pos[n.id] = box{marginX + c*(nodeW+colGap), y, h}
			y += h + rowGap
		}
		height = max(height, y)
	}
	width := marginX*2 + len(cols)*nodeW + max(0, len(cols)-1)*colGap
	esc := html.EscapeString

	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="convmap" role="img" xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d"><title>%s</title>`,
		width, height, width, height, esc(title))
	b.WriteString(`<defs><marker id="arr" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="7" markerHeight="7" orient="auto"><path d="M0,0 L8,4 L0,8 z" fill="#8a8a85"/></marker></defs>`)
	for _, e := range edges {
		a, ok1 := pos[e.from]
		z, ok2 := pos[e.to]
		if !ok1 || !ok2 {
			continue
		}
		x1, y1 := a.x+nodeW, a.y+a.h/2
		x2, y2 := z.x-2, z.y+z.h/2
		mx := (x1 + x2) / 2
		fmt.Fprintf(&b, `<path d="M%d,%d C%d,%d %d,%d %d,%d" fill="none" stroke="#a9a8a2" stroke-width="1.3" marker-end="url(#arr)"/>`,
			x1, y1, mx, y1, mx, y2, x2, y2)
		if e.label != "" {
			fmt.Fprintf(&b, `<text x="%d" y="%d" class="el" text-anchor="middle">%s</text>`, mx, (y1+y2)/2-4, esc(e.label))
		}
	}
	for _, col := range cols {
		for _, n := range col {
			p := pos[n.id]
			if n.href != "" {
				fmt.Fprintf(&b, `<a href="%s">`, esc(n.href))
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="6" class="n-%s"/>`, p.x, p.y, nodeW, p.h, esc(n.kind))
			for i, l := range n.lines {
				cls := "nt"
				if i == 0 {
					cls = "nh"
				}
				fmt.Fprintf(&b, `<text x="%d" y="%d" class="%s">%s</text>`, p.x+9, p.y+14+i*lineH, cls, esc(clip(l, 27)))
			}
			if n.href != "" {
				b.WriteString(`</a>`)
			}
		}
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// attemptNode draws one attempt.
func attemptNode(id string, a store.AttemptSummary) mnode {
	n := mnode{id: id, lines: []string{fmt.Sprintf("attempt %d · t=%.2f", a.Attempt, a.Temp)}}
	switch {
	case a.Accepted:
		n.kind = "ok"
		n.lines = append(n.lines, "accepted")
	case a.Reason == "void":
		n.kind = "void"
		n.lines = append(n.lines, "nothing returned")
	default:
		n.kind = "bad"
		n.lines = append(n.lines, "refused: "+a.Reason)
	}
	if a.OutTok > 0 {
		n.lines = append(n.lines, fmt.Sprintf("%d tok out", a.OutTok))
	}
	return n
}

// outcomeOf says, in Go's words, what a waking led to.
func outcomeOf(sensor string, accepted bool, severity string) mnode {
	n := mnode{id: "out", kind: "out"}
	switch {
	case sensor == "reflection" && accepted:
		n.lines = []string{"diary entry", "in the ghost's words", "+ the letter's note"}
	case sensor == "reflection":
		n.lines = []string{"diary entry", "Go record (fallback)"}
	case sensor == "reckoning" && accepted:
		n.lines = []string{"digest.md", "+ the weekly letter"}
	case sensor == "reckoning":
		n.lines = []string{"weekly letter", "Go's count only"}
	case severity != "":
		n.lines = []string{"finding", "severity " + severity, "(Go's floor applied)"}
	case accepted:
		n.lines = []string{"no finding kept"}
	default:
		n.lines = []string{"dropped", "no attempt accepted"}
	}
	return n
}

// wakingMap: what the bot was told, each attempt in turn, what came of it.
func wakingMap(w store.Waking, us []store.Utterance, severity string) template.HTML {
	told := mnode{id: "told", kind: "go", lines: []string{"what the bot was told", w.Sensor,
		fmt.Sprintf("%.1f KB prompt", float64(len(w.Prompt))/1024)}}
	if w.Voice != "" {
		told.lines = append(told.lines, "voice "+w.Voice)
	}
	if w.Grammar != "" {
		told.lines = append(told.lines, "+ grammar")
	}
	cols := [][]mnode{{told}}
	var edges []medge
	prev, accepted := "told", false
	for i, u := range us {
		id := fmt.Sprintf("a%d", i)
		cols = append(cols, []mnode{attemptNode(id, store.AttemptSummary{
			Attempt: u.Attempt, Temp: u.Temp, Accepted: u.Accepted, Reason: u.Reason, OutTok: u.OutTok})})
		label := ""
		if i == 0 && u.PromptTok > 0 {
			label = fmt.Sprintf("%d tok in", u.PromptTok)
		} else if i > 0 {
			label = "retry"
		}
		edges = append(edges, medge{prev, id, label})
		prev = id
		accepted = accepted || u.Accepted
	}
	out := outcomeOf(w.Sensor, accepted, severity)
	cols = append(cols, []mnode{out})
	edges = append(edges, medge{prev, "out", ""})
	return flowSVG("conversation map of waking "+fmt.Sprint(w.ID), cols, edges)
}

// runMap: the sensors read, every waking of the run, and what the run
// produced. Each waking box links to its page.
func runMap(m store.RunMap) template.HTML {
	read := mnode{id: "read", kind: "go", lines: []string{"sensors read", fmt.Sprintf("%d readings", m.Readings)}}
	if m.Failed > 0 {
		read.lines = append(read.lines, fmt.Sprintf("%d could not read", m.Failed))
	}
	read.lines = append(read.lines, fmt.Sprintf("%d judged by the model", countPerception(m)))

	var perception, reflection []mnode
	var edges []medge
	letter := mnode{id: "letter", kind: "out", lines: []string{"no letter"}}
	if len(m.Letters) > 0 {
		letter.lines = []string{fmt.Sprintf("%d letter(s)", len(m.Letters))}
		for _, s := range m.Letters {
			letter.lines = append(letter.lines, strings.TrimPrefix(s, "[ghost] "))
		}
	}
	diaryNode := mnode{id: "diary", kind: "out", lines: []string{"diary entry", "Go record"}}
	var extra []mnode
	for _, w := range m.Wakings {
		id := fmt.Sprintf("w%d", w.ID)
		n := mnode{id: id, href: fmt.Sprintf("/waking/%d", w.ID), lines: []string{w.Sensor}}
		accepted := false
		var chain []string
		for _, a := range w.Attempts {
			if a.Accepted {
				accepted = true
				chain = append(chain, "ok")
			} else {
				chain = append(chain, a.Reason)
			}
		}
		n.kind = "bad"
		if accepted {
			n.kind = "ok"
		}
		if len(w.Attempts) == 0 {
			n.kind = "void"
			chain = []string{"no attempts"}
		}
		n.lines = append(n.lines, strings.Join(chain, " → "))
		switch w.Sensor {
		case "reflection":
			reflection = append(reflection, n)
			edges = append(edges, medge{id, "diary", ""})
			if accepted {
				diaryNode.lines = []string{"diary entry", "in the ghost's words"}
				edges = append(edges, medge{id, "letter", "note"})
			}
		case "reckoning":
			reflection = append(reflection, n)
			if accepted {
				extra = append(extra, mnode{id: "digest", kind: "out", lines: []string{"digest.md", "rewritten"}})
				edges = append(edges, medge{id, "digest", ""})
			}
			edges = append(edges, medge{id, "letter", "the week"})
		default:
			if sev, ok := m.Findings[w.ID]; ok {
				n.lines = append(n.lines, "finding: "+sev)
				edges = append(edges, medge{id, "letter", ""})
			}
			perception = append(perception, n)
			edges = append(edges, medge{"read", id, ""})
		}
	}
	cols := [][]mnode{{read}}
	if len(perception) > 0 {
		cols = append(cols, perception)
	}
	if len(reflection) > 0 {
		cols = append(cols, reflection)
		// Reflection is given today's facts and every finding. Drawn as one
		// edge from the readings plus one from each perception that produced
		// a finding: an edge from every quiet sensor would be all wires.
		edges = append(edges, medge{"read", reflection[0].id, "today's facts"})
		for _, w := range m.Wakings {
			if _, ok := m.Findings[w.ID]; ok {
				edges = append(edges, medge{fmt.Sprintf("w%d", w.ID), reflection[0].id, ""})
			}
		}
	}
	cols = append(cols, append([]mnode{letter, diaryNode}, extra...))
	return flowSVG("conversation map of run "+m.Run.RunID, cols, edges)
}

func countPerception(m store.RunMap) int {
	n := 0
	for _, w := range m.Wakings {
		if w.Sensor != "reflection" && w.Sensor != "reckoning" {
			n++
		}
	}
	return n
}
