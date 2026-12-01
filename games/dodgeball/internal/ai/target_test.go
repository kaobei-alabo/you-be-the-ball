package ai

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestTargetWeightFormula(t *testing.T) {
	tests := []struct{ d, want float64 }{
		{0, 1}, {TargetFalloff, 0.5}, {2 * TargetFalloff, 0.2},
	}
	for _, tt := range tests {
		if got := targetWeight(tt.d); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("targetWeight(%v) = %v, want %v", tt.d, got, tt.want)
		}
	}
}

func TestPickWeightedEdgeCases(t *testing.T) {
	rng := sim.NewRNG(1)
	if got := pickWeighted(&rng, nil); got != -1 {
		t.Errorf("empty = %d, want -1", got)
	}
	if got := pickWeighted(&rng, []float64{0, 0}); got != -1 {
		t.Errorf("all zero = %d, want -1", got)
	}
	if got := pickWeighted(&rng, []float64{0, 5}); got != 1 {
		t.Errorf("only nonzero = %d, want 1", got)
	}
}

func TestChooseTargetDistribution(t *testing.T) {
	from := sim.Vec{X: 100, Y: 100}
	s := stateOf(
		outerAt(sim.SideLeft, 0),
		inner(sim.Vec{X: 100, Y: 100}),                   // d=0  -> w=1
		inner(sim.Vec{X: 100 + TargetFalloff, Y: 100}),   // d=R  -> w=0.5
		inner(sim.Vec{X: 100 + 2*TargetFalloff, Y: 100}), // d=2R -> w=0.2
	)
	rng := sim.NewRNG(42)
	counts := map[sim.ActorID]int{}
	const n = 20000
	for i := 0; i < n; i++ {
		id, ok := chooseTarget(&rng, s, from)
		if !ok {
			t.Fatal("no target")
		}
		counts[id]++
	}
	total := 1.0 + 0.5 + 0.2
	for id, w := range map[sim.ActorID]float64{1: 1, 2: 0.5, 3: 0.2} {
		got, want := float64(counts[id])/n, w/total
		if math.Abs(got-want) > 0.02 {
			t.Errorf("actor %d picked %.3f of the time, want %.3f", id, got, want)
		}
	}
	if counts[0] != 0 {
		t.Error("an outfield actor was chosen as target")
	}
}

func TestChooseTargetNoInner(t *testing.T) {
	rng := sim.NewRNG(1)
	if _, ok := chooseTarget(&rng, stateOf(outerAt(sim.SideLeft, 0)), sim.Vec{}); ok {
		t.Error("expected no target")
	}
}
