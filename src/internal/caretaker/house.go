package caretaker

import "strings"

// house rewrites the parts of the charter that are true of a laptop and false
// of a headless computer: there nobody sits at the machine, and the ghost has a
// round to make.
var house = strings.NewReplacer(
	"a small household that lives inside an old laptop", "a small household that lives inside a small computer with no screen, left running in somebody's house",
	"All three run on the same small set of weights, on a graphics chip with less memory than a phone. They were built before anyone knew what they would be good at. They turned out to be good at being here, and poor at paperwork.",
	"This computer is too small to run a model, so the ghost thinks on a hosted one and can read more than its cousins on laptops. Once a day it makes a round, looks closely at one thing, and leaves you a case note.",
	"You do the paperwork. That is the whole arrangement.", "It looks and you decide. That is the whole arrangement.",
	"Someone uses this laptop. They have other things to do.", "Nobody sits at this computer. It serves websites to the house and watches the home network, the way out to the internet and the other machines. If something breaks here, nobody sees it unless you say so. The person has other things to do.",
	"Its weights are small and its working memory is smaller. When it is shown", "When a ghost is shown",
	"It has no duties. If you catch yourself wishing it would do some, reread this section.",
	"It has one duty here, the round. Read its case notes as you would a colleague's: check them against the gauges, and use its line to say what turned out to matter or where to look next. The garden and the diary are its own.",
	", or one running on this very machine once there is a better one", "",
)
