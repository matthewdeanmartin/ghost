package sensor

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
)

func TestComposeInventoryCountsServiceIdentities(t *testing.T) {
	cfg := []byte(`{"name":"immich","services":{"api":{"deploy":{"replicas":2},"depends_on":{"init":{"condition":"service_completed_successfully"}}},"database":{},"disabled-by-scale":{"scale":0},"init":{}}}`)
	expected, err := declaredServices(cfg, inventory.Immich)
	if err != nil || !reflect.DeepEqual(expected, map[string]int{"api": 2, "database": 1, "disabled-by-scale": 0}) {
		t.Fatal(expected, err)
	}
	row := func(name, state, oneoff string) string {
		b, _ := json.Marshal(map[string]string{"State": state, "Labels": "com.docker.compose.project=immich,com.docker.compose.service=" + name + ",com.docker.compose.oneoff=" + oneoff})
		return string(b)
	}
	raw := strings.Join([]string{row("api", "running", "False"), row("api", "running", "False"), row("old", "running", "False"), row("database", "exited", "False"), row("database", "running", "True"), row("init", "running", "False"), row("optional", "running", "False")}, "\n")
	actual, err := runningServices(raw, inventory.Immich, map[string]bool{"optional": true, "init": true})
	if err != nil {
		t.Fatal(err)
	}
	p := inventory.Snapshot{Project: inventory.Immich, Expected: expected, Running: actual}
	if p.Differences() != "database: expected 1, running 0; old: expected 0, running 1" {
		t.Fatal(p)
	}
	for _, bad := range []string{"bad json", row("", "running", "False"), strings.Replace(row("api", "running", "False"), "project=immich", "project=other", 1)} {
		if _, err := runningServices(bad, inventory.Immich, nil); err == nil {
			t.Fatal("partial output accepted", bad)
		}
	}
	for _, bad := range []string{`{"name":"other","services":{"api":{}}}`, `{"name":"immich","services":{"api":{"scale":2,"deploy":{"replicas":3}}}}`} {
		if _, err := declaredServices([]byte(bad), inventory.Immich); err == nil {
			t.Fatal("bad declaration accepted", bad)
		}
	}
	empty, err := runningServices("", inventory.Immich, nil)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatal(empty, err)
	}
	historical, err := Revive("lab_drift", []byte(`{"recently_modified":[{"file":"old.yml"}]}`))
	if err != nil || historical.Interesting {
		t.Fatal(historical, err)
	}
}
