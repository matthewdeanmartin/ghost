package ghost

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
)

type powerEvent struct {
	ID      int `xml:"System>EventID"`
	Created struct {
		At time.Time `xml:"SystemTime,attr"`
	} `xml:"System>TimeCreated"`
}

func powerHistory(ctx context.Context) ([]powerEvent, error) {
	raw, err := exec.CommandContext(ctx, "wevtutil.exe", "qe", "System", "/q:*[System[Provider[@Name='Microsoft-Windows-Kernel-General'] and (EventID=12 or EventID=13)]]", "/f:xml", "/e:Events", "/uni:false").Output()
	if err != nil {
		return nil, err
	}
	var events struct {
		Events []powerEvent `xml:"Event"`
	}
	err = xml.Unmarshal(raw, &events)
	return events.Events, err
}

// Windows records kernel shutdown (13) and startup (12). Only a pair
// bracketing the whole local date can establish a full day powered off.
func dayPower(events []powerEvent, day time.Time) (awake, off bool) {
	end := day.AddDate(0, 0, 1)
	previous := 0
	for _, e := range events {
		at := e.Created.At
		if at.Before(day) || at.Equal(day) && e.ID == 13 {
			previous = e.ID
			continue
		}
		if !at.Before(end) {
			return false, previous == 13 && e.ID == 12
		}
		return true, false
	}
	return false, false
}

// A retained System event proves activity on days Ghost itself missed.
// Pass only calendar bounds as environment data to the fixed read-only query.
func systemActivity(ctx context.Context, day time.Time) (bool, error) {
	const query = `
$bounds = @{
	LogName = 'System'
	StartTime = [datetimeoffset]::Parse($env:GHOST_DAY_START).LocalDateTime
	EndTime = [datetimeoffset]::Parse($env:GHOST_DAY_END).LocalDateTime.AddTicks(-1)
}
try {
	$null = Get-WinEvent -FilterHashtable $bounds -MaxEvents 1 -ErrorAction Stop
	'awake'
} catch {
	if ($_.FullyQualifiedErrorId -notlike 'NoMatchingEventsFound*') { exit 1 }
}
exit 0`
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", query)
	cmd.Env = append(os.Environ(), "GHOST_DAY_START="+day.Format(time.RFC3339), "GHOST_DAY_END="+day.AddDate(0, 0, 1).Format(time.RFC3339))
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)) == "awake", err
}

const offEntry = "Go record: computer was off."
const unknownEntry = "Go record: no activity or power history was available for this date."

// The normal CLI waking lock serializes appenders. Each completed append is
// itself the receipt, so interruption after an append is safe to replay.
func (g *Ghost) backfillDiary(ctx context.Context, now time.Time) error {
	journal := g.Diary
	entries, err := journal.Read()
	if err != nil {
		return err
	}
	first, err := g.Store.FirstDiaryDay(ctx)
	if err != nil {
		return err
	}
	const layout = "2006-01-02"
	now = now.Local()
	today := now.Format(layout)
	type coverage struct{ exists, complete bool }
	dates := map[string]coverage{}
	for _, e := range entries {
		if e.At.IsZero() {
			continue
		}
		key := e.At.Local().Format(layout)
		if first == "" || key < first {
			first = key
		}
		c := dates[key]
		c.exists = true
		isFallback := strings.HasPrefix(e.Body, "Go record:") || strings.HasPrefix(e.Body, "Woke, read ")
		if !isFallback || e.Body == offEntry || e.Body == unknownEntry {
			c.complete = true
		}
		dates[key] = c
	}
	if first == "" || first >= today {
		return nil
	}
	firstDay, err := time.ParseInLocation(layout, first, now.Location())
	if err != nil {
		return err
	}
	canReflect := g.Cfg.HasModel() && g.Cfg.Reflection.Enabled && g.Model != nil
	var events []powerEvent
	readPower := false
	var powerErr error
	// A slow model retry for an old fallback must not keep newer gaps
	// invisible for the entire waking. Cover empty dates first.
	var missing, retry []time.Time
	for day := firstDay; day.Format(layout) < today; day = day.AddDate(0, 0, 1) {
		c := dates[day.Format(layout)]
		if c.complete || c.exists && !canReflect {
			continue
		}
		if c.exists {
			retry = append(retry, day)
		} else {
			missing = append(missing, day)
		}
	}
	history := recentProse(entries)
	var unavailable error
	for _, day := range append(missing, retry...) {
		key := day.Format(layout)
		c := dates[key]
		if err := ctx.Err(); err != nil {
			return err
		}
		d, err := g.Store.DiaryDay(ctx, day)
		if err != nil {
			return err
		}
		active := c.exists || d.Present || d.Runs > 0
		body := unknownEntry
		if !active {
			if !readPower {
				events, powerErr = powerHistory(ctx)
				readPower = true
				if powerErr != nil {
					g.logf("diary power history unavailable: %v", powerErr)
					if ctx.Err() != nil {
						return ctx.Err()
					}
				}
			}
			awake, off := dayPower(events, day)
			active = awake
			if off {
				body = offEntry
			} else if !awake {
				active, err = systemActivity(ctx, day)
				if err != nil || !active && powerErr != nil {
					// Leave this date open for retry without blocking later
					// dates that have their own readings or presence records.
					if unavailable == nil {
						unavailable = fmt.Errorf("read System activity for %s: %w", key, errors.Join(err, powerErr))
					}
					continue
				}
			}
		}
		if active {
			summary := fmt.Sprintf("The computer was on. Ghost recorded %d wakings, %d readings and %d findings.", d.Runs, d.Readings, d.Findings)
			body = "Go record: backfill. " + summary
			if canReflect {
				entry, err := g.reflectMissedDay(ctx, key, summary, d.Observations, history)
				if err != nil {
					g.logf("diary backfill for %s: %v", key, err)
				} else {
					body = entry
					history = append(history, recentProse([]diary.Entry{{Body: body}})...)
				}
			}
			if c.exists && strings.HasPrefix(body, "Go record:") {
				continue
			}
		}
		if err := journal.Append(diary.Entry{At: time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 0, 0, day.Location()), Body: body}); err != nil {
			return err
		}
	}
	return unavailable
}

func (g *Ghost) reflectMissedDay(ctx context.Context, date, summary string, observations []string, history diaryHistory) (string, error) {
	self, err := os.ReadFile(g.Cfg.BuddhaPath())
	if err != nil {
		return "", err
	}
	system := g.Cfg.RenderCharter(string(self))
	prompt := "Looking back on " + calendar.Date(g.wakingTime(), date) + ", write your diary entry for that day using its surviving records. " + summary + "\n" + strings.Join(observations, "\n")
	messages := []model.Message{{Role: "system", Content: system}, {Role: "user", Content: prompt}}
	var entry reflect.Result
	_, by, err := g.completeWaking(ctx, "diary-backfill", messages, reflect.BackfillGrammar, 1, func(raw string) error {
		var doc struct{ Diary string }
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			return err
		}
		entry.Diary = strings.TrimSpace(doc.Diary)
		if entry.Diary == "" || strings.ContainsAny(entry.Diary, "\r\n") {
			return fmt.Errorf("expected one diary paragraph")
		}
		if err := history.check(entry.Diary); err != nil {
			return err
		}
		return entry.Validate(system+"\n"+prompt, observations)
	})
	if err != nil {
		return "", err
	}
	return "Ghost (" + by.Short() + "): Backfill for " + date + ". " + entry.Diary, nil
}
