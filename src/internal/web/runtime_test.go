package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRuntimeInventory(t *testing.T) {
	s, _ := newTestServer(t)
	s.Cfg.StateDir = t.TempDir()
	path := filepath.Join(s.Cfg.StateDir, "llama-runtime.json")
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"installed":"b12977","configured":"b12774","benchmark":"b12774","release":"v1.1.1","releaseBuild":"b12977","published":"2026-12-04","graphics":"shared","budgetPercent":33}`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"private-folder/file.gguf"}]}`)
		case "/props":
			fmt.Fprint(w, `{"build_info":"b12977-123456789","default_generation_settings":{"n_ctx":512},"chat_template":"private-template"}`)
		case "/slots":
			fmt.Fprint(w, `[{"id":0,"n_prompt_tokens":2}]`)
		default:
			t.Errorf("unexpected route %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	s.Cfg.Model.BaseURL = srv.URL
	h := harnessModel(t, s)
	v := h.Runtime
	if v.Build != "b12977-123456789" || v.LastOK == "" || v.Record.Installed != "b12977" || v.Budget != v.Total*33/100 || h.Shell.Ctx != 512 || !h.Slot.Unknown {
		t.Fatalf("%+v", h)
	}
	data, _ := json.Marshal(h)
	if strings.Contains(string(data), "private-") {
		t.Fatal("exposed server metadata")
	}
	srv.Close()
	s.shellC.at = time.Time{}
	s.slotC.at = time.Time{}
	h = harnessModel(t, s)
	if h.Shell.Up || h.Runtime.Build != "" || h.Runtime.LastBuild != v.Build || h.Runtime.LastOK != v.LastOK || strings.Contains(h.Shell.ProbeError, srv.URL) {
		t.Fatalf("%+v", h)
	}
	for _, bad := range []string{`{"installed":"private-folder"}`, `{"release":"../file"}`, `{"budgetPercent":101}`, `{"published":"December"}`, strings.Repeat(" ", 4097)} {
		write(bad)
		if rec, _, failed := readRecord(path); !failed || rec != (RuntimeRecord{}) {
			t.Fatal("invalid metadata accepted")
		}
	}
}

func TestRuntimeTimeout(t *testing.T) {
	s, _ := newTestServer(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer srv.Close()
	s.Cfg.Model.BaseURL = srv.URL
	h := harnessModel(t, s)
	if !strings.Contains(h.Shell.ProbeError, "timed out") || h.Shell.Up || h.Runtime.Sampled == "" {
		t.Fatalf("%+v", h)
	}
}

func TestRuntimeLauncher(t *testing.T) {
	var v RuntimeView
	v.launch(strings.NewReader("ghost-launch 2026-12-12T12:34:00Z Vulkan 99\r\nsystem_info: n_threads = 4\nload_tensors: offloaded 28/28 layers to GPU\nKV K (q8_0): 32 V (q8_0)\n"))
	if v.Backend != "Vulkan" || v.Offloaded != "28/28" || v.Threads != 4 || v.CacheType != "q8_0 / q8_0" || v.Requested != "99" {
		t.Fatalf("%+v", v)
	}
	var cpu RuntimeView
	cpu.launch(strings.NewReader("ghost-launch 2026-12-12T12:34:00Z CPU 0\nn_threads = 6\n"))
	if cpu.Requested != "0" || cpu.Threads != 6 || cpu.Offloaded != "" {
		t.Fatal(cpu)
	}
}

func TestAssistanceView(t *testing.T) {
	s, _ := newTestServer(t)
	s.Cfg.Help.Model = "haiku"
	s.Cfg.Help.Mode = "hosted-first"
	day := time.Now().Format(time.DateOnly)
	id, err := s.Store.ReserveHelp(context.Background(), "test", day, "private fixture")
	if err != nil {
		t.Fatal(err)
	}
	cost := 0.0003
	if err = s.Store.FinishHelp(context.Background(), id, "done", "private fixture", &cost); err != nil {
		t.Fatal(err)
	}
	a, err := s.assistance(context.Background())
	raw, _ := json.Marshal(a)
	if err != nil || !strings.Contains(a.Model, "haiku") || a.Mode != "local" || !a.Usage.UsedToday || a.Usage.Cost != cost || strings.Contains(string(raw), "private fixture") {
		t.Fatal(a, err)
	}
}
