package caretaker

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// THE INTERVIEW. Every visit keeps the case file it was given. Another model
// can sit the same days later, and a person says which reply they would rather
// have had, without being told who wrote it. It is a bench. Nobody has to pass
// it to be hired.
//
// Case files hold everything the house recorded. They stay in the state
// directory, and no part of them belongs in the repository.

const keptCases = 40

// SavedCase is one day's question, whole.
type SavedCase struct {
	ID       string              `json:"id"`
	At       time.Time           `json:"at"`
	Charter  string              `json:"charter"`
	Offers   []string            `json:"offers"`
	Areas    []string            `json:"areas"`
	Lines    map[string][]string `json:"lines"`
	Facts    map[string]string   `json:"facts"`
	Memories []int64             `json:"memories"`
	Tickets  []int64             `json:"cases"`
}

func (s SavedCase) Case() *Case {
	return &Case{Memories: s.Memories, Cases: s.Tickets, areas: s.Areas, lines: s.Lines, facts: s.Facts}
}

func (s SavedCase) Question() Question {
	return Question{Charter: s.Charter, Case: s.Case().String(), Schema: Schema(s.Offers)}
}

// Area is the lines of one part of the case file, to jog a person's memory.
func (s SavedCase) Area(prefix string) []string {
	for _, a := range s.Areas {
		if strings.HasPrefix(a, prefix) {
			return s.Lines[a]
		}
	}
	return nil
}

func casesDir(state string) string { return filepath.Join(state, "interview", "cases") }

// SaveCase keeps a case file and drops the oldest past the limit.
func SaveCase(state, run, charter string, c *Case, offers []string) error {
	now := time.Now()
	s := SavedCase{ID: now.Format("20060102T150405") + "-" + filepath.Base(run), At: now, Charter: charter, Offers: offers, Areas: c.areas, Lines: c.lines, Facts: c.facts, Memories: c.Memories, Tickets: c.Cases}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	dir := casesDir(state)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, s.ID+".json"), raw, 0o600); err != nil {
		return err
	}
	names, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	slices.Sort(names)
	for _, old := range names[:max(0, len(names)-keptCases)] {
		err = errors.Join(err, os.Remove(old))
	}
	return err
}

// Cases reads the newest n saved cases, newest first.
func Cases(state string, n int) ([]SavedCase, error) {
	names, err := filepath.Glob(filepath.Join(casesDir(state), "*.json"))
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	slices.Reverse(names)
	var out []SavedCase
	for _, name := range names[:min(n, len(names))] {
		raw, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var s SavedCase
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(name), err)
		}
		out = append(out, s)
	}
	return out, nil
}

// Sitting is one candidate's answer to one case. Problem says why there is no
// usable reply.
type Sitting struct {
	Case      string  `json:"case"`
	Candidate string  `json:"candidate"`
	Model     string  `json:"model"`
	Seconds   float64 `json:"seconds"`
	Problem   string  `json:"problem,omitempty"`
	Reply     *Reply  `json:"reply,omitempty"`
	Loose     int     `json:"loose"`
}

// Vote is the person's choice on one case. Winner is empty for a tie.
type Vote struct {
	Case   string   `json:"case"`
	Shown  []string `json:"shown"`
	Winner string   `json:"winner"`
}

// Sit asks one candidate one case and checks the reply as a visit's would be.
func Sit(ctx context.Context, s SavedCase, candidate string, mind Mind) Sitting {
	out := Sitting{Case: s.ID, Candidate: candidate}
	start := time.Now()
	a, err := mind(ctx, s.Question())
	out.Seconds, out.Model = time.Since(start).Seconds(), a.Model
	if err == nil {
		var r Reply
		if r, err = Parse(a.Text, s.Case(), s.Offers); err == nil {
			out.Reply, out.Loose = &r, len(r.Loose)
		}
	}
	if err != nil {
		out.Problem = err.Error()
	}
	return out
}

func logPath(state, name string) string { return filepath.Join(state, "interview", name+".jsonl") }

func appendRow(state, name string, row any) error {
	raw, err := json.Marshal(row)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(state, "interview"), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(logPath(state, name), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return errors.Join(err, f.Close())
}

func readRows[T any](state, name string) ([]T, error) {
	raw, err := os.ReadFile(logPath(state, name))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []T
	lines := bufio.NewScanner(bytes.NewReader(raw))
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var row T
		if err := json.Unmarshal(lines.Bytes(), &row); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, lines.Err()
}

func AddSitting(state string, s Sitting) error { return appendRow(state, "sittings", s) }
func Sittings(state string) ([]Sitting, error) { return readRows[Sitting](state, "sittings") }
func AddVote(state string, v Vote) error       { return appendRow(state, "votes", v) }
func Votes(state string) ([]Vote, error)       { return readRows[Vote](state, "votes") }

func sortedKeys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Score is the table. A reply that failed Go's checks is counted and never
// shown to the person, so it cannot win.
func Score(sittings []Sitting, votes []Vote) string {
	type tally struct {
		sat, usable, letters, loose, dropped, judged, won, tied int
		seconds                                                 float64
		problems                                                map[string]int
	}
	all := map[string]*tally{}
	for _, s := range sittings {
		t := all[s.Candidate]
		if t == nil {
			t = &tally{problems: map[string]int{}}
			all[s.Candidate] = t
		}
		t.sat++
		t.seconds += s.Seconds
		t.loose += s.Loose
		if s.Reply == nil {
			t.problems[s.Problem]++
			continue
		}
		t.usable++
		t.dropped += len(s.Reply.Dropped)
		if s.Reply.Write {
			t.letters++
		}
	}
	for _, v := range votes {
		for _, c := range v.Shown {
			if t := all[c]; t != nil {
				t.judged++
				if v.Winner == c {
					t.won++
				} else if v.Winner == "" {
					t.tied++
				}
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%-10s %8s %8s %8s %14s %8s %8s %14s\n", "candidate", "cases", "usable", "letters", "loose figures", "dropped", "seconds", "picked by you")
	for _, name := range sortedKeys(all) {
		t := all[name]
		picked := "not judged"
		if t.judged > 0 {
			picked = fmt.Sprintf("%d of %d", t.won, t.judged)
			if t.tied > 0 {
				picked += fmt.Sprintf(", %d tied", t.tied)
			}
		}
		fmt.Fprintf(&b, "%-10s %8d %8d %8d %14d %8d %8.0f %14s\n", name, t.sat, t.usable, t.letters, t.loose, t.dropped, t.seconds/float64(t.sat), picked)
	}
	for _, name := range sortedKeys(all) {
		for _, p := range sortedKeys(all[name].problems) {
			fmt.Fprintf(&b, "  %s, %d time(s): %s\n", name, all[name].problems[p], p)
		}
	}
	return b.String()
}

const localTokens = 3000

// Local is a model served on this computer, such as llama-server.
func Local(base string) (Mind, error) {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "http" || u.Hostname() != "localhost" && !net.ParseIP(u.Hostname()).IsLoopback() {
		return nil, errors.New("a local candidate must be served on this computer, such as http://127.0.0.1:18800")
	}
	base = strings.TrimSuffix(base, "/")
	call := func(ctx context.Context, method, path string, body, into any) error {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return errors.New("the local server did not answer")
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("the local server returned %d", resp.StatusCode)
		}
		return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(into)
	}
	return func(ctx context.Context, q Question) (Answer, error) {
		ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
		defer cancel()
		var tokens struct{ Tokens []int }
		if err := call(ctx, "POST", "/tokenize", map[string]string{"content": q.Charter + q.Case}, &tokens); err != nil {
			return Answer{}, err
		}
		var slots []struct {
			Room int `json:"n_ctx"`
		}
		if err := call(ctx, "GET", "/slots", nil, &slots); err != nil {
			return Answer{}, err
		}
		// Refuse before asking. A server that quietly drops half the case file
		// would produce an answer to a different question.
		if need := len(tokens.Tokens) + localTokens; len(slots) == 0 || slots[0].Room < need {
			room := 0
			if len(slots) > 0 {
				room = slots[0].Room
			}
			return Answer{}, fmt.Errorf("the case file does not fit: it needs a context of %d tokens and this server has %d", need, room)
		}
		var res struct {
			Model   string
			Choices []struct {
				Finish  string `json:"finish_reason"`
				Message struct{ Content string }
			}
		}
		err := call(ctx, "POST", "/v1/chat/completions", map[string]any{
			"messages":        []map[string]string{{"role": "system", "content": q.Charter}, {"role": "user", "content": q.Case}},
			"max_tokens":      localTokens,
			"response_format": map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "visit", "strict": true, "schema": q.Schema}},
		}, &res)
		if err != nil {
			return Answer{}, err
		}
		if len(res.Choices) == 0 || res.Choices[0].Finish != "stop" {
			return Answer{Model: res.Model}, errors.New("the local model did not finish its reply")
		}
		return Answer{Model: res.Model, Text: res.Choices[0].Message.Content}, nil
	}, nil
}
