package reflect

// The headings Prompt and ReckoningPrompt write, one spelling each. Exported
// because the admin site splits stored prompts on them (internal/web,
// convo.go) to draw the conversation map: if a heading changes here, the map
// changes with it instead of silently mislabelling the prompt.
const (
	HeadSelf   = "# Who you are"
	HeadDigest = "# What you have come to know about this machine"
	HeadRecent = "# Your recent days, oldest first"
	// HeadRecentS20 is the heading before S24, kept so the admin site can
	// still split prompts stored before the order changed.
	HeadRecentS20  = "# Your recent days, most recent first"
	HeadLedger     = "# The record (measured, not remembered)"
	HeadToday      = "# Today"
	HeadNotes      = "# Notes you left yourself"
	HeadOwner      = "# Your owner wrote to you"
	HeadSender     = "# Letters to you"
	HeadCarried    = "# What you carried forward last time"
	HeadWeekDiary  = "# Your diary this week, oldest first"
	HeadWeekRecord = "# The week's record (counted, not remembered)"
)
