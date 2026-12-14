package ghost

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

func TestHelpAfterLocalDecision(t *testing.T) {
	for _, tc := range []struct {
		reply           string
		attempts, calls int
		offline         bool
	}{
		{"quiet", 1, 0, false}, {"write Check the site.", 1, 0, false}, {"ask_help", 1, 1, false}, {"invalid", 2, 1, false}, {"ask_help", 3, 1, true},
	} {
		name := tc.reply
		if tc.offline {
			name += "_offline"
		}
		t.Run(name, func(t *testing.T) {
			var asks []string
			g, st := noteGhost(t, tc.reply, &asks)
			ctx := context.Background()
			g.currentRun = "fixture"
			if err := st.StartRun(ctx, g.currentRun, "schedule"); err != nil {
				t.Fatal(err)
			}
			g.Cfg.Realm = config.RealmProd
			g.Cfg.Help.Enabled = true
			g.Scheduled = true
			g.AllTiers = false
			g.voice = voice.V4
			r := sensor.Reading{Sensor: "harness", Severity: "warning", Interesting: true, OK: true, Payload: sensor.HarnessPayload{SiteUp: false}}
			calls := 0
			g.testHelp = func(_ context.Context, name string, _ advisor.Brief) (advisor.Opinion, error) {
				calls++
				if name != "luna" || len(asks) == 0 {
					t.Fatal("wrong provider or skipped local")
				}
				if tc.offline {
					return advisor.Opinion{}, errors.New("offline")
				}
				return advisor.Opinion{Priority: "routine"}, nil
			}
			got, _, _, _, err := g.sensorMail(ctx, r, "private fixture", nil)
			if (err != nil) != tc.offline || len(asks) != tc.attempts || calls != tc.calls || !strings.Contains(asks[0], "ask_help") {
				t.Fatalf("asks %d calls %d err %v", len(asks), calls, err)
			}
			if tc.calls == 1 {
				if !tc.offline && (got.Quiet || got.Severity != "warning" || got.Action != "" || !strings.Contains(got.Because, "luna")) {
					t.Fatal(got)
				}
				if _, call := g.helpFor(ctx, r, time.Now().Format(time.DateOnly)); call != nil {
					t.Fatal("offered spent tool")
				}
				if id, e := st.ReserveHelp(ctx, "another", time.Now().Format(time.DateOnly), "second"); e != nil || id != 0 {
					t.Fatal("reused daily call", id, e)
				}
			}
			g.Cfg.UseCanary()
			if _, call := g.helpFor(ctx, r, "other-day"); call != nil {
				t.Fatal("canary allowed help")
			}
			g.Cfg.Realm = config.RealmProd
			g.Simulated.Name = "replay"
			if _, call := g.helpFor(ctx, r, "other-day"); call != nil {
				t.Fatal("replay allowed help")
			}
		})
	}
}
