// Package gpureview describes what happened during an actual model request and
// gives Ghost the decision about whether the correspondent would benefit from a note.
package gpureview

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

type Sample struct {
	At                              time.Time
	Active                          bool // the endpoint reported a processing slot before and after this sample
	CardPct, TempC, UsedMB, TotalMB *int
	ThermalLimit                    bool // the driver reported an active thermal slowdown
	OtherEnginePct                  *int // busiest engine on another physical adapter owned by the endpoint PID
	SharedMB                        *int // system memory used by this PID on the NVIDIA adapter
	AvailableMB                     *int // available system RAM at the same time
	CPUCorePct                      *int // endpoint process CPU, 100% per logical core
}

type Window struct {
	Model, Task  string
	Placement    string
	At           time.Time
	Samples      []Sample
	Rate, Median float64 // output tokens / wall second, including prompt processing
	Comparisons  int
}

const (
	LowActivity     = "The intended GPU showed little activity across multiple samples while the endpoint was working."
	OtherAdapter    = "The endpoint process kept an engine on another physical adapter near capacity."
	Throttling      = "The driver reported thermal throttling."
	HighTemperature = "High temperature and high GPU activity coincided repeatedly."
	SlowReply       = "This reply was slower than comparable replies."
	FullMemory      = "Dedicated memory was nearly full during the slower reply."
)

func (w Window) Signals() []string {
	var signals []string
	var low, other, full, hot int
	var limited bool
	for _, s := range w.Samples {
		if s.ThermalLimit {
			limited = true
		}
		if !s.Active {
			continue
		}
		if s.CardPct != nil && *s.CardPct <= 5 {
			low++
		}
		if s.OtherEnginePct != nil && *s.OtherEnginePct >= 95 {
			other++
		}
		if s.UsedMB != nil && s.TotalMB != nil && *s.TotalMB > 0 && *s.UsedMB*100 >= 95*(*s.TotalMB) {
			full++
		}
		if s.CardPct != nil && *s.CardPct >= 95 && s.TempC != nil && *s.TempC >= 80 {
			hot++
		}
	}
	if low >= 2 {
		signals = append(signals, LowActivity)
	}
	if other >= 2 {
		signals = append(signals, OtherAdapter)
	}
	if limited {
		signals = append(signals, Throttling)
	}
	if hot >= 2 && !limited {
		signals = append(signals, HighTemperature)
	}
	if w.Comparisons >= 3 && w.Rate > 0 && w.Rate < w.Median*0.65 {
		signals = append(signals, SlowReply)
		if full > 0 {
			signals = append(signals, FullMemory)
		}
	}
	return signals
}

// span preserves the range and makes partial coverage visible in the transcript.
func span(samples []Sample, get func(Sample) *int) string {
	var lo, hi, n int
	for _, s := range samples {
		v := get(s)
		if v == nil {
			continue
		}
		if n == 0 || *v < lo {
			lo = *v
		}
		if n == 0 || *v > hi {
			hi = *v
		}
		n++
	}
	if n == 0 {
		return "?"
	}
	value := fmt.Sprint(lo)
	if hi != lo {
		value = fmt.Sprintf("%d to %d", lo, hi)
	}
	if n != len(samples) {
		value += fmt.Sprintf(" (%d measured)", n)
	}
	return value
}

func (w Window) Evidence() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Request: %s on %s, %s. %s\n", w.Task, w.Model, w.At.UTC().Format(time.RFC3339), w.Placement)
	var active []Sample
	for _, s := range w.Samples {
		if s.Active {
			active = append(active, s)
		}
	}
	samples := w.Samples
	if len(samples) > 0 {
		fmt.Fprintf(&b, "Observed for %.1f seconds. Processing confirmed at both ends of %d/%d samples.\n", samples[len(samples)-1].At.Sub(w.At).Seconds(), len(active), len(samples))
		if len(active) > 0 {
			samples = active
			b.WriteString("During confirmed processing:\n")
		} else {
			b.WriteString("While processing was unconfirmed:\n")
		}
		fmt.Fprintf(&b, "NVIDIA activity %s%%, temperature %s C.\n", span(samples, func(s Sample) *int { return s.CardPct }), span(samples, func(s Sample) *int { return s.TempC }))
		fmt.Fprintf(&b, "Activity on the endpoint process's busiest engine on a different adapter: %s%%.\n", span(samples, func(s Sample) *int { return s.OtherEnginePct }))
		fmt.Fprintf(&b, "Endpoint CPU use: %s%% (100%% is one logical core).\n", span(samples, func(s Sample) *int { return s.CPUCorePct }))
		fmt.Fprintf(&b, "NVIDIA dedicated memory %s of %s MiB; endpoint process shared GPU memory %s MiB; system RAM available %s MiB.\n", span(samples, func(s Sample) *int { return s.UsedMB }), span(samples, func(s Sample) *int { return s.TotalMB }), span(samples, func(s Sample) *int { return s.SharedMB }), span(samples, func(s Sample) *int { return s.AvailableMB }))
	} else {
		b.WriteString("No adapter utilization samples completed.\n")
	}
	if w.Rate > 0 {
		fmt.Fprintf(&b, "This reply: %.1f output tokens per wall second (includes prompt time). ", w.Rate)
	}
	if w.Comparisons >= 3 {
		fmt.Fprintf(&b, "Median %.1f across %d earlier comparable replies.\n", w.Median, w.Comparisons)
		if w.Rate >= w.Median && w.Rate > 0 {
			b.WriteString("This request delivered tokens at least as quickly as the comparison median.\n")
		}
	} else {
		b.WriteString("Usual reply speed unknown.\n")
	}
	fmt.Fprintf(&b, "Go observed: %s\n", strings.Join(w.Signals(), " "))
	return b.String()
}

const GrammarV1 = `root ::= "Assessment: " [^.!?\r\n]{1,200} [.!?] "\n" ("Send to owner" | "Keep with waking")`

func MessagesV1(evidence string) []model.Message {
	return []model.Message{{Role: "system", Content: "You are Ghost. Your local model lives on the laptop's NVIDIA GPU. Your owner wants to hear about problems that affect replies or the hardware. Interpret the measurements in plain English. A working card can be busy or hold most of its memory. A busy slot can be preparing a prompt. Shared GPU memory can be ordinary. Missing measurements are marked ?. Go's observations are yours to challenge. Say when a cause is uncertain."}, {Role: "user", Content: evidence + "What happened to this request? Would interrupting me about it help? Give me one short sentence about what the evidence suggests. Then put your delivery choice on the next line. Send to owner delivers your sentence. Keep with waking saves it in the transcript."}}
}

const Grammar = `root ::= "Assessment: " [^.!?\r\n]{1,200} [.!?] "\n" ("Send a note" | "Keep with waking")`

func MessagesV2(evidence string) []model.Message {
	return []model.Message{{Role: "system", Content: voice.WorkerCharter + " Review a local model request. A busy card or high dedicated memory use can be ordinary. A busy slot may be preparing a prompt. A question mark means unmeasured."}, {Role: "user", Content: evidence + "Could this episode affect someone's work on the laptop? Give a short assessment. Send a note puts your sentence in the letter. Keep with waking leaves it in the transcript."}}
}

func Messages(evidence string) []model.Message {
	return []model.Message{
		{Role: "system", Content: voice.WorkerCharter + " The local model normally runs on the NVIDIA GPU. A working card can be busy or hold most of its memory. Shared GPU memory can be ordinary, and a busy slot can be preparing a prompt. A question mark means unmeasured. You can challenge Go’s interpretation."},
		{Role: "user", Content: evidence + "What happened to this particular request? Consider its speed alongside the hardware observations. Would interrupting the person using the laptop help? Sending a note shares your assessment. Keeping it with the waking saves it in the transcript."},
	}
}

func ParseV1(raw string) (string, error) { return parse(raw, "Send to owner") }
func Parse(raw string) (string, error)   { return parse(raw, "Send a note") }
func parse(raw, send string) (string, error) {
	line, choice, ok := strings.Cut(strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n")), "\n")
	note, prefix := strings.CutPrefix(line, "Assessment: ")
	if !ok || !prefix || strings.TrimSpace(note) == "" || len([]rune(note)) > 400 {
		return "", errors.New("expected a short assessment before the delivery choice")
	}
	switch choice {
	case "Keep with waking":
		return "", nil
	case send:
		return strings.TrimSpace(note), nil
	default:
		return "", fmt.Errorf("expected %s or Keep with waking", send)
	}
}
