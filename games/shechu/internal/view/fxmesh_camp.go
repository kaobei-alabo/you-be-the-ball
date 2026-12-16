package view

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The effect meshes of M5: the enemy buildings' range outlines, the punch
// clock's ring and the copier's crumpled paper. A range outline is built
// at its real size (one mesh per tier, every building of a tier having
// the same box and range), so its rounded corners stay round: posed with
// a scale of 1 at the building's centre, it is the box grown by the range,
// the line map.md asks for.

// makeDecal3 builds the M5 decal id.
func makeDecal3(b *mb, id MeshID) {
	switch id {
	case MeshRange0, MeshRange1, MeshRange2:
		hw, hh, r := rangeShape(world.Tier(id - MeshRange0))
		b.dashedRound(hw, hh, r, OutlineDashes, OutlineWidth/world.PxPerUnit)
	case MeshBell:
		// A thin ring (about 4 px at the clock's 200 px) with a soft glow on
		// its inside edge, so the scraps of it the alleys leave in view still
		// read as one circle of sound, not as thick road paint.
		b.band(0.98, 1, 24, withA(fxWhite, 0.95), nil)
		b.fadeInner(0.92, 0.98, 24)
		for i := range 8 {
			b.tick(2*math.Pi*float64(i)/8, 1.02, 1.08, 0.012, withA(fxWhite, 0.9))
		}
	}
}

// fadeInner is a soft glow from radius r0 (nothing) to r1 (half the
// band's alpha), inside a thin ring.
func (b *mb) fadeInner(r0, r1 float32, n int) {
	in, out := withA(fxWhite, 0), withA(fxWhite, 0.45)
	for i := range n {
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		p := [4]FxV{ringPt(a0, r0, FxDecalH), ringPt(a0, r1, FxDecalH), ringPt(a1, r1, FxDecalH), ringPt(a1, r0, FxDecalH)}
		b.triN(up, [3]FxV{p[0], p[1], p[2]}, [3]color.NRGBA{in, out, out})
		b.triN(up, [3]FxV{p[0], p[2], p[3]}, [3]color.NRGBA{in, out, in})
	}
}

// makeFlyer3 builds the M5 flying mesh id.
func makeFlyer3(b *mb, id MeshID) {
	if id == MeshBall {
		b.crumple(0.22)
	}
}

// rangeShape is the half width and half depth of tier t's box and its
// range, in units, read from the world's first building of that tier.
func rangeShape(t world.Tier) (hw, hh, r float32) {
	w := world.Get()
	for i := range w.Buildings {
		bd := &w.Buildings[i]
		if bd.Tier != t {
			continue
		}
		hw = float32(bd.Box.X1-bd.Box.X0) / world.Sub / 2 / world.PxPerUnit
		hh = float32(bd.Box.Y1-bd.Box.Y0) / world.Sub / 2 / world.PxPerUnit
		return hw, hh, float32(bd.Range / world.PxPerUnit)
	}
	return 1, 1, 200 / world.PxPerUnit
}

// dashedRound is a rounded rectangle round a box of half size hw x hh,
// r out from it, as n dashes w wide, each OutlineOn of its period: two
// triangles a dash, each a straight quad from one point of the line to
// another (on the corners a chord of an arc of radius r, which at 6 units
// bends less than a hundredth of a unit over a dash); and on every
// OutlineTickEvery-th dash a tick pointing inward, toward the building.
func (b *mb) dashedRound(hw, hh, r float32, n int, w float32) {
	total := 4*hw + 4*hh + 2*math.Pi*r
	period := total / float32(n)
	c := withA(fxWhite, 0.95)
	h := w / 2
	tick := float32(OutlineTickPx / world.PxPerUnit)
	for k := range n {
		s0 := float32(k) * period
		s1 := s0 + period*OutlineOn
		ax, az, anx, anz := roundAt(hw, hh, r, s0)
		bx, bz, bnx, bnz := roundAt(hw, hh, r, s1)
		b.flat(c, FxV{ax - anx*h, FxPrintH, az - anz*h}, FxV{bx - bnx*h, FxPrintH, bz - bnz*h},
			FxV{bx + bnx*h, FxPrintH, bz + bnz*h}, FxV{ax + anx*h, FxPrintH, az + anz*h})
		if k%OutlineTickEvery != 0 {
			continue
		}
		mx, mz, nx, nz := roundAt(hw, hh, r, (s0+s1)/2)
		tx, tz := -nz, nx // along the line
		b.flat(c, FxV{mx - tx*h, FxPrintH, mz - tz*h}, FxV{mx + tx*h, FxPrintH, mz + tz*h},
			FxV{mx + tx*h - nx*tick, FxPrintH, mz + tz*h - nz*tick}, FxV{mx - tx*h - nx*tick, FxPrintH, mz - tz*h - nz*tick})
	}
}

// roundAt is the point s along the rounded rectangle (from the north
// edge's west end, clockwise seen from above: east along the north edge)
// and its outward normal. North is −Z.
func roundAt(hw, hh, r, s float32) (x, z, nx, nz float32) {
	arc := math.Pi * r / 2
	type leg struct {
		l      float32
		corner bool
		cx, cz float32 // an edge's start, or a corner's centre
		dx, dz float32 // an edge's way; a corner's first angle is dx
	}
	legs := [8]leg{
		{2 * hw, false, -hw, -hh - r, 1, 0},
		{arc, true, hw, -hh, -math.Pi / 2, 0},
		{2 * hh, false, hw + r, -hh, 0, 1},
		{arc, true, hw, hh, 0, 0},
		{2 * hw, false, hw, hh + r, -1, 0},
		{arc, true, -hw, hh, math.Pi / 2, 0},
		{2 * hh, false, -hw - r, hh, 0, -1},
		{arc, true, -hw, -hh, math.Pi, 0},
	}
	for _, g := range legs {
		if s > g.l {
			s -= g.l
			continue
		}
		if g.corner {
			a := float64(g.dx) + float64(s/r)
			cs, sn := float32(math.Cos(a)), float32(math.Sin(a))
			return g.cx + r*cs, g.cz + r*sn, cs, sn
		}
		n := signN(g.dx, g.dz)
		return g.cx + g.dx*s, g.cz + g.dz*s, n.X, n.Z
	}
	return -hw, -hh - r, 0, -1
}

// signN is the outward normal of an edge going (dx, dz) clockwise seen
// from above (north −Z): turning the way left of it, which is outward.
func signN(dx, dz float32) FxV { return FxV{X: dz, Z: -dx} }

// crumple is a crumpled sheet of paper about r across its middle: an
// octahedron cut once into 32 faces, each point pushed in or out by its
// own small amount (the same for a point two faces share, so it stays
// closed), each face shaded by its facing like the statics.
func (b *mb) crumple(r float32) {
	axes := [6]FxV{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	faces := [8][3]int{{0, 2, 4}, {4, 2, 1}, {1, 2, 5}, {5, 2, 0}, {0, 4, 3}, {4, 1, 3}, {1, 5, 3}, {5, 0, 3}}
	at := func(v FxV) FxV {
		l := float32(math.Sqrt(float64(dot(v, v))))
		k := r * crumpleJitter(v) / l
		return FxV{v.X * k, v.Y * k, v.Z * k}
	}
	mid := func(a, c FxV) FxV { return FxV{(a.X + c.X) / 2, (a.Y + c.Y) / 2, (a.Z + c.Z) / 2} }
	for _, f := range faces {
		a, c, d := axes[f[0]], axes[f[1]], axes[f[2]]
		ac, cd, da := mid(a, c), mid(c, d), mid(d, a)
		for _, t := range [4][3]FxV{{a, ac, da}, {ac, c, cd}, {da, cd, d}, {ac, cd, da}} {
			p := [3]FxV{at(t[0]), at(t[1]), at(t[2])}
			n := FxV{p[0].X + p[1].X + p[2].X, p[0].Y + p[1].Y + p[2].Y, p[0].Z + p[1].Z + p[2].Z}
			col := shade(fxPaper, 0.7+0.25*float64(n.Y/(3*r))+0.12*float64(n.Z/(3*r)))
			b.triN(n, p, [3]color.NRGBA{col, col, col})
		}
	}
}

// crumpleJitter is a point's own push, 0.78..1, from where it lies on the
// unit octahedron (so shared points agree).
func crumpleJitter(v FxV) float32 {
	h := math.Sin(float64(v.X)*12.9898+float64(v.Y)*78.233+float64(v.Z)*37.719) * 43758.5453
	return 0.78 + 0.22*float32(h-math.Floor(h))
}
