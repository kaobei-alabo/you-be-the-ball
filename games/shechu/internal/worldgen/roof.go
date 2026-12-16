package worldgen

import (
	"fmt"
	"image/color"
	"math"
)

// Roof clutter (map.md: water tanks, air conditioners, illegal tin
// additions): small boxes standing on a block's top tier, kept RoofInsetPx
// from its edges (so a neighbour's wall cut at the roof's height still
// hides nothing they could stand in front of) and each no higher than the
// height rule allows over its own footprint.

// clutterKind is one thing on a roof.
type clutterKind uint8

const (
	clutterTank clutterKind = iota // 水塔: a pale tank on a stand
	clutterAC                      // an air conditioner
	clutterShed                    // 鐵皮加蓋: a tin room with a ridge roof
	clutterSign                    // a neon board or LED ticker facing south
)

// roofClutter places the clutter of a lot's top tier as pieces.
func roofClutter(p *lotPlan, top *piece, g *northGap, name string, src Source) []*piece {
	tp := &p.tiers[len(p.tiers)-1]
	in := inset(tp.poly, func(int) float64 { return RoofInsetPx })
	if in == nil || area(in) < 200 {
		return nil
	}
	x0, y0, x1, y1 := bounds(in)
	s := p.lot.Seed
	var out []*piece
	n := min(MaxClutter, int(area(in)/ClutterAreaPx)+1)
	for i := range n {
		h := hash4(s, uint32(i), 31, 7)
		kind := clutterKind(h % 3)
		if p.style == styleHouse || p.style == styleBrick {
			if h%4 == 0 {
				kind = clutterShed
			}
		}
		w, d := clutterSize(kind, h)
		cx := x0 + w/2 + float64(h>>8%1000)/1000*math.Max(0, x1-x0-w)
		cy := y0 + d/2 + float64(h>>18%1000)/1000*math.Max(0, y1-y0-d)
		box := rectPoly(cx-w/2, cy-d/2, cx+w/2, cy+d/2)
		if !allIn(in, box) || overlapsAny(out, box) {
			continue
		}
		top := tp.z1 + clutterH(kind)
		if g.polyAllowed(box) < top {
			continue
		}
		m := newMesh(fmt.Sprintf("%s_c%d", name, i), ClassSolid, src)
		drawClutter(m, kind, box, tp.z1, top, h)
		out = append(out, newPiece(m, box, tp.z1, top, nil))
	}
	for _, c := range out {
		c.on = top
	}
	return out
}

// clutterSize is a thing's footprint, px.
func clutterSize(k clutterKind, h uint32) (w, d float64) {
	switch k {
	case clutterTank:
		return 10, 10
	case clutterAC:
		return 8 + float64(h%3)*2, 6
	}
	return 22 + float64(h%4)*6, 16 + float64(h>>3%3)*4
}

// clutterH is how tall a thing stands over the roof, units.
func clutterH(k clutterKind) float64 {
	switch k {
	case clutterTank:
		return 0.42
	case clutterAC:
		return 0.18
	}
	return 0.36
}

// drawClutter draws one thing in box from z0 to z1 units.
func drawClutter(m *Mesh, k clutterKind, box []fv, z0, z1 float64, h uint32) {
	x0, y0, x1, y1 := bounds(box)
	switch k {
	case clutterTank:
		c := tankCols[h%uint32(len(tankCols))]
		m.prism(hexagon((x0+x1)/2, (y0+y1)/2, (x1-x0)/2), z0, z1, shadeCol(c, 1.08), c, nil)
	case clutterAC:
		m.box(x0, y0, x1, y1, z0, z1, acCol, shadeCol(acCol, 0.9))
	default:
		c := tinCols[h%uint32(len(tinCols))]
		wallH := z0 + (z1-z0)*0.6
		m.box(x0, y0, x1, y1, z0, wallH, c, shadeCol(c, 0.9))
		ridge(m, x0, y0, x1, y1, wallH, z1, shadeCol(c, 1.15))
		if h%2 == 0 { // a lit window in the tin room
			m.face(fv{x0 + 4, y1}, fv{x0 + 9, y1}, z0+0.06, wallH-0.04, 0, 1, litWarm, litWarm, whiteRect)
		}
	}
}

// ridge is a gable roof over [x0, x1] x [y0, y1] from h0 at the eaves to
// h1 at an east-west ridge: two sloping quads and the east and west
// gables.
func ridge(m *Mesh, x0, y0, x1, y1, h0, h1 float64, c color.NRGBA) {
	ym := (y0 + y1) / 2
	m.quad(at(x0, y1, h0), at(x1, y1, h0), at(x1, ym, h1), at(x0, ym, h1), [3]float64{0, 1, 1}, c, shadeCol(c, 1.1))
	m.quad(at(x0, y0, h0), at(x1, y0, h0), at(x1, ym, h1), at(x0, ym, h1), [3]float64{0, 1, -1}, shadeCol(c, 0.8), shadeCol(c, 0.9))
	m.tri(at(x1, y0, h0), at(x1, y1, h0), at(x1, ym, h1), [3]float64{1, 0, 0}, shadeCol(c, 0.85), shadeCol(c, 0.85), shadeCol(c, 0.85))
	m.tri(at(x0, y0, h0), at(x0, y1, h0), at(x0, ym, h1), [3]float64{-1, 0, 0}, shadeCol(c, 0.8), shadeCol(c, 0.8), shadeCol(c, 0.8))
}

// hexagon is a regular hexagon of radius r round (cx, cy), flat to the
// south so its front is one wall.
func hexagon(cx, cy, r float64) []fv {
	out := make([]fv, 6)
	for k := range 6 {
		a := float64(k) * math.Pi / 3
		out[k] = fv{cx + r*math.Cos(a), cy + r*math.Sin(a)}
	}
	return out
}

// octagon is a regular octagon of radius r round (cx, cy).
func octagon(cx, cy, r float64) []fv {
	out := make([]fv, 8)
	for k := range 8 {
		a := (float64(k) + 0.5) * math.Pi / 4
		out[k] = fv{cx + r*math.Cos(a), cy + r*math.Sin(a)}
	}
	return out
}

// allIn is whether every corner of q lies in convex p.
func allIn(p, q []fv) bool {
	for _, v := range q {
		if !inConvex(p, v.x, v.y, 0) {
			return false
		}
	}
	return true
}

// overlapsAny is whether box overlaps the footprint of a piece in ps (by
// bounds, with a little air between).
func overlapsAny(ps []*piece, box []fv) bool {
	x0, y0, x1, y1 := bounds(box)
	for _, p := range ps {
		if x0 < p.x1+3 && p.x0 < x1+3 && y0 < p.y1+3 && p.y0 < y1+3 {
			return true
		}
	}
	return false
}
