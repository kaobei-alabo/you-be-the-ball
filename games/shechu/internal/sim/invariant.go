package sim

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// CheckSolid is the hard rule over every live body: each is free on its
// layer and outside the live dynamic boxes, and unless it warped, the hull
// from its last position to this one is free. Every sim test calls it after
// every Step (architecture 3.7, layer 3). The error names the tick, the
// unit, its kind and where it stands, in map pixels.
func (s *State) CheckSolid() error {
	var err error
	s.EachBody(func(id UnitID, k world.BodyKind, b *phys.Body) {
		if err != nil {
			return
		}
		if e := s.Space.Check(b); e != nil {
			x, y := b.Pos().PxF()
			err = fmt.Errorf("sim: tick %d: unit %d (kind %d) at (%.2f, %.2f) px: %w", s.Tick, id, k, x, y, e)
		}
	})
	return err
}
