package finding

import (
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
)

func TestMailCanOnlyProposeAnOfferedAction(t *testing.T) {
	offered := map[string]runbook.Response{
		"restart_docker_desktop": {Kind: runbook.KindSay, Action: "restart_docker_desktop"},
		"check-service":          {Kind: runbook.KindPropose, Action: "restart_immich", Describe: "Bring the photo service back up"},
		"unimplemented":          {Kind: runbook.KindPropose, Action: "clear_cache"},
	}
	_, grammar := MailRequest("docker", "warning", "Alex", "measurements", offered)
	if !strings.Contains(grammar, "check-service") || strings.Contains(grammar, "restart_docker_desktop") {
		t.Fatal(grammar)
	}
	for _, choice := range []string{"restart_docker_desktop", "unimplemented", "restart_immich", "check-service\npropose check-service"} {
		if _, err := ParseMail("write A note\npropose "+choice, "docker", "warning", offered); err == nil {
			t.Fatal(choice)
		}
	}
	quiet, err := ParseMail("quiet", "docker", "warning", offered)
	if err != nil || !quiet.Quiet || quiet.Action != "" {
		t.Fatal(quiet, err)
	}
	note, err := ParseMail("write Check the photo service\npropose check-service", "docker", "warning", offered)
	if err != nil || note.Action != "restart_immich" || note.Sensor != "docker" || note.Severity != "warning" {
		t.Fatal(note, err)
	}
}
