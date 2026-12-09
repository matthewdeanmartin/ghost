package web

import "net/http"

// The wakings page answers "what has this thing actually been saying?"
//
// THE DISTINCTION FROM /runs, which is the operator's and is the reason the
// page exists at all:
//
//	"It looks like runs is the times the workflow is triggered, but not all of
//	 those are times when the bot was awake"
//
// /runs lists scheduler wake-ups. Since the calm-day gate, most of those
// contain no conversation whatsoever: nineteen sensors read, zero model calls,
// no letter. /wakings lists only the moments there was something to say, which
// makes the gap between the two lists a feature -- scroll both and you can SEE
// how often the ghost stayed quiet. That is why the wakings page carries the
// run count.

func (s *Server) runCount(r *http.Request) int {
	rs, err := s.Store.Runs(r.Context(), 500, "")
	if err != nil {
		return 0
	}
	return len(rs)
}
