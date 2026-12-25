package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// THE GHOST'S TASKS. Four, with fixed names: a configurable name would mean
// `remove` could be pointed at someone else's task.
//
//	Ghost               every N hours: `ghost run --prod`, the production wake-up
//	Ghost admin site    at logon, rechecked every 5 min: `ghost serve`
//	Ghost model server  at logon: start-model.sh (llama-server on the NVIDIA card)
//	Ghost canary site   at logon, rechecked every 5 min: `ghost serve --canary`
//
// The canary's site is always up like production's (operator, 2026-12-10):
// the same availability, different promises about stability.
//
// The tasks run as the operator, unelevated (safety rule #2), only while they
// are logged on. Windows owns the server. Production recovery can request
// this same registered task after two confirmed refusals.
//
// The XML templates are LITERAL. The only substitutions are paths this program
// produced (its own executable and directory, Git's bash), the operator's
// account name for the logon trigger, and integers from config -- none from a
// model. That is CONTRIBUTING.md safety rule #1 applied to the one place the
// ghost necessarily shells out: registering itself.
//
// See spec/HISTORY.md, S2 and S13.

// The shared <Settings> block. %s: MultipleInstancesPolicy, %s: time limit.
const taskSettings = `  <Settings>
    <MultipleInstancesPolicy>%s</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings>
      <StopOnIdleEnd>false</StopOnIdleEnd>
      <RestartOnIdle>false</RestartOnIdle>
    </IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <WakeToRun>false</WakeToRun>
    <ExecutionTimeLimit>%s</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
`

const taskHead = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.4" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>%s</Description>
    <URI>\%s</URI>
  </RegistrationInfo>
`

const taskPrincipal = `  <Principals>
    <Principal id="Author">
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
`

const taskAction = `  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>%s</Arguments>
      <WorkingDirectory>%s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`

// The wake-up. A fixed near-past start boundary with a daily trigger plus
// repetition is the shape Task Scheduler wants.
const triggerCalendar = `  <Triggers>
    <CalendarTrigger>
      <StartBoundary>2026-01-01T09:00:00</StartBoundary>
      <Enabled>true</Enabled>
      <ScheduleByDay><DaysInterval>1</DaysInterval></ScheduleByDay>
      <Repetition>
        <Interval>PT%dH</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
    </CalendarTrigger>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <UserId>%s</UserId>
      <Delay>PT2M</Delay>
    </LogonTrigger>
  </Triggers>
`

// At logon, for THIS user only: an any-user logon trigger needs elevation.
// %s: the account. %s: the repetition block, or empty.
const triggerLogon = `  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <UserId>%s</UserId>
      <Delay>PT30S</Delay>%s
    </LogonTrigger>
  </Triggers>
`

// THE WATCHDOG. Task Scheduler's RestartOnFailure fires only when a task
// fails to LAUNCH, never when the process exits later. Repeating the logon
// trigger every 5 minutes with MultipleInstancesPolicy=IgnoreNew is the
// working equivalent: while the site runs, each repetition is ignored; if it
// has died, the next one starts it.
const repeatEvery5m = `
      <Repetition>
        <Interval>PT5M</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>`

// conhost --headless hosts a console program with no window. Without it a
// logon task running a console program leaves a console window open on the
// desktop for as long as it runs.
const conhost = `C:\Windows\System32\conhost.exe`

// Git for Windows' bash, at its installer default. start-model.sh is bash.
const gitBash = `C:\Program Files\Git\usr\bin\bash.exe`

type task struct {
	name string
	xml  string
	// skip, when set, is why this task cannot be registered on this machine.
	skip string
}

func buildTasks(cfg *config.Config) ([]task, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("cannot determine own path: %w", err)
	}
	exe, _ = filepath.Abs(exe)
	dir := filepath.Dir(exe)
	hours := cfg.Schedule.EveryHours
	if hours < 1 {
		hours = 6
	}
	limit := cfg.Schedule.ExecLimitMinutes
	if limit < 1 {
		limit = 30
	}
	u, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("cannot determine the current account: %w", err)
	}

	// BATTERY POLICY LIVES IN THE GHOST, NOT IN THE TASK. Task Scheduler can
	// only express "never on battery", which is too blunt: the operator
	// travels, and a ghost that goes blind for an unplugged trip loses
	// exactly the history the disk-growth sensor needs. So the task allows
	// battery runs and `ghost run` declines below min_battery_pct.
	run := task{name: sensor.TaskRun, xml: fmt.Sprintf(taskHead, "Ghost observes this computer, records findings and writes letters.", sensor.TaskRun) +
		fmt.Sprintf(triggerCalendar, hours, xmlEscape(u.Username)) + taskPrincipal +
		fmt.Sprintf(taskSettings, "IgnoreNew", fmt.Sprintf("PT%dM", limit)) +
		fmt.Sprintf(taskAction, xmlEscape(exe), "run --prod --opportunity", xmlEscape(dir))}

	// PT0S: no time limit. A site that is killed after 72 hours (the default)
	// is a site that is mysteriously down every third day.
	site := task{name: sensor.TaskSite, xml: fmt.Sprintf(taskHead, "The ghost's admin site, on 127.0.0.1 only.", xmlEscape(sensor.TaskSite)) +
		fmt.Sprintf(triggerLogon, xmlEscape(u.Username), repeatEvery5m) + taskPrincipal +
		fmt.Sprintf(taskSettings, "IgnoreNew", "PT0S") +
		fmt.Sprintf(taskAction, conhost, "--headless "+quoteArg(exe)+" serve", xmlEscape(dir))}

	canarySite := task{name: sensor.TaskCanarySite, xml: fmt.Sprintf(taskHead, "The canary ghost's admin site, on 127.0.0.1 only. No promises about stability.", xmlEscape(sensor.TaskCanarySite)) +
		fmt.Sprintf(triggerLogon, xmlEscape(u.Username), repeatEvery5m) + taskPrincipal +
		fmt.Sprintf(taskSettings, "IgnoreNew", "PT0S") +
		fmt.Sprintf(taskAction, conhost, "--headless "+quoteArg(exe)+" serve --canary", xmlEscape(dir))}

	script := filepath.Join(dir, "start-model.sh")
	model := task{name: sensor.TaskModel, xml: fmt.Sprintf(taskHead, "llama-server on the NVIDIA card, for the ghost. start-model.sh refuses any other GPU.", xmlEscape(sensor.TaskModel)) +
		fmt.Sprintf(triggerLogon, xmlEscape(u.Username), "") + taskPrincipal +
		fmt.Sprintf(taskSettings, "IgnoreNew", "PT0S") +
		fmt.Sprintf(taskAction, conhost, "--headless "+quoteArg(gitBash)+" "+quoteArg(script), xmlEscape(dir))}
	if !fileExists(script) {
		model.skip = "start-model.sh is not beside ghost.exe"
	} else if !fileExists(gitBash) {
		model.skip = "Git Bash is not at " + gitBash
	}
	if !cfg.ManagedModel() {
		return []task{run, site, canarySite}, nil
	}
	return []task{run, site, model, canarySite}, nil
}

// quoteArg quotes a path for the <Arguments> element, XML-escaped.
func quoteArg(p string) string { return xmlEscape(`"` + p + `"`) }

func cmdSchedule(cfg *config.Config) int {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: ghost schedule <install|status|remove|xml>")
		return exitConfig
	}
	ts, err := buildTasks(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	switch os.Args[2] {
	case "install":
		return scheduleInstall(cfg, ts)
	case "status":
		return scheduleStatus(ts)
	case "remove":
		return scheduleRemove(ts)
	case "xml":
		// Print and exit: lets the operator read exactly what would be
		// registered before anything touches Task Scheduler.
		for _, t := range ts {
			fmt.Printf("<!-- %s -->\n%s\n", t.name, t.xml)
		}
		return exitOK
	default:
		fmt.Fprintf(os.Stderr, "unknown: %q\n", os.Args[2])
		return exitConfig
	}
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func scheduleInstall(cfg *config.Config, ts []task) int {
	failed := false
	for _, t := range ts {
		if t.skip != "" {
			fmt.Printf("skipped %q: %s\n", t.name, t.skip)
			continue
		}
		if err := registerTask(t); err != nil {
			fmt.Fprintf(os.Stderr, "%q: %v\n", t.name, err)
			failed = true
			continue
		}
		fmt.Printf("registered %q\n", t.name)
	}
	fmt.Printf("\nthe wake-up runs every %dh, unelevated, on battery above %d%%.\n",
		cfg.Schedule.EveryHours, cfg.Schedule.MinBatteryPct)
	fmt.Printf("Profile %s. Registered services start at your next logon.\n", cfg.Profile())
	for _, t := range ts {
		if t.name != sensor.TaskRun && t.skip == "" {
			fmt.Printf("  schtasks /Run /TN %q\n", t.name)
		}
	}
	fmt.Println("Verify with ghost schedule status")
	if failed {
		return exitFailed
	}
	return exitOK
}

func registerTask(t task) error {
	// schtasks /create /XML requires a file, and it must be UTF-16LE with a BOM
	// to match the declared encoding -- a UTF-8 file is rejected with an
	// unhelpful parse error.
	tmp, err := os.CreateTemp("", "ghost-task-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(utf16LE(t.xml)); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	// Literal argument slice. The name is one of three constants; the file is
	// the one just written.
	out, err := exec.Command("schtasks", "/create", "/TN", t.name, "/XML", tmp.Name(), "/F").CombinedOutput()
	if err != nil {
		return errors.New(strings.TrimSpace(decodeConsole(out)))
	}
	return nil
}

func scheduleStatus(ts []task) int {
	for _, t := range ts {
		out, err := exec.Command("schtasks", "/query", "/TN", t.name, "/FO", "LIST", "/V").CombinedOutput()
		fmt.Printf("%s\n", t.name)
		if err != nil {
			fmt.Println("  not registered (ghost schedule install)")
			continue
		}
		if xml, err := exec.Command("schtasks", "/query", "/TN", t.name, "/XML").CombinedOutput(); err == nil && staleTask(t.xml, decodeConsole(xml)) {
			fmt.Println("  OUT OF DATE: registered by an older version. Run ghost schedule install")
		}
		// The verbose listing is long; surface the lines that answer "is it
		// working and when did it last work".
		want := []string{"Status", "Last Run Time", "Last Result", "Next Run Time", "Schedule Type", "Repeat: Every"}
		for _, line := range strings.Split(decodeConsole(out), "\n") {
			for _, w := range want {
				if strings.HasPrefix(strings.TrimSpace(line), w) {
					fmt.Println("  " + strings.TrimSpace(line))
					break
				}
			}
		}
	}
	fmt.Println("\n(Last Result for the wake-up is the ghost's exit code: 0 ok, 1 partial, 2 failed, 3 misconfigured)")
	return exitOK
}

// staleTask compares what decides when and how a task starts. Windows rewrites
// the rest of the document. The wake-up ran for ten days without its logon
// trigger, because a build does not register tasks and nothing said so.
func staleTask(want, have string) bool {
	args := func(s string) string {
		_, s, _ = strings.Cut(s, "<Arguments>")
		s, _, _ = strings.Cut(s, "</Arguments>")
		return strings.ReplaceAll(s, "&quot;", `"`)
	}
	for _, trigger := range []string{"<LogonTrigger>", "<CalendarTrigger>"} {
		if strings.Contains(want, trigger) != strings.Contains(have, trigger) {
			return true
		}
	}
	return args(want) != args(have)
}

func scheduleRemove(ts []task) int {
	failed := false
	for _, t := range ts {
		out, err := exec.Command("schtasks", "/delete", "/TN", t.name, "/F").CombinedOutput()
		if err != nil {
			fmt.Printf("%q: %s\n", t.name, strings.TrimSpace(decodeConsole(out)))
			failed = true
			continue
		}
		fmt.Printf("removed %q\n", t.name)
	}
	if failed {
		return exitPartial
	}
	return exitOK
}

// utf16LE encodes with a BOM. schtasks insists.
func utf16LE(s string) []byte {
	out := []byte{0xFF, 0xFE}
	for _, r := range s {
		if r > 0xFFFF {
			r = 0xFFFD
		}
		out = append(out, byte(r), byte(r>>8))
	}
	return out
}

// decodeConsole trims NULs that schtasks sometimes emits. It does NOT attempt
// codepage conversion: the fields we read are ASCII.
func decodeConsole(b []byte) string {
	return strings.ReplaceAll(string(b), "\x00", "")
}
