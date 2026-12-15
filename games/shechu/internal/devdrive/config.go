package devdrive

// The tunable numbers of the drivers, in frames (ticks) and map pixels.
const (
	// Chaos: each set of held keys lasts chaosMin..chaosMax frames.
	chaosMin, chaosMax = 3, 30

	// Lane: steer to the lane point this far ahead of the projection, and
	// press one ability every lanePress frames (Attack is always held).
	laneAhead = 60.0
	lanePress = 120

	// WallHug: look this far for a solid edge, in steps of hugProbe; once
	// the 社畜 has not moved for hugStuck frames it is against the edge, and
	// keeps pushing for hugPushMin..hugPushMax frames (tilting 45° either
	// way now and then, to slide into the corners along the edge), then
	// wanders a random way for hugWanderMin..hugWanderMax frames.
	hugLook                    = 480
	hugProbe                   = 4
	hugStuck                   = 8
	hugPushMin, hugPushMax     = 30, 180
	hugTilt                    = 40
	hugWanderMin, hugWanderMax = 20, 150

	// Duel: walk out along the lane until the foe is within duelSight px,
	// then close in until within duelClose (inside every melee reach).
	duelSight = 320.0
	duelClose = 28.0

	// Caster and Bully press each ready ability once every pressGap frames,
	// and go back to a 限時動態 marker in a window of every returnAfter
	// frames (so the return comes 0-2 s after the cast).
	pressGap    = 15
	returnAfter = 120

	// Caster: close on the foe until within casterClose px, strafing one
	// time in casterStrafe frames once there.
	casterClose  = 40.0
	casterStrafe = 90

	// Bully: look at a foe within bullySight px; stand bullyGap px beyond
	// it from its nearest wall (or by that wall), within bullyClose; keep
	// a mode bullyMin..bullyMax frames.
	bullySight         = 400.0
	bullyGap           = 50.0
	bullyClose         = 10.0
	bullyMin, bullyMax = 120, 360

	// Picker: hold an arrow on one frame and let go on the next, so each
	// hold is a press (the rules see edges).
	pickCols = 7

	// Jungler and Kiter: within jungleNear px of a camp's home the driver
	// fights there (pressing abilities); the Jungler goes home to heal
	// below jungleLow percent of its health until it has jungleWell, and
	// takes on the meeting from level jungleMeetLvl; the Kiter rests kiteRest
	// frames after a camp it kited has reset.
	jungleNear    = 80.0
	jungleLow     = 25
	jungleWell    = 90
	jungleMeetLvl = 4
	jungleClockHP = 85 // the Jungler opens a clock only above this share of its health
	jungleStuck   = 45 // frames walking without moving before it steps aside …
	jungleNudge   = 30 // … for this many frames
	kiteRest      = 180
)
