package config

import "testing"

func TestProfiles(t *testing.T) {
	for _, p := range []string{"lenovo", "local", "go-only", "typo"} {
		t.Setenv("GHOST_PROFILE", p)
		c, e := Load(t.TempDir())
		if p == "typo" {
			if e == nil {
				t.Fatal("accepted unknown profile")
			}
			continue
		}
		if e != nil || c.HasModel() != (p != "go-only") || c.UsesSensor("model_gpu") != (p == "lenovo") || c.HasDocker() != (p == "lenovo") {
			t.Fatal(p, e)
		}
	}
}
