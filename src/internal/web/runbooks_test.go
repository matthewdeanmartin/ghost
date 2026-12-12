package web

import (
	"context"
	"net/http"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

func TestOperatorRunbookUsesExistingApprovalQueue(t *testing.T) {
	s, st := newTestServer(t)
	request := func(action string, want int) {
		t.Helper()
		w := postJSON(s, "/api/v1/runbooks/request", RunbookRequest{Action: action}, true)
		if w.Code != want {
			t.Fatalf("%s: %d %s", action, w.Code, w.Body.String())
		}
	}
	request("suggest_reboot", http.StatusBadRequest)
	request("restart_docker_desktop", http.StatusOK)
	request("restart_docker_desktop", http.StatusOK)
	ps, err := st.ServiceProposals(context.Background(), "restart_docker_desktop")
	if err != nil || len(ps) != 1 || ps[0].Decision != "" || ps[0].DoneAt != "" || ps[0].ExpiresAt == "" {
		t.Fatalf("expected one expiring request waiting for approval: %+v %v", ps, err)
	}
	s.Cfg.Realm = config.RealmCanary
	request("start_docker", http.StatusBadRequest)
}
