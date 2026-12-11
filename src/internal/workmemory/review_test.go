package workmemory

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestRecallBeforeMailAndForgetOnlyShownMemory(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.StartRun(ctx, "one", "manual"); err != nil {
		t.Fatal(err)
	}
	id, err := st.AddNoteToSelf(ctx, store.NoteToSelf{Body: "The thumbnail queue drained during the last import.", WrittenBy: "model", Job: "services"})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/props" {
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":5120}}`)
		} else {
			fmt.Fprint(w, `{"input_tokens":300}`)
		}
	}))
	defer server.Close()
	client := model.New(server.URL, "model", 144, 0, time.Second)
	review := Review{Store: st, Run: "one", Job: "services", Person: "Reader", Now: time.Now()}
	var prompts []string
	replies := []string{`{"recall":"what happened to thumbnails and the queue?"}`, fmt.Sprintf(`{"forget":%d}`, id), "quiet"}
	ask := func(ctx context.Context, msgs []model.Message, grammar string, accept func(string) error) (Reply, error) {
		i := len(prompts)
		prompts = append(prompts, msgs[1].Content)
		if i == 0 && accept(fmt.Sprintf(`{"forget":%d}`, id)) == nil {
			t.Fatal("forgot an unseen ID")
		}
		if i == 2 && strings.Contains(grammar, "memchar") {
			t.Fatal("unbounded loop")
		}
		wid, e := st.BeginWaking(ctx, store.Waking{RunID: "one", Sensor: "docker_cpu", Started: time.Now(), Grammar: grammar})
		if e != nil {
			t.Fatal(e)
		}
		err := accept(replies[i])
		if e := st.AddUtterance(ctx, store.Utterance{WakingID: wid, Attempt: 1, Raw: replies[i], Accepted: err == nil}); e != nil {
			t.Fatal(e)
		}
		return Reply{WakingID: wid, Model: "model"}, err
	}
	final := func(raw string) error {
		if raw != "quiet" {
			return fmt.Errorf("not final")
		}
		return nil
	}
	base := []model.Message{{Role: "system", Content: "Mail review"}, {Role: "user", Content: "Current evidence"}}
	const gr = `root ::= "quiet"`
	_, err = review.RunReview(ctx, client, base, gr, final, ask)
	if err != nil || len(prompts) != 3 || !strings.Contains(prompts[1], "The thumbnail queue drained") || strings.Contains(prompts[2], "queue drained") || !strings.Contains(prompts[2], "Forgot memory") {
		t.Fatalf("%v %v", err, prompts)
	}
	requests, err := st.MemoryRequests(ctx)
	if err != nil || len(requests) != 2 || requests[0].Action != "forget" || requests[1].Action != "recall" || requests[1].RunID != "one" {
		t.Fatal(requests, err)
	}
	matches, err := st.Recall(ctx, "services", "")
	if err != nil || len(matches) != 0 {
		t.Fatal(matches, err)
	}
	prompts = nil
	replies = []string{`{"remember":"The second import completed without intervention."}`, "quiet"}
	_, err = review.RunReview(ctx, client, base, gr, final, ask)
	if err != nil || !strings.Contains(prompts[1], "Saved Ghost memory") {
		t.Fatal(prompts, err)
	}
}

func TestReviewPreservesCurrentEvidenceWhenHistoryDoesNotFit(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	_, err = st.AddNoteToSelf(ctx, store.NoteToSelf{WrittenBy: "Ghost", Job: "services", Body: "historic-marker"})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/props" {
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":2048}}`)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read failed", 500)
			return
		}
		tokens := 100
		if strings.Contains(string(body), "historic-marker") {
			tokens += 481
		}
		fmt.Fprintf(w, `{"input_tokens":%d}`, tokens)
	}))
	defer server.Close()
	c := model.New(server.URL, "model", 96, 0, time.Second)
	base := []model.Message{{Role: "system", Content: "Review"}, {Role: "user", Content: "Current evidence"}}
	r := Review{Store: st, Run: "example", Job: "services", Now: time.Now(), Sample: true}
	calls := 0
	_, err = r.RunReview(ctx, c, base, `root ::= "quiet"`, func(string) error { return nil }, func(ctx context.Context, msgs []model.Message, gr string, accept func(string) error) (Reply, error) {
		calls++
		if strings.Contains(msgs[1].Content, "historic-marker") || !strings.Contains(msgs[1].Content, "Current evidence") || !strings.Contains(gr, "recall ::=") {
			t.Fatal(msgs, gr)
		}
		return Reply{}, accept("quiet")
	})
	if err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestMailContextExpiresAndStaysScoped(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.StartRun(ctx, "one", "manual"); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	for i, age := range []time.Duration{time.Second, 24 * time.Hour, 25 * time.Hour} {
		_, err = st.AddReply(ctx, store.Reply{MessageID: fmt.Sprint(i), Body: fmt.Sprint(age), ReceivedAt: now.Add(-age).Format(time.RFC3339), Accepted: true, RunID: "one"})
		if err != nil {
			t.Fatal(err)
		}
	}
	ms, err := st.ActiveMessages(ctx, now, "Reader", "services")
	if err != nil || len(ms) != 1 || !strings.Contains(ms[0].Body, "1s") {
		t.Fatal(ms, err)
	}
	wid, err := st.BeginWaking(ctx, store.Waking{RunID: "one", Sensor: "docker_cpu", Started: now})
	if err != nil {
		t.Fatal(err)
	}
	n := store.NoteToSelf{RunID: "one", WakingID: wid, Job: "services", Body: "Import recovered", WrittenBy: "model"}
	first, err := st.AddNoteToSelf(ctx, n)
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.AddNoteToSelf(ctx, n)
	if err != nil || first != second {
		t.Fatal(first, second, err)
	}
	for job, want := range map[string]int{"books": 0, "services": 1} {
		ns, err := st.Recall(ctx, job, "")
		if err != nil || len(ns) != want {
			t.Fatal(job, ns, err)
		}
	}
}
