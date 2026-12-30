package expert

import (
	"fmt"
	"sort"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// PromptHead opens the context section of a perception prompt (S18 step 2).
// The admin site's conversation map splits on it.
const PromptHead = "the rest of this look:"

// FocusedContext includes only observations bearing on this particular problem.
// A missing prerequisite is evidence too, especially before a proposed repair.
func FocusedContext(f Facts, verdicts map[string]Conclusion, about string, names []string) string {
	subset := Facts{readings: map[string]sensor.Reading{}}
	ruled := map[string]Conclusion{}
	for _, name := range names {
		if reading, ok := f.readings[name]; ok {
			subset.readings[name] = reading
			if c, ok := verdicts[name]; ok {
				ruled[name] = c
			}
		} else {
			subset.failed = append(subset.failed, name)
		}
	}
	return Context(subset, ruled, about)
}

// Context is what a model judging one sensor is told about everything else
// the run saw: the rules' verdicts and a line per other perception.
//
// The operator's point: a model asked whether 500 MB is enough can only
// answer if it knows what the machine is doing. One sensor alone is a zombie
// with a task; this is the whole picture, in as few tokens as it fits in.
//
// NUMBERS ONLY. No program, file, container or update names: every name is
// text someone else chose, and a context line is not the place to let one
// in. The sensor being judged has its own fenced block for its names.
//
// The sensor being judged is not repeated here; its numbers are above.
func Context(f Facts, verdicts map[string]Conclusion, about string) string {
	var lines []string
	var ruled []string
	for name, c := range verdicts {
		if name != about && !c.Quiet {
			ruled = append(ruled, fmt.Sprintf("  %s is %s (rule %s)", name, c.Severity, c.Rule))
		}
	}
	sort.Strings(ruled)
	lines = append(lines, ruled...)
	names := make([]string, 0, len(f.readings))
	for n := range f.readings {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if n == about {
			continue
		}
		if l := brief(f, n); l != "" {
			lines = append(lines, "  "+n+": "+l)
		}
	}
	var failed []string
	for _, n := range f.failed {
		if n != about {
			failed = append(failed, n)
		}
	}
	if len(failed) > 0 {
		sort.Strings(failed)
		lines = append(lines, "  could not be read: "+strings.Join(failed, ", "))
	}
	if len(lines) == 0 {
		return ""
	}
	return PromptHead + "\n" + "  (for context only; your finding is about " + about + ")\n" + strings.Join(lines, "\n") + "\n"
}

// brief is one sensor as a line of numbers, or "" if it has nothing a
// judgement elsewhere could use.
func brief(f Facts, name string) string {
	switch p := f.readings[name].Payload.(type) {
	case sensor.DiskPayload:
		var v []string
		for _, x := range p.Volumes {
			v = append(v, fmt.Sprintf("%s %s free of %s", x.Mount, gb(x.FreeGB), gb(x.TotalGB)))
		}
		return strings.Join(v, ", ")
	case sensor.DiskGrowthPayload:
		var v []string
		for _, x := range p.Points {
			if x.Days >= 7 {
				v = append(v, fmt.Sprintf("%s median %+.2f points a day over %d days", x.Mount, x.MedianPctPerDay, x.Days))
			} else {
				v = append(v, fmt.Sprintf("%s %+.1f points over %.0f hours", x.Mount, x.DeltaPct, x.OverHours))
			}
		}
		return strings.Join(v, ", ")
	case sensor.DiskUsagePayload:
		var v []string
		for _, s := range p.Scans {
			v = append(v, fmt.Sprintf("%s scanned, %s measured", s.Mount, gb(float64(s.Result.Bytes)/(1<<30))))
		}
		return strings.Join(v, ", ")
	case sensor.MemoryPayload:
		return fmt.Sprintf("RAM %.0f%% used, commit at %.0f%% of its limit", p.UsedPct, p.CommitPct)
	case sensor.CPULoadPayload:
		return fmt.Sprintf("%.0f%% busy", p.BusyPct)
	case sensor.ThermalPayload:
		if p.MaxMHz == 0 {
			return ""
		}
		return fmt.Sprintf("clock at %.0f%% of maximum", p.ClockRatioPct)
	case sensor.BatteryPayload:
		if !p.HasBattery {
			return "no battery"
		}
		return fmt.Sprintf("%d%% charged, on mains %t, saver %t", p.PercentLeft, p.OnAC, p.SaverEnabled)
	case sensor.SmartPayload:
		if _, bad := p.Classify(); !bad {
			return "" // healthy or unread, which is no news for another reading
		}
		var v []string
		for _, d := range p.Drives {
			v = append(v, d.Model+": "+d.Assessment)
		}
		return "Drive health: " + strings.Join(v, ", ")
	case sensor.UptimePayload:
		return fmt.Sprintf("up %.0f hours, restart pending %t", p.UptimeHours, p.PendingReboot)
	case sensor.UpdatesPayload:
		if !p.Available {
			return "unknown"
		}
		return fmt.Sprintf("%d Windows updates queued", p.Count)
	case sensor.WingetPayload:
		return fmt.Sprintf("%d programs have upgrades", p.Count)
	case sensor.ImmichPayload:
		if p.DockerDown {
			return "docker not running"
		}
		answer := "not answering"
		if p.Answering {
			answer = "answering"
		}
		return answer
	case sensor.DockerCPUPayload:
		if p.DaemonDown {
			return "docker not running"
		}
		return fmt.Sprintf("%d containers observed at all three samples", len(p.Containers))
	case sensor.DockerDiskPayload:
		if p.DaemonDown {
			return "docker not running"
		}
		return fmt.Sprintf("%s reclaimable", gb(p.TotalReclaimableGB))
	case sensor.DockerStatePayload:
		if !p.Available || p.DaemonDown {
			return "docker not running"
		}
		return fmt.Sprintf("%d running, %d stopped, %d unhealthy", p.Running, p.Stopped, p.Unhealthy)
	case sensor.DockerDesktopPayload:
		if !p.Installed {
			return "not installed"
		}
		if !p.AppRunning {
			return "app not running"
		}
		return "app running, engine " + p.Engine
	case sensor.DefenderPayload:
		return fmt.Sprintf("real-time protection %t, signatures %d days old", p.RealTimeEnabled, p.SignatureAgeDays)
	case sensor.Graded:
		return p.Line
	case sensor.FirewallPayload:
		return fmt.Sprintf("all profiles on %t", p.AllEnabled)

	}
	return ""
}

// Brief is one reading as the line of numbers the perception prompt's context
// uses, or "" when there is none. The admin site's sensor pages show it (S41).
func Brief(r sensor.Reading) string {
	if !r.OK {
		return ""
	}
	if p, ok := r.Payload.(inventory.Snapshot); ok {
		if !p.Known() {
			return "Inventory unmeasured: " + p.Unknown
		}
		if delta := p.Differences(); delta != "" {
			return delta
		}
		return "Declared and running replica counts match."
	}
	return brief(NewFacts([]sensor.Reading{r}, Limits{}), r.Sensor)
}

// RulesFor lists the rules that speak for a sensor.
func RulesFor(name string) []Rule {
	var out []Rule
	for _, r := range Rules {
		if r.Speaks == name {
			out = append(out, r)
		}
	}
	return out
}
