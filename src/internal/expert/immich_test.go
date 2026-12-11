package expert

import (
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"testing"
)

func TestImmichRules(t *testing.T) {
	for _, id := range []string{"docker_down", "down", "partial", "unhealthy", "not_answering", "exposed", "outdated", "current"} {
		p := sensor.ImmichPayload{Answering: true, Version: "v1", URL: "http://localhost:2283"}
		for _, name := range []string{"immich_server", "immich_redis", "immich_postgres"} {
			p.Containers = append(p.Containers, sensor.ImmichContainer{Name: name, State: "running"})
		}
		latest := "v1"
		switch id {
		case "docker_down":
			p.DockerDown = true
		case "down":
			p.Answering = false
			p.Containers = nil
		case "partial":
			p.Containers = p.Containers[:1]
		case "unhealthy":
			p.Containers[0].Health = "unhealthy"
		case "not_answering":
			p.Answering = false
		case "exposed":
			p.Containers[0].Exposed = true
		case "outdated":
			latest = "v2"
		}
		got := settle(reading("immich", p, "info", false), reading("immich_release", sensor.ImmichReleasePayload{Latest: latest}, "info", false))
		if !got["immich_release"].Quiet {
			t.Fatal(got)
		}
		if id == "current" || id == "down" || id == "partial" {
			if _, ok := got["immich"]; ok {
				t.Fatal(got)
			}
			continue
		}
		c := must(t, got, "immich", "immich."+id)
		if id == "docker_down" && !c.Quiet {
			t.Fatal(c)
		}
	}
}
