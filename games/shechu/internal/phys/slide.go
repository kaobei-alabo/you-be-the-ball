package phys

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// SlideFrom is where a walk of d from p ends for foot f on layer l: x then
// y by bisection so walls slide, ±45° turns when it moved under half of
// |d|, and only the longer single-axis move when the L round a
// corner is not free (architecture 4.4). It is stateless so the view's
// predictor can use it.
//
// The result is always free and so is the hull from p to it, so a lerp
// between the two can never cut through a corner. A p that is not free
// (which no live body ever is) does not move at all.
func (s *Space) SlideFrom(l world.Layer, f world.Foot, p, d world.Pt) world.Pt {
	d = clampMove(d)
	if d == (world.Pt{}) || !s.Free(l, f, p) {
		return p
	}
	best := s.slideAxes(l, f, p, d)
	moved := dist2(p, best)
	if moved >= slideRetry*slideRetry*dist2(world.Pt{}, d) {
		return best
	}
	// Poor progress: most likely a diagonal kerb, whose 4 px stair steps
	// stop an axis move dead. Try the move turned 45° each way (scaled by
	// cos 45°, so the walk is no faster along the kerb) and keep whichever
	// moves farthest. A turn counts only along a real diagonal kerb: the
	// foot must be free one stair step (4 px each way) along the turn, and
	// it must not lose ground along d. The probe starts where the axis move
	// stopped. So a walk straight into a straight
	// wall stops instead of drifting along it. Counter-clockwise on screen
	// goes first and wins a tie; the untouched move wins a tie against
	// both. Distance, ground, probe and turning are the same after a
	// half-turn of the map: mirror-exact.
	stuck := best
	for _, t := range [2]world.Pt{turnCCW(d), turnCW(d)} {
		if t.X == 0 || t.Y == 0 || !s.Free(l, f, stuck.Add(world.Pt{X: sign32(t.X) * kerbProbe, Y: sign32(t.Y) * kerbProbe})) {
			continue
		}
		c := s.slideAxes(l, f, p, t)
		if m := dist2(p, c); m > moved && progress(p, c, d) >= 0 {
			best, moved = c, m
		}
	}
	return best
}

// progress is the dot product (e-p)·d: below zero when the move from p to
// e went backwards against d. Each product is converted on its own so no
// machine fuses it, and the answer is the same everywhere.
func progress(p, e, d world.Pt) float64 {
	ex, ey := float64(e.X)-float64(p.X), float64(e.Y)-float64(p.Y)
	return float64(ex*float64(d.X)) + float64(ey*float64(d.Y))
}

// slideAxes moves x as far as it is free, then y as far as it is free, so
// a walk into a wall slides along it. If the L-shaped path cuts a convex
// corner (the hull from p to the end is not free) it keeps only the longer
// single-axis move, x on a tie.
func (s *Space) slideAxes(l world.Layer, f world.Foot, p, d world.Pt) world.Pt {
	px := s.reach(l, f, p, world.Pt{X: d.X})
	pxy := s.reach(l, f, px, world.Pt{Y: d.Y})
	if pxy == px || s.FreeHull(l, f, p, pxy) {
		return pxy
	}
	py := s.reach(l, f, p, world.Pt{Y: d.Y})
	if abs32(px.X-p.X) >= abs32(py.Y-p.Y) {
		return px
	}
	return py
}

// turnCCW is d turned 45° counter-clockwise as seen on screen (y points
// down) and scaled by cos 45°. Truncation toward zero keeps
// turnCCW(-d) == -turnCCW(d).
func turnCCW(d world.Pt) world.Pt {
	return world.Pt{X: (d.X + d.Y) / 2, Y: (d.Y - d.X) / 2}
}

// turnCW is d turned 45° clockwise as seen on screen, scaled by cos 45°.
func turnCW(d world.Pt) world.Pt {
	return world.Pt{X: (d.X - d.Y) / 2, Y: (d.X + d.Y) / 2}
}

// Slide walks b by d and returns its new place. Soft separation is part of
// d: the caller adds the bodies' Push to the walk before calling, so the
// push obeys the walls like any step (architecture 4.4). A fixed or dead
// body does not move.
func (s *Space) Slide(b *Body, d world.Pt, tick uint32) world.Pt {
	if !b.live || b.fixed {
		return b.pos
	}
	b.begin(tick, false)
	b.pos = s.SlideFrom(b.layer, b.foot, b.pos, d)
	return b.pos
}
