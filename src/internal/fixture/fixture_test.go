package fixture

import (
	"encoding/json"
	"strings"
	"testing"
)

// THE BUG THIS TEST EXISTS FOR.
//
// The first scrubber dropped any key named "profiles", which duly destroyed
// firewall.profiles -- the Domain/Private/Public firewall profiles, which are
// not operator traces at all and are the entire point of that sensor.
//
// Keying on a field NAME is guessing. Two sensors are allowed to use the same
// word. Scrubbing keys on the VALUE SHAPE instead: an ssid-bearing object.
func TestScrubKeepsFirewallProfiles(t *testing.T) {
	in := []byte(`{"payload":{"profiles":[
	  {"name":"Domain","enabled":true},
	  {"name":"Private","enabled":true},
	  {"name":"Public","enabled":true}]}}`)
	out, removed, err := Scrub(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Domain", "Private", "Public"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("scrub destroyed the %s firewall profile; it is not an operator trace", want)
		}
	}
	if len(removed) != 0 {
		t.Errorf("removed %v from a payload with nothing private in it", removed)
	}
}

// The thing actually being protected: where the laptop has been.
func TestScrubRemovesSSIDs(t *testing.T) {
	in := []byte(`{"payload":{"profile_count":8,"profiles":[
	  {"ssid":"SomeHotelWiFi","auth":"WPA2"},
	  {"ssid":"AnAirportNetwork","auth":"open"}]}}`)
	out, removed, err := Scrub(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, leak := range []string{"SomeHotelWiFi", "AnAirportNetwork"} {
		if strings.Contains(s, leak) {
			t.Errorf("SSID %q survived scrubbing; this repo is public", leak)
		}
	}
	// The COUNT is the analytically useful part and must survive.
	if !strings.Contains(s, "8") {
		t.Error("profile_count was destroyed; the count is what has analytic value")
	}
	if len(removed) == 0 {
		t.Error("scrub removed SSIDs but did not report doing so")
	}
}

func TestScrubRedactsUserPaths(t *testing.T) {
	in := []byte(`{"payload":{"command":"C:\\Users\\someperson\\Thing.exe"}}`)
	out, _, err := Scrub(in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "someperson") {
		t.Errorf("username survived in %s", out)
	}
}

// A transcript claims to be what the machine said. Edits make it a synthetic.
// Allowing both at once would let a hand-tuned payload be presented as an
// observation, which is the fixture equivalent of an unwatermarked letter.
func TestTranscriptWithEditsIsRejected(t *testing.T) {
	m := Manifest{
		Name:   "x",
		Source: SourceTranscript,
		Edits:  []Edit{{Sensor: "disk", Path: "free_pct", From: 9.2, To: 0.4, Why: "test"}},
	}
	if err := m.Validate(); err == nil {
		t.Fatal("a transcript carrying hand edits must not validate: it is a synthetic")
	}
}

func TestSyntheticRequiresAReasonForEachEdit(t *testing.T) {
	m := Manifest{
		Name:   "x",
		Source: SourceSynthetic,
		Edits:  []Edit{{Sensor: "disk", Path: "free_pct", From: 9.2, To: 0.4}},
	}
	if err := m.Validate(); err == nil {
		t.Fatal("an edit with no stated reason must not validate")
	}
}

// Scrubbing must never produce invalid JSON, whatever it removes.
func TestScrubOutputStaysValidJSON(t *testing.T) {
	in := []byte(`{"payload":{"profiles":[{"ssid":"a"}],"nested":{"deep":{"ssid":"b"}}},"ok":true}`)
	out, _, err := Scrub(in)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("scrub produced invalid JSON: %v", err)
	}
	if strings.Contains(string(out), `"a"`) {
		t.Error("top-level ssid survived")
	}
	if strings.Contains(string(out), `"b"`) {
		t.Error("nested ssid survived; scrubbing must recurse")
	}
}
