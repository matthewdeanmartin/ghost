package caretaker

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/voice"
)

func reply(t *testing.T, change func(map[string]any)) string {
	t.Helper()
	m := map[string]any{"write": true, "letter": "Q: has 61.5 GB left, down 28.5 GB. Clear Q:/cache.", "claims": []any{map[string]any{"says": "Q: is filling.", "facts": []string{"F1"}}},
		"offers": []any{}, "notebook": "Watched Q:.", "watch": []string{"Q:"}, "for_ghost": "", "remember": []any{}, "forget": []int{}}
	if change != nil {
		change(m)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestParse(t *testing.T) {
	c := &Case{}
	if id := c.Add("Gauges", "Q: lost 28.5 GB, from 90.0 GB to 61.5 GB."); id != "F1" {
		t.Fatal(id)
	}
	c.Add("Gauges", "The battery is at 80 percent.")
	c.Memories = []int64{4}
	if r, err := Parse(reply(t, func(m map[string]any) {
		m["remember"] = []any{map[string]any{"about": "person", "text": " Hates\nbeing told twice. "}}
		m["forget"] = []int{4}
	}), c, nil); err != nil || r.Remember[0].Text != "Hates being told twice." || r.Forget[0] != 4 {
		t.Fatal(r, err)
	}
	offers := []string{"start_docker"}
	r, err := Parse(reply(t, nil), c, offers)
	if err != nil || len(r.Loose) != 0 {
		t.Fatal(r, err)
	}
	letter := r.Render(c, "some/model")
	if !strings.Contains(letter, "~ caretaker, some/model") || !strings.Contains(letter, "Q: lost 28.5 GB") {
		t.Fatal(letter)
	}
	if got := r.Resolve(c); len(got) != 1 || !strings.Contains(got[0].Facts[0], "Q: lost 28.5 GB") {
		t.Fatal(got)
	}
	// A figure from elsewhere in the case is still loose: it was not cited.
	r, err = Parse(reply(t, func(m map[string]any) { m["letter"] = "Q: has about 62 GB left and 80 percent, or 4,096 of something." }), c, offers)
	if err != nil || strings.Join(r.Loose, " ") != "80 4,096" || !strings.Contains(r.Render(c, "m"), "could not find these figures") {
		t.Fatal(r.Loose, err)
	}
	// Control characters cannot forge a header or hide text.
	r, err = Parse(reply(t, func(m map[string]any) { m["for_ghost"] = "a\r\nBcc: x\u202e\x1b[2J" }), c, offers)
	if err != nil || strings.ContainsAny(r.ForGhost, "\r\n\x1b\u202e") {
		t.Fatalf("%q %v", r.ForGhost, err)
	}
	if r, err = Parse(reply(t, func(m map[string]any) { m["write"] = false }), c, offers); err != nil || r.Letter != "" || r.Claims != nil {
		t.Fatal("a quiet visit kept its letter", r, err)
	}
	for name, change := range map[string]func(map[string]any){
		"unknown fact":   func(m map[string]any) { m["claims"] = []any{map[string]any{"says": "x", "facts": []string{"F9"}}} },
		"no fact":        func(m map[string]any) { m["claims"] = []any{map[string]any{"says": "x", "facts": []string{}}} },
		"no claims":      func(m map[string]any) { m["claims"] = []any{} },
		"no notebook":    func(m map[string]any) { m["notebook"] = " " },
		"unknown repair": func(m map[string]any) { m["offers"] = []any{map[string]any{"action": "format_disk", "why": "x"}} },
		"stray memory":   func(m map[string]any) { m["forget"] = []int{5} },
		"odd subject":    func(m map[string]any) { m["remember"] = []any{map[string]any{"about": "weather", "text": "x"}} },
		"extra field":    func(m map[string]any) { m["command"] = "del" },
		"long letter":    func(m map[string]any) { m["letter"] = strings.Repeat("x", maxLetter+1) },
	} {
		if _, err := Parse(reply(t, change), c, offers); err == nil {
			t.Error("accepted:", name)
		}
	}
	if _, err := Parse("I would rather chat.", c, offers); err == nil {
		t.Error("accepted prose")
	}
}

func TestCharterFile(t *testing.T) {
	dir := t.TempDir()
	if s, err := Charter(dir); err != nil || s != Seed() {
		t.Fatal(err)
	}
	path := filepath.Join(dir, CharterFile)
	if err := os.WriteFile(path, []byte("Mine now."), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := Charter(dir); err != nil || s != "Mine now." {
		t.Fatal("an edited charter was replaced", s, err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Charter(dir); err == nil {
		t.Fatal("an empty charter was used")
	}
}

// The same mechanical checks the ghost's charter passes (spec/PROMPT-RUBRIC.md).
func TestCharterFollowsTheRubric(t *testing.T) {
	if m := voice.SentienceTrope(Seed()); m != "" {
		t.Errorf("trope %q", m)
	}
	for _, p := range append(voice.BossyMarkers, `*"`, "fits you best") {
		if strings.Contains(Seed(), p) {
			t.Errorf("contains %q", p)
		}
	}
}
