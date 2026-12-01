package view

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestTuckSquashesThenCurls(t *testing.T) {
	sx, sy, curled := Tuck(sim.WindUpTicks) // first wind-up tick
	if curled || sy >= 1 || sx <= 1 {
		t.Errorf("start: sx %.2f sy %.2f curled %v, want a slight squash", sx, sy, curled)
	}
	prevSY := sy
	for left := sim.WindUpTicks - 1; left >= 1; left-- {
		_, sy, curled = Tuck(left)
		if curled {
			break
		}
		if sy > prevSY {
			t.Errorf("ticks left %d: squash relaxed %.2f → %.2f", left, prevSY, sy)
		}
		prevSY = sy
	}
	if _, _, curled := Tuck(1); !curled {
		t.Error("last wind-up tick should already show the ball")
	}
}

func TestBallSpinRollsWithTravel(t *testing.T) {
	right, left := sim.Vec{X: 10}, sim.Vec{X: -10}
	if a, b := BallSpin(10, right), BallSpin(11, right); b <= a {
		t.Errorf("rolling right should spin clockwise: %.2f → %.2f", a, b)
	}
	if a, b := BallSpin(10, left), BallSpin(11, left); b >= a {
		t.Errorf("rolling left should spin anticlockwise: %.2f → %.2f", a, b)
	}
	// One tick of travel turns the ball by distance / radius (it rolls).
	want := right.Len() / BallSpriteR
	if got := BallSpin(1, right) - BallSpin(0, right); math.Abs(got-want) > 1e-9 {
		t.Errorf("spin per tick = %.3f, want %.3f", got, want)
	}
}
