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

	// Picker: hold an arrow on one frame and let go on the next, so each
	// hold is a press (the rules see edges).
	pickCols = 7
)
