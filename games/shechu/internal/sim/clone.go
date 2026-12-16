package sim

import (
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Clone is a deep copy, for mirror and replay tests: stepping the copy
// never changes the original. The Space is copied too, since it holds the
// match's dynamic boxes; the world under it is shared, being immutable.
func (s *State) Clone() *State {
	c := *s
	sp := *s.Space
	c.Space = &sp
	c.Minions = slices.Clone(s.Minions)
	c.Missiles = slices.Clone(s.Missiles)
	c.Zones = slices.Clone(s.Zones)
	c.Hits = slices.Clone(s.Hits)
	c.Drops = slices.Clone(s.Drops)
	c.Later = slices.Clone(s.Later)
	c.ev = slices.Clone(s.ev)
	c.dead = slices.Clone(s.dead)
	c.pans = slices.Clone(s.pans)
	c.snap, c.walks, c.area, c.disp, c.held = nil, nil, nil, nil, nil // scratch, never shared
	return &c
}

// EachBody calls f for every unit's body, in UnitID order (tests, proof):
// the 社畜 of every seat (1..6) whether or not they are on the map yet,
// then every live creature (32..47), the decoys (48, 49) and the minions (64+).
// A body that is not live passes phys.Check, so a caller may check all.
func (s *State) EachBody(f func(id UnitID, k world.BodyKind, b *phys.Body)) {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		f(h.ID, h.BK, &h.Body)
	}
	for i := range s.Creatures {
		if c := &s.Creatures[i]; c.Body.Live() {
			f(c.ID, c.BK, &c.Body)
		}
	}
	for t := range s.Decoy {
		if d := &s.Decoy[t]; d.Body.Live() {
			f(d.ID, d.BK, &d.Body)
		}
	}
	for i := range s.Minions {
		if m := &s.Minions[i]; m.Body.Live() {
			f(m.ID, m.BK, &m.Body)
		}
	}
}
