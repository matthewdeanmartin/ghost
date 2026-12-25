package main

import (
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"strings"
	"testing"
)

func TestScheduledProfiles(t *testing.T) {
	for _, profile := range []string{"lenovo", "local", "go-only"} {
		c := config.Default()
		c.Machine.Profile = profile
		tasks, err := buildTasks(c)
		if err != nil {
			t.Fatal(err)
		}
		found, run := false, false
		for _, task := range tasks {
			if task.name == sensor.TaskModel {
				found = true
			}
			if task.name == sensor.TaskRun {
				run = strings.Contains(task.xml, "--opportunity") && strings.Contains(task.xml, "<LogonTrigger>") && strings.Contains(task.xml, "<WakeToRun>false")
			}
		}
		if !run || found != (profile == "lenovo") {
			t.Fatal(profile, run, found)
		}
	}
}

func TestAskForWakeIsPatient(t *testing.T) {
	beats, asked := 0, []int{}
	for i := range 14 {
		var ask bool
		if beats, ask = askForWake(beats, true); ask {
			asked = append(asked, i)
		}
	}
	if len(asked) != 3 || asked[0] != 1 || asked[1] != 7 {
		t.Fatal(asked)
	}
	if beats, _ = askForWake(1, false); beats != 0 {
		t.Fatal("one late beat was remembered after a wake-up")
	}
}

func TestStaleTask(t *testing.T) {
	tasks, err := buildTasks(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tasks {
		if staleTask(task.xml, task.xml) || !staleTask(task.xml, strings.ReplaceAll(task.xml, "<Arguments>", "<Arguments>old ")) {
			t.Fatal(task.name)
		}
	}
	if old := strings.ReplaceAll(tasks[0].xml, "LogonTrigger", "Gone"); !staleTask(tasks[0].xml, old) {
		t.Fatal("missed the absent logon trigger")
	}
}
