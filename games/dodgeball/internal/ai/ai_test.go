package ai

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestZeroInputOutsideActivePhases(t *testing.T) {
	for _, ph := range []sim.Phase{sim.PhaseHitStop, sim.PhaseCinematic, sim.PhaseOver} {
		for _, actors := range [][]sim.Actor{
			{inner(sim.Vec{X: 240, Y: 122}), ballAt(sim.Vec{X: 140, Y: 122}, sim.Vec{X: 6})},
			{outerAt(sim.SideLeft, 20), inner(sim.Vec{X: 250, Y: 110})},
		} {
			s := stateOf(actors...)
			s.Phase = ph
			if in := New(0, 1).Next(s); in != (sim.Input{}) {
				t.Errorf("phase %v: input %+v, want none", ph, in)
			}
		}
	}
}

func TestInvalidSelfIsIdle(t *testing.T) {
	if in := New(5, 1).Next(stateOf(inner(sim.Vec{X: 240, Y: 122}))); in != (sim.Input{}) {
		t.Errorf("input = %+v", in)
	}
}

func TestDeterministic(t *testing.T) {
	states := []sim.State{threatState(0), threatState(10), threatState(40)}
	for _, mk := range []func(i int) sim.State{
		func(i int) sim.State { return states[i%3] },
		func(i int) sim.State {
			s := stateOf(outerAt(sim.SideLeft, float64(i)), inner(sim.Vec{X: 250, Y: 110}))
			s.Tick = i
			return s
		},
	} {
		a, b := New(0, 99), New(0, 99)
		for i := 0; i < 300; i++ {
			s := mk(i)
			if ia, ib := a.Next(s), b.Next(s); ia != ib {
				t.Fatalf("tick %d diverged: %+v vs %+v", i, ia, ib)
			}
		}
	}
}

func TestZoneChangeResetsMemory(t *testing.T) {
	b := New(0, 4)
	b.Next(stateOf(inner(sim.Vec{X: 240, Y: 122})))
	s := stateOf(outerAt(sim.SideLeft, 20), inner(sim.Vec{X: 250, Y: 110}))
	b.Next(s)
	if b.inner.started {
		t.Error("inner memory survived zone change")
	}
}
