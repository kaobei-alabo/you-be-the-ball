package view

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestCinematicProgress(t *testing.T) {
	tests := []struct {
		ticks int
		want  float64
	}{
		{sim.CinematicTicks, 0},
		{sim.CinematicTicks / 2, 0.5},
		{0, 1},
		{-5, 1},
		{sim.CinematicTicks * 2, 0},
	}
	for _, tt := range tests {
		if got := CinematicProgress(tt.ticks); math.Abs(got-tt.want) > 0.01 {
			t.Errorf("CinematicProgress(%d) = %v, want %v", tt.ticks, got, tt.want)
		}
	}
}

// Test positions derive from the court so they hold at any resolution:
// near the left edge, near the right edge, and the centre of the inner court.
func leftVictim() sim.Vec {
	in := sim.Court.Inner
	return sim.Vec{X: in.X + 0.1*in.W, Y: in.Center().Y}
}

func rightVictim() sim.Vec {
	in := sim.Court.Inner
	return sim.Vec{X: in.X + 0.9*in.W, Y: in.Center().Y}
}

func TestNearestOutfield(t *testing.T) {
	left, tl := NearestOutfield(leftVictim())
	right, tr := NearestOutfield(rightVictim())
	if left != sim.SideLeft || right != sim.SideRight {
		t.Errorf("sides = %v, %v", left, right)
	}
	for _, c := range []struct {
		side sim.Side
		p    sim.Vec
	}{{left, tl}, {right, tr}} {
		path := sim.Court.Out[c.side].Path
		if path.At(path.Nearest(c.p)).Dist(c.p) > 1e-6 {
			t.Errorf("target %+v is not on the %v path", c.p, c.side)
		}
	}
}

func TestPoseStartsOffscreenAndUndimmed(t *testing.T) {
	for _, victim := range []sim.Vec{leftVictim(), rightVictim()} {
		p := CinematicPose(0, victim)
		if p.Dim != 0 || p.Carrying {
			t.Errorf("start pose = %+v", p)
		}
		if p.Dog.X > -art.DogW/2 && p.Dog.X < sim.ScreenW+art.DogW/2 {
			t.Errorf("dog starts on screen at %v", p.Dog)
		}
		if p.Victim != victim {
			t.Errorf("victim moved before pickup: %+v", p.Victim)
		}
	}
}

func TestPoseDogMovesTowardTarget(t *testing.T) {
	victim := leftVictim() // nearest outfield is left → dog heads left
	side, _ := NearestOutfield(victim)
	if side != sim.SideLeft {
		t.Fatal("test setup")
	}
	prev := CinematicPose(0, victim).Dog.X
	for p := 0.05; p <= 1.0001; p += 0.05 {
		cur := CinematicPose(p, victim)
		if !cur.DogFacesLeft {
			t.Fatalf("dog should face left at %v", p)
		}
		if cur.Dog.X > prev+1e-9 {
			t.Fatalf("dog moved backwards at %v: %v > %v", p, cur.Dog.X, prev)
		}
		prev = cur.Dog.X
	}
}

func TestPosePickupAndEnd(t *testing.T) {
	victim := rightVictim()
	pick := CinematicPose(PickupAt+0.001, victim)
	if !pick.Carrying || pick.Victim.Dist(victim) > mouthDist/2 {
		t.Errorf("pickup pose = %+v", pick)
	}
	before := CinematicPose(PickupAt-0.01, victim)
	if before.Carrying {
		t.Error("carrying before pickup")
	}
	side, target := NearestOutfield(victim)
	end := CinematicPose(1, victim)
	if side != sim.SideRight || end.Victim.Dist(target) > 1e-6 || end.Dim != 0 || !end.Carrying {
		t.Errorf("end pose = %+v target=%+v", end, target)
	}
}

func TestPoseDimRampsAndHolds(t *testing.T) {
	v := sim.Court.Inner.Center()
	if d := CinematicPose(0.5, v).Dim; d != 1 {
		t.Errorf("mid dim = %v, want 1", d)
	}
	if a, b := CinematicPose(0.03, v).Dim, CinematicPose(0.06, v).Dim; !(a > 0 && b > a && b <= 1) {
		t.Errorf("fade-in not monotone: %v %v", a, b)
	}
}
