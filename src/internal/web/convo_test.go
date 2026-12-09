package web

import (
	"github.com/matthewdeanmartin/ghost/internal/expert"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// The charter is free text, and this one is hostile to the split: it opens
// with the same heading reflect writes, and contains a later heading too.
const charter = "# Who you are\n\nYou are the ghost of this machine.\n\n# Today\n\nNot a real section: part of the charter.\n"

func kinds(ps []PromptPart) string {
	var k []string
	for _, p := range ps {
		k = append(k, p.Kind)
	}
	return strings.Join(k, " ")
}

// The parts must add back up to the prompt exactly: the split may label text,
// never lose or invent it.
func addsUp(t *testing.T, prompt string, ps []PromptPart) {
	t.Helper()
	var b strings.Builder
	for i, p := range ps {
		if i == 1 {
			b.WriteString(store.PromptSeparator)
		}
		b.WriteString(p.Text)
	}
	if b.String() != prompt {
		t.Errorf("parts do not add back up to the prompt:\n%q\n%q", b.String(), prompt)
	}
}

// Built by the real builders, so a heading changed there is a failure here.
func TestReflectionHasASelf(t *testing.T) {
	user := reflect.Prompt(reflect.Past{Self: charter, Digest: "C: fills in autumn.",
		Recent: []string{"Ghost (m, t=0.00): the disk fell."}, Ledger: []string{"2026-12-09 ok: 4 readings"},
		Notes: []reflect.Note{{ID: 3, When: "2026-12-09", Body: "check C:"}}},
		reflect.Facts{Readings: 4, Worst: "info"})
	prompt := reflect.SystemPrompt + store.PromptSeparator + user
	ps := promptParts(prompt)
	if got := kinds(ps); got != "system self memory memory record memory task" {
		t.Fatalf("kinds: %s", got)
	}
	addsUp(t, prompt, ps)
	if !strings.Contains(ps[1].Text, "part of the charter") {
		t.Error("a heading inside the charter split the charter")
	}
	if !ps[0].Stable || !ps[1].Stable || ps[2].Stable {
		t.Error("only the system prompt and the charter are stable")
	}
	if zombie(ps) {
		t.Error("a bot with a charter and a diary called a zombie")
	}
}

func TestReckoningHasASelf(t *testing.T) {
	user := reflect.ReckoningPrompt(charter, "", []string{"Go record: a calm night."}, reflect.Week{Days: 7})
	prompt := "system" + store.PromptSeparator + user
	ps := promptParts(prompt)
	if got := kinds(ps); got != "system self memory memory task" {
		t.Fatalf("kinds: %s", got)
	}
	addsUp(t, prompt, ps)
}

// Perception: a task and tools, and nothing of itself. The zombie.
func TestPerceptionIsAZombie(t *testing.T) {
	e := runbook.Entry{Sensor: "uptime", Stance: "notice", Means: "a reboot is pending",
		Responses: []runbook.Response{{ID: "mention_reboot", Kind: runbook.KindSay, Describe: "say so"}}}
	user := "sensor: uptime\nHere's what was measured.\n  uptime_hours: 1.2\n\n" + e.ForPrompt() + "What's your finding?\n"
	prompt := "You're the ghost who lives in this laptop." + store.PromptSeparator + user
	ps := promptParts(prompt)
	if got := kinds(ps); got != "system task tools" {
		t.Fatalf("kinds: %s", got)
	}
	addsUp(t, prompt, ps)
	if !zombie(ps) {
		t.Error("a bot with no charter and no memory not called a zombie")
	}
	// With no runbook entry, the measurements are the whole task.
	ps = promptParts("sys" + store.PromptSeparator + "sensor: disk\nC: has 8% free\n")
	if got := kinds(ps); got != "system task" {
		t.Errorf("no runbook: %s", got)
	}
	// S18 step 2: the rest of the look is the record, between the task and
	// the tools.
	prompt = "sys" + store.PromptSeparator + "sensor: smart\nok\n\n" + expert.PromptHead + "\n  disk: C: 9% free\n\n" + runbook.PromptLead + "x\n"
	ps = promptParts(prompt)
	if got := kinds(ps); got != "system task record tools" {
		t.Errorf("with context: %s", got)
	}
	addsUp(t, prompt, ps)
}

func TestReflectionWithoutItsFilesIsAZombie(t *testing.T) {
	prompt := "sys" + store.PromptSeparator + reflect.Prompt(reflect.Past{}, reflect.Facts{})
	ps := promptParts(prompt)
	if !zombie(ps) {
		t.Errorf("no charter and no days, but not a zombie: %s", kinds(ps))
	}
	addsUp(t, prompt, ps)
}

func TestUnsplittablePromptIsOnePart(t *testing.T) {
	ps := promptParts("just text")
	if len(ps) != 1 || ps[0].Text != "just text" {
		t.Errorf("%+v", ps)
	}
}
