package finding

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
)

// Only an offered action with an implemented proposal consumer can reach the
// model dispatch path. Advisory identifiers, including colliding names, are text.
func ProposalAction(r runbook.Response) string {
	if r.Kind != runbook.KindPropose && r.Kind != runbook.KindAutonomous {
		return ""
	}
	switch r.Action {
	case "start_docker", "restart_docker_desktop", "restart_immich", "restart_calibre_web":
		return r.Action
	}
	return ""
}

func MailRequest(sensor, severity, person, evidence string, offered map[string]runbook.Response) (string, string) {
	var options []string
	for id, resp := range offered {
		if ProposalAction(resp) != "" {
			options = append(options, id)
		}
	}
	sort.Strings(options)
	var b strings.Builder
	b.WriteString(evidence)
	fmt.Fprintf(&b, "\nGo recorded %s as %s. Would a note help %s decide what to do about this reading? Choose quiet or write a short note.\n", sensor, severity, person)
	grammar := `root ::= "quiet" | "write " note` + "\n" + `note ::= [^\r\n]{1,240}`
	if len(options) > 0 {
		var ids []string
		for _, id := range options {
			ids = append(ids, strconv.Quote(id))
			fmt.Fprintf(&b, "Optional proposal %s: %s (queued for review).\n", id, offered[id].Describe)
			if w, ok := runbook.WorkflowFor(offered[id].Action); ok {
				fmt.Fprintf(&b, "Problem: %s If already healthy: %s Stop there. Before repair: %s After approval: %s Success check: %s\n", w.Problem, w.Healthy, w.Guard, w.Repair, w.Verify)
			}
		}
		grammar += "\nchoice ::= " + strings.Join(ids, " | ")
		grammar = strings.Replace(grammar, `"write " note`, `"write " note ("\npropose " choice)?`, 1)
	}
	return b.String(), grammar
}

func ParseMail(raw, sensor, severity string, offered map[string]runbook.Response) (Result, error) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	if raw == "quiet" {
		return Result{Quiet: true}, nil
	}
	line, selected, extra := strings.Cut(raw, "\n")
	note, ok := strings.CutPrefix(line, "write ")
	if !ok || strings.TrimSpace(note) == "" || len([]rune(note)) > 240 {
		return Result{}, errors.New("expected quiet or a short note")
	}
	d := Result{Sensor: sensor, Severity: severity, Body: strings.TrimSpace(note)}
	if extra {
		id, ok := strings.CutPrefix(selected, "propose ")
		action := ProposalAction(offered[id])
		if !ok || action == "" {
			return Result{}, errors.New("proposal was not offered")
		}
		d.Response, d.Action = id, action
	}
	return d, nil
}
