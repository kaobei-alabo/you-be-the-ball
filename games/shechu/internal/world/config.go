package world

// The tunable numbers of the map's derived data. The geometry itself (the
// shapes, buildings, lanes and points) is map.md's and lives in its tables;
// what is here decides how the closed ground is cut into lots, where props
// stand and how strict the self-tests are.
const (
	// LaneHalfW is half a lane street's width: every lane is 160 px curb to
	// curb, centreline ±80 (map.md section 3). The MinionLane corridor uses
	// the same number.
	LaneHalfW = 80

	// MinionOff is how far off its polyline a minion may steer: 80 less
	// half a 24 px foot, so a minion's foot never leaves the street.
	MinionOff = 68
	// MinionAhead is how far ahead of its projection a minion steers.
	MinionAhead = 40
	// minionStepPx is how far the corridor test walks a minion per tick
	// (60 px/s at 60 ticks a second, rounded up).
	minionStepPx = 1.5

	// BuildingRange and HQRange are how far a building shoots, from its box
	// edge (map.md section 4).
	BuildingRange = 200
	HQRange       = 210

	// CampLeash is how far a camp chases from its home (map.md section 6).
	CampLeash = 220

	// LotMaxPx is the longest side a rectangular lot may have before it is
	// split, so that a block is several buildings, not one.
	LotMaxPx = 224
	// lotGapPx is how far a lot keeps from a diagonal or round kerb. Any
	// gap ≥ 0 keeps a lot off open cells; 1 px absorbs the rounding of its
	// corners to 1/16 px.
	lotGapPx = 1
	// lotArcPieces is how many wedges a lot near a round plaza is cut into,
	// so its facade can follow the curve.
	lotArcPieces = 24
	// lotArcGrowPx is how far beyond a circle's box the wedges reach.
	lotArcGrowPx = 32
	// lotMinArea is the smallest lot kept, in px²: smaller slivers are
	// left as plain closed ground.
	lotMinArea = 48

	// LandmarkReach is how far a landmark's lot may be from its label
	// anchor. map.md puts the anchors on lane centrelines, 80 px from either
	// curb and 80·√2 ≈ 113 px from the block corner at a bend, so the
	// architecture's 64 cannot hold; 120 is the bend corner plus a little.
	LandmarkReach = 120

	// DecoyReach is how far from its caster the 董事長立牌 is set (design.md).
	DecoyReach = 60

	// PathTolerance is how far a measured shortest path may be from map.md
	// section 8's figure, as a fraction.
	PathTolerance = 0.05
)

// Prop spacing and sizes, in px.
const (
	lampEvery   = 160 // along every lane, both curbs
	lampSet     = 7   // centre past the curb
	lampFoot    = 8
	poolInset   = 28 // a lamp's light pool, centre inside the curb
	poolSize    = 40
	signEvery   = 320 // green road signs (map.md section 2)
	signSet     = 12
	signFootW   = 16
	signFootH   = 10
	stallEvery  = 56 // 宵夜街 stalls along both edges
	stallSet    = 22 // centre past the band edge
	stallFoot   = 24
	lanternGap  = 128 // lantern strings across 宵夜街
	postSet     = 9   // a post's centre past the curb it stands behind
	postFoot    = 6
	treeEvery   = 48
	treeFoot    = 14
	binFoot     = 8
	placeTries  = 4 // nudges along the curb when a spot is taken
	placeNudge  = 8
	scooterFoot = 10
	scooterGap  = 13
	busStopW    = 40
	busStopD    = 10
)
