package sim

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// CheckSolid is the hard rule over every live body: each is on the layer
// its kind must walk on, free on that layer and outside the live dynamic
// boxes, and unless it warped, the hull from its last position to this one
// is free. Every sim test calls it after every Step (architecture 3.7,
// layer 3). The error names the tick, the unit, its kind and where it
// stands, in map pixels.
//
// The layer is checked too because phys checks a body against the layer
// stored in the body: a minion spawned on LayerWalk would pass every other
// check while it walked out of its band into the alleys.
func (s *State) CheckSolid() error {
	var err error
	s.EachBody(func(id UnitID, k world.BodyKind, b *phys.Body) {
		if err != nil {
			return
		}
		x, y := b.Pos().PxF()
		if want := layerOf(k); b.Live() && b.Layer() != want {
			err = fmt.Errorf("sim: tick %d: unit %d (kind %d) at (%.2f, %.2f) px walks on layer %d, want %d", s.Tick, id, k, x, y, b.Layer(), want)
			return
		}
		if e := s.Space.Check(b); e != nil {
			err = fmt.Errorf("sim: tick %d: unit %d (kind %d) at (%.2f, %.2f) px: %w", s.Tick, id, k, x, y, e)
		}
	})
	return err
}

// layerOf is the mask layer a body kind must walk on: the minions keep to
// their lane corridors (LayerMinionLane), everything else walks the whole
// street (LayerWalk; creatures are held to their camps by the sim, not by
// a mask).
func layerOf(k world.BodyKind) world.Layer {
	if k == world.KindDispatch || k == world.KindTemp {
		return world.LayerMinionLane
	}
	return world.LayerWalk
}
