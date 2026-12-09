package sensor

import (
	"context"
	"encoding/json"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// Process reports which programs are actually running.
//
// WHY, and it is job 1 of the quiet-time work: installed software says what
// the operator once downloaded; RUNNING software says how the machine is
// actually used. A home-lab suggestion keyed to the installed list recommends
// companions for things never launched. Keyed to the process list, it
// recommends companions for things in daily use.
//
// NAMES AND COUNTS ONLY, NOT COMMAND LINES. Not a privacy rule -- the operator
// has authorised reading the machine, and the model is local. It is that
// command lines carry API keys, tokens and file paths, add nothing the
// catalogue can use, and would put a live credential in the database and in a
// model prompt for zero benefit. The catalogue matches on executable names.
//
// LIKE EVERY OTHER SENSOR, THIS IS ADVISORY. A running process is never a
// fault: the operator chose to run it. So this is recorded, never judged --
// the same correction browser_novelty needed.
type Process struct{}

func (Process) Name() string { return "process_list" }

// Tier1: cheaper than a 20 MB SQLite copy, dearer than reading a counter, and
// the answer changes over hours rather than minutes.
func (Process) Tier() Tier { return Tier1 }

type ProcStat struct {
	Name      string  `json:"name"`
	Instances int     `json:"instances"`
	WorkingMB float64 `json:"working_mb"`
}

type ProcessPayload struct {
	Total    int        `json:"total"`
	Distinct int        `json:"distinct"`
	Top      []ProcStat `json:"top"`
	Note     string     `json:"note,omitempty"`
}

func (p Process) Read(ctx context.Context) Reading {
	// Get-Process, not tasklist: it returns structured data, so nothing is
	// parsed out of a formatted table. The argument list is a compile-time
	// literal with no interpolation, per the rule that no model output and no
	// configuration value ever reaches a command line.
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive",
		"-Command", "Get-Process | Select-Object Name,WorkingSet64 | ConvertTo-Json -Compress")
	out, err := cmd.Output()
	if err != nil {
		return Fail(p.Name(), err)
	}
	var raw []struct {
		Name         string  `json:"Name"`
		WorkingSet64 float64 `json:"WorkingSet64"`
	}
	if jerr := json.Unmarshal(out, &raw); jerr != nil {
		return Fail(p.Name(), jerr)
	}
	agg := map[string]*ProcStat{}
	for _, r := range raw {
		n := strings.ToLower(strings.TrimSpace(r.Name))
		if n == "" {
			continue
		}
		if agg[n] == nil {
			agg[n] = &ProcStat{Name: n}
		}
		agg[n].Instances++
		agg[n].WorkingMB += r.WorkingSet64 / (1024 * 1024)
	}
	pay := ProcessPayload{Total: len(raw), Distinct: len(agg)}
	for _, st := range agg {
		st.WorkingMB = float64(int(st.WorkingMB*10)) / 10
		pay.Top = append(pay.Top, *st)
	}
	// Sorted by memory rather than instance count: twelve svchost instances
	// say nothing about how the machine is used, whereas the processes holding
	// real memory are the ones the operator is actually working in.
	sort.Slice(pay.Top, func(i, j int) bool {
		if pay.Top[i].WorkingMB != pay.Top[j].WorkingMB {
			return pay.Top[i].WorkingMB > pay.Top[j].WorkingMB
		}
		return pay.Top[i].Name < pay.Top[j].Name
	})
	if len(pay.Top) > 25 {
		pay.Top = pay.Top[:25]
	}
	pay.Note = "names and instance counts only; command lines are deliberately not read"

	return Reading{
		Sensor: p.Name(), TakenAt: time.Now().UTC(), OK: true, Payload: pay,
		Interesting: false, // a running process is a choice, never a fault
		Severity:    "info",
	}
}
