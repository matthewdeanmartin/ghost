package harnessbench

import (
	"slices"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

func TestMatchedTonePanelAndReplay(t *testing.T) {
	msgs := []model.Message{{Role: "system", Content: voice.WorkerCharter}, {Role: "user", Content: "One fictional reading."}}
	panel := ToneConditions(false, 1)
	reverse := ToneConditions(false, 2)
	ids, phrases, registers := map[string]bool{}, map[string]bool{}, map[string]int{}
	for i, tone := range panel {
		if tone != reverse[len(panel)-1-i] || ids[tone.ID] || phrases[tone.Text] {
			t.Fatalf("duplicate phrasing or unbalanced order at %d", i)
		}
		ids[tone.ID], phrases[tone.Text] = true, true
		registers[tone.Register]++
		m := tone.messages(msgs)
		if m[1] != msgs[1] || !strings.HasSuffix(m[0].Content, tone.Text) || msgs[0].Content != voice.WorkerCharter {
			t.Fatal("a trial changed the shared evidence or task")
		}
	}
	if len(panel) != 10 || registers["supportive"] != 5 || registers["authoritarian"] != 5 {
		t.Fatal(registers)
	}
	replay := ToneConditions(true, 1)
	if len(replay) != 1 || !slices.Equal(replay[0].messages(msgs), msgs) {
		t.Fatal("historical replay changed the prompt")
	}
}
