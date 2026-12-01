package ai

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func ballAt(p, v sim.Vec) sim.Actor {
	return sim.Actor{Role: sim.RoleBoss, Zone: sim.ZoneOuter, Pos: p, Vel: v, Act: sim.ActFlying, OutDay: -1}
}

func threatState(tick int) sim.State {
	s := stateOf(
		inner(sim.Vec{X: 240, Y: 122}),
		ballAt(sim.Vec{X: 140, Y: 122}, sim.Vec{X: sim.DefaultRules().BallSpeed}),
	)
	s.Tick = tick
	return s
}

func TestInnerDodgesBallHeadingAtIt(t *testing.T) {
	dodged := 0
	const seeds = 200
	for seed := uint64(1); seed <= seeds; seed++ {
		in := New(0, seed).Next(threatState(0))
		if hasVertical(in) {
			dodged++
		}
	}
	rate := float64(dodged) / seeds
	// Dodges most of the time, but the deliberate miss rate lets some through.
	if rate < 0.6 || rate > 0.95 {
		t.Errorf("dodge rate = %.2f, want within [0.6, 0.95]", rate)
	}
}

func TestInnerDoesNotReactBeforeReactionTime(t *testing.T) {
	for seed := uint64(1); seed <= 50; seed++ {
		b := New(0, seed)
		calm := stateOf(inner(sim.Vec{X: 240, Y: 122}))
		first := b.Next(calm)
		for tick := 1; tick < ticks(ReactMinSec); tick++ {
			if got := b.Next(threatState(tick)); got != first {
				t.Fatalf("seed %d tick %d reacted early: %+v vs %+v", seed, tick, got, first)
			}
		}
	}
}

func TestInnerReactsAfterReactionTime(t *testing.T) {
	reacted := 0
	for seed := uint64(1); seed <= 100; seed++ {
		b := New(0, seed)
		b.Next(stateOf(inner(sim.Vec{X: 240, Y: 122})))
		if hasVertical(b.Next(threatState(ticks(ReactMaxSec) + 1))) {
			reacted++
		}
	}
	if reacted < 60 {
		t.Errorf("only %d/100 reacted after the reaction time", reacted)
	}
}

func TestInnerUsesCoworkerAsCover(t *testing.T) {
	cover := inner(sim.Vec{X: 200, Y: 122})
	s := stateOf(inner(sim.Vec{X: 240, Y: 122}), ballAt(sim.Vec{X: 100, Y: 122}, sim.Vec{X: sim.DefaultRules().BallSpeed}), cover)
	others := innerPositions(s, 0)
	ths := withCover(threatsOf(s, 0), others)
	if clear, _ := trajectory(s.Actors[0].Pos, stay, others, ths); clear < DodgeClearance {
		t.Errorf("standing behind a coworker should be safe, clearance %.1f", clear)
	}
}

func TestInnerDodgesWindUp(t *testing.T) {
	wind := sim.Actor{Role: sim.RoleBoss, Zone: sim.ZoneOuter, Pos: sim.Vec{X: 100, Y: 122},
		Facing: sim.DirRight, Act: sim.ActWindUp, ActTicks: sim.WindUpTicks, OutDay: -1}
	ths := threatsOf(stateOf(inner(sim.Vec{X: 240, Y: 122}), wind), 0)
	if len(ths) != 1 || ths[0].delay != sim.WindUpTicks {
		t.Fatalf("wind-up threat not detected: %+v", ths)
	}
	if got := dodge(sim.Vec{X: 240, Y: 122}, nil, ths); !hasVertical(got) {
		t.Errorf("dodge = %+v, want vertical movement", got)
	}
}

func TestInnerIdleStaysInsideCourt(t *testing.T) {
	b := New(0, 7)
	pos := sim.Vec{X: 240, Y: 122}
	for tick := 0; tick < 6000; tick++ {
		s := stateOf(inner(pos))
		s.Tick = tick
		in := b.Next(s)
		if in.Fire {
			t.Fatal("inner AI pressed Fire")
		}
		d, ok := sim.DirFromInput(in)
		if ok {
			pos = sim.Court.Inner.Clamp(pos.Add(d.Vec().Scale(sim.InnerSpeed)), sim.BodyRadius)
		}
		if !sim.Court.Inner.Contains(pos) {
			t.Fatalf("left the court at %v", pos)
		}
	}
	c := sim.Court.Inner.Center()
	if pos.Dist(c) > WanderRangeX+WanderRangeY+20 {
		t.Errorf("drifted far from centre: %v", pos)
	}
}

func TestDodgeBlockedByWallPicksOtherWay(t *testing.T) {
	pos := sim.Vec{X: 300, Y: sim.Court.Inner.Y + sim.BodyRadius}
	ths := []threat{{pos: sim.Vec{X: 200, Y: pos.Y}, vel: sim.Vec{X: sim.DefaultRules().BallSpeed}, end: 1e9}}
	got := dodge(pos, nil, ths)
	if got.Up {
		t.Errorf("tried to dodge into the wall: %+v", got)
	}
	if !got.Down {
		t.Errorf("dodge = %+v, want Down", got)
	}
}

func TestKeysToward(t *testing.T) {
	if got := keysToward(sim.Vec{X: 1, Y: 1}); got != (sim.Input{}) {
		t.Errorf("tiny vector = %+v, want none", got)
	}
	if got := keysToward(sim.Vec{X: 50, Y: -50}); !got.Right || !got.Up {
		t.Errorf("diagonal = %+v", got)
	}
}
