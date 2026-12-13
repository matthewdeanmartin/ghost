package sensor

import (
	"context"
	"encoding/csv"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Harness watches the ghost's own body: the tasks that wake it and keep it
// running, its logs, its database and its admin site.
//
// WHY. Every other sensor watches the laptop. If the schedule silently stops,
// a log fills C:, the database corrupts or the admin site dies, the ghost is
// the last to know -- and on 2026-12-09 a runaway console filled the pagefile
// and took the machine down while every sensor watched something else. The
// ghost is an SRE; it gets a sensor for its own service.
//
// Configured by Configure (it needs paths and the store); registered only
// then. Fixed literal arguments to schtasks only (safety rule #1); querying
// one's own tasks needs no elevation (safety rule #2).
type Harness struct {
	Cfg HarnessSettings
}

// HarnessSettings is everything the sensor needs from outside the package.
type HarnessSettings struct {
	SkipModelTask bool
	ScheduleLate  func(context.Context) bool
	DBPath        string
	Logs          map[string]string // display name -> path
	SitePorts     []int             // any one answering counts as up
	EveryHours    int               // the schedule's interval
	// QuickCheck runs PRAGMA quick_check. "ok" means healthy.
	QuickCheck func(ctx context.Context) (string, error)
	// LastScheduled is the start time and status of the newest scheduled run
	// BEFORE this one. Zero time: there has never been one.
	LastScheduled func(ctx context.Context) (time.Time, string, error)
}

// Task names. Duplicated as literals in queryTask below on purpose: the
// subprocess rule wants every argument visible as a literal at the call site.
// TestQueryTaskKnowsEveryTask checks the two agree.
const (
	TaskRun   = "Ghost"
	TaskSite  = "Ghost admin site"
	TaskModel = "Ghost model server"
	// TaskCanarySite serves the canary's record, always up beside production's.
	TaskCanarySite = "Ghost canary site"
)

type TaskState struct {
	Name       string `json:"name"`
	Registered bool   `json:"registered"`
	Status     string `json:"status,omitempty"`
	LastRun    string `json:"last_run,omitempty"`
	LastResult string `json:"last_result,omitempty"`
	NextRun    string `json:"next_run,omitempty"`
	// Verdict is Go's reading of LastResult: ok, running, never run, failed.
	Verdict string `json:"verdict"`
}

type FileStat struct {
	Name   string  `json:"name"`
	Exists bool    `json:"exists"`
	MB     float64 `json:"mb"`
}

type HarnessPayload struct {
	ScheduleLate bool        `json:"schedule_late,omitempty"`
	Tasks        []TaskState `json:"tasks"`
	Logs         []FileStat  `json:"logs"`

	DBMB    float64 `json:"db_mb"`
	WALMB   float64 `json:"wal_mb"`
	DBCheck string  `json:"db_check"`

	// Hours since the previous scheduled run started; -1 if never.
	LastScheduledAgeH   float64 `json:"last_scheduled_age_h"`
	LastScheduledStatus string  `json:"last_scheduled_status,omitempty"`
	EveryHours          int     `json:"every_hours"`

	SiteUp   bool `json:"site_up"`
	SitePort int  `json:"site_port,omitempty"`
}

// Thresholds. A log over LogWarnMB is a C: problem in waiting: the
// llama-server log grows about 100 KB a day in normal use, so 512 MB means
// something is spewing (the shape of the 70 GB incident).
const (
	LogWarnMB = 512
	WALWarnMB = 256
)

func (Harness) Name() string { return "harness" }
func (Harness) Tier() Tier   { return Tier0 }

func (h Harness) Read(ctx context.Context) Reading {
	p := HarnessPayload{EveryHours: h.Cfg.EveryHours, LastScheduledAgeH: -1}

	p.Tasks = []TaskState{queryTask(ctx, TaskRun), queryTask(ctx, TaskSite)}
	if !h.Cfg.SkipModelTask {
		p.Tasks = append(p.Tasks, queryTask(ctx, TaskModel))
	}
	p.Tasks = append(p.Tasks, queryTask(ctx, TaskCanarySite))
	if h.Cfg.ScheduleLate != nil {
		p.ScheduleLate = h.Cfg.ScheduleLate(ctx)
	}

	names := make([]string, 0, len(h.Cfg.Logs))
	for n := range h.Cfg.Logs {
		names = append(names, n)
	}
	sortStrings(names)
	for _, n := range names {
		p.Logs = append(p.Logs, statFile(n, h.Cfg.Logs[n]))
	}

	p.DBMB = statFile("db", h.Cfg.DBPath).MB
	p.WALMB = statFile("wal", h.Cfg.DBPath+"-wal").MB
	if h.Cfg.QuickCheck != nil {
		if res, err := h.Cfg.QuickCheck(ctx); err != nil {
			p.DBCheck = "could not check: " + err.Error()
		} else {
			p.DBCheck = res
		}
	}
	if h.Cfg.LastScheduled != nil {
		if at, st, err := h.Cfg.LastScheduled(ctx); err == nil && !at.IsZero() {
			p.LastScheduledAgeH = time.Since(at).Hours()
			p.LastScheduledStatus = st
		}
	}
	for _, port := range h.Cfg.SitePorts {
		c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
		if err == nil {
			c.Close()
			p.SiteUp, p.SitePort = true, port
			break
		}
	}
	sev, interesting := p.Classify()
	return ok(h.Name(), p, sev, interesting)
}

// Problems lists what is wrong, worst first, in Go's words. Classify and the
// admin site both use it, so the page and the letter cannot disagree.
func (p HarnessPayload) Problems() (critical, warning []string) {
	if p.DBCheck != "" && p.DBCheck != "ok" {
		critical = append(critical, "database integrity check: "+p.DBCheck)
	}
	for _, t := range p.Tasks {
		switch {
		case !t.Registered && t.Name == TaskRun:
			critical = append(critical, fmt.Sprintf("task %q is not registered: nothing wakes the ghost", t.Name))
		case !t.Registered:
			warning = append(warning, fmt.Sprintf("task %q is not registered", t.Name))
		case strings.HasPrefix(t.Verdict, "failed"):
			warning = append(warning, fmt.Sprintf("task %q last result: %s", t.Name, t.Verdict))
		case t.Name == TaskModel && strings.EqualFold(t.Status, "Ready"):
			warning = append(warning, "Ghost model server task is idle. Check the live probe on Harness → Model.")
		}
	}
	if p.ScheduleLate {
		warning = append(warning, fmt.Sprintf("no completed scheduled run during two available intervals of %d hours", p.EveryHours))
	}
	if !p.SiteUp {
		warning = append(warning, "admin site is not answering")
	}
	for _, l := range p.Logs {
		if l.MB > LogWarnMB {
			warning = append(warning, fmt.Sprintf("%s is %.0f MB", l.Name, l.MB))
		}
	}
	if p.WALMB > WALWarnMB {
		warning = append(warning, fmt.Sprintf("database write-ahead log is %.0f MB", p.WALMB))
	}
	return critical, warning
}

func (p HarnessPayload) Classify() (string, bool) {
	c, w := p.Problems()
	switch {
	case len(c) > 0:
		return "critical", true
	case len(w) > 0:
		return "warning", true
	}
	return "info", false
}

// queryTask asks Task Scheduler about one of the ghost's tasks. One literal
// call per task: see the note on the task-name constants.
func queryTask(ctx context.Context, name string) TaskState {
	var out string
	var err error
	switch name {
	case TaskRun:
		out, err = runLiteral(ctx, "schtasks", "/query", "/TN", "Ghost", "/FO", "CSV", "/V")
	case TaskSite:
		out, err = runLiteral(ctx, "schtasks", "/query", "/TN", "Ghost admin site", "/FO", "CSV", "/V")
	case TaskModel:
		out, err = runLiteral(ctx, "schtasks", "/query", "/TN", "Ghost model server", "/FO", "CSV", "/V")
	case TaskCanarySite:
		out, err = runLiteral(ctx, "schtasks", "/query", "/TN", "Ghost canary site", "/FO", "CSV", "/V")
	default:
		return TaskState{Name: name, Verdict: "unknown task"}
	}
	if err != nil {
		return TaskState{Name: name, Verdict: "not registered"}
	}
	return parseTaskCSV(name, out)
}

// parseTaskCSV reads `schtasks /query /FO CSV /V` by HEADER NAME, not column
// position, and deliberately drops HostName and the run-as user: neither
// belongs in a stored payload.
func parseTaskCSV(name, out string) TaskState {
	t := TaskState{Name: name, Registered: true}
	// LazyQuotes: schtasks does not escape quotes inside a field, so a task
	// whose command line quotes a path ("Task To Run") is malformed CSV.
	cr := csv.NewReader(strings.NewReader(strings.ReplaceAll(out, "\x00", "")))
	cr.LazyQuotes = true
	cr.FieldsPerRecord = -1
	rows, err := cr.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Verdict = "unreadable"
		return t
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimSpace(h)] = i
	}
	get := func(k string) string {
		if i, ok := col[k]; ok && i < len(rows[1]) {
			return strings.TrimSpace(rows[1][i])
		}
		return ""
	}
	t.Status = get("Status")
	t.LastRun = get("Last Run Time")
	t.LastResult = get("Last Result")
	t.NextRun = get("Next Run Time")
	t.Verdict = verdict(t.Status, t.LastResult)
	return t
}

// verdict reads Task Scheduler's last result. 0 is success; for the run task
// the ghost's own exit codes apply (1 partial). 267009 (0x41301) is
// "currently running" and 267011 (0x41303) "has not yet run".
func verdict(status, result string) string {
	if strings.EqualFold(status, "Running") {
		return "running"
	}
	code, err := strconv.ParseInt(result, 0, 64)
	if err != nil {
		return "unknown"
	}
	switch code {
	case 0:
		return "ok"
	case 1:
		return "ok (partial run)"
	case 267009:
		return "running"
	case 267011:
		return "never run"
	}
	return fmt.Sprintf("failed (code %d)", code)
}

func statFile(name, path string) FileStat {
	st, err := os.Stat(path)
	if err != nil {
		return FileStat{Name: name}
	}
	return FileStat{Name: name, Exists: true, MB: float64(st.Size()) / (1 << 20)}
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// harnessLogs is the standard log set for a state dir: the ghost's own log
// and the model server's, which lives in the production run dir.
func HarnessLogs(runDir, prodRunDir string) map[string]string {
	return map[string]string{
		"ghost.log":        filepath.Join(runDir, "ghost.log"),
		"llama-server.log": filepath.Join(prodRunDir, "llama-server.log"),
	}
}
