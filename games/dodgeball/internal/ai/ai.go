// Package ai drives non-player actors by producing the same virtual key
// presses a human would [spec 7]. An AI may keep private memory (reaction
// timers, chosen target) but must take randomness only from its own seeded
// RNG so a game stays replayable.
package ai

import "github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

// Brain controls one actor. It implements control.Controller.
type Brain struct {
	self  sim.ActorID
	rng   sim.RNG
	zone  sim.Zone
	inner innerMem
	outer outerMem
}

// New returns a brain for actor self. Give each brain a distinct seed.
func New(self sim.ActorID, seed uint64) *Brain {
	return &Brain{self: self, rng: sim.NewRNG(seed)}
}

// Next implements control.Controller. It presses keys only during the
// countdown and play; in every other phase the actor is idle.
func (b *Brain) Next(s sim.State) sim.Input {
	if !active(s.Phase) || int(b.self) < 0 || int(b.self) >= len(s.Actors) {
		b.inner, b.outer = innerMem{}, outerMem{}
		return sim.Input{}
	}
	me := s.Actors[b.self]
	if me.Zone != b.zone {
		b.zone = me.Zone
		b.inner, b.outer = innerMem{}, outerMem{}
	}
	if me.Zone == sim.ZoneOuter {
		return b.nextOuter(s, me)
	}
	return b.nextInner(s, me)
}

func active(p sim.Phase) bool { return p == sim.PhaseCountdown || p == sim.PhasePlaying }
