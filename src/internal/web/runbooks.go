package web

import (
	"fmt"
	"net/http"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
)

type ServiceWorkflow struct {
	Workflow    runbook.Workflow `json:"workflow"`
	Unavailable string           `json:"unavailable"`
}

type RunbookRequest struct {
	Action string `json:"action"`
}

func (s *Server) workflowUnavailable(action string) string {
	switch {
	case s.Cfg.IsCanary():
		return "Service repairs run in production."
	case action == "restart_calibre_web" && !s.Cfg.Books.Enabled:
		return "Enable the book library in configuration to use this repair."
	case action == "restart_immich" && (s.Cfg.Immich.Dir == "" || s.Cfg.LabDir == ""):
		return "Configure the Immich project and lab folders to use this repair."
	}
	return ""
}

func (s *Server) v1Runbooks(r *http.Request) (any, error) {
	var rows []ServiceWorkflow
	for _, workflow := range runbook.Workflows {
		reason := s.workflowUnavailable(workflow.Action)
		if reason == "" {
			var err error
			reason, err = s.Store.ServiceRequestState(r.Context(), workflow.Action, true)
			if err != nil {
				return nil, err
			}
		}
		rows = append(rows, ServiceWorkflow{workflow, reason})
	}
	return rows, nil
}

func (s *Server) requestRunbook(w http.ResponseWriter, r *http.Request) error {
	workflow, ok := runbook.WorkflowFor(r.FormValue("action"))
	if !ok {
		return fmt.Errorf("unknown service workflow")
	}
	if allowed, why := runbook.MayGhostPerform(workflow.Action); !allowed {
		return fmt.Errorf("%s", why)
	}
	if why := s.workflowUnavailable(workflow.Action); why != "" {
		return fmt.Errorf("%s", why)
	}
	_, err := s.Store.RequestService(r.Context(), "", 0, workflow.Action, "Requested from Runbooks. "+workflow.Guard+" "+workflow.Repair, true)
	if err != nil {
		return err
	}
	return wrote(w)
}
