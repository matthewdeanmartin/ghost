package ghost

import (
	"github.com/matthewdeanmartin/ghost/internal/flat"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// The operator reads every conversation on the admin site:
//
//	"If we are giving the bot json we're giving me json because I have to
//	 read conversations."
//
// So no prompt may carry JSON. Before this test existed, lab_drift and
// updates_pending had no builder and fell through to a raw dump.
func TestNoPromptCarriesJSON(t *testing.T) {
	type unbuilt struct {
		Things []struct {
			Name string `json:"name"`
			Size int    `json:"size_mb"`
		} `json:"things"`
		Fine bool   `json:"fine"`
		Note string `json:"note"`
	}
	var many unbuilt
	for i := 0; i < 12; i++ {
		many.Things = append(many.Things, struct {
			Name string `json:"name"`
			Size int    `json:"size_mb"`
		}{"item", i})
	}
	payloads := map[string]any{
		"lab_drift": sensor.LabDriftPayload{Available: true, Checked: 6, Recent: []sensor.DriftItem{
			{File: "dev.yml", ModifiedAgo: "3 hours"},
			{File: "security-lab.yml", ModifiedAgo: "1 days", Forbidden: true, Why: "deliberately vulnerable"},
		}, Note: "a note written for humans"},
		"lab_drift_missing": sensor.LabDriftPayload{Available: false, Note: "no lab_dir configured"},
		"updates_pending": sensor.UpdatesPayload{Available: true, Count: 12,
			Updates: []sensor.PendingUpdate{{Title: "a"}, {Title: "b"}, {Title: "c"}, {Title: "d"}},
			Note:    "read-only: the ghost never downloads or installs an update"},
		"updates_failed":  sensor.UpdatesPayload{Available: false, Reason: "0x80240044"},
		"some_new_sensor": many,
	}
	for _, id := range voice.IDs() {
		cfg := config.Default()
		cfg.Model.Voice = id
		g := &Ghost{Cfg: cfg}
		for name, p := range payloads {
			r := sensor.Reading{Sensor: name, TakenAt: time.Now(), OK: true, Payload: p}
			user, _, err := g.prompt(r, 0, "")
			if err != nil {
				t.Fatal(err)
			}
			for _, bad := range []string{"{", "}", `":`, "[{"} {
				if strings.Contains(user, bad) {
					t.Errorf("%s/%s: prompt contains %q:\n%s", id, name, bad, user)
				}
			}
			// The disclaimer that came back out of the model as "the note
			// confirms the ghost never downloads or installs anything".
			if strings.Contains(user, "never downloads") {
				t.Errorf("%s/%s: a human-facing disclaimer reached the model", id, name)
			}
			// The deliberately-vulnerable stack is counted, never named.
			if strings.Contains(user, "security-lab") {
				t.Errorf("%s/%s: a forbidden stack was named", id, name)
			}
		}
	}
}

func TestFlattenCapsAndSaysSo(t *testing.T) {
	raw := `{"hosts":["a","b","c","d","e","f","g"],"rows":[{"n":1},{"n":2},{"n":3},{"n":4},{"n":5},{"n":6}],"ok":true,"pct":12.345}`
	got := flat.Flatten(raw)
	for _, want := range []string{"and 2 more", "rows: and 1 more", "ok: yes", "pct: 12.3"} {
		if !strings.Contains(got, want) {
			t.Errorf("flatten missing %q:\n%s", want, got)
		}
	}
	if strings.ContainsAny(got, `{}"`) {
		t.Errorf("flatten left JSON syntax behind:\n%s", got)
	}
}
