package runbook

import (
	_ "embed"
	"encoding/json"
)

// Workflow describes the branches of an existing service executor. The action
// remains a compiled identifier. No step text is interpreted as a command.
type Workflow struct {
	Action  string   `json:"action"`
	Title   string   `json:"title"`
	Sensor  string   `json:"sensor"`
	Related []string `json:"related"`
	Problem string   `json:"problem"`
	Healthy string   `json:"healthy"`
	Guard   string   `json:"guard"`
	Repair  string   `json:"repair"`
	Verify  string   `json:"verify"`
	Rule    string   `json:"rule"`
}

//go:embed workflows.json
var workflowData []byte

var Workflows []Workflow

func init() {
	if err := json.Unmarshal(workflowData, &Workflows); err != nil {
		panic(err)
	}
}

func WorkflowFor(action string) (Workflow, bool) {
	for _, w := range Workflows {
		if w.Action == action {
			return w, true
		}
	}
	return Workflow{}, false
}
