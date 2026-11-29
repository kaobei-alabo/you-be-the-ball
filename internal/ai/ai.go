// Package ai drives non-player actors by producing the same virtual key
// presses a human would [spec 7]. An AI may keep private memory (reaction
// timers, chosen target) but must take randomness only from its own seeded
// RNG so a game stays replayable.
package ai

import "you-be-the-ball-cpn/internal/sim"

// Brain controls one actor. It implements control.Controller.
type Brain struct {
	self sim.ActorID
	rng  sim.RNG
}

// New returns a brain for actor self. Give each brain a distinct seed.
func New(self sim.ActorID, seed uint64) *Brain {
	return &Brain{self: self, rng: sim.NewRNG(seed)}
}

// Next implements control.Controller.
//
// TODO(agent-ai): spec §7 — inner dodging (7.1) and outer attacking (7.2),
// switching on s.Actors[b.self].Zone. Until then the actor stands still.
func (b *Brain) Next(s sim.State) sim.Input {
	return sim.Input{}
}
