package ghost

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

const cpuMailGrammar = `root ::= "quiet" | "write " [1-6] "\n" [^\r\n]+`

func (g *Ghost) reviewContainerCPU(ctx context.Context, p sensor.DockerCPUPayload, look string) (finding.Result, model.Usage, Byline, bool, error) {
	var candidates []sensor.ContainerCPU
	for _, c := range p.Containers {
		if c.ForReview() {
			candidates = append(candidates, c)
		}
	}
	if len(candidates) == 0 {
		return finding.Result{Quiet: true}, model.Usage{}, Byline{}, false, nil
	}
	// Show the largest sustained departures first, within the local context.
	excess := func(c sensor.ContainerCPU) float64 { return min(c.Samples[0], c.Samples[1], c.Samples[2]) - c.P90 }
	sort.SliceStable(candidates, func(i, j int) bool { return excess(candidates[i]) > excess(candidates[j]) })
	total := len(candidates)
	candidates = candidates[:min(total, 6)]
	var b strings.Builder
	fmt.Fprintf(&b, "Container CPU (100%% is one core). Three samples over %.0f seconds. Showing %d of %d unusual containers.\n", p.Ended.Sub(p.Started).Seconds(), len(candidates), total)
	for i, c := range candidates {
		fmt.Fprintf(&b, "%d. %s, image %s: %s\n", i+1, fence(c.Name), fence(c.Image), c.Comparison())
	}
	b.WriteString(look)
	user := b.String()
	msgs := []model.Message{{Role: "system", Content: voice.ContainerCPUv2}, {Role: "user", Content: user}}
	var decision finding.Result
	accept := func(raw string) error {
		out := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
		if out == "quiet" {
			decision = finding.Result{Quiet: true}
			return nil
		}
		row, note, ok := strings.Cut(out, "\n")
		n, err := strconv.Atoi(strings.TrimPrefix(row, "write "))
		note = strings.TrimSpace(note)
		if !ok || row != fmt.Sprintf("write %d", n) || err != nil || n < 1 || n > len(candidates) || note == "" || len(note) > 600 || strings.ContainsAny(note, "\r\n") {
			return errors.New("expected quiet or a note for an offered container")
		}
		if _, bad := echoesPrompt(note, voice.ContainerCPUv2, user); bad {
			return errors.New("prompt echo")
		}
		if _, bad := repeatsItself(note); bad {
			return errors.New("repeated note")
		}
		c := candidates[n-1]
		decision = finding.Result{Sensor: "docker_cpu", Severity: finding.SevInfo, Body: note,
			Because: fmt.Sprintf("Go measured over %.0f s for %s: %s", p.Ended.Sub(p.Started).Seconds(), c.Name, c.Comparison())}
		return nil
	}
	res, by, err := g.reviewBeforeMail(ctx, g.Model, "docker_cpu", msgs, cpuMailGrammar, 2, accept)
	return decision, res.Usage, by, errors.Is(err, model.ErrVoid), err
}
