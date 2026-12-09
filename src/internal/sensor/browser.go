package sensor

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure Go, same driver as the store
)

// Browser reads Firefox history to give the model something new to think about.
//
// WHY THIS EXISTS, in the operator's words:
//
//	"The LLM lives in a 4gb vram slot on my computer. The bot needs new input
//	 on the regular or it is circling the toilet bowl of looking at its own
//	 weight over and over and it will never say anything new or interesting."
//
// Correct, and it is the strongest argument for this sensor. Disk percentages
// and container counts are the same facts every six hours; a 2B model given
// only those will produce the same sentence forever. Browsing history is the
// one signal on this machine that genuinely changes.
//
// THE PRIVACY POSITION, also the operator's: the model is local, in VRAM, with
// no network. Nothing leaves the machine, so reading everything is fine, and
// summarising is for fitting a 2048-token context rather than for secrecy.
//
// THE ONE CONSTRAINT THAT STILL BINDS: /e/github/ghost is a PUBLIC repository.
// So history may reach the local database, the local model and the local
// Maildir, and must never reach a commit. That is enforced by
// browser_commit_test.go and by fixture scrubbing, not by restraint.
//
// NOVELTY IS THE POINT. "You visit github.com a lot" is true every week and
// therefore worthless. What is worth surfacing is CHANGE: hosts seen in the
// recent window that were absent from the baseline before it. That is the
// signal that can prompt a suggestion the operator has not already had.
type Browser struct {
	// ProfileDir is the Firefox profile. Empty means auto-detect.
	ProfileDir string
	// WindowDays is the "recent" window; BaselineDays is what it is new against.
	WindowDays   int
	BaselineDays int
	// TopN caps how many hosts are reported. This is a CONTEXT-SIZE limit,
	// not a privacy limit: the model has ~2048 tokens and 1,760 hosts will not
	// fit, so the sensor aggregates rather than truncating arbitrarily.
	TopN int
	// Enabled is opt-in, because reading history is a decision the operator
	// should make explicitly even though it stays on the machine.
	Enabled bool
}

func (Browser) Name() string { return "browser_novelty" }

// Tier2: this is a daily question, not a six-hourly one, and copying a 20 MB
// SQLite file is the most expensive read in the sensor set.
func (Browser) Tier() Tier { return Tier2 }

// HostStat is one host's activity.
type HostStat struct {
	Host   string `json:"host"`
	Visits int    `json:"visits"`
	Places int    `json:"places"`
	New    bool   `json:"new,omitempty"`
}

type BrowserPayload struct {
	Profile      string `json:"profile"`
	WindowDays   int    `json:"window_days"`
	BaselineDays int    `json:"baseline_days"`
	TotalPlaces  int    `json:"total_places"`
	TotalVisits  int    `json:"total_visits"`
	WindowVisits int    `json:"window_visits"`
	DistinctHost int    `json:"distinct_hosts"`
	// NewHosts is the novelty signal: present in the window, absent from the
	// baseline. This is the field a suggestion should be built from.
	NewHosts []HostStat `json:"new_hosts"`
	// TopHosts is context, and deliberately second. It barely changes.
	TopHosts []HostStat `json:"top_hosts"`
	Note     string     `json:"note,omitempty"`
}

// firefoxProfile finds the default-release profile, preferring the one with
// the largest places.sqlite -- profiles accumulate and the stale ones are
// typically empty, as this machine's 0-byte pcatjq5r.default shows.
func firefoxProfile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	root := filepath.Join(home, "AppData", "Roaming", "Mozilla", "Firefox", "Profiles")
	ents, err := os.ReadDir(root)
	if err != nil {
		return "", fmt.Errorf("no firefox profiles at %s: %w", root, err)
	}
	best, bestSize := "", int64(-1)
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		p := filepath.Join(root, e.Name(), "places.sqlite")
		fi, serr := os.Stat(p)
		if serr != nil {
			continue
		}
		if fi.Size() > bestSize {
			best, bestSize = filepath.Join(root, e.Name()), fi.Size()
		}
	}
	if best == "" {
		return "", fmt.Errorf("no places.sqlite under %s", root)
	}
	return best, nil
}

// copyForRead snapshots the database.
//
// Firefox holds places.sqlite open in WAL mode, so reading it in place can see
// a torn state or fail on the lock. Copying the main file AND the -wal is the
// documented way to get a consistent read without asking the operator to close
// their browser.
func copyForRead(profile string) (string, func(), error) {
	tmp, err := os.MkdirTemp("", "ghost-places")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(tmp) }
	for _, name := range []string{"places.sqlite", "places.sqlite-wal", "places.sqlite-shm"} {
		src := filepath.Join(profile, name)
		in, oerr := os.Open(src)
		if oerr != nil {
			if name == "places.sqlite" {
				cleanup()
				return "", nil, oerr
			}
			continue // -wal and -shm may legitimately be absent
		}
		out, cerr := os.Create(filepath.Join(tmp, name))
		if cerr != nil {
			in.Close()
			cleanup()
			return "", nil, cerr
		}
		_, copyErr := io.Copy(out, in)
		in.Close()
		out.Close()
		if copyErr != nil {
			cleanup()
			return "", nil, copyErr
		}
	}
	return filepath.Join(tmp, "places.sqlite"), cleanup, nil
}

func (b Browser) Read(ctx context.Context) Reading {
	if !b.Enabled {
		return Reading{
			Sensor: b.Name(), TakenAt: time.Now().UTC(), OK: true,
			Payload: BrowserPayload{
				Note: "disabled; set browser.enabled in config to let the ghost read history",
			},
			Interesting: false, Severity: "info",
		}
	}
	profile := b.ProfileDir
	if profile == "" {
		p, err := firefoxProfile()
		if err != nil {
			return Fail(b.Name(), err)
		}
		profile = p
	}
	snap, cleanup, err := copyForRead(profile)
	if err != nil {
		return Fail(b.Name(), fmt.Errorf("snapshot history: %w", err))
	}
	defer cleanup()

	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(snap)+"?mode=ro")
	if err != nil {
		return Fail(b.Name(), err)
	}
	defer db.Close()

	win := b.WindowDays
	if win <= 0 {
		win = 7
	}
	base := b.BaselineDays
	if base <= 0 {
		base = 90
	}
	top := b.TopN
	if top <= 0 {
		top = 20
	}

	p := BrowserPayload{
		Profile: filepath.Base(profile), WindowDays: win, BaselineDays: base,
	}
	db.QueryRowContext(ctx, `SELECT COUNT(*) FROM moz_places`).Scan(&p.TotalPlaces)
	db.QueryRowContext(ctx, `SELECT COUNT(*) FROM moz_historyvisits`).Scan(&p.TotalVisits)

	// Firefox stores visit_date as microseconds since the epoch.
	now := time.Now()
	winStart := now.AddDate(0, 0, -win).UnixMicro()
	baseStart := now.AddDate(0, 0, -base).UnixMicro()

	hosts := func(from, to int64) (map[string]*HostStat, int) {
		out := map[string]*HostStat{}
		total := 0
		rows, qerr := db.QueryContext(ctx, `
		  SELECT p.url, COUNT(v.id)
		    FROM moz_places p JOIN moz_historyvisits v ON v.place_id = p.id
		   WHERE v.visit_date >= ? AND v.visit_date < ?
		     AND p.url LIKE 'http%'
		   GROUP BY p.url`, from, to)
		if qerr != nil {
			return out, 0
		}
		defer rows.Close()
		for rows.Next() {
			var raw string
			var n int
			if rows.Scan(&raw, &n) != nil {
				continue
			}
			u, perr := url.Parse(raw)
			if perr != nil || u.Host == "" {
				continue
			}
			h := strings.ToLower(u.Hostname())
			h = strings.TrimPrefix(h, "www.")
			// LOCAL SERVICES ARE NOT INTERESTS.
			//
			// The first live run of this sensor reported 127.0.0.1 as the top
			// new host with 28 visits -- which was the ghost's own admin site,
			// built an hour earlier. A watchdog counting its own UI as evidence
			// of the operator's curiosity is a feedback loop, and it would have
			// crowded out the real signal in a 12-entry list.
			//
			// Anything without a dot is a bare hostname on this machine or LAN;
			// loopback and RFC1918 are local by definition.
			if !strings.Contains(h, ".") || h == "localhost" ||
				strings.HasPrefix(h, "127.") || strings.HasPrefix(h, "192.168.") ||
				strings.HasPrefix(h, "10.") || strings.HasPrefix(h, "172.") ||
				strings.HasPrefix(h, "[") {
				continue
			}
			if out[h] == nil {
				out[h] = &HostStat{Host: h}
			}
			out[h].Visits += n
			out[h].Places++
			total += n
		}
		return out, total
	}

	recent, recentVisits := hosts(winStart, now.UnixMicro())
	baseline, _ := hosts(baseStart, winStart)
	p.WindowVisits = recentVisits
	p.DistinctHost = len(recent)

	for h, st := range recent {
		if _, seen := baseline[h]; !seen {
			st.New = true
			p.NewHosts = append(p.NewHosts, *st)
		}
		p.TopHosts = append(p.TopHosts, *st)
	}
	byVisits := func(s []HostStat) {
		sort.Slice(s, func(i, j int) bool {
			if s[i].Visits != s[j].Visits {
				return s[i].Visits > s[j].Visits
			}
			return s[i].Host < s[j].Host
		})
	}
	byVisits(p.NewHosts)
	byVisits(p.TopHosts)
	if len(p.NewHosts) > top {
		p.NewHosts = p.NewHosts[:top]
	}
	if len(p.TopHosts) > top {
		p.TopHosts = p.TopHosts[:top]
	}
	p.Note = fmt.Sprintf(
		"hosts new in the last %d days, measured against the %d days before that; "+
			"capped at %d entries to fit the model context, not for privacy",
		win, base, top)

	// INTERESTING MEANS NEW, not merely busy.
	//
	// Browsing always happens, so "there was browsing" is never news. A run is
	// interesting only when the window contains hosts the baseline did not --
	// which is exactly the input that lets the model say something it has not
	// said before.
	// NEVER INTERESTING, DELIBERATELY -- and this was a correction.
	//
	// The first live run set Interesting when new hosts appeared, so the
	// sensor went through the normal judging path and the model wrote: "New
	// hosts appeared in the measurement window compared to the baseline."
	// A restatement of the schema, naming no host and suggesting nothing.
	//
	// The prompt was not the problem. The ARCHITECTURE was: browsing novelty
	// is not a fault to report, it is INPUT to a suggestion. Asking "is this a
	// problem?" of a list of websites has no useful answer, and a letter
	// saying "you visited new websites" is precisely the non-actionable noise
	// the calm-day gate exists to suppress.
	//
	// So this sensor is recorded and never judged. internal/quiet reads the
	// stored payload and turns it into a suggestion, where the question is
	// "what does this suggest?" -- which the data can actually answer.
	return Reading{
		Sensor: b.Name(), TakenAt: time.Now().UTC(), OK: true, Payload: p,
		Interesting: false,
		Severity:    "info",
	}
}
