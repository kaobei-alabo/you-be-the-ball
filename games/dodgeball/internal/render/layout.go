package render

import "github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

// Text scales. The pixel fonts only look crisp at whole-number scales, so
// every size here is an integer (12 px Font at 1× for body text, 2× for
// titles and big numbers).
const (
	textBody       = 1.0 // body text, roster names, settings rows
	textHeading    = 2.0 // headings, menu items, the cinematic title
	textBigNumber  = 4.0 // countdown digits, GO
	textGameTitle  = 4.0 // the title screen's game name
	textResultHead = 2.0 // results headline
)

// u is the pixel density relative to the 384×216 layout the proportions
// were designed on (2 at 768×432). Hand-tuned lengths are written as
// n*u so they follow ScreenW.
const u = sim.ScreenW / 384.0
