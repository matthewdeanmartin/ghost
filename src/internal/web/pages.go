package web

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/md"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func (s *Server) handleIndex(r *http.Request) (string, any, error) {
	ctx := r.Context()
	st, err := s.Store.Stats(ctx)
	if err != nil {
		return "", nil, err
	}
	runs, _ := s.Store.Runs(ctx, 8, "")
	pending, _ := s.Store.Proposals(ctx, true, 20)
	findings, _ := s.Store.Findings(ctx, 10, "", "")
	sensors, _ := s.Store.Sensors(ctx)
	var failing []store.SensorRow
	for _, sr := range sensors {
		if !sr.LastOK {
			failing = append(failing, sr)
		}
	}
	lastRun := "never"
	stale := false
	if st.HaveLastRun {
		lastRun = fmt.Sprintf("%.1f hours ago", time.Since(st.LastRunAt).Hours())
		stale = time.Since(st.LastRunAt) > 2*time.Duration(s.Cfg.Schedule.EveryHours)*time.Hour
	}
	return "index", map[string]any{
		"Nav": "home", "Stats": st, "Runs": runs, "Pending": pending,
		"Findings": findings, "Failing": failing, "LastRun": lastRun, "Stale": stale,
		"DB": s.Store.Path(),
	}, nil
}

func (s *Server) handleRuns(r *http.Request) (string, any, error) {
	runs, err := s.Store.Runs(r.Context(), qint(r, "limit", 100), r.URL.Query().Get("trigger"))
	return "runs", map[string]any{"Nav": "runs", "Runs": runs,
		"Trigger": r.URL.Query().Get("trigger")}, err
}

func (s *Server) handleFindings(r *http.Request) (string, any, error) {
	q := r.URL.Query()
	fs, err := s.Store.Findings(r.Context(), qint(r, "limit", 100), q.Get("sensor"), q.Get("severity"))
	return "findings", map[string]any{"Nav": "findings", "Findings": fs,
		"Sensor": q.Get("sensor"), "Severity": q.Get("severity"),
		"Back": r.URL.RequestURI()}, err
}

func (s *Server) handleApprovals(r *http.Request) (string, any, error) {
	all := r.URL.Query().Get("state") == "all"
	ps, err := s.Store.Proposals(r.Context(), !all, 200)
	if err != nil {
		return "", nil, err
	}
	type row struct {
		store.Proposal
		Hash       string
		Autonomous bool
		WhyNot     string
	}
	rows := make([]row, 0, len(ps))
	for _, p := range ps {
		rows = append(rows, row{
			Proposal: p,
			Hash:     store.RationaleHash(p.Action, p.Params, p.Rationale),
		})
	}
	return "approvals", map[string]any{"Nav": "approvals", "Rows": rows,
		"All": all, "Back": r.URL.RequestURI()}, nil
}

func (s *Server) handleSensors(r *http.Request) (string, any, error) {
	ss, err := s.Store.Sensors(r.Context())
	if err != nil {
		return "", nil, err
	}
	// One chart, chosen because disk is the sensor whose trend actually
	// predicts a problem. Inline SVG: the CSP forbids external scripts, so
	// there is no charting library to load.
	pts, _ := s.Store.Series(r.Context(), "disk", "free_pct", 30)
	return "sensors", map[string]any{"Nav": "sensors", "Sensors": ss,
		"Chart": sparkline(pts), "ChartN": len(pts),
		"Fields": store.SeriesFields()}, nil
}

// sparkline renders points as an inline SVG polyline.
//
// Deliberately minimal: a y-axis anchored at zero, no interpolation, and no
// smoothing. A smoothed disk-usage line would imply measurements between the
// samples, and there are none -- the same reason the observation gap is
// reported rather than filled in.
func sparkline(pts []store.SeriesPoint) template.HTML {
	if len(pts) < 2 {
		return ""
	}
	const w, h = 720.0, 120.0
	min, max := pts[0].Value, pts[0].Value
	for _, p := range pts {
		if p.Value < min {
			min = p.Value
		}
		if p.Value > max {
			max = p.Value
		}
	}
	// Anchor at zero so a 2% change does not look like a cliff.
	if min > 0 {
		min = 0
	}
	if max == min {
		max = min + 1
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg viewBox="0 0 %.0f %.0f" width="100%%" height="%.0f" role="img" aria-label="disk free percent over time">`, w, h, h)
	fmt.Fprintf(&b, `<rect x="0" y="0" width="%.0f" height="%.0f" fill="#fbfbfa"/>`, w, h)
	b.WriteString(`<polyline fill="none" stroke="#3b6ea5" stroke-width="2" points="`)
	for i, p := range pts {
		x := w * float64(i) / float64(len(pts)-1)
		y := h - (h-8)*((p.Value-min)/(max-min)) - 4
		fmt.Fprintf(&b, "%.1f,%.1f ", x, y)
	}
	b.WriteString(`"/>`)
	fmt.Fprintf(&b, `<text x="4" y="12" font-size="10" fill="#666">max %.1f</text>`, max)
	fmt.Fprintf(&b, `<text x="4" y="%.0f" font-size="10" fill="#666">min %.1f</text>`, h-4, min)
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

func tplFuncs() template.FuncMap {
	return template.FuncMap{
		"sevClass": func(s string) string {
			switch s {
			case "critical":
				return "sev-crit"
			case "warning":
				return "sev-warn"
			}
			return "sev-info"
		},
		// Rendered text (internal/md). Always paired in the templates with
		// the "raw" popup, so a bad rendering can never hide what was said.
		"md":     md.Render,
		"pretty": md.Pretty,
		"shortTime": func(s string) string {
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				return t.Local().Format("Jan 2 15:04")
			}
			if len(s) >= 16 {
				return s[:16]
			}
			return s
		},
		"short": func(n int, s string) string {
			if len(s) <= n {
				return s
			}
			return s[:n] + "..."
		},
	}
}
