package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestSummarize(t *testing.T) {
	s := sim.State{Actors: []sim.Actor{
		{Role: sim.RoleBoss, Zone: sim.ZoneOuter, Hits: 1, OutDay: -1}, // 0
		{Zone: sim.ZoneInner, OutDay: -1},                              // 1 survivor
		{Zone: sim.ZoneOuter, OutDay: 30, Hits: 3},                     // 2 out day 30
		{Zone: sim.ZoneOuter, OutDay: 40, Hits: 0},                     // 3 out earlier
		{Zone: sim.ZoneInner, OutDay: -1},                              // 4 survivor
		{Zone: sim.ZoneOuter, OutDay: 30, Hits: 3},                     // 5 tie with 2
	}}
	sum := Summarize(s)

	if len(sum.Survivors) != 2 || sum.Survivors[0] != 1 || sum.Survivors[1] != 4 {
		t.Errorf("survivors = %v", sum.Survivors)
	}
	wantOut := []OutEntry{{3, 40}, {2, 30}, {5, 30}}
	if len(sum.Out) != len(wantOut) {
		t.Fatalf("out = %v", sum.Out)
	}
	for i, w := range wantOut {
		if sum.Out[i] != w {
			t.Errorf("out[%d] = %v, want %v", i, sum.Out[i], w)
		}
	}
	wantHits := []HitEntry{{2, 3}, {5, 3}, {0, 1}, {3, 0}}
	if len(sum.Hits) != len(wantHits) {
		t.Fatalf("hits = %v", sum.Hits)
	}
	for i, w := range wantHits {
		if sum.Hits[i] != w {
			t.Errorf("hits[%d] = %v, want %v", i, sum.Hits[i], w)
		}
	}
}

func TestFxObserve(t *testing.T) {
	prev := sim.State{Actors: []sim.Actor{{}, {Pos: sim.Vec{X: 7, Y: 9}}}}
	hit := sim.HitInfo{Victim: 1}
	fx := Fx{}.Observe(prev, []sim.Event{sim.EvHit{Hit: hit}, sim.EvCinematic{Hit: hit, Skippable: true}, sim.EvGo{}})
	if !fx.HasHitPos || fx.HitPos != (sim.Vec{X: 7, Y: 9}) {
		t.Errorf("hit pos = %+v", fx)
	}
	if !fx.Skippable || fx.GoTicks != GoShowTicks {
		t.Errorf("fx = %+v", fx)
	}
	if got := fx.Tick().GoTicks; got != GoShowTicks-1 {
		t.Errorf("tick -> %d", got)
	}
	if got := (Fx{}).Tick().GoTicks; got != 0 {
		t.Errorf("tick below zero: %d", got)
	}
}

func TestFxObserveIgnoresBadVictim(t *testing.T) {
	fx := Fx{}.Observe(sim.State{}, []sim.Event{sim.EvHit{Hit: sim.HitInfo{Victim: 5}}})
	if fx.HasHitPos {
		t.Error("out-of-range victim must not set a hit position")
	}
}
