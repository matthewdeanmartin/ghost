// Package diary appends to days.md, the ghost's record of what happened to it.
//
// THE FORMAT AND THE DISCIPLINE come from spec/CONTINUITY.md:
//
//	## days.md — 2026-12-09T03:14Z
//	Stopped mid-Reckoning. Had read 4 of 7 hosts.
//	Resuming from host 5 next time.
//
// Three rules from that spec, each with a reason:
//
// APPEND-ONLY, with O_APPEND and one write per entry. An append cannot
// truncate what is already there, so a crash costs the current entry and
// nothing else. A rewrite could lose the whole past.
//
// IT GROWS WITHOUT BOUND, BY DESIGN. This is the ghost's past and is never
// trimmed. A rotated diary is a ghost with amnesia at a boundary it did not
// choose, and the file is prose measured in kilobytes a year.
//
// WRITTEN AS THE DAY HAPPENS, never at exit. The spec is explicit that the
// ghost does not write its memoirs when it is stopped: an entry owed at exit
// is an entry lost to a power cut, and it would also give the ghost a reason
// to want to finish before stopping, which is exactly the motive the whole
// continuity design exists to remove.
package diary

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

const heading = "## days.md — "

// Diary is an append-only log at a fixed path.
type Diary struct {
	Path string
}

// Entry is one thing that happened.
//
// Deliberately plain text rather than structured fields: this file is read by
// the ghost as prose at the head of its context, and a table of fields would
// cost tokens to parse into the understanding that prose already carries.
type Entry struct {
	At   time.Time
	Body string
}

// Append writes one entry.
//
// ONE write(2) THEN fsync, per the spec. Building the whole entry in memory
// first means a partial entry cannot appear in the file: with two writes, a
// crash between them leaves a header with no body, which later reads as the
// ghost having forgotten what it was doing.
func (d Diary) Append(e Entry) error {
	if d.Path == "" {
		return fmt.Errorf("diary: no path configured")
	}
	// Read splits on the heading wherever it stands, so text that quotes one
	// would become an entry nobody wrote.
	body := strings.ReplaceAll(strings.TrimRight(e.Body, "\n"), heading, "days.md — ")
	if strings.TrimSpace(body) == "" {
		// An empty entry is worse than no entry: it claims something happened
		// and records nothing about it.
		return fmt.Errorf("diary: refusing to append an empty entry")
	}
	at := e.At
	if at.IsZero() {
		at = time.Now()
	}
	text := fmt.Sprintf(heading+"%s\n%s\n\n", at.UTC().Format("2006-01-02T15:04Z"), body)

	f, err := os.OpenFile(d.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		return err
	}
	// fsync, because the point of the diary is that it survives the thing that
	// interrupted the ghost. An entry in the page cache is an entry that did
	// not survive a power cut, which is the case it exists for.
	return f.Sync()
}

// Read returns the whole diary, newest entry first.
//
// The file is read in full rather than tailed: it grows in kilobytes a year,
// and a page showing the diary from the middle would be a page that cannot
// show the beginning -- which for a document whose entire purpose is continuity
// is the wrong compromise.
func (d Diary) Read() ([]Entry, error) {
	raw, err := os.ReadFile(d.Path)
	if os.IsNotExist(err) {
		// Not an error. A ghost that has not written anything yet has an
		// empty past, not a broken one.
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, chunk := range strings.Split(string(raw), heading) {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		nl := strings.IndexByte(chunk, '\n')
		if nl < 0 {
			// A header with no body: the shape a crash between two writes
			// would leave. Kept visible rather than dropped, because silently
			// hiding a torn entry hides the crash that caused it.
			out = append(out, Entry{Body: "(entry header with no body; likely an interrupted write)"})
			continue
		}
		at, perr := time.Parse("2006-01-02T15:04Z", strings.TrimSpace(chunk[:nl]))
		e := Entry{Body: strings.TrimSpace(chunk[nl+1:])}
		if perr == nil {
			e.At = at
		}
		out = append(out, e)
	}
	// Newest first for reading. The FILE stays chronological -- it is appended
	// to, and the ghost reads it forwards as its own history.
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	// Backfills append to the file after newer entries. Preserve append order for ties.
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}
