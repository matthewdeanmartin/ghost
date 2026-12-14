package web

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestSensorHistory(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	st.StartRun(ctx, "real", "schedule")
	st.StartRun(ctx, "replay", "sim")
	now := time.Now().UTC().Truncate(time.Second)
	for _, tc := range []struct {
		name, payload, missing string
		value                  float64
	}{
		{"linux_thermal", `{"CPU":52.5}`, `{"CPU":null}`, 52.5},
		{"linux_cpu", `{"BusyPercent":0}`, `{}`, 0},
		{"linux_memory", `{"AvailableKiB":1048576}`, `{}`, 1},
		{"linux_disk", `[{"Role":"root","AvailableBytes":1073741824}]`, `[{"Role":"root"}]`, 1},
		{"memory", `{"commit_pct":0}`, `{"used_pct":45}`, 0},
		{"model_gpu", `{"vram_used_mb":1200}`, `{}`, 1200},
		{"battery", `{"has_battery":true,"percent_left":82}`, `{"has_battery":true,"percent_left":-1}`, 82},
		{"disk", `{"volumes":[{"mount":"X:","free_gb":0},{"mount":"Y:","free_gb":80}]}`, `{"volumes":[{"mount":"X:"}]}`, 0},
	} {
		reading(t, st, "real", tc.name, now.Add(-91*24*time.Hour), tc.payload)
		reading(t, st, "real", tc.name, now.Add(-time.Hour), tc.missing)
		reading(t, st, "real", tc.name, now, tc.payload)
		reading(t, st, "replay", tc.name, now, tc.payload)
		var charts []HistorySeries
		if status := getJSON(t, s, "/api/v1/sensors/"+tc.name+"/series?days=9999", &charts); status != 200 || len(charts) == 0 {
			t.Fatalf("%s: %d %+v", tc.name, status, charts)
		}
		if pt := charts[0].Points; len(pt) != 1 || pt[0].Value != tc.value || pt[0].At != stamp(now) {
			t.Errorf("%s points: %+v", tc.name, pt)
		}
		if tc.name == "disk" && (len(charts) != 2 || charts[1].Label != "Y:" || charts[0].Warning != s.Cfg.Thresholds.DiskWarnFreeGB) {
			t.Fatalf("drives: %+v", charts)
		}
	}
	if w := get(t, s, "/api/v1/sensors/uptime/series", ctx); w.Code != 200 || w.Body.String() != "[]\n" {
		t.Fatalf("empty: %d %s", w.Code, w.Body)
	}
}

func TestSensorHistoryKeepsLatest2000Readings(t *testing.T) {
	s, st := newTestServer(t)
	st.StartRun(context.Background(), "r", "schedule")
	start := time.Now().UTC().Add(-time.Hour)
	for i := 0; i < 2002; i++ {
		reading(t, st, "r", "model_gpu", start.Add(time.Duration(i)*time.Second), fmt.Sprintf(`{"vram_used_mb":%d}`, i))
	}
	var series []HistorySeries
	getJSON(t, s, "/api/v1/sensors/model_gpu/series", &series)
	if len(series) != 1 || len(series[0].Points) != 2000 || series[0].Points[0].Value != 2 || series[0].Points[1999].Value != 2001 {
		t.Fatal("history is not the latest 2000 measurements in chronological order")
	}
}
