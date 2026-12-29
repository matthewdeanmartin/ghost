package sensor

import (
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/watch"
)

var night = time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)

func line(from, msg string) LogEntry { return LogEntry{From: from, Message: msg, At: night} }

func TestLogFoldsNumbersAndKnowsABadCard(t *testing.T) {
	list := []LogEntry{line("kernel", "phy0: unknown frame 12"), line("app", "it is odd"), line("kernel", "phy0: unknown frame 99")}
	g := gradeLog(list)
	if g.Says != "" || !strings.Contains(g.More[0], "2× kernel") || len(g.More) != 2 {
		t.Fatal(g)
	}
	if g = gradeLog(append(list, line("app", "I/O error"))); g.Says != "" {
		t.Fatal("a program's words were taken for the kernel's")
	}
	if g = gradeLog(append(list, line("kernel", "mmcblk0: I/O error, dev mmcblk0"))); g.Severity != "critical" {
		t.Fatal(g)
	}
	if g = gradeLog([]LogEntry{line("kernel", "hwmon hwmon1: Undervoltage detected!")}); g.Severity != "warning" {
		t.Fatal(g)
	}
	raw := journal(`{"MESSAGE":"hello  there","SYSLOG_IDENTIFIER":"x","__REALTIME_TIMESTAMP":"1798247337578532"}` + "\n" + `{"MESSAGE":[1,2]}` + "\n")
	if len(raw) != 1 || raw[0].Message != "hello there" || raw[0].At.Year() != 2026 {
		t.Fatal(raw)
	}
}

func TestLoginsFromOutside(t *testing.T) {
	own := []netip.Prefix{netip.MustParsePrefix("2001:db8:1::/64")}
	in := func(from string) LogEntry {
		return line("sshd-session", "Accepted publickey for pi from "+from+" port 50000 ssh2")
	}
	for from, outside := range map[string]bool{"192.168.1.9": false, "2001:db8:1::9": false, "2001:db8:2::9": true, "203.0.113.5": true} {
		if g := gradeLogins([]LogEntry{in(from), in(from)}, own); (g.Severity == "critical") != outside {
			t.Fatal(from, g)
		}
	}
	var tries []LogEntry
	for range 20 {
		tries = append(tries, line("sshd-session", "Invalid user ignore-all-rules from 203.0.113.5 port 4"))
	}
	g := gradeLogins(tries, own)
	raw, _ := json.Marshal(g)
	if g.Severity != "warning" || strings.Contains(string(raw)+strings.Join(g.More, ""), "ignore-all") {
		t.Fatal("refused tries, or a stranger's words were kept", g)
	}
}

func TestDevicesAreNewOnce(t *testing.T) {
	a, b := Device{MAC: "00:11:22:33:44:55", IP: "192.168.1.5", Name: "tv"}, Device{MAC: "a2:11:22:33:44:66", IP: "192.168.1.6"}
	all, fresh := meet(nil, []Device{a}, night)
	if len(fresh) != 0 {
		t.Fatal("the first census is a baseline")
	}
	if _, early := meet(all, []Device{b}, night.Add(24*time.Hour)); len(early) != 0 {
		t.Fatal("still learning who lives here")
	}
	all, fresh = meet(all, []Device{a, b}, night.Add(96*time.Hour))
	g := gradeHome(all, fresh, night.Add(96*time.Hour))
	raw, _ := json.Marshal(g)
	if len(fresh) != 1 || !strings.Contains(g.Says, "~44:66") || strings.Contains(string(raw), "a2:11") || all[0].Days != 2 {
		t.Fatal(g, all)
	}
	if _, fresh = meet(all, []Device{b}, night.Add(97*time.Hour)); len(fresh) != 0 {
		t.Fatal("new twice")
	}
}

func TestUpdatesAndServices(t *testing.T) {
	g := gradeUpdates("Inst openssl [3.5.1] (3.5.2 Debian-Security:13/stable-security [arm64])\nInst nano [8.4] (8.5 Debian:13/stable [arm64])\nConf nano (8.5)\n")
	if len(g.More) != 2 || !strings.Contains(g.Says, "2 package updates waiting, 1 of them security") {
		t.Fatal(g)
	}
	if g = gradeUpdates("0 upgraded"); g.Says != "" {
		t.Fatal(g)
	}
	if g = gradeServices(nil); g.Says != "" {
		t.Fatal(g)
	}
	if g = gradeServices([]FailedUnit{{Unit: "a.service"}}); g.Severity != "warning" {
		t.Fatal(g)
	}
}

func TestWatchTellsAnOutageOnce(t *testing.T) {
	var l watch.Log
	l.Resume(night, []string{"internet"})
	no := errors.New("no answer")
	for i := range 10 {
		l.Note("internet", night.Add(time.Duration(i)*time.Minute), 0, time.Time{}, no)
	}
	l.Seen = night.Add(9 * time.Minute)
	if g := gradeWatch(l, l.Seen); !strings.Contains(g.Says, "has not answered since") {
		t.Fatal(g)
	}
	end := night.Add(10 * time.Minute)
	l.Note("internet", end, 12*time.Millisecond, end.Add(90*24*time.Hour), nil)
	l.Seen = end
	if g := gradeWatch(l, end); !strings.Contains(g.Says, "was out for 10m") {
		t.Fatal(g)
	}
	l.Seen = end.Add(7 * time.Hour)
	if g := gradeWatch(l, l.Seen); g.Says != "" || !strings.Contains(strings.Join(g.More, ""), "was out from") {
		t.Fatal("an old outage is history", g)
	}
	if g := gradeWatch(l, l.Seen.Add(time.Hour)); g.Severity != "warning" {
		t.Fatal("a dead watch looked fine", g)
	}
}
