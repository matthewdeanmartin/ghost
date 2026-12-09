package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

// taskName is fixed. A configurable task name would mean `remove` could be
// pointed at someone else's task.
const taskName = `Ghost`

// taskXML is a LITERAL template. The only substitutions are the executable
// path, the working directory and the repeat interval -- all produced by this
// program, none by a model, none from user input. That is CONTRIBUTING.md
// constraint #1 applied to the one place in the ghost that necessarily shells
// out: registering itself.
//
// Each setting is here for a reason; see spec/sprints/S2-scheduler.md.
const taskXML = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.4" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>The laptop's ghost: observes, records, and writes a letter.</Description>
    <URI>\Ghost</URI>
  </RegistrationInfo>
  <Triggers>
    <CalendarTrigger>
      <StartBoundary>%s</StartBoundary>
      <Enabled>true</Enabled>
      <ScheduleByDay><DaysInterval>1</DaysInterval></ScheduleByDay>
      <Repetition>
        <Interval>PT%dH</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
    </CalendarTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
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
    <ExecutionTimeLimit>PT%dM</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>run</Arguments>
      <WorkingDirectory>%s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`

func cmdSchedule(cfg *config.Config) int {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: ghost schedule <install|status|remove|xml>")
		return exitConfig
	}
	switch os.Args[2] {
	case "install":
		return scheduleInstall(cfg)
	case "status":
		return scheduleStatus()
	case "remove":
		return scheduleRemove()
	case "xml":
		// Print and exit: lets the operator read exactly what would be
		// registered before anything touches Task Scheduler.
		x, err := buildXML(cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitConfig
		}
		fmt.Print(x)
		return exitOK
	default:
		fmt.Fprintf(os.Stderr, "unknown: %q\n", os.Args[2])
		return exitConfig
	}
}

func buildXML(cfg *config.Config) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("cannot determine own path: %w", err)
	}
	exe, _ = filepath.Abs(exe)
	hours := cfg.Schedule.EveryHours
	if hours < 1 {
		hours = 6
	}
	limit := cfg.Schedule.ExecLimitMinutes
	if limit < 1 {
		limit = 30
	}
	// A fixed near-past start boundary with a daily trigger plus repetition is
	// the shape Task Scheduler wants; the date just has to be in the past.
	// BATTERY POLICY LIVES IN THE GHOST, NOT IN THE TASK.
	//
	// Task Scheduler can only express "never on battery", which is too blunt:
	// the operator travels, and a ghost that goes blind for an unplugged trip
	// loses exactly the history the disk-growth sensor needs. So the task
	// allows battery runs and `ghost run` declines below min_battery_pct.
	//
	// StopIfGoingOnBatteries is also false: killing a run mid-flight because
	// someone unplugged the laptop leaves a half-finished run for no benefit,
	// and the run is already bounded by its own deadline.
	return fmt.Sprintf(taskXML,
		"2026-01-01T09:00:00",
		hours,
		limit,
		xmlEscape(exe),
		xmlEscape(filepath.Dir(exe)),
	), nil
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func scheduleInstall(cfg *config.Config) int {
	x, err := buildXML(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	// schtasks /create /XML requires a file, and it must be UTF-16LE with a BOM
	// to match the declared encoding -- a UTF-8 file is rejected with an
	// unhelpful parse error.
	tmp, err := os.CreateTemp("", "ghost-task-*.xml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(utf16LE(x)); err != nil {
		tmp.Close()
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	tmp.Close()

	// Literal argument slice. No shell, no interpolation of anything dynamic
	// beyond the task name and this file's path.
	out, err := exec.Command("schtasks", "/create", "/TN", taskName,
		"/XML", tmp.Name(), "/F").CombinedOutput()
	fmt.Print(decodeConsole(out))
	if err != nil {
		fmt.Fprintln(os.Stderr, "schtasks /create failed:", err)
		return exitFailed
	}
	fmt.Printf("\nregistered %q: every %dh, unelevated, runs on battery above %d%%\n",
		taskName, cfg.Schedule.EveryHours, cfg.Schedule.MinBatteryPct)
	fmt.Println("verify with: ghost schedule status")
	return exitOK
}

func scheduleStatus() int {
	out, err := exec.Command("schtasks", "/query", "/TN", taskName,
		"/FO", "LIST", "/V").CombinedOutput()
	s := decodeConsole(out)
	if err != nil {
		fmt.Println("not registered (ghost schedule install)")
		return exitOK
	}
	// The verbose listing is long; surface the lines that answer "is it
	// working and when did it last work".
	want := []string{"TaskName", "Status", "Last Run Time", "Last Result",
		"Next Run Time", "Run As User", "Schedule", "Repeat: Every"}
	for _, line := range strings.Split(s, "\n") {
		for _, w := range want {
			if strings.HasPrefix(strings.TrimSpace(line), w) {
				fmt.Println("  " + strings.TrimSpace(line))
				break
			}
		}
	}
	fmt.Println("\n  (Last Result is the ghost's exit code: 0 ok, 1 partial, 2 failed, 3 misconfigured)")
	return exitOK
}

func scheduleRemove() int {
	out, err := exec.Command("schtasks", "/delete", "/TN", taskName, "/F").CombinedOutput()
	fmt.Print(decodeConsole(out))
	if err != nil {
		fmt.Fprintln(os.Stderr, "schtasks /delete failed:", err)
		return exitFailed
	}
	fmt.Printf("removed %q\n", taskName)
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
