package sensor

import (
	"errors"
	"testing"
)

// S26: Docker Desktop stopped is a fact, not a broken sensor. The texts are
// what the docker CLI says on Windows (canary, 2026-12-10).
func TestDaemonDownIsRecognised(t *testing.T) {
	down := []string{
		"docker ps -a: exit status 1: error during connect: This error may indicate that the docker daemon is not running.: Get \"http://%2F%2F.%2Fpipe%2Fdocker_engine/v1.24/containers/json\": open //./pipe/docker_engine: The system cannot find the file specified.",
		"Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?",
	}
	for _, m := range down {
		if !daemonDown(errors.New(m)) {
			t.Errorf("not recognised as Docker stopped: %q", m)
		}
	}
	for _, m := range []string{"docker is not on PATH", "docker timed out after 25s", "permission denied"} {
		if daemonDown(errors.New(m)) {
			t.Errorf("taken for Docker stopped, but is a real failure: %q", m)
		}
	}
	if daemonDown(nil) {
		t.Error("no error is not Docker stopped")
	}
}
