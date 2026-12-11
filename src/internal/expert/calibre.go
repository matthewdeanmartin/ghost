package expert

import (
	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func calibreHealth(f Facts) (Conclusion, bool) {
	p, ok := get[sensor.CalibrePayload](f, "calibre_web")
	if !ok {
		return Conclusion{}, false
	}
	c := Conclusion{Severity: "warning", Response: "describe_only"}
	switch {
	case p.DockerDown:
		c.Quiet = true
		c.Because = []string{"calibre_web: Docker is down"}
	case p.Exposed:
		c.Says = "The book library is published beyond loopback."
		c.Because = []string{"calibre_web: a published port has a non-loopback binding"}
	case !p.Running || !p.Answering:
		if v, _ := get[inventory.Snapshot](f, "calibre_inventory"); v.Known() && v.Differences() != "" {
			return Conclusion{Quiet: true, Because: []string{"calibre_inventory: the review includes endpoint availability"}}, true
		}
		c.Response = "restart_calibre_web"
		c.Says = "Calibre-Web is not answering its local sign-in page."
		if !p.Running {
			c.Says = "The Calibre-Web container is not running."
		}
		c.Because = []string{"calibre_web: " + c.Says}
	case p.Latest != "" && p.Version != "" && p.Latest != p.Version:
		c.Severity = "info"
		c.Says = "The installed Calibre-Web image is " + p.Version + "; LinuxServer lists " + p.Latest + "."
		c.Because = []string{"calibre_web: installed and release tags differ"}
	default:
		c.Quiet = true
		c.Because = []string{"calibre_web: local library answers"}
	}
	return c, true
}
