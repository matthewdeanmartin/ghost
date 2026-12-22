package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
)

func TestJudgeIsBlind(t *testing.T) {
	state := t.TempDir()
	c := &caretaker.Case{}
	c.Add("What Go concludes right now", "Q: is low.")
	if err := caretaker.SaveCase(state, "r", "charter", c, nil); err != nil {
		t.Fatal(err)
	}
	saved, _ := caretaker.Cases(state, 1)
	for _, name := range []string{"luna", "haiku"} {
		r := &caretaker.Reply{Notebook: "kept by number " + map[string]string{"luna": "one", "haiku": "two"}[name]}
		if err := caretaker.AddSitting(state, caretaker.Sitting{Case: saved[0].ID, Candidate: name, Model: "maker/" + name, Reply: r}); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	swap := func(n int, f func(int, int)) { f(0, 1) }
	if err := interviewJudge(state, strings.NewReader("what\na\n"), &out, swap); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); strings.Contains(s, "luna") || strings.Contains(s, "haiku") || !strings.Contains(s, "Q: is low.") {
		t.Fatal(s)
	}
	votes, err := caretaker.Votes(state)
	if err != nil || len(votes) != 1 || votes[0].Winner != "haiku" {
		t.Fatal(votes, err)
	}
	out.Reset()
	if err := interviewJudge(state, strings.NewReader(""), &out, swap); err != nil || !strings.Contains(out.String(), "Nothing to judge") {
		t.Fatal(out.String(), err)
	}
}
