package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestCharterRendersConfiguredNameInBothViews(t *testing.T) {
	c := config.Default()
	c.StateDir = t.TempDir()
	c.DisplayName = "Alex"
	if err := os.WriteFile(c.BuddhaPath(), []byte("{{DISPLAY_NAME}} uses this laptop."), 0600); err != nil {
		t.Fatal(err)
	}
	s := Server{Cfg: c}
	result, err := s.v1Self(httptest.NewRequest("GET", "/api/v1/self", nil))
	if err != nil {
		t.Fatal(err)
	}
	page := result.(Text)
	if page.Text != "Alex uses this laptop." || !strings.Contains(page.Html, page.Text) {
		t.Fatal(page)
	}
}

// v1Routes is every typed read endpoint and the type it promises. The test
// decodes each answer STRICTLY into that type, so a field Go sends that the
// type doesn't declare (and so TypeScript doesn't know about) fails here.
func v1Routes(run string, waking int64) map[string]any {
	return map[string]any{
		"/api/v1/suggestions":             []Suggestion{},
		"/api/v1/shell":                   Shell{},
		"/api/v1/overview":                Overview{},
		"/api/v1/runs":                    []Run{},
		"/api/v1/runs/" + run:             RunDetail{},
		"/api/v1/findings":                []Finding{},
		"/api/v1/approvals":               []Proposal{},
		"/api/v1/sensors":                 SensorsPage{},
		"/api/v1/wakings":                 WakingsPage{},
		"/api/v1/wakings/" + itoa(waking): WakingDetail{},
		"/api/v1/self":                    Text{},
		"/api/v1/diary":                   DiaryPage{},
		"/api/v1/mail":                    MailPage{},
		"/api/v1/memory":                  MemoryPage{},
		"/api/v1/tasks":                   TasksPage{},
		"/api/v1/harness/model":           HarnessModel{},
		"/api/v1/harness/storage":         HarnessStorage{},
		"/api/v1/harness/hosted":          HostedPage{},
		"/api/v1/hive":                    HivePage{},
		"/api/v1/ghost/caretaker":         CaretakerPage{},
		"/api/v1/cases":                   CasesPage{},
		"/api/v1/files/desktop":           DesktopPage{},
		"/api/v1/files/drives":            DrivesPage{},
		"/api/v1/files/downloads":         DownloadsPage{},
		"/api/v1/books":                   BooksPage{},
		"/api/v1/docker":                  DockerPage{},
		"/api/v1/sensors/disk":            SensorDetail{},
		"/api/v1/sensors/disk/series":     []HistorySeries{},
	}
}

func TestEveryV1EndpointAnswersItsType(t *testing.T) {
	s, st := newTestServer(t)
	run, waking := seedConversation(t, st)
	for path, proto := range v1Routes(run, waking) {
		w := get(t, s, path, context.Background())
		if w.Code != 200 {
			t.Errorf("%s: %d %s", path, w.Code, w.Body.String())
			continue
		}
		if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s: content type %q", path, ct)
		}
		body := w.Body.String() // before decoding: the decoder drains the buffer
		dec := json.NewDecoder(strings.NewReader(body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(reflect.New(reflect.TypeOf(proto)).Interface()); err != nil {
			t.Errorf("%s: does not decode as %T: %v", path, proto, err)
		}
		// Lists must arrive as [] and never null: the UI iterates them.
		if strings.Contains(body, ": null") {
			t.Errorf("%s: has a null where a list or value belongs:\n%s", path, body)
		}
	}
}

func TestV1UnknownIsNotFound(t *testing.T) {
	s, _ := newTestServer(t)
	for _, p := range []string{"/api/v1/runs/nope", "/api/v1/wakings/x", "/api/v1/wakings/999999"} {
		if w := get(t, s, p, context.Background()); w.Code == 200 {
			t.Errorf("%s answered 200", p)
		}
	}
	if w := get(t, s, "/api/v1/runs/nope", context.Background()); w.Code != http.StatusNotFound {
		t.Errorf("unknown run: %d, want 404", w.Code)
	}
}

// Every read endpoint refuses POST.
func TestV1IsReadOnly(t *testing.T) {
	s, st := newTestServer(t)
	run, waking := seedConversation(t, st)
	for path := range v1Routes(run, waking) {
		req := httptest.NewRequest("POST", path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(WriteHeader, "1")
		req.RemoteAddr = "127.0.0.1:1"
		w := httptest.NewRecorder()
		s.secure(s.mux).ServeHTTP(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: %d, want 405", path, w.Code)
		}
	}
}

// Model text in the Markdown fields arrives escaped.
func TestV1WakingEscapesModelText(t *testing.T) {
	s, st := newTestServer(t)
	_, waking := seedConversation(t, st)
	w := get(t, s, "/api/v1/wakings/"+itoa(waking), context.Background())
	var d WakingDetail
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	for _, u := range d.Utterances {
		if strings.Contains(u.RawHtml, "<script") {
			t.Errorf("unescaped script in rawHtml: %s", u.RawHtml)
		}
	}
	if len(d.Utterances) != 2 || d.Utterances[1].Raw == "" {
		t.Errorf("utterances: %+v", d.Utterances)
	}
}

func postJSON(s *Server, path string, body any, header bool) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if header {
		req.Header.Set(WriteHeader, "1")
	}
	req.RemoteAddr = "127.0.0.1:1"
	w := httptest.NewRecorder()
	s.secure(s.mux).ServeHTTP(w, req)
	return w
}

func TestJSONWrites(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	if err := st.StartRun(ctx, "r1", "manual"); err != nil {
		t.Fatal(err)
	}
	id, err := st.InsertProposal(ctx, store.Proposal{RunID: "r1", Kind: "ghost_action",
		Action: "empty_recycle_bin", Params: "{}", Rationale: "the bin holds 3.1 GB"})
	if err != nil {
		t.Fatal(err)
	}
	good := DecideRequest{ID: id, Decision: "approved",
		RationaleHash: store.RationaleHash("empty_recycle_bin", "{}", "the bin holds 3.1 GB")}

	if w := postJSON(s, "/api/decide", good, false); w.Code != http.StatusBadRequest {
		t.Errorf("without %s: %d, want 400", WriteHeader, w.Code)
	}
	if w := postJSON(s, "/api/decide", map[string]any{"id": id, "decision": "approved", "sneaky": 1}, true); w.Code != http.StatusBadRequest {
		t.Errorf("unknown field: %d, want 400", w.Code)
	}
	stale := good
	stale.RationaleHash = "deadbeef"
	if w := postJSON(s, "/api/decide", stale, true); w.Code != http.StatusConflict {
		t.Errorf("stale hash: %d, want 409", w.Code)
	}
	w := postJSON(s, "/api/decide", good, true)
	var res WriteResult
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil || !res.OK {
		t.Fatalf("good decide: %d %s", w.Code, w.Body.String())
	}
	p, _ := st.Proposal(ctx, id)
	if p.Decision != "approved" {
		t.Errorf("decision stored as %q", p.Decision)
	}
	if w := postJSON(s, "/api/undecide", UndecideRequest{ID: id}, true); w.Code != 200 {
		t.Errorf("undecide: %d %s", w.Code, w.Body.String())
	}
	if w := postJSON(s, "/api/label", LabelRequest{ID: 1, Mattered: "maybe"}, true); w.Code != http.StatusBadRequest {
		t.Errorf("bad label: %d, want 400", w.Code)
	}
}

func TestDiaryBylineIsCutFromTheWords(t *testing.T) {
	for _, c := range []struct{ body, author, byline, words string }{
		{"Ghost (MiniCPM5-2B, t=0.00): the disk fell.", "ghost", "Ghost (MiniCPM5-2B, t=0.00)", "the disk fell."},
		{"Ghost: I know this because I wrote it down.", "ghost", "Ghost", "I know this because I wrote it down."},
		{"Go record: Woke, read 4 sensors.", "go", "Go record", "Woke, read 4 sensors."},
		{"Woke, read 19 sensors.", "go", "Go record", "Woke, read 19 sensors."},
		// Not a byline the ghost writes: never credit the ghost with it.
		{"Ghost (unterminated: words", "go", "", "Ghost (unterminated: words"},
		{"something else", "go", "", "something else"},
	} {
		a, b, w := splitByline(c.body)
		if a != c.author || b != c.byline || w != c.words {
			t.Errorf("%q: got (%q, %q, %q)", c.body, a, b, w)
		}
	}
}

func TestDrivesPageShowsTheLatestScan(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	if err := st.StartRun(ctx, "r1", "schedule"); err != nil {
		t.Fatal(err)
	}
	for i, p := range []string{`{"scans":[{"mount":"C:","report":"Where the space is on C:"}]}`, `{"notes":["nothing to scan"]}`} {
		if _, err := st.InsertReading(ctx, store.Reading{RunID: "r1", Sensor: "disk_usage", OK: true,
			TakenAt: time.Now().Add(time.Duration(i) * time.Minute), Payload: p}); err != nil {
			t.Fatal(err)
		}
	}
	var p DrivesPage
	if err := json.Unmarshal(get(t, s, "/api/v1/files/drives", ctx).Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Space) != 1 || p.Space[0].Mount != "C:" || p.Space[0].Report != "Where the space is on C:" {
		t.Errorf("space: %+v", p.Space)
	}
}

// S37: "Done by the ghost" merges carried-out actions and tidy runs from the
// last 24 hours, newest first, and leaves out refusals and older ones.
func TestOverviewToday(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	st.StartRun(ctx, "r-old", "manual")
	st.StartRun(ctx, "r-new", "manual")
	st.RecordMove(ctx, "r-new", `d\a.msi`, `d\Installers\a.msi`, 0)
	st.RecordMove(ctx, "r-new", `d\b.msi`, `d\Installers\b.msi`, 0)
	mk := func(run, note string) {
		id, err := st.InsertProposal(ctx, store.Proposal{RunID: run, Kind: "ghost_action", Action: "restart_docker_desktop",
			Params: "{}", Rationale: "r"})
		if err != nil {
			t.Fatal(err)
		}
		if err := st.MarkProposalDone(ctx, id, note); err != nil {
			t.Fatal(err)
		}
	}
	mk("r-new", "restarted Docker Desktop and its VM")
	mk("r-new", "refused: expired yesterday")
	st.AddDayNote(ctx, store.DayNote{RunID: "r-old", Body: "older", Model: "m", Voice: "v"})
	st.AddDayNote(ctx, store.DayNote{RunID: "r-new", Body: "All is calm.", Model: "m", Voice: "v"})

	var o Overview
	w := get(t, s, "/api/v1/overview", ctx)
	if err := json.Unmarshal(w.Body.Bytes(), &o); err != nil {
		t.Fatal(err, w.Body.String())
	}
	if o.Note.Body != "All is calm." {
		t.Errorf("note: %+v", o.Note)
	}
	if len(o.Did) != 2 {
		t.Fatalf("did: %+v", o.Did)
	}
	if o.TodayCounts.Runs != 2 {
		t.Fatal(o.TodayCounts)
	}
	var filed, repairs int
	for _, a := range o.Activity {
		if a.Job == "downloads" && a.Activity == "filed" {
			filed = a.Count
		}
		if a.Job == "services" && a.Activity == "repair attempts" {
			repairs = a.Count
		}
	}
	if filed != 2 || repairs != 1 {
		t.Fatal(o.Activity)
	}
	var moved, restarted bool
	for _, d := range o.Did {
		switch {
		case d.What == "moved 2 file(s) in Downloads":
			moved = d.Undo == "ghost tidy undo --run r-new --area Downloads --prod" && d.Link == "/work/runs/r-new"
		case strings.HasSuffix(d.What, ": restarted Docker Desktop and its VM"):
			restarted = true
		}
	}
	if !moved || !restarted {
		t.Errorf("did: %+v", o.Did)
	}
	// Nothing older than the window.
	got, err := s.did(httptest.NewRequest("GET", "/", nil), time.Now().Add(time.Hour))
	if err != nil || len(got) != 0 {
		t.Errorf("did from the future: %+v %v", got, err)
	}
}

func TestOverviewShowsLatestDiaryEntry(t *testing.T) {
	s, _ := newTestServer(t)
	s.Cfg.StateDir = t.TempDir()
	body := "## days.md — 2026-01-01T00:00Z\nFirst\n\n## days.md — 2026-01-02T00:00Z\nLatest\n"
	if err := os.WriteFile(s.Cfg.DiaryPath(), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	var o Overview
	if status := getJSON(t, s, "/api/v1/overview", &o); status != 200 || o.Diary.Body != "Latest" {
		t.Fatalf("overview %d, diary %q", status, o.Diary.Body)
	}
}
