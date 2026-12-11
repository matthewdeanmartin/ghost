package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// The job belongs to the server. This short-lived subscriber can reconnect, navigate
// away or disconnect without cancelling inference. Its initial snapshot covers gaps.
func (s *Server) chatEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", 405)
		return
	}
	id := r.URL.Query().Get("id")
	if !chatID.MatchString(id) {
		http.Error(w, "invalid reply", 400)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	tick := time.NewTicker(120 * time.Millisecond)
	defer tick.Stop()
	end := time.NewTimer(45 * time.Second)
	defer end.Stop()
	size := -1
	for {
		s.chat.mu.Lock()
		t := s.chat.live
		s.chat.mu.Unlock()
		if t.ID != id {
			fmt.Fprint(w, "event: settled\ndata: {}\n\n")
			flusher.Flush()
			return
		}
		n := len(t.Answer) + len(t.Reasoning)
		if !t.Slow && n != size {
			raw, err := json.Marshal(t)
			if err != nil {
				return
			}
			if _, err = fmt.Fprintf(w, "data: %s\n\n", raw); err != nil {
				return
			}
			flusher.Flush()
			size = n
		}
		select {
		case <-r.Context().Done():
			return
		case <-end.C:
			return
		case <-tick.C:
		}
	}
}
