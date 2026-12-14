package phys

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// The tunable numbers of movement (architecture 4.4). Distances are in
// 1/16 px (world.Sub).
const (
	// MaxDynamic is how many dynamic solid boxes there can be: the two
	// copiers and the two clocks while they live.
	MaxDynamic = 4

	// slideRetry: when a slide moves less than this share of the asked
	// move, the ±45° turns are tried too.
	slideRetry = 0.5

	// kerbProbe: a ±45° turn is taken only if the foot is free this far
	// along both axes of the turn, which is true beside a diagonal kerb's
	// stair steps (one cell) and false facing a straight wall.
	kerbProbe = world.MaskCell * world.Sub

	// The Place spiral: rings every spiralStep out to spiralMax, in the 16
	// directions of spiralDirs (place.go), in a fixed mirror-invariant
	// order. farMax is the wider search used only when from is not free.
	spiralStep = 4 * world.Sub
	spiralMax  = 48 * world.Sub
	farMax     = 256 * world.Sub

	// lineStep is the length of one hull in LineClear.
	lineStep = 8 * world.Sub

	// Soft separation: push this share of the overlap, at most sepMax a
	// tick (Push, ClampPush).
	sepShare = 0.5
	sepMax   = 2 * world.Sub

	// maxMove is the longest component a single Slide or Sweep is asked
	// to make; a longer move is shortened along its own direction. Nothing
	// longer than the map can be free, so this changes no result and keeps
	// every sum far from int32 overflow.
	maxMove = world.WorldW * world.Sub
)
