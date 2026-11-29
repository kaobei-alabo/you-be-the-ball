package sim

import (
	"reflect"
	"testing"
)

func TestWindUpThenLaunch(t *testing.T) {
	p := Court.Out[SideLeft].Path
	s := playing(outerAt(RoleBoss, SideLeft, p.Len()*0.15))
	dir := s.Actors[0].Facing.Vec()
	s, evs := Step(s, inputs(1, 0, Input{Fire: true}))
	if s.Actors[0].Act != ActWindUp || !reflect.DeepEqual(evs, []Event{EvWindUp{Actor: 0, Dir: dir}}) {
		t.Fatalf("press: act %v events %v", s.Actors[0].Act, evs)
	}
	start := s.Actors[0].Pos
	walk := inputs(1, 0, Input{Left: true})
	for i := 1; i < WindUpTicks; i++ {
		s, evs = Step(s, walk)
		if s.Actors[0].Act != ActWindUp || len(evs) != 0 {
			t.Fatalf("wind-up tick %d: act %v events %v", i, s.Actors[0].Act, evs)
		}
	}
	if s.Actors[0].Pos != start || s.Actors[0].Facing.Vec() != dir {
		t.Error("actor moved or re-aimed during wind-up")
	}
	s, evs = Step(s, walk)
	a := s.Actors[0]
	if a.Act != ActFlying || a.Vel != dir.Scale(DefaultRules().BallSpeed) {
		t.Fatalf("after wind-up: act %v vel %v", a.Act, a.Vel)
	}
	if !reflect.DeepEqual(evs, []Event{EvLaunch{Actor: 0, Dir: dir}}) {
		t.Errorf("events = %v", evs)
	}
	// Straight down from the left top strip lands in the left bottom strip.
	s, e, _ := runUntil(t, s, Frame{}, 200, func(e Event) bool {
		return isType[EvLand](e) || isType[EvOutOfBounds](e)
	})
	if !reflect.DeepEqual(e, EvLand{Actor: 0, Side: SideLeft}) {
		t.Errorf("outcome = %v, want land left", e)
	}
	if b := s.Actors[0]; b.Act != ActRecover || b.Side != SideLeft || b.Pos != p.At(b.PathS) {
		t.Errorf("after landing: %+v", b)
	}
}

func TestFlightOutcomes(t *testing.T) {
	// Positions derive from Court (left / middle-gap / right thirds) so the
	// cases stay meaningful when the layout is rescaled.
	in := Court.Inner
	leftX, midX, rightX := in.X+Court.Third/2, in.Center().X, in.Right()-Court.Third/2
	cy := in.Center().Y
	tests := []struct {
		name     string
		ball     Actor
		want     Event
		wantSide Side
	}{
		{"lands on the far side", ball(SideLeft, Vec{midX, cy}, Vec{1, 0}, true),
			EvLand{Actor: 0, Side: SideRight}, SideRight},
		{"lands back on own side", ball(SideLeft, Vec{in.X + 12, cy}, Vec{-1, 0}, true),
			EvLand{Actor: 0, Side: SideLeft}, SideLeft},
		{"lands via top edge in a side third", ball(SideRight, Vec{rightX, in.Y + 4}, Vec{0, -1}, true),
			EvLand{Actor: 0, Side: SideRight}, SideRight},
		{"out of bounds respawns on the other side", ball(SideLeft, Vec{midX, in.Bottom() - 4}, Vec{0, 1}, true),
			EvOutOfBounds{Actor: 0, Respawn: SideRight}, SideRight},
		{"out of bounds from right respawns left", ball(SideRight, Vec{midX, in.Y + 4}, Vec{0, -1}, true),
			EvOutOfBounds{Actor: 0, Respawn: SideLeft}, SideLeft},
		{"ball that never enters is out of bounds", ball(SideLeft, Vec{in.X - bandW + 4, in.Y - bandW + 2}, Vec{-1, -1}, false),
			EvOutOfBounds{Actor: 0, Respawn: SideRight}, SideRight},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := playing(tt.ball, emp(leftX, cy)) // bystander off every path
			s, e, _ := runUntil(t, s, Frame{}, 300, func(e Event) bool {
				return isType[EvLand](e) || isType[EvOutOfBounds](e) || isType[EvHit](e)
			})
			if !reflect.DeepEqual(e, tt.want) {
				t.Fatalf("outcome = %v, want %v", e, tt.want)
			}
			b := s.Actors[0]
			path := Court.Out[tt.wantSide].Path
			if b.Zone != ZoneOuter || b.Side != tt.wantSide || b.Act != ActRecover ||
				b.ActTicks != RecoverTicks || b.Pos != path.At(b.PathS) || b.Vel != (Vec{}) {
				t.Errorf("after outcome: %+v", b)
			}
			s, _ = run(s, RecoverTicks, Frame{})
			if s.Actors[0].Act != ActIdle {
				t.Errorf("act after recover = %v, want Idle", s.Actors[0].Act)
			}
		})
	}
}

func TestBallHitsFirstEmployeeOnPath(t *testing.T) {
	// The farther employee has the lower ID, so ID order cannot fake the result.
	s := playing(emp(250, 100), emp(150, 100), ball(SideLeft, Vec{60, 100}, Vec{1, 0}, true))
	_, e, _ := runUntil(t, s, Frame{}, 100, func(e Event) bool { return isType[EvHit](e) })
	if hit := e.(EvHit).Hit; hit.Victim != 1 || hit.By != 2 {
		t.Errorf("hit = %+v, want victim 1 by 2", hit)
	}
}

func TestBallMissesEmployeeOutOfLine(t *testing.T) {
	off := ContactRadius + 0.5
	s := playing(emp(200, 100+off), ball(SideLeft, Vec{60, 100}, Vec{1, 0}, true))
	_, e, _ := runUntil(t, s, Frame{}, 200, func(e Event) bool {
		return isType[EvHit](e) || isType[EvLand](e)
	})
	if !isType[EvLand](e) {
		t.Errorf("outcome = %v, want a miss", e)
	}
}

func TestBallHitsAtContactRadius(t *testing.T) {
	// The ball is dodgeball-sized: a body just inside ContactRadius of the
	// line is hit, one that a full-body ball would still have clipped is not.
	if ContactRadius >= 2*HitRadius {
		t.Fatalf("ContactRadius %v should be below the old body-vs-body %v", ContactRadius, 2*HitRadius)
	}
	for _, tt := range []struct {
		off  float64
		want bool
	}{{ContactRadius - 0.5, true}, {ContactRadius + 0.5, false}} {
		s := playing(emp(200, 100+tt.off), ball(SideLeft, Vec{60, 100}, Vec{1, 0}, true))
		_, e, _ := runUntil(t, s, Frame{}, 200, func(e Event) bool {
			return isType[EvHit](e) || isType[EvLand](e)
		})
		if got := isType[EvHit](e); got != tt.want {
			t.Errorf("offset %.1f: hit = %v, want %v", tt.off, got, tt.want)
		}
	}
}

func TestBossAndBallsAreNeverHit(t *testing.T) {
	// Two balls cross each other and fly over the boss on the right end line.
	// Positions derive from Court so the test survives layout changes: ball
	// 2 drops through the right third, where the bottom edge is outfield.
	in := Court.Inner
	p := Court.Out[SideRight].Path
	boss := outerAt(RoleBoss, SideRight, p.Nearest(Vec{in.Right() + bandW/2, in.Center().Y}))
	crossX := in.Right() - Court.Third/2
	s := playing(
		boss,
		ball(SideLeft, Vec{crossX - Court.Third/2, in.Center().Y}, Vec{1, 0}, true),
		ball(SideLeft, Vec{crossX, in.Y + 1}, Vec{0, 1}, true),
	)
	s, evs := run(s, 60, Frame{})
	if n := countType[EvHit](evs); n != 0 {
		t.Fatalf("got %d hits, want none", n)
	}
	if n := countType[EvLand](evs); n != 2 {
		t.Errorf("got %d landings, want 2", n)
	}
	if s.Phase != PhasePlaying {
		t.Errorf("phase = %v", s.Phase)
	}
}

func TestHitStopFreezesOtherBalls(t *testing.T) {
	s := hitSetup(ball(SideRight, Vec{300, 60}, Vec{0, 1}, true), emp(200, 180))
	s, _ = Step(s, Frame{})
	pos := s.Actors[2].Pos
	s, _ = run(s, HitStopTicks-1, Frame{})
	if s.Actors[2].Pos != pos {
		t.Errorf("other ball moved during hit-stop: %v → %v", pos, s.Actors[2].Pos)
	}
}
