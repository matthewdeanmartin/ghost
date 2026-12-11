package expert

import (
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func TestCalibrePriorities(t *testing.T) {
	for _, tc := range []struct {
		p        sensor.CalibrePayload
		quiet    bool
		response string
	}{
		{sensor.CalibrePayload{DockerDown: true}, true, "describe_only"},
		{sensor.CalibrePayload{Running: true, Answering: true}, true, "describe_only"},
		{sensor.CalibrePayload{Exposed: true}, false, "describe_only"},
		{sensor.CalibrePayload{Running: true}, false, "restart_calibre_web"},
		{sensor.CalibrePayload{}, false, "restart_calibre_web"},
		{sensor.CalibrePayload{Running: true, Answering: true, Version: "a", Latest: "b"}, false, "describe_only"},
	} {
		v, ok := calibreHealth(NewFacts([]sensor.Reading{{Sensor: "calibre_web", OK: true, Payload: tc.p}}, Limits{}))
		if !ok || v.Quiet != tc.quiet || v.Response != tc.response {
			t.Fatal(tc, v)
		}
	}
}
