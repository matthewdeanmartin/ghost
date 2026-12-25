package changes

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCompare(t *testing.T) {
	early := time.Date(2030, 3, 1, 8, 0, 0, 0, time.UTC)
	late := early.AddDate(0, 0, 3)
	from, to := Snapshot{}, Snapshot{}
	put := func(name, a, b string) {
		from[name], to[name] = Taken{early, []byte(a)}, Taken{late, []byte(b)}
	}
	put("disk", `{"volumes":[{"mount":"Q:","free_gb":90},{"mount":"R:","free_gb":10}]}`, `{"volumes":[{"mount":"Q:","free_gb":61.5},{"mount":"R:","free_gb":10.2},{"mount":"S:","free_gb":5}]}`)
	put("disk_usage", `{"scans":[]}`, `{"scans":[{"mount":"Q:","changes":[{"path":"Q:/cache","delta":21474836480},{"path":"Q:/tmp","delta":1000}]}]}`)
	put("winget_outdated", `{"packages":[{"name":"Editor","id":"e","installed":"1","available":"2"},{"name":"Player","id":"p","installed":"3","available":"4"}]}`,
		`{"packages":[{"name":"Editor","id":"e","installed":"2","available":"5"},{"name":"Shell","id":"s","installed":"7","available":"8"}]}`)
	put("startup_items", `{"items":[{"name":"Sync","source":"run","command":"a"}]}`, `{"items":[{"name":"Sync","source":"run","command":"b"},{"name":"Helper","source":"run","command":"c"}]}`)
	put("uptime", `{"boot_time":"2030-02-20T07:00:00Z","pending_reboot":true}`, `{"boot_time":"2030-03-03T07:00:00Z","pending_reboot":false}`)
	put("docker_state", `{"docker_available":false}`, `{"docker_available":true,"containers":[{"name":"db","state":"running"}]}`)
	put("updates_pending", `{"query_succeeded":false}`, `{"query_succeeded":true,"updates":[{"title":"Patch"}]}`)
	put("firewall", `{"profiles":[{"name":"public","enabled":true}]}`, `{"profiles":[{"name":"public","enabled":false}]}`)
	put("defender", `not json`, `{"realtime_protection_enabled":false}`)
	from["appx_inventory"] = Taken{early, []byte(`{"packages":[]}`)} // no later reading

	var got []string
	for _, c := range Compare(from, to) {
		if c.Sensor == "" || c.Kind == "" || !c.From.Equal(early) || !c.To.Equal(late) {
			t.Errorf("incomplete %+v", c)
		}
		got = append(got, c.Text)
	}
	for _, want := range []string{
		"Q: lost 28.5 GB of free space, from 90.0 GB to 61.5 GB.",
		"The folder Q:/cache grew by 20.0 GB between the last two scans of Q:.",
		"Editor went from 1 to 2.", "Player was updated or removed. It was at 3.", "Update available for Shell: 7 to 8.",
		"A startup command was edited: Sync (run).", "Now starts with Windows: Helper (run).",
		"Windows no longer wants a restart.", "Docker is answering again.", "The public firewall was turned off.",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	// Eleven: those ten and the restart. Small moves, new volumes, failed
	// queries and unreadable payloads are not changes.
	if len(got) != 11 || !strings.HasPrefix(got[0], "Q: lost") {
		t.Errorf("%d: %q", len(got), got)
	}
	if back := Compare(from, from); len(back) != 0 {
		t.Errorf("a moment differs from itself: %v", back)
	}
}
