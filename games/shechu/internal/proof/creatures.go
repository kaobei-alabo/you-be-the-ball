package proof

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// checkCreatures is the picture-level hard rule for the creature records
// (M5): a creature that walks (a mug, a sticky note) is pictured on a point
// free for its foot on the Walk layer, clear of the live solid boxes, and
// the same creature in two pictures in a row with the same warp is joined
// by a free hull, exactly what a guest lerps; a fixed one (the copier, the
// whiteboard, the clock) stands in its own solid box, so its point is
// checked against the masks alone, and it never moves. Records are in id
// order in both pictures.
func (g guard) checkCreatures(prev, p *rules.Picture) error {
	walk := &world.Get().Masks[world.LayerWalk]
	j, nPrev := 0, 0
	if prev != nil {
		nPrev = prev.NCreatures()
	}
	for i := range p.NCreatures() {
		c := p.Creature(i)
		at := pxPt(c.X, c.Y)
		f := world.FootOf(c.Kind)
		for j < nPrev && prev.Creature(j).ID < c.ID {
			j++
		}
		var q *rules.UnitRec
		if j < nPrev {
			if r := prev.Creature(j); r.ID == c.ID && r.Warp == c.Warp {
				q = &r
			}
		}
		if world.FixedKind(c.Kind) {
			if !walk.FreeBox(f.Box(at)) || q != nil && (q.X != c.X || q.Y != c.Y) {
				return fmt.Errorf("tick %d: creature %d (kind %d) pictured at (%d, %d) px, on closed ground or moved", p.Tick, c.ID, c.Kind, c.X, c.Y)
			}
			continue
		}
		if !g.sp.Free(world.LayerWalk, f, at) {
			return fmt.Errorf("tick %d: creature %d pictured at (%d, %d) px, not free", p.Tick, c.ID, c.X, c.Y)
		}
		if q != nil && !g.sp.FreeHull(world.LayerWalk, f, pxPt(q.X, q.Y), at) {
			return fmt.Errorf("tick %d: creature %d lerps (%d, %d) → (%d, %d) px through a solid", p.Tick, c.ID, q.X, q.Y, c.X, c.Y)
		}
	}
	return nil
}
