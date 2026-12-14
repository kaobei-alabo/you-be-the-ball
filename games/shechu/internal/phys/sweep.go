package phys

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// SweepFrom is the farthest point along the straight move d from p whose
// hull from p is free, and whether the move was cut short. Dashes, charges,
// knockbacks and pulls use it.
//
// It bisects over the points k/n of the way, n being the move's length in
// 1/16 px along its longer axis. The hulls from p to those points are
// nested, so the bisection is exact: the answer is the last free one to the
// 1/16 px, in about log2(n) mask tests. Because the whole hull from p must
// be free, no wall is ever skipped, however thin and however long the move
// (architecture 4.4). A p that is not free does not move and is cut short.
func (s *Space) SweepFrom(l world.Layer, f world.Foot, p, d world.Pt) (world.Pt, bool) {
	d = clampMove(d)
	if !s.Free(l, f, p) {
		return p, d != (world.Pt{})
	}
	end := s.reach(l, f, p, d)
	return end, end != p.Add(d)
}

// Sweep moves b straight by d, stopping at the first wall, and returns
// where it stopped and whether the move was cut short. A fixed or dead
// body does not move and the move counts as cut short.
func (s *Space) Sweep(b *Body, d world.Pt, tick uint32) (world.Pt, bool) {
	if !b.live || b.fixed {
		return b.pos, d != (world.Pt{})
	}
	b.begin(tick, false)
	end, cut := s.SweepFrom(b.layer, b.foot, b.pos, d)
	b.pos = end
	return end, cut
}
