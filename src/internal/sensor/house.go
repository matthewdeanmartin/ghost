package sensor

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/watch"
)

// A HEADLESS COMPUTER THAT NEVER SLEEPS is the one that can keep watch over a
// house. These readings are about that. The arithmetic is here, where it is
// tested on every system. The Linux reader only collects.

// Graded is a reading that brings its own words. The stored payload is Value
// alone, so old rows and charts keep their shape.
type Graded struct {
	Value    any
	Severity string
	// Says is Go's conclusion, or "" when there is nothing to conclude.
	Says string
	// Line is the reading in one line. More is the evidence a closer look gets.
	Line string
	More []string
}

func (g Graded) MarshalJSON() ([]byte, error) { return json.Marshal(g.Value) }

// graded builds the reading. A conclusion is what makes one interesting.
func graded(name string, g Graded) Reading {
	if g.Severity == "" {
		g.Severity = finding.SevInfo
	}
	return ok(name, g, g.Severity, g.Says != "")
}

// HouseVolume reads a stored linux_disk row on any system.
type HouseVolume struct {
	Role           string
	AvailableBytes float64
	TotalBytes     float64
}

// ---- the log

type LogEntry struct {
	From, Message string
	At            time.Time
}
type LogGroup struct {
	From    string    `json:"from"`
	Message string    `json:"message"`
	Count   int       `json:"count"`
	First   time.Time `json:"first"`
	Last    time.Time `json:"last"`
}

// journal reads systemd's JSON lines. A message that is not text is skipped.
func journal(out string) []LogEntry {
	var list []LogEntry
	for _, line := range strings.Split(out, "\n") {
		var e struct {
			Message string `json:"MESSAGE"`
			From    string `json:"SYSLOG_IDENTIFIER"`
			At      string `json:"__REALTIME_TIMESTAMP"`
		}
		if json.Unmarshal([]byte(line), &e) != nil || e.Message == "" {
			continue
		}
		var micros int64
		fmt.Sscan(e.At, &micros)
		if r := []rune(e.Message); len(r) > 240 {
			e.Message = string(r[:240]) + "…"
		}
		list = append(list, LogEntry{e.From, strings.Join(strings.Fields(e.Message), " "), time.UnixMicro(micros).UTC()})
	}
	return list
}

var digits = regexp.MustCompile(`[0-9a-fA-F]*[0-9][0-9a-fA-F]*`)

// grouped folds lines that differ only in their numbers, most frequent first.
func grouped(list []LogEntry) []LogGroup {
	at := map[string]int{}
	var out []LogGroup
	for _, e := range list {
		key := e.From + " " + digits.ReplaceAllString(e.Message, "#")
		i, seen := at[key]
		if !seen {
			i = len(out)
			at[key] = i
			out = append(out, LogGroup{From: e.From, Message: e.Message, First: e.At})
		}
		out[i].Count++
		out[i].Last = e.At
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

// trouble are log lines with one meaning. The first that matches a kernel line wins.
var trouble = []struct {
	is             *regexp.Regexp
	severity, says string
}{
	{regexp.MustCompile(`(?i)EXT4-fs error|I/O error|mmc\d+: .*(error|timeout|timed out)|Remounting filesystem read-only`), finding.SevCritical,
		"The kernel reports errors on the storage. A memory card that does this is often failing: copy anything worth keeping off it"},
	{regexp.MustCompile(`(?i)Out of memory: Killed process`), finding.SevWarning, "The kernel ran out of memory and stopped a program"},
	{regexp.MustCompile(`(?i)under-?voltage detected`), finding.SevWarning, "The power supply dipped below what the board needs. A better supply or cable fixes that"},
}

func gradeLog(list []LogEntry) Graded {
	groups := grouped(list)
	g := Graded{Line: fmt.Sprintf("%d errors in the system log in the last day, of %d kinds", len(list), len(groups))}
	for _, k := range trouble {
		n, last := 0, LogEntry{}
		for _, e := range list {
			if e.From == "kernel" && k.is.MatchString(e.Message) {
				n++
				last = e
			}
		}
		if n > 0 {
			g.Severity = k.severity
			g.Says = fmt.Sprintf("%s. %d such lines in a day, last at %s: %s", k.says, n, last.At.Local().Format("15:04"), last.Message)
			break
		}
	}
	for _, x := range groups[:min(25, len(groups))] {
		g.More = append(g.More, fmt.Sprintf("%d× %s: %s (first %s, last %s)", x.Count, x.From, x.Message, x.First.Local().Format("Mon 15:04"), x.Last.Local().Format("Mon 15:04")))
	}
	g.Value = struct {
		Errors int        `json:"errors"`
		Kinds  int        `json:"kinds"`
		Groups []LogGroup `json:"groups"`
	}{len(list), len(groups), append([]LogGroup{}, groups[:min(12, len(groups))]...)}
	return g
}

// ---- who came in

type Login struct {
	User   string    `json:"user"`
	From   string    `json:"from"`
	Method string    `json:"method"`
	Count  int       `json:"count"`
	Last   time.Time `json:"last"`
}

var (
	accepted = regexp.MustCompile(`^Accepted (\S+) for (\S+) from (\S+) port`)
	refused  = regexp.MustCompile(`^(?:Failed \S+ for (?:invalid user )?\S*|Invalid user \S*|Connection closed by (?:invalid|authenticating) user \S*) (?:from )?([0-9a-fA-F.:]+) port`)
)

// household reports an address on this side of the router. IPv6 gives every
// device at home a public address, so those are judged by this machine's own
// networks.
func household(addr string, own []netip.Prefix) bool {
	a, err := netip.ParseAddr(addr)
	return err == nil && (a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() ||
		slices.ContainsFunc(own, func(p netip.Prefix) bool { return p.Contains(a) }))
}

func gradeLogins(list []LogEntry, own []netip.Prefix) Graded {
	in := []Login{}
	fails := map[string]int{}
	total := 0
	for _, e := range list {
		if m := accepted.FindStringSubmatch(e.Message); m != nil {
			i := slices.IndexFunc(in, func(l Login) bool { return l.Method == m[1] && l.User == m[2] && l.From == m[3] })
			if i < 0 {
				in = append(in, Login{User: m[2], From: m[3], Method: m[1]})
				i = len(in) - 1
			}
			in[i].Count++
			in[i].Last = e.At
		} else if m := refused.FindStringSubmatch(e.Message); m != nil {
			fails[m[1]]++
			total++
		}
	}
	g := Graded{Line: fmt.Sprintf("SSH in the last day: logins from %d places, %d refused tries", len(in), total)}
	for _, l := range in {
		g.More = append(g.More, fmt.Sprintf("%s logged in from %s by %s, %d time(s), last %s", l.User, l.From, l.Method, l.Count, l.Last.Local().Format("Mon 15:04")))
		if !household(l.From, own) {
			g.Severity = finding.SevCritical
			g.Says = fmt.Sprintf("Somebody logged in over SSH from outside the house: %s from %s, by %s", l.User, l.From, l.Method)
		}
	}
	for _, from := range sortedKeys(fails) {
		g.More = append(g.More, fmt.Sprintf("%d refused tries from %s", fails[from], from))
	}
	if g.Says == "" && total >= 20 {
		g.Severity = finding.SevWarning
		g.Says = fmt.Sprintf("%d SSH logins were refused in a day, from %d address(es)", total, len(fails))
	}
	g.Value = struct {
		Logins  []Login        `json:"logins"`
		Refused int            `json:"refused"`
		From    map[string]int `json:"refused_from,omitempty"`
	}{in, total, fails}
	return g
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---- services and updates

type FailedUnit struct {
	Unit        string `json:"unit"`
	Description string `json:"description"`
	Scope       string `json:"scope"`
}

func gradeServices(failed []FailedUnit) Graded {
	g := Graded{Value: struct {
		Failed []FailedUnit `json:"failed"`
	}{append([]FailedUnit{}, failed...)}, Line: "No service has failed"}
	if len(failed) == 0 {
		return g
	}
	var names []string
	for _, f := range failed {
		names = append(names, f.Unit)
		g.More = append(g.More, fmt.Sprintf("%s (%s, %s service)", f.Unit, f.Description, f.Scope))
	}
	g.Severity = finding.SevWarning
	g.Says = "Failed services: " + strings.Join(names, ", ")
	g.Line = g.Says
	return g
}

var upgrade = regexp.MustCompile(`(?m)^Inst (\S+) (?:\[([^\]]*)\] )?\((\S+) ([^)]*)\)`)

func gradeUpdates(out string) Graded {
	type update struct {
		Name     string `json:"name"`
		From     string `json:"from"`
		To       string `json:"to"`
		Security bool   `json:"security"`
	}
	list, security := []update{}, 0
	g := Graded{}
	for _, m := range upgrade.FindAllStringSubmatch(out, -1) {
		u := update{m[1], m[2], m[3], strings.Contains(strings.ToLower(m[4]), "security")}
		note := ""
		if u.Security {
			security++
			note = ", a security fix"
		}
		list = append(list, u)
		g.More = append(g.More, fmt.Sprintf("%s %s → %s%s", u.Name, u.From, u.To, note))
	}
	g.Line = fmt.Sprintf("%d package updates waiting, %d of them security fixes", len(list), security)
	if security > 0 {
		g.Says = g.Line
	}
	g.Value = struct {
		Count    int      `json:"count"`
		Security int      `json:"security"`
		Packages []update `json:"packages"`
	}{len(list), security, list[:min(40, len(list))]}
	return g
}

// ---- who is home

// Device is one thing seen on the home network. The hardware address stays in
// the state folder. A reading carries its last two bytes, enough to tell two
// phones apart.
type Device struct {
	MAC   string    `json:"mac"`
	Name  string    `json:"name"`
	IP    string    `json:"ip"`
	First time.Time `json:"first"`
	Last  time.Time `json:"last"`
	Days  int       `json:"days"` // days on which it was seen
}

func (d Device) label() string {
	tail := d.MAC
	if len(tail) == 17 {
		tail = tail[12:]
	}
	name := d.Name
	if name == "" {
		name = "unnamed device"
	}
	if d.random() {
		name += " (made-up address, usual for phones)"
	}
	return name + " " + d.IP + " ~" + tail
}

// random is a locally administered address: phones invent one per network.
func (d Device) random() bool {
	return len(d.MAC) == 17 && strings.ContainsRune("26ae", rune(d.MAC[1]))
}

// meet folds what answered now into everything ever seen. Phones sleep through
// a census, so the first three days are for learning who lives here.
func meet(known, now []Device, at time.Time) (all, fresh []Device) {
	all = slices.Clone(known)
	settled := slices.ContainsFunc(known, func(k Device) bool { return at.Sub(k.First) >= 72*time.Hour })
	for _, d := range now {
		i := slices.IndexFunc(all, func(k Device) bool { return k.MAC == d.MAC })
		if i < 0 {
			d.First, d.Last, d.Days = at, at, 1
			all = append(all, d)
			if settled {
				fresh = append(fresh, d)
			}
			continue
		}
		k := &all[i]
		if k.Last.Local().Format(time.DateOnly) != at.Local().Format(time.DateOnly) {
			k.Days++
		}
		k.Last, k.IP = at, d.IP
		if d.Name != "" {
			k.Name = d.Name
		}
	}
	return all, fresh
}

func gradeHome(all, fresh []Device, at time.Time) Graded {
	here, away, news := []string{}, []string{}, []string{}
	g := Graded{}
	for _, d := range all {
		if d.Last.Equal(at) {
			here = append(here, d.label())
			g.More = append(g.More, fmt.Sprintf("here: %s, first seen %s, on %d day(s)", d.label(), d.First.Local().Format("Jan 2"), d.Days))
		} else if d.Days >= 3 {
			away = append(away, d.label())
			g.More = append(g.More, fmt.Sprintf("not answering: %s, last seen %s, on %d day(s)", d.label(), d.Last.Local().Format("Mon Jan 2 15:04"), d.Days))
		}
	}
	for _, d := range fresh {
		news = append(news, d.label())
	}
	g.Line = fmt.Sprintf("%d devices answered on the home network, %d never seen before", len(here), len(news))
	if len(news) > 0 {
		g.Says = "New on the home network: " + strings.Join(news, "; ")
	}
	g.Value = struct {
		Count int      `json:"count"`
		New   []string `json:"new"`
		Here  []string `json:"here"`
		Away  []string `json:"away"`
	}{len(here), news, here, away}
	return g
}

// ---- the watch

func gradeWatch(l watch.Log, now time.Time) Graded {
	type row struct {
		Name     string  `json:"name"`
		Up       bool    `json:"up"`
		Millis   int     `json:"ms"`
		CertDays *int    `json:"cert_days,omitempty"`
		DownMin  float64 `json:"down_minutes_7d"`
		Outages  int     `json:"outages_7d"`
		Why      string  `json:"why,omitempty"`
	}
	rows := []row{}
	var says, line []string
	g := Graded{}
	if now.Sub(l.Seen) > watch.Stale {
		return Graded{Severity: finding.SevWarning, Says: "The night watch has stopped. Nothing has checked the internet or the sites since " + l.Seen.Local().Format("Mon 15:04"), Line: "The watch is not running",
			Value: map[string]any{"seen": l.Seen}}
	}
	for _, s := range l.States {
		r := row{Name: s.Name, Up: !s.Down, Why: s.Why}
		if n := len(s.Millis); n > 0 {
			m := slices.Clone(s.Millis)
			slices.Sort(m)
			r.Millis = m[n/2]
		}
		for _, o := range l.Outages {
			end := o.To
			if end.IsZero() {
				end = now
			}
			if o.Name != s.Name || now.Sub(end) > 7*24*time.Hour {
				continue
			}
			r.Outages++
			r.DownMin += end.Sub(o.From).Round(time.Minute).Minutes()
			until := "and is still out"
			if !o.To.IsZero() {
				until = "to " + o.To.Local().Format("Mon 15:04")
			}
			g.More = append(g.More, fmt.Sprintf("%s was out from %s %s (%s): %s", o.Name, o.From.Local().Format("Mon Jan 2 15:04"), until, end.Sub(o.From).Round(time.Minute), o.Why))
			// Six hours is one waking to the next, so an outage is told once.
			if !o.To.IsZero() && now.Sub(o.To) < 6*time.Hour && end.Sub(o.From) >= 5*time.Minute {
				says = append(says, fmt.Sprintf("%s was out for %s, from %s to %s", o.Name, end.Sub(o.From).Round(time.Minute), o.From.Local().Format("Mon 15:04"), o.To.Local().Format("15:04")))
			}
		}
		if s.Down {
			says = append([]string{fmt.Sprintf("%s has not answered since %s: %s", s.Name, s.First.Local().Format("Mon 15:04"), s.Why)}, says...)
			line = append(line, s.Name+" is out")
		} else {
			line = append(line, fmt.Sprintf("%s answers in %d ms", s.Name, r.Millis))
		}
		if !s.Expires.IsZero() {
			d := int(s.Expires.Sub(now).Hours() / 24)
			r.CertDays = &d
			g.More = append(g.More, fmt.Sprintf("%s: its certificate has %d days left", s.Name, d))
			if d < 21 {
				says = append(says, fmt.Sprintf("the certificate for %s has %d days left", s.Name, d))
			}
		}
		rows = append(rows, r)
	}
	g.Line = strings.Join(line, ", ")
	g.More = append(g.More, "Watching without a break since "+l.Since.Local().Format("Mon Jan 2 15:04")+", every 20 minutes.")
	if len(says) > 0 {
		g.Severity, g.Says = finding.SevWarning, strings.Join(says, ". ")
	}
	g.Value = struct {
		Since   time.Time `json:"since"`
		Watched []row     `json:"watched"`
	}{l.Since, rows}
	return g
}
