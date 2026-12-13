package sensor

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCPUCollectorScopesStatsBeforeReading(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows PowerShell collector")
	}
	// A fake docker checks the exact argv the production script would send.
	// An empty eligible set must never expand into an unscoped stats call.
	const script = `$global:LASTEXITCODE = 0
$eligible = $env:GHOST_TEST_CPU_ELIGIBLE -eq 'true'
function docker {
  if ($args -contains 'ps') {
    foreach ($p in @('security-lab','aws-sandbox')) {
      @{ID=('b'*64); Names='service'; Image='example'; Labels="com.docker.compose.project=$p"} | ConvertTo-Json -Compress
    }
    if ($eligible) { @{ID=('a'*64); Names='worker'; Image='example'; Labels=''} | ConvertTo-Json -Compress }
  } elseif ($args -contains 'stats') {
    if (!$eligible -or $args[-1] -ne ('a'*64) -or $args -contains ('b'*64)) { throw 'Unscoped stats' }
    @{Container=('a'*64); CPUPerc='121.50%'} | ConvertTo-Json -Compress
  } else { throw 'unexpected docker command' }
}
` + cpuSnapshotScript
	for _, eligible := range []bool{false, true} {
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
		cmd.Env = append(os.Environ(), "GHOST_TEST_CPU_ELIGIBLE="+strconv.FormatBool(eligible))
		out, err := cmd.CombinedOutput()
		if err != nil || (strings.Contains(string(out), "121.50%") != eligible) {
			t.Fatalf("eligible %t: %v %s", eligible, err, out)
		}
	}
}

func TestDockerCPUUsesEachServicesOwnNormal(t *testing.T) {
	now := time.Now().UTC()
	worker := ContainerCPU{Name: "worker", Image: "worker:1", Samples: []float64{50, 60, 70}}
	cache := ContainerCPU{Name: "cache", Image: "cache:1", Samples: []float64{0, 1, 2}}
	var h []DockerCPUPayload
	for _, age := range []int{0, 1, 1, 2, 2, 3, 3, 15} {
		h = append(h, DockerCPUPayload{Ended: now.AddDate(0, 0, -age), Containers: []ContainerCPU{worker, cache}})
	}
	worker.Samples = []float64{60, 63, 59}
	cache.Samples = []float64{8, 9, 10}
	p := DockerCPUPayload{Started: now, Containers: []ContainerCPU{worker, cache, {Name: "cache", Image: "cache:2", Samples: cache.Samples}}}
	p.compare(h)
	w, c, newImage := p.Containers[0], p.Containers[1], p.Containers[2]
	if w.ForReview() || !c.ForReview() || newImage.ForReview() || c.Median != 1 || c.P90 != 2 || c.HistoryWindows != 6 || c.HistoryDays != 3 {
		t.Fatalf("comparison: %+v", p.Containers)
	}
	c.Samples[1] = 0
	if c.ForReview() {
		t.Fatal("a spike triggered review")
	}
}

func TestDockerCPUCollectsThreeSamplesFromSameInstance(t *testing.T) {
	n := 0
	snapshot := func(context.Context) ([]cpuSample, error) {
		n++
		rows := []cpuSample{{"a", "worker", "image", "123.4%"}}
		if n != 2 {
			rows = append(rows, cpuSample{"b", "short", "image", "20%"})
		}
		return rows, nil
	}
	r := (DockerCPU{}).read(context.Background(), snapshot, 0)
	p := r.Payload.(DockerCPUPayload)
	if !r.OK || r.Interesting || n != 3 || len(p.Containers) != 1 || !reflect.DeepEqual(p.Containers[0].Samples, []float64{123.4, 123.4, 123.4}) {
		t.Fatalf("cold start or incomplete window: %+v", r)
	}
	rd, err := Revive("docker_cpu", []byte(r.PayloadJSON()))
	if err != nil || !reflect.DeepEqual(rd.Payload, p) {
		t.Fatalf("replay: %+v %v", rd, err)
	}
	for _, tc := range []struct {
		v        string
		err      error
		ok, down bool
	}{
		{"", errors.New("daemon is not running"), true, true},
		{"", errors.New("status 500"), false, false},
		{"--", nil, false, false},
	} {
		r := (DockerCPU{}).read(context.Background(), func(context.Context) ([]cpuSample, error) {
			return []cpuSample{{"a", "worker", "image", tc.v}}, tc.err
		}, 0)
		if r.OK != tc.ok || (r.OK && r.Payload.(DockerCPUPayload).DaemonDown != tc.down) {
			t.Errorf("%+v: %+v", tc, r)
		}
	}
}
