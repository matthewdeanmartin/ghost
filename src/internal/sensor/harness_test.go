package sensor

import (
	"os"
	"strings"
	"testing"
)

func TestHarnessClassify(t *testing.T) {
	healthy := func() HarnessPayload {
		return HarnessPayload{
			Tasks: []TaskState{
				{Name: TaskRun, Registered: true, Verdict: "ok"},
				{Name: TaskSite, Registered: true, Verdict: "running"},
				{Name: TaskModel, Registered: true, Verdict: "running"},
			},
			Logs:              []FileStat{{Name: "llama-server.log", Exists: true, MB: 3}},
			DBCheck:           "ok",
			EveryHours:        6,
			LastScheduledAgeH: 5,
			SiteUp:            true,
		}
	}
	cases := []struct {
		name string
		mut  func(*HarnessPayload)
		want string
	}{
		{"healthy", func(*HarnessPayload) {}, "info"},
		{"never scheduled yet", func(p *HarnessPayload) { p.LastScheduledAgeH = -1 }, "info"},
		{"corrupt db", func(p *HarnessPayload) { p.DBCheck = "row 3 missing from index" }, "critical"},
		{"run task gone", func(p *HarnessPayload) { p.Tasks[0].Registered = false }, "critical"},
		{"site task gone", func(p *HarnessPayload) { p.Tasks[1].Registered = false }, "warning"},
		{"model task failed", func(p *HarnessPayload) { p.Tasks[2].Verdict = "failed (code 2)" }, "warning"},
		{"model task exited cleanly", func(p *HarnessPayload) {
			p.Tasks[2].Status, p.Tasks[2].Verdict = "Ready", "ok"
		}, "warning"},
		{"overnight gap", func(p *HarnessPayload) { p.LastScheduledAgeH = 30 }, "info"},
		{"schedule stale", func(p *HarnessPayload) { p.ScheduleLate = true }, "warning"},
		{"site down", func(p *HarnessPayload) { p.SiteUp = false }, "warning"},
		{"log spewing", func(p *HarnessPayload) { p.Logs[0].MB = 2048 }, "warning"},
		{"wal bloated", func(p *HarnessPayload) { p.WALMB = 900 }, "warning"},
	}
	for _, c := range cases {
		p := healthy()
		c.mut(&p)
		got, interesting := p.Classify()
		if got != c.want || interesting != (c.want != "info") {
			t.Errorf("%s: got %s/%t, want %s", c.name, got, interesting, c.want)
		}
	}
}

// Real schtasks output shape (header names, quoted CSV). Host and user are
// dropped by design; this fixture's values are invented.
func TestParseTaskCSV(t *testing.T) {
	out := `"HostName","TaskName","Next Run Time","Status","Logon Mode","Last Run Time","Last Result","Author","Run As User"
"EXAMPLE","\Ghost","12/9/2026 3:00:00 PM","Ready","Interactive only","12/9/2026 9:00:01 AM","1","x","y"
`
	ts := parseTaskCSV(TaskRun, out)
	if !ts.Registered || ts.Status != "Ready" || ts.LastResult != "1" || ts.Verdict != "ok (partial run)" {
		t.Fatalf("%+v", ts)
	}
	if strings.Contains(ts.Status+ts.LastRun+ts.NextRun, "EXAMPLE") {
		t.Fatal("host name leaked into the payload")
	}
	// schtasks leaves the quotes inside "Task To Run" unescaped.
	logon := `"HostName","TaskName","Next Run Time","Status","Last Run Time","Last Result","Task To Run","Start In"
"EXAMPLE","\Ghost admin site","N/A","Running","12/9/2026 10:20:26 AM","267009","C:\Windows\System32\conhost.exe --headless "E:\x\ghost.exe" serve","E:\x"
`
	if ts := parseTaskCSV(TaskSite, logon); ts.Verdict != "running" || ts.Status != "Running" {
		t.Fatalf("logon task with a quoted command line: %+v", ts)
	}
	for res, want := range map[string]string{"0": "ok", "267011": "never run", "2": "failed (code 2)", "0x1": "ok (partial run)"} {
		if got := verdict("Ready", res); got != want {
			t.Errorf("verdict(%s) = %s, want %s", res, got, want)
		}
	}
}

// queryTask spells each task name as a literal (the subprocess rule). This
// keeps those literals and the constants in step.
func TestQueryTaskKnowsEveryTask(t *testing.T) {
	src, err := os.ReadFile("harness.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{TaskRun, TaskSite, TaskModel, TaskCanarySite} {
		if !strings.Contains(string(src), `"/TN", "`+name+`", "/FO"`) {
			t.Errorf("queryTask has no literal schtasks query for %q", name)
		}
	}
}
