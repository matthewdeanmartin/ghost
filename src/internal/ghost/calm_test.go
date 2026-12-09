package ghost

import (
	"testing"
	"time"
)

// A heartbeat must go out on the FIRST run, so that a freshly installed ghost
// is not silently indistinguishable from a broken one.
func TestFirstRunIntroducesItself(t *testing.T) {
	g := &Ghost{}
	note := g.heartbeatNote(0, 17)
	for _, want := range []string{"now watching", "17 sensors"} {
		if !containsStr(note, want) {
			t.Errorf("first-run note = %q, want it to mention %q", note, want)
		}
	}
}

// A later heartbeat must say how long the silence was, because the whole
// purpose is to make silence legible.
func TestHeartbeatStatesTheDurationOfSilence(t *testing.T) {
	g := &Ghost{}
	note := g.heartbeatNote(8*24*time.Hour, 17)
	for _, want := range []string{"Still watching", "8 days", "broken watchdog"} {
		if !containsStr(note, want) {
			t.Errorf("heartbeat = %q, want it to mention %q", note, want)
		}
	}
}

// The note is written by Go. If a model ever produced it, the risk is that it
// invents significance in a statement whose entire content is "nothing
// happened" -- confabulation at its purest, for no benefit.
func TestHeartbeatIsDeterministic(t *testing.T) {
	g := &Ghost{}
	a := g.heartbeatNote(9*24*time.Hour, 17)
	b := g.heartbeatNote(9*24*time.Hour, 17)
	if a != b {
		t.Error("the heartbeat must be deterministic; it is a template, not a generation")
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
