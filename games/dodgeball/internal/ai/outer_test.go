package ai

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// shot records one launch seen by the mini simulator.
type shot struct {
	tick     int
	prevHeld bool
	origin   sim.Vec
	dir      sim.Vec
}

// runOuter drives an outfield brain against a static inner target with a
// minimal stand-in for Step (walk + fire edge), returning launches.
func runOuter(b *Brain, me sim.Actor, others []sim.Actor, ticksN int, phase sim.Phase) ([]shot, []sim.Input) {
	var shots []shot
	var inputs []sim.Input
	prev := false
	s := stateOf(append([]sim.Actor{me}, others...)...)
	s.Phase = phase
	for tick := 0; tick < ticksN; tick++ {
		s.Tick = tick
		s.Actors[0] = me
		in := b.Next(s)
		inputs = append(inputs, in)
		move, face := sim.OuterIntent(me.Side, me.PathS, in)
		if in.Fire && !prev && me.Act == sim.ActIdle {
			shots = append(shots, shot{tick, prev, me.Pos, face.Vec()})
			me.Act, me.ActTicks = sim.ActWindUp, sim.WindUpTicks
			prev = in.Fire
			continue
		}
		if me.Act == sim.ActWindUp { // the test ends after the first launch
			me.Act = sim.ActIdle
		}
		prev = in.Fire
		me.PrevFire = prev
		if me.Act == sim.ActIdle && move != 0 {
			me.PathS += float64(move) * sim.OuterSpeed
			me.Pos = sim.Court.Out[me.Side].Path.At(me.PathS)
		}
	}
	return shots, inputs
}

func missDistance(sh shot, target sim.Vec) float64 {
	rel := target.Sub(sh.origin)
	return math.Abs(rel.X*sh.dir.Y-rel.Y*sh.dir.X) + math.Min(0, rel.Dot(sh.dir))*1000
}

func TestOuterFiresCleanEdgeAtAlignableTarget(t *testing.T) {
	target := inner(sim.Vec{X: 250, Y: 110})
	for seed := uint64(1); seed <= 20; seed++ {
		me := outerAt(sim.SideLeft, 20)
		shots, inputs := runOuter(New(0, seed), me, []sim.Actor{target}, 1200, sim.PhasePlaying)
		if len(shots) == 0 {
			t.Fatalf("seed %d: never fired", seed)
		}
		if shots[0].prevHeld {
			t.Fatalf("seed %d: Fire was not a false->true edge", seed)
		}
		// No two consecutive Fire ticks: it always releases between shots.
		for i := 1; i < len(inputs); i++ {
			if inputs[i].Fire && inputs[i-1].Fire {
				t.Fatalf("seed %d: Fire held for two ticks at %d", seed, i)
			}
		}
		if d := missDistance(shots[0], target.Pos); d > AimErrorPx+FireTolerancePx+2 {
			t.Errorf("seed %d: shot misses target by %.1f px", seed, d)
		}
	}
}

func TestOuterWalksWhenNotAligned(t *testing.T) {
	target := inner(sim.Vec{X: 300, Y: 100})
	me := outerAt(sim.SideLeft, 0)
	s := stateOf(me, target)
	in := New(0, 3).Next(s)
	if in.Fire {
		t.Error("fired while unaligned")
	}
	if move, _ := sim.OuterIntent(me.Side, me.PathS, in); move == 0 {
		t.Errorf("did not walk towards a firing spot: %+v", in)
	}
}

func TestOuterDoesNotFireInCountdown(t *testing.T) {
	target := inner(sim.Vec{X: 250, Y: 110})
	shots, _ := runOuter(New(0, 5), outerAt(sim.SideLeft, 20), []sim.Actor{target}, 1200, sim.PhaseCountdown)
	if len(shots) != 0 {
		t.Error("fired during countdown")
	}
}

func TestOuterIdleWithoutTargets(t *testing.T) {
	s := stateOf(outerAt(sim.SideRight, 50))
	if in := New(0, 1).Next(s); in != (sim.Input{}) {
		t.Errorf("input = %+v, want none", in)
	}
}

func TestOuterReleasesTargetWhenItLeavesInner(t *testing.T) {
	a, b := inner(sim.Vec{X: 250, Y: 110}), inner(sim.Vec{X: 300, Y: 150})
	br := New(0, 9)
	s := stateOf(outerAt(sim.SideLeft, 20), a, b)
	br.Next(s)
	first := br.outer.target
	s.Actors[first].Zone = sim.ZoneOuter
	br.Next(s)
	if !br.outer.hasTarget || br.outer.target == first {
		t.Errorf("target not re-drawn after leaving: %+v", br.outer)
	}
}

func TestOuterGivesUpTargetWithoutSpot(t *testing.T) {
	br := New(0, 2)
	s := stateOf(outerAt(sim.SideLeft, 20), inner(sim.Vec{X: 250, Y: 110}))
	br.Next(s)
	br.outer.hasGoal = false
	br.outer.noSpot = ticks(NoSpotTimeoutSec)
	br.Next(s)
	if br.outer.noSpot >= ticks(NoSpotTimeoutSec) {
		t.Error("noSpot counter not reset by re-draw")
	}
}

func TestOuterIdleDuringWindUp(t *testing.T) {
	me := outerAt(sim.SideLeft, 20)
	me.Act = sim.ActWindUp
	s := stateOf(me, inner(sim.Vec{X: 250, Y: 110}))
	if in := New(0, 1).Next(s); in != (sim.Input{}) {
		t.Errorf("input during wind-up = %+v", in)
	}
}

func TestOuterMovingTargetPrediction(t *testing.T) {
	still := inner(sim.Vec{X: 200, Y: 100})
	moving := still
	moving.Moving, moving.Facing = true, sim.DirRight
	from := sim.Vec{X: 40, Y: 36}
	p0 := predictPos(still, from, sim.Vec{}, 0, sim.DefaultRules().BallSpeed)
	p1 := predictPos(moving, from, sim.Vec{}, 0, sim.DefaultRules().BallSpeed)
	if p1.X <= p0.X {
		t.Errorf("moving target not led: %v vs %v", p1, p0)
	}
}

func TestWalkKeysAreHonouredBySim(t *testing.T) {
	for _, side := range []sim.Side{sim.SideLeft, sim.SideRight} {
		path := sim.Court.Out[side].Path
		for s := 0.0; s <= path.Len(); s += 5 {
			for _, m := range []int{-1, 1} {
				in := walkKeys(side, s, m)
				if mv, _ := sim.OuterIntent(side, s, in); mv != m {
					t.Fatalf("side %v s=%.0f m=%d: sim moves %d", side, s, m, mv)
				}
			}
		}
	}
}

// TestOuterFiresAtPacingTarget: a target that never stops walking must still
// be shot at promptly. Regression for the wait timer restarting every time
// the firing spot moved (bosses stalled 20+ s at the start of a match).
func TestOuterFiresAtPacingTarget(t *testing.T) {
	const limitSec = 4
	for seed := uint64(1); seed <= 20; seed++ {
		s, err := sim.New(sim.Setup{Seed: seed, Roles: []sim.Role{sim.RoleBoss, sim.RoleEmployee}, P1: 1})
		if err != nil {
			t.Fatal(err)
		}
		boss := New(0, seed)
		fired := false
		for tick := 0; tick < sim.CountdownTicks+limitSec*sim.TPS && !fired; tick++ {
			pace := sim.Input{Left: (tick/60)%2 == 0, Right: (tick/60)%2 == 1}
			var evs []sim.Event
			s, evs = sim.Step(s, sim.Frame{Inputs: []sim.Input{boss.Next(s), pace}})
			for _, e := range evs {
				if l, ok := e.(sim.EvLaunch); ok && l.Actor == 0 {
					fired = true
				}
			}
		}
		if !fired {
			t.Errorf("seed %d: boss did not launch within %ds of play at a pacing target", seed, limitSec)
		}
	}
}

// The wait before a throw counts only Playing time, so a target locked during
// the countdown does not make every outfielder throw the instant play starts.
func TestOuterWaitStartsAtGo(t *testing.T) {
	target := inner(sim.Vec{X: 250, Y: 110})
	for seed := uint64(1); seed <= 20; seed++ {
		b := New(0, seed)
		s := stateOf(outerAt(sim.SideLeft, 20), target)
		s.Phase = sim.PhaseCountdown
		for tick := 0; tick < sim.CountdownTicks; tick++ {
			s.Tick = tick
			b.Next(s)
		}
		s.Phase = sim.PhasePlaying
		for i := 0; i < ticks(WaitMinSec)-1; i++ { // the last wait tick may fire
			s.Tick = sim.CountdownTicks + i
			if b.Next(s).Fire {
				t.Fatalf("seed %d: fired %d ticks after GO, before the %.1f s minimum wait", seed, i, WaitMinSec)
			}
		}
	}
}
