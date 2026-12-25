// Package changes answers "what changed?" by comparing two moments the ghost
// recorded. It is Go from end to end: no model, no scan and no guess about why.
package changes

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"
)

// Taken is one recorded reading.
type Taken struct {
	At      time.Time
	Payload []byte
}

// Snapshot is the newest reading of each sensor at some moment.
type Snapshot map[string]Taken

// Change is one difference, in words.
type Change struct {
	Sensor string `json:"sensor"`
	// Kind is grew, shrank, added, removed or changed.
	Kind string    `json:"kind"`
	Text string    `json:"text"`
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	rank float64
}

// minGB is the smallest free-space difference worth a line.
const minGB = 0.5

// Compare lists what differs, the most consequential first. A sensor missing
// from either side is skipped: absence of a reading is not a change.
func Compare(from, to Snapshot) []Change {
	out := []Change{}
	for _, d := range differs {
		a, okA := from[d.sensor]
		b, okB := to[d.sensor]
		if !okA || !okB || !b.At.After(a.At) {
			continue
		}
		found := d.compare(a.Payload, b.Payload)
		for i := range found {
			found[i].Sensor, found[i].From, found[i].To = d.sensor, a.At, b.At
			found[i].rank += d.rank
		}
		out = append(out, found...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].rank > out[j].rank })
	return out
}

// Watched lists the sensors a comparison can speak about.
func Watched() []string {
	var out []string
	for _, d := range differs {
		out = append(out, d.sensor)
	}
	return out
}

var differs = []struct {
	sensor  string
	rank    float64
	compare func(a, b []byte) []Change
}{
	{"disk", 50, disk},
	{"disk_usage", 40, folders},
	{"uptime", 30, uptime},
	{"firewall", 35, firewall},
	{"defender", 35, defender},
	{"docker_state", 20, containers},
	{"docker_desktop", 15, versionOf("Docker Desktop", "desktop_version")},
	{"immich", 15, versionOf("Immich", "version")},
	{"calibre_web", 15, versionOf("Calibre-Web", "version")},
	{"startup_items", 25, startup},
	{"appx_inventory", 10, apps},
	{"winget_outdated", 5, packages},
	{"updates_pending", 12, updates},
	{"network_profiles", 3, networks},
}

// pair decodes both sides, and refuses to compare what it cannot read.
func pair[T any](a, b []byte) (x, y T, ok bool) {
	ok = json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil
	return
}

func disk(a, b []byte) (out []Change) {
	type payload struct {
		Volumes []struct {
			Mount string  `json:"mount"`
			Free  float64 `json:"free_gb"`
		}
	}
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	was := map[string]float64{}
	for _, v := range x.Volumes {
		was[v.Mount] = v.Free
	}
	for _, v := range y.Volumes {
		before, known := was[v.Mount]
		delta := v.Free - before
		if !known || math.Abs(delta) < minGB {
			continue
		}
		kind, verb := "grew", "gained"
		if delta < 0 {
			kind, verb = "shrank", "lost"
		}
		out = append(out, Change{Kind: kind, rank: min(math.Abs(delta), 40),
			Text: fmt.Sprintf("%s %s %.1f GB of free space, from %.1f GB to %.1f GB.", v.Mount, verb, math.Abs(delta), before, v.Free)})
	}
	return out
}

// folders reads the newest scan's own comparison with the scan before it.
// Scans are rare, so most readings hold none.
func folders(a, b []byte) (out []Change) {
	type payload struct {
		Scans []struct {
			Mount   string
			Changes []struct {
				Path  string
				Delta int64
			}
		}
	}
	_, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	for _, s := range y.Scans {
		rows := slices.Clone(s.Changes)
		sort.SliceStable(rows, func(i, j int) bool { return abs(rows[i].Delta) > abs(rows[j].Delta) })
		for i, c := range rows {
			gb := float64(c.Delta) / (1 << 30)
			if i == 5 || math.Abs(gb) < minGB {
				break
			}
			kind := "grew"
			if gb < 0 {
				kind = "shrank"
			}
			out = append(out, Change{Kind: kind, rank: min(math.Abs(gb), 9),
				Text: fmt.Sprintf("The folder %s %s by %.1f GB between the last two scans of %s.", c.Path, kind, math.Abs(gb), s.Mount)})
		}
	}
	return out
}

func abs(n int64) int64 { return max(n, -n) }

func uptime(a, b []byte) (out []Change) {
	type payload struct {
		Boot    string `json:"boot_time"`
		Pending bool   `json:"pending_reboot"`
	}
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	// Two readings of one boot can round to different seconds.
	p, e1 := time.Parse(time.RFC3339, x.Boot)
	q, e2 := time.Parse(time.RFC3339, y.Boot)
	if e1 == nil && e2 == nil && q.Sub(p).Abs() > 5*time.Minute {
		out = append(out, Change{Kind: "changed", rank: 2, Text: "The computer restarted, most recently on " + q.Local().Format("January 2 at 15:04") + "."})
	}
	if x.Pending != y.Pending {
		text := "Windows now wants a restart."
		if x.Pending {
			text = "Windows no longer wants a restart."
		}
		out = append(out, Change{Kind: "changed", Text: text})
	}
	return out
}

func firewall(a, b []byte) (out []Change) {
	type payload struct {
		Profiles []struct {
			Name    string
			Enabled bool
		}
	}
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	was := map[string]bool{}
	for _, p := range x.Profiles {
		was[p.Name] = p.Enabled
	}
	for _, p := range y.Profiles {
		if before, known := was[p.Name]; known && before != p.Enabled {
			out = append(out, Change{Kind: "changed", Text: "The " + p.Name + " firewall was turned " + onOff(p.Enabled) + "."})
		}
	}
	return out
}

func defender(a, b []byte) []Change {
	type payload struct {
		On bool `json:"realtime_protection_enabled"`
	}
	x, y, ok := pair[payload](a, b)
	if !ok || x.On == y.On {
		return nil
	}
	return []Change{{Kind: "changed", Text: "Defender's real-time protection was turned " + onOff(y.On) + "."}}
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func containers(a, b []byte) (out []Change) {
	type payload struct {
		Up         bool `json:"docker_available"`
		Containers []struct{ Name, State string }
	}
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	if x.Up != y.Up {
		text := "Docker stopped answering."
		if y.Up {
			text = "Docker is answering again."
		}
		return []Change{{Kind: "changed", Text: text}}
	}
	if !y.Up {
		return nil
	}
	was, is := map[string]string{}, map[string]string{}
	for _, c := range x.Containers {
		was[c.Name] = c.State
	}
	for _, c := range y.Containers {
		is[c.Name] = c.State
	}
	for _, name := range keys(was, is) {
		before, had := was[name]
		after, has := is[name]
		switch {
		case !had:
			out = append(out, Change{Kind: "added", Text: "New container: " + name + ", " + after + "."})
		case !has:
			out = append(out, Change{Kind: "removed", Text: "Container gone: " + name + "."})
		case before != after:
			out = append(out, Change{Kind: "changed", Text: fmt.Sprintf("Container %s went from %s to %s.", name, before, after)})
		}
	}
	return out
}

func versionOf(name, field string) func(a, b []byte) []Change {
	return func(a, b []byte) []Change {
		x, y, ok := pair[map[string]any](a, b)
		if !ok {
			return nil
		}
		before, _ := x[field].(string)
		after, _ := y[field].(string)
		if before == "" || after == "" || before == after {
			return nil
		}
		return []Change{{Kind: "changed", Text: fmt.Sprintf("%s went from version %s to %s.", name, before, after)}}
	}
}

func startup(a, b []byte) (out []Change) {
	type payload struct {
		Items []struct{ Name, Source, Command string }
	}
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	index := func(p payload) map[string]string {
		m := map[string]string{}
		for _, i := range p.Items {
			m[i.Name+" ("+i.Source+")"] = i.Command
		}
		return m
	}
	was, is := index(x), index(y)
	for _, name := range keys(was, is) {
		before, had := was[name]
		after, has := is[name]
		switch {
		case !had:
			out = append(out, Change{Kind: "added", Text: "Now starts with Windows: " + name + "."})
		case !has:
			out = append(out, Change{Kind: "removed", Text: "No longer starts with Windows: " + name + "."})
		case before != after:
			out = append(out, Change{Kind: "changed", Text: "A startup command was edited: " + name + "."})
		}
	}
	return out
}

func apps(a, b []byte) []Change {
	type payload struct{ Packages []struct{ Name string } }
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	names := func(p payload) (out []string) {
		for _, i := range p.Packages {
			out = append(out, i.Name)
		}
		return
	}
	return comeAndGo(names(x), names(y), "Store app installed: %s.", "Store app removed: %s.")
}

func updates(a, b []byte) []Change {
	type payload struct {
		OK      bool `json:"query_succeeded"`
		Updates []struct{ Title string }
	}
	x, y, ok := pair[payload](a, b)
	if !ok || !x.OK || !y.OK {
		return nil
	}
	names := func(p payload) (out []string) {
		for _, i := range p.Updates {
			out = append(out, i.Title)
		}
		return
	}
	return comeAndGo(names(x), names(y), "Windows update waiting: %s.", "Windows update no longer waiting: %s.")
}

func networks(a, b []byte) []Change {
	type payload struct{ Profiles []struct{ SSID string } }
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	names := func(p payload) (out []string) {
		for _, i := range p.Profiles {
			out = append(out, i.SSID)
		}
		return
	}
	return comeAndGo(names(x), names(y), "Wi-Fi network remembered: %s.", "Wi-Fi network forgotten: %s.")
}

// packages reads winget's list of what is OUT OF DATE. Leaving that list means
// updated or removed, and the list cannot say which.
func packages(a, b []byte) (out []Change) {
	type item struct{ Name, ID, Installed, Available string }
	type payload struct{ Packages []item }
	x, y, ok := pair[payload](a, b)
	if !ok {
		return nil
	}
	index := func(p payload) (map[string]item, map[string]string) {
		m, n := map[string]item{}, map[string]string{}
		for _, i := range p.Packages {
			if i.Installed == i.Available {
				continue // winget sometimes offers the version already there
			}
			m[i.ID], n[i.ID] = i, i.Name
		}
		return m, n
	}
	was, wasNames := index(x)
	is, isNames := index(y)
	for _, id := range keys(wasNames, isNames) {
		before, had := was[id]
		after, has := is[id]
		switch {
		case !had:
			out = append(out, Change{Kind: "added", Text: fmt.Sprintf("Update available for %s: %s to %s.", after.Name, after.Installed, after.Available)})
		case !has:
			out = append(out, Change{Kind: "removed", rank: 2, Text: fmt.Sprintf("%s was updated or removed. It was at %s.", before.Name, before.Installed)})
		case before.Installed != after.Installed:
			out = append(out, Change{Kind: "changed", rank: 2, Text: fmt.Sprintf("%s went from %s to %s.", after.Name, before.Installed, after.Installed)})
		}
	}
	return out
}

func comeAndGo(was, is []string, came, went string) (out []Change) {
	a, b := map[string]string{}, map[string]string{}
	for _, n := range was {
		a[n] = ""
	}
	for _, n := range is {
		b[n] = ""
	}
	for _, name := range keys(a, b) {
		_, had := a[name]
		_, has := b[name]
		if !had {
			out = append(out, Change{Kind: "added", Text: fmt.Sprintf(came, name)})
		} else if !has {
			out = append(out, Change{Kind: "removed", Text: fmt.Sprintf(went, name)})
		}
	}
	return out
}

func keys(a, b map[string]string) []string {
	var out []string
	for k := range a {
		out = append(out, k)
	}
	for k := range b {
		if _, dup := a[k]; !dup {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// Render is the plain-text report.
func Render(list []Change, from, to time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s to %s\n\n", from.Local().Format("Mon Jan 2 15:04"), to.Local().Format("Mon Jan 2 15:04"))
	if len(list) == 0 {
		b.WriteString("Nothing the ghost compares is different.\n")
	}
	for _, c := range list {
		late := ""
		if c.From.Sub(from) > 36*time.Hour {
			late = " (first measured " + c.From.Local().Format("Jan 2") + ")"
		}
		fmt.Fprintf(&b, "- %s%s\n", c.Text, late)
	}
	return b.String()
}
