package worldgen

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// This file is the small mesh kit every generator uses. Positions are given
// in map pixels on the ground (x east, y south) plus a height in units, and
// converted to units here, so no generator does its own unit maths.
//
// Winding: a triangle's front is counter-clockwise seen from outside, in the
// right-handed frame X east, Y up, Z south (normal = (b-a)×(c-a)). Every
// helper takes the outward direction and orders the corners to match it, so
// the winding is right by construction.

// whiteUV is the atlas texel every vertex-coloured mesh samples: the
// colour comes from the vertex, the texture only multiplies by white.
var whiteUV = [2]float32{whiteBlock / 2.0 / AtlasSize, whiteBlock / 2.0 / AtlasSize}

// unitX and unitZ convert map pixels to 3D units (world.ToUnits, in
// float64 so the exact 1/16 px values stay exact).
func unitX(xPx float64) float32 {
	return float32(xPx/world.PxPerUnit - world.WorldW/2/world.PxPerUnit)
}

func unitZ(yPx float64) float32 {
	return float32(yPx/world.PxPerUnit - float64(world.WorldH)/2/world.PxPerUnit)
}

// pxOf is the map pixel under a 3D position.
func pxOf(v V3) (x, y float64) {
	return (float64(v.X) + world.WorldW/2/world.PxPerUnit) * world.PxPerUnit,
		(float64(v.Z) + float64(world.WorldH)/2/world.PxPerUnit) * world.PxPerUnit
}

// at is the 3D point at map pixel (x, y), h units up.
func at(x, y, h float64) V3 { return V3{unitX(x), float32(h), unitZ(y)} }

// newMesh starts an empty mesh.
func newMesh(name string, cl Class, src Source) *Mesh {
	return &Mesh{Name: name, Class: cl, Layer: layerOf(cl), Src: src}
}

// layerOf is the draw layer of a class: ground and decals first, then
// everything solid, then what hangs overhead.
func layerOf(cl Class) Layer {
	switch cl {
	case ClassGround, ClassDecal:
		return LayerGround
	case ClassOverhead:
		return LayerTop
	}
	return LayerSolid
}

// tris is how many triangles m holds.
func (m *Mesh) tris() int { return len(m.Idx) / 3 }

// vert adds one vertex and returns its index.
func (m *Mesh) vert(p V3, uv [2]float32, c color.NRGBA) uint16 {
	m.Pos = append(m.Pos, p)
	m.UV = append(m.UV, uv)
	m.Col = append(m.Col, c)
	return uint16(len(m.Pos) - 1)
}

// tri adds triangle a, b, c facing out (any vector on its front side).
func (m *Mesh) tri(a, b, c V3, out [3]float64, ca, cb, cc color.NRGBA) {
	if dot3(cross3(sub3(b, a), sub3(c, a)), out) < 0 {
		b, c, cb, cc = c, b, cc, cb
	}
	i := m.vert(a, whiteUV, ca)
	j := m.vert(b, whiteUV, cb)
	k := m.vert(c, whiteUV, cc)
	m.Idx = append(m.Idx, i, j, k)
}

// quad adds the planar quad a, b, c, d (in order round its edge) facing
// out, coloured bottom (a, b) and top (c, d) so walls can darken toward the
// street.
func (m *Mesh) quad(a, b, c, d V3, out [3]float64, lo, hi color.NRGBA) {
	m.tri(a, b, c, out, lo, lo, hi)
	m.tri(a, c, d, out, lo, hi, hi)
}

// prism extrudes the convex polygon poly (map px) from y0 to y1 units: a
// flat top, and a wall on every edge for which wall(k) is true, skipping
// walls that face north, which the game camera (always south of what it
// sees, section 6.3) can never see.
func (m *Mesh) prism(poly []fv, y0, y1 float64, top, side color.NRGBA, wall func(k int) bool) {
	if len(poly) < 3 || y1 <= y0 {
		return
	}
	up := [3]float64{0, 1, 0}
	for k := 1; k+1 < len(poly); k++ {
		m.tri(at(poly[0].x, poly[0].y, y1), at(poly[k].x, poly[k].y, y1), at(poly[k+1].x, poly[k+1].y, y1), up, top, top, top)
	}
	cx, cy := centroid(poly)
	for k, a := range poly {
		b := poly[(k+1)%len(poly)]
		nx, ny := b.y-a.y, a.x-b.x
		if nx*((a.x+b.x)/2-cx)+ny*((a.y+b.y)/2-cy) < 0 {
			nx, ny = -nx, -ny
		}
		l := math.Hypot(nx, ny)
		if l == 0 || ny/l < -northSkip || (wall != nil && !wall(k)) {
			continue
		}
		nx, ny = nx/l, ny/l
		s := faceShade(nx, ny)
		m.quad(at(a.x, a.y, y0), at(b.x, b.y, y0), at(b.x, b.y, y1), at(a.x, a.y, y1),
			[3]float64{nx, 0, ny}, shadeCol(side, s*wallFoot), shadeCol(side, s))
	}
}

// box is an axis-aligned box over [x0, x1] x [y0, y1] map px from h0 to h1
// units (no bottom, no north wall).
func (m *Mesh) box(x0, y0, x1, y1, h0, h1 float64, top, side color.NRGBA) {
	m.prism([]fv{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, h0, h1, top, side, nil)
}

// slab is a box with every side wall, also the north one, for things seen
// from below or from anywhere (overheads).
func (m *Mesh) slab(x0, y0, x1, y1, h0, h1 float64, c color.NRGBA) {
	m.box(x0, y0, x1, y1, h0, h1, c, c)
	north := [3]float64{0, 0, -1}
	sc := shadeCol(c, faceShade(0, -1))
	m.quad(at(x1, y0, h0), at(x0, y0, h0), at(x0, y0, h1), at(x1, y0, h1), north, sc, sc)
	down := [3]float64{0, -1, 0}
	dc := shadeCol(c, 0.5)
	m.quad(at(x0, y0, h0), at(x1, y0, h0), at(x1, y1, h0), at(x0, y1, h0), down, dc, dc)
}

// flat is a horizontal quad over [x0, x1] x [y0, y1] map px at h units,
// facing up.
func (m *Mesh) flat(x0, y0, x1, y1, h float64, c color.NRGBA) {
	m.quad(at(x0, y0, h), at(x1, y0, h), at(x1, y1, h), at(x0, y1, h), [3]float64{0, 1, 0}, c, c)
}

// faceShade is the baked light of a wall facing (nx, ny) on the map: the
// moon from the south-east, so south faces are brightest.
func faceShade(nx, ny float64) float64 { return shadeBase + shadeSouth*ny + shadeEast*nx }

// northSkip: walls whose outward normal points north more than this are
// left out (they face away from the camera).
const northSkip = 1e-6

func sub3(a, b V3) [3]float64 {
	return [3]float64{float64(a.X - b.X), float64(a.Y - b.Y), float64(a.Z - b.Z)}
}

func cross3(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func dot3(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// prismCols is prism with a colour of its own for each wall: wall(k) gives
// edge k's colour and whether it has a wall at all.
func (m *Mesh) prismCols(poly []fv, y0, y1 float64, top color.NRGBA, wall func(k int) (color.NRGBA, bool)) {
	if len(poly) < 3 || y1 <= y0 {
		return
	}
	m.topPoly(poly, y1, top)
	cx, cy := centroid(poly)
	for k, a := range poly {
		b := poly[(k+1)%len(poly)]
		c, ok := wall(k)
		if !ok {
			continue
		}
		m.wall(a, b, cx, cy, y0, y1, c)
	}
}

// wall is the wall a→b of a convex polygon centred at (cx, cy), from y0
// to y1 units, lit by its facing; a wall facing north is left out (section
// 6.3: the camera never sees it). It reports the outward normal and
// whether it was drawn.
func (m *Mesh) wall(a, b fv, cx, cy, y0, y1 float64, c color.NRGBA) (nx, ny float64, ok bool) {
	nx, ny, ok = outward(a, b, cx, cy)
	if !ok || y1 <= y0 {
		return nx, ny, false
	}
	s := faceShade(nx, ny)
	m.quad(at(a.x, a.y, y0), at(b.x, b.y, y0), at(b.x, b.y, y1), at(a.x, a.y, y1),
		[3]float64{nx, 0, ny}, shadeCol(c, s*wallFoot), shadeCol(c, s))
	return nx, ny, true
}

// outward is edge a→b's outward unit normal on the map for a convex
// polygon centred at (cx, cy), and false if the edge faces north or has no
// length.
func outward(a, b fv, cx, cy float64) (nx, ny float64, ok bool) {
	nx, ny = b.y-a.y, a.x-b.x
	if nx*((a.x+b.x)/2-cx)+ny*((a.y+b.y)/2-cy) < 0 {
		nx, ny = -nx, -ny
	}
	l := math.Hypot(nx, ny)
	if l == 0 {
		return 0, 0, false
	}
	nx, ny = nx/l, ny/l
	return nx, ny, ny >= -northSkip
}

// topPoly is the flat top of convex polygon poly at h units, facing up.
func (m *Mesh) topPoly(poly []fv, h float64, c color.NRGBA) {
	up := [3]float64{0, 1, 0}
	for k := 1; k+1 < len(poly); k++ {
		m.tri(at(poly[0].x, poly[0].y, h), at(poly[k].x, poly[k].y, h), at(poly[k+1].x, poly[k+1].y, h), up, c, c, c)
	}
}

// face is a quad on a wall: along the ground from a to b (map px), from
// z0 to z1 units, facing (nx, ny), with its own colours bottom and top and
// an atlas rectangle (u0, v0)-(u1, v1) mapped left to right as seen from
// the front (pass whiteRect for a plain colour).
func (m *Mesh) face(a, b fv, z0, z1, nx, ny float64, lo, hi color.NRGBA, r uvRect) {
	out := [3]float64{nx, 0, ny}
	p := [4]V3{at(a.x, a.y, z0), at(b.x, b.y, z0), at(b.x, b.y, z1), at(a.x, a.y, z1)}
	// Seen from the front the text must read left to right: someone facing
	// (−nx, −ny) on the map (y down) has (ny, −nx) on their right, so a is
	// the left end when b lies that way from it.
	uv := [4][2]float32{{r.u0, r.v1}, {r.u1, r.v1}, {r.u1, r.v0}, {r.u0, r.v0}}
	if (b.x-a.x)*ny+(b.y-a.y)*(-nx) < 0 {
		uv = [4][2]float32{{r.u1, r.v1}, {r.u0, r.v1}, {r.u0, r.v0}, {r.u1, r.v0}}
	}
	col := [4]color.NRGBA{lo, lo, hi, hi}
	m.quadUV(p, uv, col, out)
}

// quadUV adds quad p (in order round its edge) with its UVs and colours,
// facing out.
func (m *Mesh) quadUV(p [4]V3, uv [4][2]float32, col [4]color.NRGBA, out [3]float64) {
	ord := [6]int{0, 1, 2, 0, 2, 3}
	if dot3(cross3(sub3(p[1], p[0]), sub3(p[2], p[0])), out) < 0 {
		ord = [6]int{0, 2, 1, 0, 3, 2}
	}
	base := uint16(len(m.Pos))
	for k := range 4 {
		m.vert(p[k], uv[k], col[k])
	}
	for _, o := range ord {
		m.Idx = append(m.Idx, base+uint16(o))
	}
}

// uvRect is a rectangle of the atlas in UV (u right, v down).
type uvRect struct{ u0, v0, u1, v1 float32 }

// whiteRect is the atlas's white texel: plain vertex colour.
var whiteRect = uvRect{whiteUV[0], whiteUV[1], whiteUV[0], whiteUV[1]}
