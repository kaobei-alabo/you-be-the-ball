package scene3d

import (
	"image/color"
	"math"
)

// The studio's numbers (architecture 2.10, 6.7): the small second scene
// that bakes the portraits and draws the pick screen's turntable, the
// line-up and the 本月最佳員工 close-up.
const (
	// PortraitPx is a baked portrait's side, 1x px: the bottom bar's and
	// the pick cards' 56 x 56 face.
	PortraitPx = 56
	// portraitBake is how many times larger a portrait is rendered before
	// it is halved down to PortraitPx twice: a box filter, so the edges
	// of a 1,000-triangle head are smooth at 56 px.
	portraitBake = 4
	// StudioJobs is the most studio jobs (one model loaded or one
	// portrait baked) one Prepare call does: each is a few milliseconds,
	// so a Draw stays inside the upload budget (architecture 6.6).
	StudioJobs = 1

	// Portrait framing, as shares of the model's height: from the chest
	// to just over the hair, the head turned a little to the left.
	portraitLow, portraitHigh = 0.56, 1.03
	portraitYaw               = -0.38 // radians
	portraitFov               = 22.0  // degrees, vertical

	// The turntable: the whole 社畜, turning at turnSpeed rad/s.
	turnLow, turnHigh = -0.04, 1.08
	turnSpeed         = 0.9
	turnFov           = 26.0

	// The line-up: the two teams side by side, facing the camera, a
	// teamGap between them.
	lineupStep = 1.15 // units between two 社畜 of a team
	lineupGap  = 1.9  // units between the teams' inner 社畜
	lineupYaw  = 0.32 // radians each team turns toward the middle
	lineupFov  = 24.0
	lineupLow  = -0.05
	lineupHigh = 1.12
	// lineupSuperH: a line-up asked for under this many px high (the 1x
	// screen) is rendered at twice the size and halved, since with no
	// mipmaps the minified hair and eye textures speckle the faces.
	lineupSuperH = 300

	// The 本月最佳員工 close-up: waist up, swaying.
	mvpLow, mvpHigh = 0.32, 1.06
	mvpSway         = 0.35 // radians either way
	mvpSwaySpeed    = 0.6  // rad/s of the sway's phase
	mvpFov          = 24.0
)

// The studio's light: brighter than the night district's, so the faces
// read on the dark panels, with a cool fill from the left.
var (
	studioAmbient = [3]float32{0.7, 0.72, 0.82}
	studioSun     = [3]float32{1, 0.96, 0.88}
	studioFill    = [3]float32{0.55, 0.65, 0.95}
)

const (
	studioAmbientEnergy = 0.8
	studioSunEnergy     = 0.85
	studioFillEnergy    = 0.35
	studioSunYaw        = -0.5
	studioSunPitch      = -0.6
	studioFillYaw       = 2.2
	studioFillPitch     = -0.3
)

// The portrait's backdrop, top to bottom: the panels' blue-grey,
// lighter behind the head.
var (
	portraitTop    = color.RGBA{0x3a, 0x40, 0x58, 0xff}
	portraitBottom = color.RGBA{0x1c, 0x1f, 0x2c, 0xff}
)

// halfFov is tan of half a vertical field of view in degrees.
func halfFov(deg float64) float64 { return math.Tan(deg * math.Pi / 360) }
