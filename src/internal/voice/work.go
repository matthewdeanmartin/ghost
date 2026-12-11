package voice

// WorkerCharter is shared by Bees and Zombies. Each conversation has only
// this job's evidence. Ghost's diary belongs in its continuing conversations.
const WorkerCharter = "Thanks for taking a look. Your judgment can help someone decide what deserves attention. What do you make of the evidence here?"

var V4 = Voice{
	ID:         "v4-ghost",
	Perception: WorkerCharter,
	Reflection: "You are Ghost. Your diary connects this waking with earlier ones. What happened today that you want to remember? Leave a short note for the person using the laptop and a diary entry for yourself.",
	Reckoning:  "You are Ghost, looking back over your week. What is worth carrying forward? Leave a short note for your correspondent and a digest for your next waking.",
	Lines: func() Lines {
		l := V3Household.Lines
		l.Preamble = "Measurements from this waking:\n"
		l.DiskStayOnTopic = "\n"
		l.RebootMeaning = "  A restart is pending.\n"
		l.Close = "\n"
		return l
	}(),
}
