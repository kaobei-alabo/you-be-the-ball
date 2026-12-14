package phys

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// PlaceNear is want if free; else the first free point of the fixed spiral
// round it; else a sweep from from (always a free point) toward want. So it
// always returns a free point when from is free.
//
// The spiral is rings every 4 px out to 48 px, 16 directions each. Within a
// ring the free point nearest to from wins, then the one counter-clockwise
// of the line from want to from, then the one nearest the map's centre:
// every one of those keys is unchanged by the map's half-turn, so the red
// twin of a placement lands exactly on the twin of the blue one.
//
// If from is not free either (a caller bug, or a spawn whose spot is
// blocked), a wider spiral round want and then round from is searched, out
// to 256 px. Only when all of that is blocked does it return from as it is,
// and Check then reports the body.
func (s *Space) PlaceNear(l world.Layer, f world.Foot, want, from world.Pt) world.Pt {
	if s.Free(l, f, want) {
		return want
	}
	if p, ok := s.spiral(l, f, want, from, spiralMax); ok {
		return p
	}
	if s.Free(l, f, from) {
		p, _ := s.SweepFrom(l, f, from, want.Sub(from))
		return p
	}
	if p, ok := s.spiral(l, f, want, from, farMax); ok {
		return p
	}
	if p, ok := s.spiral(l, f, from, want, farMax); ok {
		return p
	}
	return from
}

// spiral is the first free point on the rings round c out to rmax, ranked
// within a ring as PlaceNear says, toward is the point the ranking prefers.
func (s *Space) spiral(l world.Layer, f world.Foot, c, toward world.Pt, rmax int32) (world.Pt, bool) {
	c, toward = onMap(c), onMap(toward)
	for r := int32(spiralStep); r <= rmax; r += spiralStep {
		var best world.Pt
		found := false
		for _, u := range spiralDirs {
			p := world.Pt{X: c.X + roundMul(r, u[0]), Y: c.Y + roundMul(r, u[1])}
			if s.Free(l, f, p) && (!found || before(p, best, c, toward)) {
				best, found = p, true
			}
		}
		if found {
			return best, true
		}
	}
	return world.Pt{}, false
}

// before is whether ring point p ranks ahead of q for a ring round c:
// nearer to toward, then counter-clockwise on screen of the line c→toward,
// then nearer the map's centre, then counter-clockwise round the centre.
// All four keys are the same after the map's half-turn.
func before(p, q, c, toward world.Pt) bool {
	if a, b := dist2(p, toward), dist2(q, toward); a != b {
		return a < b
	}
	if a, b := cross(c, toward, p), cross(c, toward, q); a != b {
		return a < b
	}
	mid := world.Pt{X: world.WorldW * world.Sub / 2, Y: world.WorldH * world.Sub / 2}
	if a, b := dist2(p, mid), dist2(q, mid); a != b {
		return a < b
	}
	return cross(c, mid, p) < cross(c, mid, q)
}

// cross is the cross product (toward-c) × (p-c). With y pointing down a
// negative value means p lies counter-clockwise on screen of c→toward.
func cross(c, toward, p world.Pt) int64 {
	ax, ay := int64(toward.X-c.X), int64(toward.Y-c.Y)
	bx, by := int64(p.X-c.X), int64(p.Y-c.Y)
	return ax*by - ay*bx
}

// spiralDirs are the 16 unit directions of the spiral, 22.5° apart, built
// from written-out constants by exact quarter and half turns, so the table
// is the same on every machine and dirs[k+8] == -dirs[k] exactly.
var spiralDirs = func() (d [16][2]float64) {
	const c, s, h = 0.9238795325112867, 0.3826834323650898, 0.7071067811865476
	first := [4][2]float64{{1, 0}, {c, s}, {h, h}, {s, c}}
	for q := range 4 {
		for k, u := range first {
			x, y := u[0], u[1]
			for range q { // a quarter turn: (x, y) -> (-y, x)
				x, y = -y, x
			}
			d[q*4+k] = [2]float64{x, y}
		}
	}
	return d
}()

// roundMul is r·u rounded half away from zero, so a direction and its
// opposite give opposite offsets.
func roundMul(r int32, u float64) int32 { return int32(math.Round(float64(r) * u)) }

// onMap is p moved onto the map's rectangle, so that the ranking's sums
// and products stay small. The rectangle is its own mirror image.
func onMap(p world.Pt) world.Pt {
	return world.Pt{
		X: max(0, min(p.X, world.WorldW*world.Sub)),
		Y: max(0, min(p.Y, world.WorldH*world.Sub)),
	}
}

// Place warps b to PlaceNear(want, from) and returns where it landed;
// warp++. A dead body does not move.
func (s *Space) Place(b *Body, want, from world.Pt, tick uint32) world.Pt {
	if !b.live {
		return b.pos
	}
	b.begin(tick, true)
	b.pos = s.PlaceNear(b.layer, b.foot, want, from)
	b.warp++
	return b.pos
}
