package main

import "fmt"

const specialist = "bee-summary-v1"

// Go knows both facts before asking for wording. The reviewer checks them
// independently. Neither the template nor the other case enters the prompt.
type incident struct {
	id, event, impact string
}

func (i incident) template() string { return i.event + ". " + i.impact + "." }

func summaryQuestions() []question {
	items := []incident{
		{"backup-a", "The backup stopped because the disk filled up", "Three folders have no backup"},
		{"backup-b", "The backup stopped because the disk filled up", "All folders still have yesterday's backup"},
		{"mail-a", "The mail server is offline", "Seven messages are waiting to be sent"},
		{"mail-b", "The mail server is offline", "No messages are waiting to be sent"},
		{"printer-a", "The printer ran out of ink", "The invoice is still waiting to print"},
		{"printer-b", "The printer ran out of ink", "The invoice finished printing before that"},
		{"battery-a", "The charger came unplugged", "The battery has 8 percent left"},
		{"battery-b", "The charger came unplugged", "The battery has 80 percent left"},
		{"photos-a", "Photo sync paused on the train", "Four pictures are only on the phone"},
		{"photos-b", "Photo sync paused on the train", "Forty pictures are only on the phone"},
		{"meeting-a", "The microphone is muted", "The interview starts in five minutes"},
		{"meeting-b", "The microphone is muted", "The interview ended five minutes ago"},
		{"disk-a", "The disk has 2 GB free", "The video export needs 6 GB"},
		{"disk-b", "The disk has 6 GB free", "The video export needs 2 GB"},
		{"network-a", "The router restarted", "The laptop is back online"},
		{"network-b", "The router restarted", "The laptop is still offline"},
		{"update-a", "The browser update finished", "A restart is required"},
		{"update-b", "The browser update finished", "No restart is required"},
		{"restore-a", "The restore finished", "Two documents failed verification"},
		{"restore-b", "The restore finished", "All documents passed verification"},
	}
	var out []question
	for _, i := range items {
		q := draft(i.id, fmt.Sprintf("Observation: %s.\nContext: %s.", i.event, i.impact))
		q.baseline = i.template()
		out = append(out, q)
	}
	return out
}
