package sim

import (
	"math"
	"testing"
)

func TestInnerMovement(t *testing.T) {
	d := InnerSpeed / math.Sqrt2
	tests := []struct {
		name   string
		in     Input
		delta  Vec
		facing Dir8
		moving bool
	}{
		{"idle", Input{}, Vec{}, DirDown, false},
		{"right", Input{Right: true}, Vec{InnerSpeed, 0}, DirRight, true},
		{"up", Input{Up: true}, Vec{0, -InnerSpeed}, DirUp, true},
		{"diagonal up-left is not faster", Input{Up: true, Left: true}, Vec{-d, -d}, DirUpLeft, true},
		{"diagonal down-right", Input{Down: true, Right: true}, Vec{d, d}, DirDownRight, true},
		{"opposite keys cancel", Input{Left: true, Right: true}, Vec{}, DirDown, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := playing(outerAt(RoleBoss, SideLeft, 10), emp(200, 120))
			next, _ := Step(s, inputs(2, 1, tt.in))
			a := next.Actors[1]
			got := a.Pos.Sub(s.Actors[1].Pos)
			if !near(got.X, tt.delta.X) || !near(got.Y, tt.delta.Y) {
				t.Errorf("moved %v, want %v", got, tt.delta)
			}
			if a.Facing != tt.facing || a.Moving != tt.moving {
				t.Errorf("facing/moving = %v/%v, want %v/%v", a.Facing, a.Moving, tt.facing, tt.moving)
			}
		})
	}
}

func TestInnerClampedToCourt(t *testing.T) {
	in := Court.Inner
	tests := []struct {
		name string
		key  Input
		want func(Vec) bool
	}{
		{"left wall", Input{Left: true}, func(p Vec) bool { return near(p.X, in.X+BodyRadius) }},
		{"right wall", Input{Right: true}, func(p Vec) bool { return near(p.X, in.Right()-BodyRadius) }},
		{"top wall", Input{Up: true}, func(p Vec) bool { return near(p.Y, in.Y+BodyRadius) }},
		{"bottom wall", Input{Down: true}, func(p Vec) bool { return near(p.Y, in.Bottom()-BodyRadius) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := playing(emp(200, 120))
			s, _ = run(s, 400, inputs(1, 0, tt.key))
			if p := s.Actors[0].Pos; !tt.want(p) {
				t.Errorf("ended at %v", p)
			}
		})
	}
}

func TestEmployeesDoNotOverlap(t *testing.T) {
	tests := []struct {
		name   string
		actors []Actor
		frame  Frame
	}{
		{"head-on", []Actor{emp(150, 120), emp(200, 120)},
			Frame{Inputs: []Input{{Right: true}, {Left: true}}}},
		{"pushed into a wall", []Actor{emp(60, 120), emp(80, 120), emp(100, 120)},
			Frame{Inputs: []Input{{}, {}, {Left: true}}}},
		{"same spot", []Actor{emp(200, 120), emp(200, 120)}, Frame{}},
		{"crowd in a corner", []Actor{emp(50, 60), emp(60, 60), emp(50, 70), emp(70, 70)},
			Frame{Inputs: []Input{{Up: true, Left: true}, {Up: true, Left: true}, {Up: true, Left: true}, {Up: true, Left: true}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := run(playing(tt.actors...), 120, tt.frame)
			for i, a := range s.Actors {
				if !Court.Inner.Contains(a.Pos) {
					t.Errorf("actor %d left the court: %v", i, a.Pos)
				}
				for j := i + 1; j < len(s.Actors); j++ {
					if d := a.Pos.Dist(s.Actors[j].Pos); d < 2*BodyRadius-0.05 {
						t.Errorf("actors %d and %d overlap: %.3f apart", i, j, d)
					}
				}
			}
		})
	}
}

func TestOuterWalksAlongPath(t *testing.T) {
	p := Court.Out[SideLeft].Path
	s0 := p.Len() * 0.15
	s := playing(outerAt(RoleBoss, SideLeft, s0))
	next, _ := Step(s, inputs(1, 0, Input{Left: true}))
	a := next.Actors[0]
	if !near(a.PathS, s0+OuterSpeed) || a.Pos != p.At(a.PathS) {
		t.Errorf("PathS %v pos %v, want %v on path", a.PathS, a.Pos, s0+OuterSpeed)
	}
	if a.Facing != DirDownLeft || !a.Moving {
		t.Errorf("facing/moving = %v/%v, want DownLeft/true", a.Facing, a.Moving)
	}
	// ← rounds the corner but has no effect on the end line (↑↓ only).
	end, _ := run(s, 1000, inputs(1, 0, Input{Left: true}))
	if a := end.Actors[0]; p.Segment(a.PathS) != 1 || a.Moving {
		t.Errorf("holding ← ended at PathS %v (segment %d), moving %v", a.PathS, p.Segment(a.PathS), a.Moving)
	}
	// Walking back along the top strip clamps at the path's start.
	end, _ = run(s, 1000, inputs(1, 0, Input{Right: true}))
	if !near(end.Actors[0].PathS, 0) {
		t.Errorf("PathS = %v, want clamped to 0", end.Actors[0].PathS)
	}
	// Down along the end line and the bottom strip clamps at the far tip.
	end, _ = run(outerOn(SideLeft, p.Len()*0.5), 1000, inputs(1, 0, Input{Down: true}))
	end, _ = run(end, 1000, inputs(1, 0, Input{Right: true}))
	if !near(end.Actors[0].PathS, p.Len()) {
		t.Errorf("PathS = %v, want clamped to %v", end.Actors[0].PathS, p.Len())
	}
}

func outerOn(side Side, s float64) State { return playing(outerAt(RoleBoss, side, s)) }

func TestOuterCanMoveButNotFireInCountdown(t *testing.T) {
	s := playing(outerAt(RoleBoss, SideLeft, 40), emp(200, 120))
	s.Phase, s.PhaseTicks = PhaseCountdown, 2
	fire := inputs(2, 0, Input{Fire: true, Left: true})
	s1, evs := Step(s, fire)
	if s1.Actors[0].Act != ActIdle || countType[EvWindUp](evs) != 0 {
		t.Fatalf("fired during countdown: act %v events %v", s1.Actors[0].Act, evs)
	}
	if !s1.Actors[0].Moving {
		t.Error("outer actor did not move during countdown")
	}
	// Holding fire through GO must not fire: a fresh press is required.
	s2, _ := run(s1, 3, fire)
	if s2.Phase != PhasePlaying || s2.Actors[0].Act != ActIdle {
		t.Fatalf("held fire launched: phase %v act %v", s2.Phase, s2.Actors[0].Act)
	}
	s3, _ := Step(s2, Frame{})
	s4, evs := Step(s3, fire)
	if s4.Actors[0].Act != ActWindUp || countType[EvWindUp](evs) != 1 {
		t.Errorf("fresh press did not wind up: act %v events %v", s4.Actors[0].Act, evs)
	}
}
