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

func TestHostedFirstReview(t *testing.T) {
	for _, tc := range []struct {
		priority     string
		calls, local int
		skip         bool
	}{
		{"prompt", 1, 0, false}, {"uncertain", 1, 1, false}, {"offline", 1, 1, false}, {"manual", 0, 1, true},
	} {
		t.Run(tc.priority, func(t *testing.T) {
			var asks []string
			g, st := noteGhost(t, "quiet", &asks)
			ctx := context.Background()
			g.currentRun = "fixture"
			if err := st.StartRun(ctx, g.currentRun, "schedule"); err != nil {
				t.Fatal(err)
			}
			g.Cfg.Realm = config.RealmProd
			g.Cfg.Help = config.HelpSettings{Enabled: true, Model: "haiku", Mode: "hosted-first"}
			g.Scheduled = !tc.skip
			g.AllTiers = false
			g.voice = voice.V4
			calls := 0
			g.testHelp = func(_ context.Context, name string, _ advisor.Brief) (advisor.Opinion, error) {
				calls++
				if name != "haiku" || len(asks) > 0 {
					t.Fatal("wrong order or provider")
				}
				if tc.priority == "offline" {
					return advisor.Opinion{}, errors.New("offline")
				}
				return advisor.Opinion{Priority: tc.priority, Cost: 0.001}, nil
			}
			r := sensor.Reading{Sensor: "harness", Severity: "warning", Interesting: true, OK: true, Payload: sensor.HarnessPayload{SiteUp: false}}
			result, _, _, _, err := g.sensorMail(ctx, r, "private fixture", nil)
			if err != nil || len(asks) != tc.local || calls != tc.calls || len(asks) > 0 && strings.Contains(asks[0], "ask_help") {
				t.Fatal(err, calls, asks)
			}
			if tc.local == 0 && (result.Quiet || !strings.Contains(result.Because, "haiku") || result.Action != "") {
				t.Fatal(result)
			}
			if _, _, _, _, err = g.sensorMail(ctx, r, "private fixture", nil); err != nil || calls != tc.calls || len(asks) != tc.local+1 {
				t.Fatal("second attempt", calls, asks, err)
			}
			u, err := st.HelpUsage(ctx, time.Now())
			if err != nil || u.Attempts != tc.calls || tc.priority == "uncertain" && u.Cost != 0.001 || tc.priority == "offline" && u.Unpriced != 1 {
				t.Fatal(u, err)
			}
		})
	}
}

func TestCloudEscalation(t *testing.T) {
	for primary, helper := range map[string]string{"luna": "sol", "haiku": "sonnet"} {
		t.Run(primary, func(t *testing.T) {
			ctx := context.Background()
			var asks []string
			g, st := noteGhost(t, "ask_help", &asks)
			g.currentRun = "fixture"
			if err := st.StartRun(ctx, g.currentRun, "schedule"); err != nil {
				t.Fatal(err)
			}
			g.Cfg.Realm = config.RealmProd
			g.Cfg.Help = config.HelpSettings{Enabled: true, Mode: "cloud", Model: primary}
			g.Scheduled = true
			g.AllTiers = false
			g.voice = voice.V4
			calls := 0
			g.testHelp = func(_ context.Context, name string, _ advisor.Brief) (advisor.Opinion, error) {
				calls++
				if name != helper || len(asks) != 1 {
					t.Fatal(name, asks)
				}
				return advisor.Opinion{Priority: "prompt", Cost: 0.01}, nil
			}
			r := sensor.Reading{Sensor: "harness", Severity: "warning", Interesting: true, OK: true, Payload: sensor.HarnessPayload{SiteUp: false}}
			result, _, _, _, err := g.sensorMail(ctx, r, "fixture", nil)
			if err != nil || calls != 1 || !strings.Contains(result.Because, advisor.Model(helper)) {
				t.Fatal(result, calls, err)
			}
		})
	}
}
