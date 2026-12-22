package ghost

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestWeatherComesFromTheBody(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.StartRun(ctx, "r", "schedule"); err != nil {
		t.Fatal(err)
	}
	g := Ghost{Store: st}
	add := func(sensor string, daysAgo int, payload string) {
		t.Helper()
		if _, err := st.InsertReading(ctx, store.Reading{RunID: "r", Sensor: sensor, OK: true, TakenAt: time.Now().AddDate(0, 0, -daysAgo), Payload: payload}); err != nil {
			t.Fatal(err)
		}
	}
	heat := func(daysAgo, c int) {
		add("model_gpu", daysAgo, fmt.Sprintf(`{"workload":{"Samples":[{"TempC":60},{"TempC":%d,"ThermalLimit":true}]}}`, c))
	}
	add("uptime", 0, `{"boot_time":"2030-01-02T08:00:00-05:00"}`)
	for d := 6; d > 1; d-- {
		heat(d, 70)
	}
	// Always at the limit is this card's ordinary weather, and four days is
	// too short a history to call anything unusual.
	heat(1, 70)
	if w, boot := g.weather(ctx, ""); w.Kind != "" || boot == "" {
		t.Fatal(w, boot)
	}
	heat(0, 72)
	if w, _ := g.weather(ctx, "2030-01-02T07:59:56-05:00"); w.Kind != garden.Warm {
		t.Fatal(w)
	}
	if w, _ := g.weather(ctx, "2030-01-01T08:00:00-05:00"); w.Kind != garden.Snow {
		t.Fatal(w)
	}
}
