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
