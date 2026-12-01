package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// A launched body curls into a dodgeball [spec 17.1].
const (
	// BallSpriteR is the drawn ball's radius in px; the ball spins as if
	// it rolled along its path at this radius.
	BallSpriteR = art.BallW / 2.0
	// tuckCurlShare is the last fraction of the wind-up already shown as
	// the ball; before it, the standing pose squashes down.
	tuckCurlShare = 0.3
	tuckSquashY   = 0.45 // height lost at the deepest squash
	tuckSquashX   = 0.2  // width gained at the deepest squash
)

// Tuck is how the wind-up looks with ticksLeft of sim.WindUpTicks to go:
// the standing sprite squashed by (sx, sy) about its feet, or, near the end,
// already curled into the ball.
func Tuck(ticksLeft int) (sx, sy float64, curled bool) {
	q := 1 - float64(ticksLeft-1)/sim.WindUpTicks // 0 on the first tick
	squash := clamp01(q / (1 - tuckCurlShare))
	if q >= 1-tuckCurlShare {
		return 1, 1, true
	}
	return 1 + tuckSquashX*squash, 1 - tuckSquashY*squash, false
}

// BallSpin is the ball's rotation in radians after tick ticks of flight at
// velocity vel: it rolls, clockwise when heading right (or down when
// heading straight down), anticlockwise otherwise.
func BallSpin(tick int, vel sim.Vec) float64 {
	dir := 1.0
	if vel.X < 0 || (vel.X == 0 && vel.Y < 0) {
		dir = -1
	}
	return dir * float64(tick) * vel.Len() / BallSpriteR
}
