package phys

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// ground is what phys asks of the static map: whether a box touches a
// closed cell of a layer. The real map answers through its masks; the tests
// answer with small hand-made grids, so phys can be proved without waiting
// for the real map and against shapes the real map does not have.
type ground interface {
	FreeBox(l world.Layer, b world.Box) bool
}

// worldGround answers from a *world.World's masks, the one definition of
// what is solid.
type worldGround struct{ w *world.World }

func (g worldGround) FreeBox(l world.Layer, b world.Box) bool {
	return g.w.Masks[l].FreeBox(b)
}

// Space is the world's masks plus the dynamic solid boxes that come and go
// during a match (copiers and clocks while alive). The host has one per
// match; a guest's predictor has its own.
type Space struct {
	g   ground
	dyn [MaxDynamic]world.Box
	on  [MaxDynamic]bool
}

// NewSpace is a Space over w with no dynamic box on.
func NewSpace(w *world.World) *Space { return newSpaceOn(worldGround{w}) }

// newSpaceOn is a Space over any ground (tests use hand-made grids).
func newSpaceOn(g ground) *Space { return &Space{g: g} }

// SetDynamic turns dynamic box i on (at b) or off. A dynamic box blocks
// every layer while it is on. A fixed body that is itself a dynamic box
// (copier, clock) should have its box turned off before it is spawned or
// placed, and on again after, or it would be pushed off its own spot.
func (s *Space) SetDynamic(i int, b world.Box, on bool) {
	s.dyn[i], s.on[i] = b, on
}

// Free is whether foot f at p overlaps no closed cell of layer l and no
// live dynamic box.
func (s *Space) Free(l world.Layer, f world.Foot, p world.Pt) bool {
	return inMap(p) && s.freeBox(l, f.Box(p))
}

// FreeHull is whether the box spanning foot(a) ∪ foot(b) is free: what a
// straight move from a to b sweeps over is inside it.
func (s *Space) FreeHull(l world.Layer, f world.Foot, a, b world.Pt) bool {
	return inMap(a) && inMap(b) && s.freeBox(l, hull(f, a, b))
}

// freeBox is the one test every move goes through: the mask of layer l and
// the live dynamic boxes.
func (s *Space) freeBox(l world.Layer, b world.Box) bool {
	if !s.g.FreeBox(l, b) {
		return false
	}
	return !s.hitsDynamic(b)
}

// hitsDynamic is whether b overlaps a live dynamic box.
func (s *Space) hitsDynamic(b world.Box) bool {
	for i := range s.dyn {
		if s.on[i] && overlaps(s.dyn[i], b) {
			return true
		}
	}
	return false
}

// LineClear is the "clear straight line" aim check: chained 8 px hulls from
// a to b on layer l. Short hulls follow a diagonal closely, so a line that
// passes a block's corner is not refused the way one big hull would be.
func (s *Space) LineClear(l world.Layer, f world.Foot, a, b world.Pt) bool {
	return s.LineClearSkip(l, f, a, b, -1)
}

// LineClearSkip is LineClear leaving dynamic box skip out (none when skip
// is not a box): the line to a solid creature, which always ends inside
// that creature's own box. Every other box and the mask still count.
func (s *Space) LineClearSkip(l world.Layer, f world.Foot, a, b world.Pt, skip int) bool {
	if !inMap(a) || !inMap(b) {
		return false
	}
	d := b.Sub(a)
	n := (cheb(d) + lineStep - 1) / lineStep
	free := func(h world.Box) bool { return s.g.FreeBox(l, h) && !s.hitsDynamicBut(h, skip) }
	if n == 0 {
		return free(f.Box(a))
	}
	prev := a
	for k := int32(1); k <= n; k++ {
		next := along(a, d, k, n)
		if !free(hull(f, prev, next)) {
			return false
		}
		prev = next
	}
	return true
}

// hitsDynamicBut is hitsDynamic leaving box skip out.
func (s *Space) hitsDynamicBut(b world.Box, skip int) bool {
	for i := range s.dyn {
		if i != skip && s.on[i] && overlaps(s.dyn[i], b) {
			return true
		}
	}
	return false
}
