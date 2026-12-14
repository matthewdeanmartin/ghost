package features

import (
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

func TestAdminProviders(t *testing.T) {
	c := config.Default()
	c.Machine.Profile = "local"
	c.Immich.Dir = "configured"
	docker := true
	c.Machine.Docker = &docker
	check := func(observe bool, want map[string]bool) {
		t.Helper()
		for _, f := range Admin(c, observe) {
			if v, ok := want[f.ID]; ok && v == f.Enabled {
				delete(want, f.ID)
			}
		}
		if len(want) != 0 {
			t.Fatalf("missing or incorrect flags %v", want)
		}
	}
	check(true, map[string]bool{"writes": false, "model": true, "docker": false, "immich": false, "tasks": false, "chat": false})
	check(false, map[string]bool{"writes": true, "model": true, "docker": true, "immich": true, "tasks": true, "chat": true})
	c.Immich.Dir = ""
	check(false, map[string]bool{"docker": true, "immich": false})
	docker = false
	c.Machine.Profile = "go-only"
	check(false, map[string]bool{"model": false, "chat": false, "docker": false})
}
