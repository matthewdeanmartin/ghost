package expert

import "github.com/matthewdeanmartin/ghost/internal/sensor"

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
	case !p.Running && !p.Answering:
		c.Quiet = true
		c.Because = []string{"calibre_web: library is stopped; demand is unknown"}
	case !p.Answering:
		c.Response = "restart_calibre_web"
		c.Says = "Calibre-Web is running but its local sign-in page did not answer."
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
