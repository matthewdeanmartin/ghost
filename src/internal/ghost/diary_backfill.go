package ghost

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/life"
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

// A missed day is recorded by Go and never narrated by the model afterwards. In
// production that took 61 attempts for 3 entries, about days the ghost had no
// memory of: practice at inventing a past.
//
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
	dates := map[string]bool{}
	for _, e := range entries {
		if e.At.IsZero() {
			continue
		}
		key := e.At.Local().Format(layout)
		if first == "" || key < first {
			first = key
		}
		dates[key] = true
	}
	born, err := g.Store.Born(ctx)
	if err != nil {
		return err
	}
	if !born.IsZero() && born.Local().Format(layout) > first {
		first = born.Local().Format(layout) // the days before belong to an archived ghost
	}
	if first == "" || first >= today {
		return nil
	}
	firstDay, err := time.ParseInLocation(layout, first, now.Location())
	if err != nil {
		return err
	}
	gone := 0 // days in a row, up to yesterday, with nothing running
	var events []powerEvent
	readPower := false
	var powerErr error
	var unavailable error
	for day := firstDay; day.Format(layout) < today; day = day.AddDate(0, 0, 1) {
		key := day.Format(layout)
		if dates[key] {
			gone = 0
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		d, err := g.Store.DiaryDay(ctx, day)
		if err != nil {
			return err
		}
		active := d.Present || d.Runs > 0
		body := unknownEntry
		if !active && g.testOff {
			body = offEntry
		} else if !active {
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
					if ctx.Err() != nil {
						return ctx.Err()
					}
					continue
				}
			}
		}
		gone++
		if active {
			gone = 0
			summary := fmt.Sprintf("The computer was on. Ghost recorded %d wakings, %d readings and %d findings.", d.Runs, d.Readings, d.Findings)
			body = "Go record: backfill. " + summary
		}
		if err := journal.Append(diary.Entry{At: time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 0, 0, day.Location()), Body: body}); err != nil {
			return err
		}
	}
	if gone >= 2 { // one day off is a weekend; several are worth telling the diary
		g.keepMoments(ctx, life.Away(today, gone))
	}
	return unavailable
}
