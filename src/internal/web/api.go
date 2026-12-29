package web

// THE TYPED API (S16). Every page of the Angular UI reads exactly one GET
// here, under /api/v1/. Rules:
//
//   - One Go struct per response, with JSON tags. No map[string]any: the
//     TypeScript interfaces in ui/src/app/api/types.ts are GENERATED from these
//     structs (tsgen.go), and an untyped map would generate `any`, which is
//     where a frontend contract quietly stops being one.
//   - These are API types, not store types. The store's rows are mapped
//     explicitly, so a column rename is a compile error here rather than a
//     silent change in what the browser receives.
//   - Rendering that is Go's by decision (operator, 2026-12-09) arrives as
//     fields beside the raw text: *Html is Markdown rendered by internal/md,
//     already escaped, and sanitised AGAIN by Angular when bound; mapSvg is
//     the run's map, whose labels are Go's alone (convmap.go). A waking's
//     prompt arrives split into its parts (convo.go); Angular draws that.
//   - routes() registers every mutation behind the same JSON write guard.

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/books"
	"github.com/matthewdeanmartin/ghost/internal/chat"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/md"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/vault"
)

// ---------------------------------------------------------------- shared types

type Run struct {
	RunID     string `json:"runId"`
	Trigger   string `json:"trigger"`
	Outcome   string `json:"outcome"`
	Note      string `json:"note"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt"`
	Readings  int    `json:"readings"`
	Findings  int    `json:"findings"`
	Letters   int    `json:"letters"`
	Voids     int    `json:"voids"`
	Model     string `json:"model"`
	Voice     string `json:"voice"`
}

type Finding struct {
	ID        int64   `json:"id"`
	RunID     string  `json:"runId"`
	Trigger   string  `json:"trigger"`
	Sensor    string  `json:"sensor"`
	Severity  string  `json:"severity"`
	Body      string  `json:"body"`
	Because   string  `json:"because"`
	Stance    string  `json:"stance"`
	Response  string  `json:"response"`
	Model     string  `json:"model"`
	Temp      float64 `json:"temp"`
	Attempt   int     `json:"attempt"`
	Voice     string  `json:"voice"`
	WakingID  int64   `json:"wakingId"`
	Voided    bool    `json:"voided"`
	CreatedAt string  `json:"createdAt"`
	Label     string  `json:"label"`
	Rule      string  `json:"rule"` // the expert rule that concluded it, if no model did
}

type SensorHealth struct {
	Sensor   string `json:"sensor"`
	Readings int    `json:"readings"`
	Failures int    `json:"failures"`
	LastSeen string `json:"lastSeen"`
	LastOK   bool   `json:"lastOk"`
}

type Proposal struct {
	ID            int64  `json:"id"`
	RunID         string `json:"runId"`
	FindingID     int64  `json:"findingId"`
	Kind          string `json:"kind"`
	Action        string `json:"action"`
	Params        string `json:"params"`
	Rationale     string `json:"rationale"`
	CreatedAt     string `json:"createdAt"`
	ExpiresAt     string `json:"expiresAt"`
	Decision      string `json:"decision"`
	DecidedAt     string `json:"decidedAt"`
	Note          string `json:"note"`
	Sensor        string `json:"sensor"`
	Severity      string `json:"severity"`
	Finding       string `json:"finding"`
	RationaleHash string `json:"rationaleHash"`
	DoneAt        string `json:"doneAt"`   // carried out or refused at execution
	DoneNote      string `json:"doneNote"` // which, and why
}

// Shell is the strip on every page: what is in the shell right now, and which
// ghost this site is showing.
type Shell struct {
	Cloud        string `json:"cloud"`
	Avatar       string `json:"avatar"`
	ShortName    string `json:"shortName"`
	MachineModel string `json:"machineModel"`
	ProbeError   string `json:"probeError"`
	Up           bool   `json:"up"`
	Loaded       string `json:"loaded"`
	Ctx          int    `json:"ctx"`
	Configured   string `json:"configured"`
	Mismatch     bool   `json:"mismatch"`
	Voice        string `json:"voice"`
	VoiceOK      bool   `json:"voiceOk"`
	Ladder       string `json:"ladder"`
	MaxTokens    int    `json:"maxTokens"`
	Reflection   bool   `json:"reflection"`
	LastRunModel string `json:"lastRunModel"`
	LastRunVoice string `json:"lastRunVoice"`
	Realm        string `json:"realm"`
	Canary       bool   `json:"canary"`
	// OtherURL is the other realm's site: the canary's from production,
	// production's from the canary. Each runs as its own scheduled task.
	OtherURL string `json:"otherUrl"`
}

// ---------------------------------------------------------------- pages

type Overview struct {
	Profile     string                `json:"profile"`
	Plan        []store.JobDecision   `json:"plan"`
	TodayCounts store.DailyCounts     `json:"todayCounts"`
	Activity    []store.ActivityCount `json:"activity"`
	Runs        int                   `json:"runs"`
	Readings    int                   `json:"readings"`
	FindingsN   int                   `json:"findingsTotal"`
	Letters     int                   `json:"letters"`
	LastRunAgoH float64               `json:"lastRunAgoH"` // -1: never
	Stale       bool                  `json:"stale"`
	EveryHours  int                   `json:"everyHours"`
	RecentRuns  []Run                 `json:"recentRuns"`
	Pending     []Proposal            `json:"pending"`
	Findings    []Finding             `json:"findings"`
	Failing     []SensorHealth        `json:"failing"`

	// Today (S37). Note is the ghost's newest note to the correspondent; Diary its
	// newest note to itself. An empty body is "none yet": the API has no nulls.
	Note     DayNote    `json:"note"`
	Did      []DidItem  `json:"did"`      // recent actions with their details and undo information
	NeedsYou []Proposal `json:"needsYou"` // pending proposals
	News     []Finding  `json:"news"`     // the newest run's findings, worst first
	Diary    DiaryEntry `json:"diary"`
	// CanaryURL is the canary's site, shown on production's overview.
	CanaryURL string `json:"canaryUrl"`
}

// DayNote is the reflection's note to the correspondent (S37).
type DayNote struct {
	Body      string `json:"body"`
	Model     string `json:"model"`
	Voice     string `json:"voice"`
	WrittenAt string `json:"writtenAt"`
	RunID     string `json:"runId"`
}

// DidItem is one thing the ghost did, on its own or on approval.
type DidItem struct {
	When string `json:"when"`
	What string `json:"what"`
	Undo string `json:"undo"` // a command that puts it back, or ""
	Link string `json:"link"` // the run it happened in
	// Outcome is the next wake-up's verdict (S42): worked, failed, unknown;
	// "pending" until checked; "" for what is not checked (tidy runs).
	Outcome  string `json:"outcome"`
	Evidence string `json:"evidence"`
}

type RunDetail struct {
	Run      Run             `json:"run"`
	Readings int             `json:"readings"`
	Failed   int             `json:"failed"`
	Wakings  []WakingSummary `json:"wakings"`
	Letters  []string        `json:"letters"`
	MapSvg   string          `json:"mapSvg"`
}

type WakingSummary struct {
	ID       int64  `json:"id"`
	Sensor   string `json:"sensor"`
	Attempts int    `json:"attempts"`
	Zombie   bool   `json:"zombie"`
}

type SeriesPoint struct {
	At    string  `json:"at"`
	Value float64 `json:"value"`
}

// SpaceScan is the latest "where the space went" scan of one volume (S17).
type SpaceScan struct {
	Mount  string `json:"mount"`
	At     string `json:"at"`
	Report string `json:"report"` // Go's text, shown as text
}

// SensorsPage is the sensors' health. The disk chart and the space scans it
// once carried moved to the files module (S39, S41).
type SensorsPage struct {
	Sensors []SensorHealth `json:"sensors"`
}

type WakingRow struct {
	ID         int64  `json:"id"`
	RunID      string `json:"runId"`
	Sensor     string `json:"sensor"`
	Started    string `json:"started"`
	Model      string `json:"model"`
	Configured string `json:"configured"`
	Voice      string `json:"voice"`
	PromptB    int    `json:"promptBytes"`
	Attempts   int    `json:"attempts"`
	Chain      string `json:"chain"`
	Retries    int    `json:"retries"`
	Duration   string `json:"duration"`
	Zombie     bool   `json:"zombie"` // given a task and no self (convo.go)
}

type WakingsPage struct {
	Wakings  []WakingRow    `json:"wakings"`
	Stats    map[string]int `json:"stats"` // refusal kind -> count, last 7 days
	RunCount int            `json:"runCount"`
	// Cache is what the prompt cache did in the last 7 days, by kind of
	// waking (S25).
	Cache []CacheRow `json:"cache"`
}

// CacheRow is one kind of waking's cache accounting. SavedS is an estimate:
// the cached tokens priced at this kind's own measured prefill rate; 0 when
// nothing was read fresh to measure the rate by.
type CacheRow struct {
	Kind     string  `json:"kind"`
	Attempts int     `json:"attempts"`
	Cached   int     `json:"cached"`
	Fresh    int     `json:"fresh"`
	SharePct int     `json:"sharePct"`
	SavedS   float64 `json:"savedS"`
}

func cacheRows(stats []store.CacheStat) []CacheRow {
	rows := []CacheRow{}
	for _, c := range stats {
		row := CacheRow{Kind: c.Kind, Attempts: c.Attempts, Cached: c.Cached, Fresh: c.Fresh}
		if total := c.Cached + c.Fresh; total > 0 {
			row.SharePct = c.Cached * 100 / total
		}
		if c.Fresh > 0 && c.FreshMs > 0 {
			row.SavedS = math.Round(float64(c.Cached)*c.FreshMs/float64(c.Fresh)/100) / 10
		}
		rows = append(rows, row)
	}
	return rows
}

type Utterance struct {
	Attempt   int     `json:"attempt"`
	Temp      float64 `json:"temp"`
	Accepted  bool    `json:"accepted"`
	Reason    string  `json:"reason"`
	Label     string  `json:"label"`
	PromptTok int     `json:"promptTok"`
	OutTok    int     `json:"outTok"`
	GenTokS   float64 `json:"genTokS"`
	// CacheTok and FreshTok (S22): prompt tokens the server served from its
	// cache, and read fresh. Both zero when the server did not say.
	CacheTok int    `json:"cacheTok"`
	FreshTok int    `json:"freshTok"`
	Raw      string `json:"raw"`
	RawHtml  string `json:"rawHtml"`
}

// PromptPart is one part of what a bot was told: the system prompt, its
// charter, its memory, the task, its tools. See convo.go.
type PromptPart struct {
	Kind  string `json:"kind"` // system | self | memory | record | task | tools
	Title string `json:"title"`
	Bytes int    `json:"bytes"`
	Text  string `json:"text"`
	Html  string `json:"html"`
	// Stable parts (the system prompt, the charter) are the same waking after
	// waking, so the page folds them.
	Stable bool `json:"stable"`
}

type WakingDetail struct {
	ID         int64        `json:"id"`
	RunID      string       `json:"runId"`
	Sensor     string       `json:"sensor"`
	Started    string       `json:"started"`
	Model      string       `json:"model"`
	Configured string       `json:"configured"`
	Voice      string       `json:"voice"`
	Attempts   int          `json:"attempts"`
	Prompt     string       `json:"prompt"` // the whole prompt, as sent
	PromptKB   float64      `json:"promptKb"`
	Parts      []PromptPart `json:"parts"` // the same prompt, split; adds back up to Prompt
	// Zombie: the bot was given a task and nothing of itself, no charter and
	// no memory, so its only identity was its weights.
	Zombie          bool        `json:"zombie"`
	Grammar         string      `json:"grammar"`
	Severity        string      `json:"severity"`
	Utterances      []Utterance `json:"utterances"`
	ReadingLetterID int64       `json:"readingLetterId"`
	Outcome         []string    `json:"outcome"` // what came of it, in Go's words
}

type Text struct {
	Missing bool   `json:"missing"`
	Path    string `json:"path"`
	Text    string `json:"text"`
	Html    string `json:"html"`
	Bytes   int    `json:"bytes"`
}

type DiaryEntry struct {
	At string `json:"at"` // "" when undated
	// Author is "ghost" (a model wrote it in reflection) or "go" (code wrote
	// it). Byline is the entry's own attribution, cut off the front of Body;
	// Html renders what is left, so the page can make the words prominent and
	// the attribution quiet.
	Author string `json:"author"`
	Byline string `json:"byline"`
	Body   string `json:"body"` // the whole entry, byline included, as written
	Html   string `json:"html"`
}

type DiaryPage struct {
	Path    string       `json:"path"`
	Entries []DiaryEntry `json:"entries"`
}

type MailLetter struct {
	File    string `json:"file"`
	Folder  string `json:"folder"`
	Subject string `json:"subject"`
	Date    string `json:"date"`
	Body    string `json:"body"`
	Html    string `json:"html"`
}

type MailPage struct {
	Dir     string       `json:"dir"`
	Letters []MailLetter `json:"letters"`
	// Replies are what was written to the ghost (S33), newest first.
	Replies []ReplyRow `json:"replies"`
}

// ReplyRow is one message to the ghost. A refused one keeps only who sent it,
// its subject and why.
type ReplyRow struct {
	Received string `json:"received"`
	From     string `json:"from"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	Accepted bool   `json:"accepted"`
	Why      string `json:"why"`
}

type MemoryItem struct {
	RunID string `json:"runId"`
	When  string `json:"when"`
	Kind  string `json:"kind"`
	What  string `json:"what"`
	Who   string `json:"who"`
}

type PinRequest struct {
	Body string `json:"body"`
}

type MemoryPage struct {
	Requests []store.MemoryRequest  `json:"requests"`
	Messages []store.ContextMessage `json:"messages"`
	Person   string                 `json:"person"`
	Memories []MemoryItem           `json:"memories"`
	Counts   map[string]int         `json:"counts"`
	Notes    []NoteItem             `json:"notes"`   // notes to self, open first (S19)
	Born     string                 `json:"born"`    // when this ghost moved in, empty for the first
	Moments  []life.Moment          `json:"moments"` // newest first
	Waiting  string                 `json:"waiting"` // what it is looking forward to, or ""
}

// NoteItem is a note the ghost left itself.
type NoteItem struct {
	Job       string `json:"job"`
	ID        int64  `json:"id"`
	WrittenAt string `json:"writtenAt"`
	WrittenBy string `json:"writtenBy"`
	WakingID  int64  `json:"wakingId"`
	Body      string `json:"body"`
	Shown     int    `json:"shown"`
	PutAwayAt string `json:"putAwayAt"` // "" while open
	Why       string `json:"why"`
}

type TaskState struct {
	Name       string `json:"name"`
	Registered bool   `json:"registered"`
	Status     string `json:"status"`
	LastRun    string `json:"lastRun"`
	LastResult string `json:"lastResult"`
	NextRun    string `json:"nextRun"`
	Verdict    string `json:"verdict"`
}

type FileSize struct {
	Name   string  `json:"name"`
	Exists bool    `json:"exists"`
	MB     float64 `json:"mb"`
}

type TasksPage struct {
	Read            bool        `json:"read"` // false until the first harness reading
	ReadOK          bool        `json:"readOk"`
	ReadErr         string      `json:"readErr"`
	TakenAt         string      `json:"takenAt"`
	Critical        []string    `json:"critical"`
	Warning         []string    `json:"warning"`
	Tasks           []TaskState `json:"tasks"`
	Logs            []FileSize  `json:"logs"`
	DBMB            float64     `json:"dbMb"`
	WALMB           float64     `json:"walMb"`
	DBCheck         string      `json:"dbCheck"`
	EveryH          int         `json:"everyHours"`
	LastSchedAgoH   float64     `json:"lastScheduledAgoH"` // -1: never
	LastSchedStatus string      `json:"lastScheduledStatus"`
	URL             string      `json:"url"`
	TLS             bool        `json:"tls"`
	CertNames       string      `json:"certNames"`
	CertDays        int         `json:"certDays"`
	SameUser        bool        `json:"sameUser"`
	PostOffice      string      `json:"postOffice"` // S46
}

type Suggestion struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Ref         string `json:"ref"`
	Text        string `json:"text"`
	Model       string `json:"model"`
	SuggestedAt string `json:"suggestedAt"`
	Declined    bool   `json:"declined"`
}
type DeclineRequest struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

func (s *Server) v1Suggestions(r *http.Request) (any, error) {
	items, err := s.Store.Suggestions(r.Context())
	if err != nil {
		return nil, err
	}
	out := make([]Suggestion, 0, len(items))
	for _, i := range items {
		out = append(out, Suggestion{ID: i.ID, Kind: i.Kind, Ref: i.Ref, Text: i.Text, Model: i.Model, SuggestedAt: i.SuggestedAt, Declined: i.Declined})
	}
	return out, nil
}

// WriteResult is what a JSON write returns.
type WriteResult struct {
	OK bool `json:"ok"`
}

// APITypes lists every response type, for the TypeScript generator.
func APITypes() []any {
	return []any{Shell{}, Overview{}, Run{}, RunDetail{}, Finding{}, Proposal{}, SensorsPage{},
		WakingsPage{}, WakingDetail{}, Text{}, DiaryPage{}, MailPage{}, MemoryPage{}, TasksPage{},
		GardenPage{}, GardenRequest{}, CaretakerPage{}, CasesPage{}, CaretakerRequest{}, CaretakerMemoryRequest{}, HivePage{}, HostedPage{}, ChangesPage{}, vault.Status{}, BackupRequest{}, chat.Picker{}, SwitchRequest{}, HarnessModel{}, HarnessStorage{}, DrivesPage{}, RecordedPage{}, ChatIndex{}, ChatDetail{}, ChatRequest{}, ChatRead{}, ChatNotice{}, BooksPage{}, DownloadsPage{}, DesktopPage{}, DockerPage{}, SensorDetail{}, HistorySeries{},
		Suggestion{}, DeclineRequest{}, PinRequest{}, WriteResult{}, DecideRequest{}, UndecideRequest{}, LabelRequest{}, features.Flag{}, CloudRequest{}, CloudView{}, FeatureRequest{}, ServiceWorkflow{}, RunbookRequest{}}
}

// ---------------------------------------------------------------- mapping

func toRun(r store.RunRow) Run {
	return Run{RunID: r.RunID, Trigger: r.Trigger, Outcome: r.Outcome, Note: r.Note,
		StartedAt: r.StartedAt, EndedAt: r.EndedAt, Readings: r.Readings, Findings: r.Findings,
		Letters: r.Letters, Voids: r.Voids, Model: r.Model, Voice: r.Voice}
}

func toRuns(rs []store.RunRow) []Run {
	out := make([]Run, 0, len(rs))
	for _, r := range rs {
		out = append(out, toRun(r))
	}
	return out
}

func toFindings(fs []store.FindingRow) []Finding {
	out := make([]Finding, 0, len(fs))
	for _, f := range fs {
		out = append(out, Finding{ID: f.ID, RunID: f.RunID, Trigger: f.Trigger, Sensor: f.Sensor,
			Severity: f.Severity, Body: f.Body, Because: f.Because, Stance: f.Stance, Response: f.Response,
			Rule: f.Rule, Model: f.Model, Temp: f.Temp, Attempt: f.Attempt, Voice: f.Voice, WakingID: f.WakingID,
			Voided: f.Voided, CreatedAt: f.CreatedAt, Label: f.Label})
	}
	return out
}

func toSensors(ss []store.SensorRow) []SensorHealth {
	out := make([]SensorHealth, 0, len(ss))
	for _, s := range ss {
		out = append(out, SensorHealth{Sensor: s.Sensor, Readings: s.Readings, Failures: s.Failures,
			LastSeen: s.LastSeen, LastOK: s.LastOK})
	}
	return out
}

func toProposals(ps []store.Proposal) []Proposal {
	out := make([]Proposal, 0, len(ps))
	for _, p := range ps {
		out = append(out, Proposal{ID: p.ID, RunID: p.RunID, FindingID: p.FindingID, Kind: p.Kind,
			Action: p.Action, Params: p.Params, Rationale: p.Rationale, CreatedAt: p.CreatedAt,
			ExpiresAt: p.ExpiresAt, Decision: p.Decision, DecidedAt: p.DecidedAt, Note: p.Note,
			Sensor: p.Sensor, Severity: p.Severity, Finding: p.FindingTxt,
			RationaleHash: store.RationaleHash(p.Action, p.Params, p.Rationale),
			DoneAt:        p.DoneAt, DoneNote: p.DoneNote})
	}
	return out
}

func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ---------------------------------------------------------------- handlers

func (s *Server) v1Shell(r *http.Request) (any, error) {
	v := s.shellResponse(s.shell(r.Context()))
	if s.cloudAvailable() && s.Store != nil {
		policy, err := advisor.Policy(r.Context(), s.Cfg, s.Store)
		if err != nil {
			return nil, err
		}
		if policy.Mode == "cloud" {
			v.Cloud = advisor.Model(policy.Model)
		}
	}
	return v, nil
}

func (s *Server) shellResponse(v ShellView) Shell {
	return Shell{Avatar: s.Cfg.Avatar(), ShortName: s.Cfg.ShortName(), MachineModel: s.Cfg.HardwareName(), ProbeError: v.Err, Up: v.Up, Loaded: v.Loaded, Ctx: v.Ctx, Configured: v.Configured, Mismatch: v.Mismatch,
		Voice: v.Voice, VoiceOK: v.VoiceOK, Ladder: v.Ladder, MaxTokens: v.MaxTokens,
		Reflection: v.Reflection, LastRunModel: v.LastRunModel, LastRunVoice: v.LastRunVoice,
		Realm: s.Cfg.Realm, Canary: s.Cfg.IsCanary(), OtherURL: s.Serve.OtherURL}
}

func (s *Server) v1Overview(r *http.Request) (any, error) {
	ctx := r.Context()
	st, err := s.Store.Stats(ctx)
	if err != nil {
		return nil, err
	}
	o := Overview{Runs: st.Runs, Readings: st.Readings, FindingsN: st.Findings, Letters: st.Letters,
		TodayCounts: st.Today, LastRunAgoH: -1, EveryHours: s.Cfg.Schedule.EveryHours}
	if st.HaveLastRun {
		o.LastRunAgoH = time.Since(st.LastRunAt).Hours()
	}
	o.Profile = s.Cfg.Profile()
	o.Plan, err = s.Store.LatestPlan(ctx)
	if err != nil {
		return nil, err
	}
	if o.Plan == nil {
		o.Plan = []store.JobDecision{}
	}
	o.Stale = (!s.Cfg.IsCanary() || s.observationOnly) && s.Store.ScheduleLate(ctx, time.Now(), s.Cfg.Schedule.EveryHours)
	runs, err := s.Store.Runs(ctx, 8, "")
	if err != nil {
		return nil, err
	}
	o.RecentRuns = toRuns(runs)
	ps, err := s.Store.Proposals(ctx, true, 20)
	if err != nil {
		return nil, err
	}
	o.Pending = toProposals(ps)
	fs, err := s.Store.Findings(ctx, 10, "", "")
	if err != nil {
		return nil, err
	}
	o.Findings = toFindings(fs)
	ss, err := s.Store.Sensors(ctx)
	if err != nil {
		return nil, err
	}
	o.Failing = []SensorHealth{}
	for _, h := range toSensors(ss) {
		if !h.LastOK {
			o.Failing = append(o.Failing, h)
		}
	}
	if err := s.today(r, &o, runs); err != nil {
		return nil, err
	}
	return o, nil
}

// didWindow is how far back "Done by the ghost" looks.
const didWindow = 24 * time.Hour

// today fills the overview's S37 sections.
func (s *Server) today(r *http.Request, o *Overview, runs []store.RunRow) error {
	ctx := r.Context()
	if !s.Cfg.IsCanary() {
		o.CanaryURL = s.Serve.OtherURL
	}
	ns, err := s.Store.DayNotes(ctx, 1)
	if err != nil {
		return err
	}
	if len(ns) > 0 {
		n := ns[0]
		o.Note = DayNote{Body: n.Body, Model: n.Model, Voice: n.Voice, WrittenAt: n.WrittenAt, RunID: n.RunID}
	}
	o.NeedsYou = o.Pending
	now := time.Now()
	since := now.Add(-didWindow)
	o.Activity, err = s.Store.JobActivity(ctx, since, now)
	if err != nil {
		return err
	}
	did, err := s.did(r, since)
	if err != nil {
		return err
	}
	o.Did = did
	o.News = []Finding{}
	if len(runs) > 0 {
		fs, err := s.Store.Findings(ctx, 500, "", "")
		if err != nil {
			return err
		}
		for _, f := range toFindings(fs) {
			if f.RunID == runs[0].RunID {
				o.News = append(o.News, f)
			}
		}
		sort.SliceStable(o.News, func(i, j int) bool { return sevRank(o.News[i].Severity) > sevRank(o.News[j].Severity) })
	}
	if es, err := (diary.Diary{Path: s.Cfg.DiaryPath()}).Read(); err == nil && len(es) > 0 {
		e := es[0] // Diary.Read returns newest first.
		author, byline, words := splitByline(e.Body)
		o.Diary = DiaryEntry{At: stamp(e.At), Author: author, Byline: byline, Body: e.Body, Html: string(md.Render(words))}
	}
	return nil
}

// did lists what the ghost carried out since a time, newest first: approved
// or autonomous actions that did something, and Downloads tidy runs.
func (s *Server) did(r *http.Request, since time.Time) ([]DidItem, error) {
	ctx := r.Context()
	out := []DidItem{}
	ps, err := s.Store.Proposals(ctx, false, 500)
	if err != nil {
		return nil, err
	}
	checks, err := s.Store.ActionChecks(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		at, err := time.Parse(time.RFC3339, p.DoneAt)
		if err != nil || at.Before(since) || !acted(p.DoneNote) {
			continue
		}
		what := p.DoneNote
		if spec, ok := runbook.Spec(p.Action); ok && spec.Summary != "" {
			what = spec.Summary + ": " + p.DoneNote
		}
		d := DidItem{When: p.DoneAt, What: what, Link: "/work/runs/" + p.RunID}
		d.Outcome, d.Evidence = actionOutcome(p, checks)
		out = append(out, d)
	}
	ms, err := s.Store.MovesByRun(ctx, since.UTC().Format(time.RFC3339), 50)
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		d := DidItem{When: m.Last, What: fmt.Sprintf("moved %d file(s) in %s", m.Moved, m.Area), Link: "/work/runs/" + m.RunID}
		if m.Undone > 0 {
			d.What += fmt.Sprintf(" (%d put back since)", m.Undone)
		}
		if m.Undone < m.Moved {
			d.Undo = undoCommand(m.RunID, s.Cfg.IsCanary(), m.Area)
		}
		out = append(out, d)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].When > out[j].When })
	return out, nil
}

// checkedActions are the actions the next wake-up gives a verdict on (S42,
// ghost/outcome.go).
var checkedActions = map[string]bool{
	"restart_calibre_web":    true,
	"restart_docker_desktop": true, "start_docker": true, "restart_immich": true, "docker_prune_build_cache": true,
}

// actionOutcome is an action's verdict and evidence, "pending" while the next
// wake-up has yet to check it, "" when it is not checked or was not done.
func actionOutcome(p store.Proposal, checks map[int64]store.ActionCheck) (string, string) {
	if c, ok := checks[p.ID]; ok {
		return c.Verdict, c.Evidence
	}
	if checkedActions[p.Action] && p.DoneAt != "" && acted(p.DoneNote) {
		return "pending", ""
	}
	return "", ""
}

// acted reports whether a done note says the action was carried out, not
// refused or found unneeded.
func acted(note string) bool {
	n := strings.TrimSpace(note)
	return n != "" && !strings.HasPrefix(n, "refused") && !strings.HasPrefix(n, "not needed")
}

// undoCommand is the command that puts a tidy run back, in this site's realm.
func undoCommand(run string, canary bool, area string) string {
	run += " --area " + area
	if canary {
		return "ghost tidy undo --run " + run
	}
	return "ghost tidy undo --run " + run + " --prod"
}

func sevRank(s string) int {
	switch s {
	case "critical":
		return 3
	case "warning":
		return 2
	case "info":
		return 1
	}
	return 0
}

func (s *Server) v1Runs(r *http.Request) (any, error) {
	rs, err := s.Store.Runs(r.Context(), qint(r, "limit", 100), r.URL.Query().Get("trigger"))
	return toRuns(rs), err
}

func (s *Server) v1Run(r *http.Request) (any, error) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/runs/")
	m, ok, err := s.Store.RunMapFor(r.Context(), id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound{fmt.Sprintf("no run %q among the 500 most recent", id)}
	}
	zombies := map[int64]bool{}
	for _, w := range m.Wakings {
		full, _, err := s.Store.Waking(r.Context(), w.ID)
		if err != nil {
			return nil, err
		}
		zombies[w.ID] = zombie(promptParts(full.Prompt))
	}
	d := RunDetail{Run: toRun(m.Run), Readings: m.Readings, Failed: m.Failed,
		Wakings: []WakingSummary{}, Letters: m.Letters, MapSvg: string(runMap(m, zombies))}
	if d.Letters == nil {
		d.Letters = []string{}
	}
	for _, w := range m.Wakings {
		d.Wakings = append(d.Wakings, WakingSummary{ID: w.ID, Sensor: w.Sensor, Attempts: len(w.Attempts),
			Zombie: zombies[w.ID]})
	}
	return d, nil
}

func (s *Server) v1Findings(r *http.Request) (any, error) {
	q := r.URL.Query()
	fs, err := s.Store.Findings(r.Context(), qint(r, "limit", 100), q.Get("sensor"), q.Get("severity"))
	return toFindings(fs), err
}

func (s *Server) v1Approvals(r *http.Request) (any, error) {
	all := r.URL.Query().Get("state") == "all"
	ps, err := s.Store.Proposals(r.Context(), !all, 200)
	return toProposals(ps), err
}

func (s *Server) v1Sensors(r *http.Request) (any, error) {
	ss, err := s.Store.Sensors(r.Context())
	if err != nil {
		return nil, err
	}
	return SensorsPage{Sensors: toSensors(ss)}, nil
}

// spaceScans are the newest disk_usage scans, if any.
func (s *Server) spaceScans(ctx context.Context) ([]SpaceScan, error) {
	out := []SpaceScan{}
	raw, err := s.Store.LatestSpaceScans(ctx)
	if err != nil {
		return nil, err
	}
	var du sensor.DiskUsagePayload
	if err := json.Unmarshal(raw, &du); err != nil {
		return nil, err
	}
	for _, sc := range du.Scans {
		out = append(out, SpaceScan{Mount: sc.Mount, At: stamp(sc.Result.At), Report: sc.Report})
	}
	return out, nil
}

func (s *Server) v1Wakings(r *http.Request) (any, error) {
	ws, err := s.Store.Wakings(r.Context(), 200)
	if err != nil {
		return nil, err
	}
	p := WakingsPage{Wakings: make([]WakingRow, 0, len(ws)), RunCount: s.runCount(r)}
	for _, w := range ws {
		row := wakingRow(w)
		if _, us, err := s.Store.Waking(r.Context(), w.ID); err == nil {
			parts := make([]string, 0, len(us))
			for _, u := range us {
				if u.Accepted {
					parts = append(parts, "accepted")
				} else {
					parts = append(parts, u.Reason)
				}
			}
			row.Chain = strings.Join(parts, " → ")
		}
		p.Wakings = append(p.Wakings, row)
	}
	p.Stats, err = s.Store.RetryStats(r.Context(), time.Now().AddDate(0, 0, -7))
	if p.Stats == nil {
		p.Stats = map[string]int{}
	}
	if err != nil {
		return p, err
	}
	cs, err := s.Store.CacheStats(r.Context(), time.Now().AddDate(0, 0, -7))
	p.Cache = cacheRows(cs)
	return p, err
}

func (s *Server) v1Waking(r *http.Request) (any, error) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/v1/wakings/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errNotFound{fmt.Sprintf("not a waking id: %q", idStr)}
	}
	w, us, err := s.Store.Waking(r.Context(), id)
	if err != nil {
		return nil, err
	}
	sev, _, err := s.Store.FindingForWaking(r.Context(), w.ID)
	if err != nil {
		return nil, err
	}
	d := WakingDetail{ID: w.ID, RunID: w.RunID, Sensor: w.Sensor, Started: stamp(w.Started),
		Model: w.Model, Configured: w.Configured, Voice: w.Voice, Attempts: w.Attempts,
		Prompt: w.Prompt, PromptKB: float64(len(w.Prompt)) / 1024, Parts: promptParts(w.Prompt),
		Grammar: w.Grammar, Severity: sev, Utterances: make([]Utterance, 0, len(us))}
	d.Zombie = zombie(d.Parts)
	accepted := false
	for _, u := range us {
		accepted = accepted || u.Accepted
		label := "rejected: " + u.Reason
		if why := books.ChoiceError(u.Reason).Error(); why != "" {
			label = "rejected: " + why
		}
		switch {
		case u.Accepted:
			label = "accepted"
		case u.Reason == "void":
			label = "void (no content returned; this is a missing measurement, not a wrong answer)"
		}
		d.Utterances = append(d.Utterances, Utterance{Attempt: u.Attempt, Temp: u.Temp, Accepted: u.Accepted,
			Reason: u.Reason, Label: label, PromptTok: u.PromptTok, OutTok: u.OutTok, GenTokS: u.GenTokS,
			CacheTok: u.CacheTok, FreshTok: u.FreshTok,
			Raw: u.Raw, RawHtml: string(md.Pretty(u.Raw))})
	}
	if w.Sensor == "bookshelf" {
		d.Outcome, d.ReadingLetterID, err = s.bookshelfOutcome(r.Context(), w, us)
		if err != nil {
			return nil, err
		}
	} else if sev == "" && w.Sensor != "reflection" && w.Sensor != "reckoning" {
		d.Outcome = workerOutcome(w, us)
	} else {
		d.Outcome = outcomeOf(w.Sensor, accepted, sev).lines
	}
	return d, nil
}

func (s *Server) v1Self(r *http.Request) (any, error) {
	raw, err := os.ReadFile(s.Cfg.BuddhaPath())
	missing := os.IsNotExist(err)
	if err != nil && !missing {
		return nil, err
	}
	text := s.Cfg.RenderCharter(string(raw))
	return Text{Missing: missing, Path: s.Cfg.BuddhaPath(), Text: text,
		Html: string(md.Render(text)), Bytes: len(raw)}, nil
}

func (s *Server) v1Diary(r *http.Request) (any, error) {
	es, err := diary.Diary{Path: s.Cfg.DiaryPath()}.Read()
	if err != nil {
		return nil, err
	}
	p := DiaryPage{Path: s.Cfg.DiaryPath(), Entries: make([]DiaryEntry, 0, len(es))}
	for _, e := range es {
		author, byline, words := splitByline(e.Body)
		p.Entries = append(p.Entries, DiaryEntry{At: stamp(e.At), Author: author, Byline: byline,
			Body: e.Body, Html: string(md.Render(words))})
	}
	return p, nil
}

func (s *Server) v1Mail(r *http.Request) (any, error) {
	ls := s.readMail()
	p := MailPage{Dir: s.Cfg.MaildirPath(), Letters: make([]MailLetter, 0, len(ls)), Replies: []ReplyRow{}}
	rs, err := s.Store.Replies(r.Context(), 50)
	if err != nil {
		return nil, err
	}
	for _, x := range rs {
		p.Replies = append(p.Replies, ReplyRow{Received: x.ReceivedAt, From: x.From, Subject: x.Subject,
			Body: x.Body, Accepted: x.Accepted, Why: x.Why})
	}
	for _, l := range ls {
		p.Letters = append(p.Letters, MailLetter{File: l.File, Folder: l.Folder, Subject: l.Subject,
			Date: stamp(l.Date), Body: l.Body, Html: string(md.Render(l.Body))})
	}
	return p, nil
}

// v1Memory shows the current messages, memories, and their sources.
func (s *Server) v1Memory(r *http.Request) (any, error) {
	ms, err := s.Store.Memories(r.Context(), 300)
	if err != nil {
		return nil, err
	}
	p := MemoryPage{Memories: make([]MemoryItem, 0, len(ms)), Counts: map[string]int{}, Notes: []NoteItem{}}
	p.Requests, err = s.Store.MemoryRequests(r.Context())
	if err != nil {
		return nil, err
	}
	p.Person = s.Cfg.Correspondent()
	p.Messages, err = s.Store.ActiveMessages(r.Context(), time.Now(), p.Person, "")
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		who := m.Who
		switch who {
		case "operator":
			who = p.Person
		case "inferred":
			who = "Go · inferred from proposal response"
		case "go":
			who = "Go · automatic recovery"
		case "ghost":
			who = "Ghost"
		}
		p.Memories = append(p.Memories, MemoryItem{RunID: m.RunID, When: stamp(m.When), Kind: m.Kind, What: m.What, Who: who})
		p.Counts[m.Kind]++
	}
	born, err := s.Store.Born(r.Context())
	if err != nil {
		return nil, err
	}
	p.Born = stamp(born)
	past, fresh, err := s.Store.Moments(r.Context())
	if err != nil {
		return nil, err
	}
	p.Moments = append(past, fresh...)
	if h, open := life.Waiting(p.Moments, time.Now().Format(time.DateOnly)); open {
		p.Waiting = h.Text
	}
	if p.Moments == nil {
		p.Moments = []life.Moment{}
	}
	slices.SortStableFunc(p.Moments, func(a, b life.Moment) int { return int(b.ID - a.ID) })
	p.Moments = p.Moments[:min(len(p.Moments), 60)]
	ns, err := s.Store.NotesToSelf(r.Context(), true, 200)
	if err != nil {
		return nil, err
	}
	var put []NoteItem
	for i := len(ns) - 1; i >= 0; i-- {
		n := ns[i]
		it := NoteItem{Job: n.Job, ID: n.ID, WrittenAt: n.WrittenAt, WrittenBy: n.WrittenBy, WakingID: n.WakingID,
			Body: n.Body, Shown: n.ReadCount, PutAwayAt: n.DeletedAt, Why: n.DeletedWhy}
		if it.PutAwayAt == "" {
			p.Notes = append(p.Notes, it)
		} else {
			put = append(put, it)
		}
	}
	p.Notes = append(p.Notes, put...)
	return p, nil
}

func (s *Server) v1Tasks(r *http.Request) (any, error) {
	s.harness.mu.Lock()
	rd := s.harness.r
	s.harness.mu.Unlock()
	t := TasksPage{Read: rd.Sensor != "", ReadOK: rd.OK, ReadErr: rd.Err, TakenAt: stamp(rd.TakenAt),
		Critical: []string{}, Warning: []string{}, Tasks: []TaskState{}, Logs: []FileSize{},
		LastSchedAgoH: -1, URL: s.Serve.URL, TLS: s.Serve.TLS, CertNames: s.Serve.CertNames,
		SameUser: s.Serve.SameUser, PostOffice: s.Serve.PostOffice}
	if !s.Serve.CertExpiry.IsZero() {
		t.CertDays = int(time.Until(s.Serve.CertExpiry).Hours() / 24)
	}
	if p, ok := rd.Payload.(sensor.HarnessPayload); ok {
		crit, warn := p.Problems()
		t.Critical = append(t.Critical, crit...)
		t.Warning = append(t.Warning, warn...)
		for _, x := range p.Tasks {
			t.Tasks = append(t.Tasks, TaskState{Name: x.Name, Registered: x.Registered, Status: x.Status,
				LastRun: x.LastRun, LastResult: x.LastResult, NextRun: x.NextRun, Verdict: x.Verdict})
		}
		for _, l := range p.Logs {
			t.Logs = append(t.Logs, FileSize{Name: l.Name, Exists: l.Exists, MB: l.MB})
		}
		t.DBMB, t.WALMB, t.DBCheck, t.EveryH = p.DBMB, p.WALMB, p.DBCheck, p.EveryHours
		t.LastSchedAgoH, t.LastSchedStatus = p.LastScheduledAgeH, p.LastScheduledStatus
	}
	return t, nil
}

// errNotFound makes jsonGet answer 404 rather than 500.
type errNotFound struct{ msg string }

func (e errNotFound) Error() string { return e.msg }

// readMail lists the newest 100 letters in the Maildir, flat and newest first.
// Capped: this is a reading page, not an archive; Thunderbird has the spool.
func (s *Server) readMail() []Letter {
	var out []Letter
	for _, folder := range []string{"new", "cur"} {
		dir := s.Cfg.MaildirPath() + string(os.PathSeparator) + folder
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			raw, err := os.ReadFile(dir + string(os.PathSeparator) + e.Name())
			if err != nil {
				continue
			}
			l := Letter{File: e.Name(), Folder: folder}
			if fi, err := e.Info(); err == nil {
				l.Date = fi.ModTime()
			}
			l.Subject, l.Body = splitMessage(string(raw))
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	if len(out) > 100 {
		out = out[:100]
	}
	return out
}

// ---------------------------------------------------------------- writes

// The three writes, as JSON. jsonToForm copies them into r.Form, which is
// what the handlers read: a leftover of the form-posting pages, harmless.
type DecideRequest struct {
	ID            int64  `json:"id"`
	Decision      string `json:"decision"` // approved | rejected | deferred
	Note          string `json:"note"`
	RationaleHash string `json:"rationale_hash"`
}

type UndecideRequest struct {
	ID int64 `json:"id"`
}

type LabelRequest struct {
	ID       int64  `json:"id"`
	Mattered string `json:"mattered"` // yes | no
	Note     string `json:"note"`
}

// WriteHeader must accompany every JSON write. A cross-site <form> cannot set
// a custom header, and a cross-site fetch() that sets one needs a CORS
// preflight this server never grants. Belt to crossSite()'s braces.
const WriteHeader = "X-Ghost-Write"

func isJSON(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

// jsonToForm decodes a JSON write into r.Form, strictly: unknown fields and
// trailing data are refused, and only the request type's fields are copied.
func jsonToForm(r *http.Request, proto any) error {
	if r.Header.Get(WriteHeader) != "1" {
		return fmt.Errorf("JSON writes need the %s: 1 header", WriteHeader)
	}
	v := reflect.New(reflect.TypeOf(proto))
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v.Interface()); err != nil {
		return fmt.Errorf("bad JSON: %w", err)
	}
	if dec.More() {
		return fmt.Errorf("bad JSON: trailing data")
	}
	form := url.Values{}
	e := v.Elem()
	for i := 0; i < e.NumField(); i++ {
		tag := strings.Split(e.Type().Field(i).Tag.Get("json"), ",")[0]
		if f := e.Field(i); !f.IsZero() {
			form.Set(tag, fmt.Sprint(f.Interface()))
		}
	}
	r.Form, r.PostForm = form, form
	return nil
}

// splitByline separates a diary entry's attribution from its words.
//
// The bylines are the ones internal/ghost writes: "Ghost (model, t=0.00):"
// for reflection, "Go record:" for code. "Ghost:" predates bylines, and an
// entry starting "Woke, read" is a Go record written before they existed.
// Anything else is shown whole and attributed to Go: crediting the ghost with
// words it may not have written is the worse mistake.
func splitByline(body string) (author, byline, words string) {
	switch {
	case strings.HasPrefix(body, "Ghost ("):
		if i := strings.Index(body, "):"); i > 0 {
			return "ghost", body[:i+1], strings.TrimSpace(body[i+2:])
		}
	case strings.HasPrefix(body, "Ghost:"):
		return "ghost", "Ghost", strings.TrimSpace(body[len("Ghost:"):])
	case strings.HasPrefix(body, "Go record:"):
		return "go", "Go record", strings.TrimSpace(body[len("Go record:"):])
	case strings.HasPrefix(body, "Woke, read "):
		return "go", "Go record", body
	}
	return "go", "", body
}
