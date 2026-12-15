package worldgen

import (
	"image/color"
	"math"
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Facades: the walls of a tier with their windows, or at street level
// their shop fronts, then the roof with its parapet. Windows and signs lie
// on their wall, drawn just after it (the painter's order inside a piece).

// facadeCtx is what the facade of one tier needs.
type facadeCtx struct {
	w    *world.World
	p    *lotPlan
	tier *tierPlan
	t    int
	g    *northGap
	at   *atlas
	pal  stylePal
	m    *Mesh
}

// buildTier draws tier t of lot plan p into m.
func buildTier(w *world.World, m *Mesh, p *lotPlan, t int, g *northGap, atl *atlas) {
	tp := &p.tiers[t]
	c := &facadeCtx{w: w, p: p, tier: tp, t: t, g: g, at: atl, pal: paletteOf(p.style, p.half, p.lot.Seed), m: m}
	cx, cy := centroid(tp.poly)
	for k, a := range tp.poly {
		b := tp.poly[(k+1)%len(tp.poly)]
		for _, s := range c.wallSpans(k, a, b) {
			nx, ny, ok := m.wall(s.a, s.b, cx, cy, s.z, tp.z1, c.pal.wall)
			if !ok {
				continue
			}
			switch {
			case tp.shop && c.streetSide(s.a, s.b, nx, ny):
				c.shopFronts(s.a, s.b, nx, ny, k)
			case !tp.shop:
				c.windows(s.a, s.b, nx, ny, s.z, k)
			}
		}
	}
	c.roof()
}

// span is a stretch of wall and the height it starts at.
type span struct {
	a, b fv
	z    float64
}

// wallSpans cuts wall k at the stretches neighbours hide (lots.go), each
// starting above what hides it.
func (c *facadeCtx) wallSpans(k int, a, b fv) []span {
	tp := c.tier
	var cuts []float64
	for _, cl := range tp.clips {
		if cl.edge == k {
			cuts = append(cuts, cl.s0, cl.s1)
		}
	}
	if len(cuts) == 0 {
		return []span{{a, b, tp.z0}}
	}
	lo, hi := math.Min(a.y, b.y), math.Max(a.y, b.y)
	cuts = append(cuts, lo, hi)
	slices.Sort(cuts)
	var out []span
	for i := 0; i+1 < len(cuts); i++ {
		s0, s1 := math.Max(cuts[i], lo), math.Min(cuts[i+1], hi)
		if s1-s0 < 0.01 {
			continue
		}
		z, mid := tp.z0, (s0+s1)/2
		for _, cl := range tp.clips {
			if cl.edge == k && mid > cl.s0 && mid < cl.s1 {
				z = math.Max(z, cl.z)
			}
		}
		if z >= tp.z1-0.02 {
			continue
		}
		pa, pb := fv{a.x, s0}, fv{a.x, s1}
		if a.y > b.y {
			pa, pb = pb, pa
		}
		out = append(out, span{pa, pb, z})
	}
	return out
}

// streetSide is whether the wall a→b, facing (nx, ny), looks onto open
// ground across the pavement.
func (c *facadeCtx) streetSide(a, b fv, nx, ny float64) bool {
	m := &c.w.Masks[world.LayerWalk]
	for _, f := range []float64{0.25, 0.5, 0.75} {
		x, y := a.x+(b.x-a.x)*f+nx*StreetProbePx, a.y+(b.y-a.y)*f+ny*StreetProbePx
		if x >= 0 && y >= 0 && m.Open(int(x)/world.MaskCell, int(y)/world.MaskCell) {
			return true
		}
	}
	return false
}

// windows draws the window grid of one wall from z (where it shows) up:
// floors of MassFloorH from the tier's foot, a column every pitch px. Glass
// blocks show only their lit windows, merged along a floor into bands (the
// dark glass is the wall); punched windows show dark ones too, unless the
// wall is so wide they would cost too much.
func (c *facadeCtx) windows(a, b fv, nx, ny, z float64, k int) {
	tp, pal := c.tier, c.pal
	l := math.Hypot(b.x-a.x, b.y-a.y)
	cols := int((l - 2*WinMarginPx) / pal.pitch)
	if cols < 1 {
		return
	}
	floors := int((tp.z1-tp.z0)/MassFloorH + 1e-6)
	off := (l - float64(cols)*pal.pitch) / 2
	ux, uy := (b.x-a.x)/l, (b.y-a.y)/l
	pt := func(s float64) fv { return fv{a.x + ux*s, a.y + uy*s} }
	south := ny > 0.7
	for f := range floors {
		zb := tp.z0 + float64(f)*MassFloorH + WinSillH
		zt := tp.z0 + float64(f+1)*MassFloorH - WinHeadH
		if zb < z || zt > tp.z1 {
			continue
		}
		run := -1
		for col := 0; col <= cols; col++ {
			lit := col < cols && c.lit(k, f, col)
			if pal.bands {
				if lit && run < 0 {
					run = col
				}
				if !lit && run >= 0 {
					s0, s1 := off+float64(run)*pal.pitch+0.5, off+float64(col)*pal.pitch-0.5
					lc := c.litCol(k, f, run)
					c.m.face(pt(s0), pt(s1), zb, zt, nx, ny, shadeCol(lc, 0.86), lc, whiteRect)
					run = -1
				}
				continue
			}
			if col == cols || (!lit && !south) || (!lit && cols > MaxDarkCols) {
				continue
			}
			s0 := off + float64(col)*pal.pitch + (pal.pitch-pal.winW)/2
			wc := pal.dark
			if lit {
				wc = c.litCol(k, f, col)
			}
			c.m.face(pt(s0), pt(s0+pal.winW), zb, zt, nx, ny, shadeCol(wc, 0.86), wc, whiteRect)
		}
	}
}

// lit is whether a window is lit: some floors work late as a whole, the
// rest a window here and there.
func (c *facadeCtx) lit(k, f, col int) bool {
	s := c.p.lot.Seed
	floor := hash4(s, uint32(c.t), uint32(f), 77)
	if floor%5 == 0 {
		return hash4(s, uint32(k), uint32(f), uint32(col))%10 < 8
	}
	return hash4(s, uint32(k*7+c.t), uint32(f), uint32(col))%100 < uint32(c.pal.litPct)
}

// litCol is a lit window's colour: the half's light, a few in the other.
func (c *facadeCtx) litCol(k, f, col int) color.NRGBA {
	h := hash4(c.p.lot.Seed, uint32(k), uint32(f), uint32(col)+99)
	return c.pal.lit[h%uint32(len(c.pal.lit))]
}

// hash4 is a fixed mix of four numbers.
func hash4(a, b, c, d uint32) uint32 {
	h := a*0x9e3779b1 ^ b*0x85ebca77 ^ c*0xc2b2ae3d ^ d*0x27d4eb2f
	h ^= h >> 15
	h *= 0x2c1b3c6d
	h ^= h >> 12
	h *= 0x297a2d39
	h ^= h >> 15
	return h
}

// shopFronts fills a street-side wall of a shop tier with shops: each a
// lit window or a rolled-down shutter, a sign board above it, some with an
// awning reaching over the pavement (inside the lot, and only as high as
// the rule allows there).
func (c *facadeCtx) shopFronts(a, b fv, nx, ny float64, k int) {
	tp := c.tier
	l := math.Hypot(b.x-a.x, b.y-a.y)
	n := max(1, int(math.Round(l/ShopW)))
	sw := l / float64(n)
	ux, uy := (b.x-a.x)/l, (b.y-a.y)/l
	pt := func(s float64) fv { return fv{a.x + ux*s, a.y + uy*s} }
	for i := range n {
		h := hash4(c.p.lot.Seed, uint32(k), uint32(i), 5)
		s0, s1 := float64(i)*sw+ShopPierPx, float64(i+1)*sw-ShopPierPx
		if s1-s0 < 6 {
			continue
		}
		pa, pb := pt(s0), pt(s1)
		z0, zs := tp.z0+0.02, tp.z0+ShopGlassH
		if h%7 == 0 {
			c.m.face(pa, pb, z0, zs, nx, ny, shutterCol, shadeCol(shutterCol, 1.15), whiteRect)
		} else {
			lc := shopLit[c.p.half][h%uint32(len(shopLit[c.p.half]))]
			c.m.face(pa, pb, z0, zs, nx, ny, lc, shadeCol(lc, 0.8), whiteRect)
		}
		c.fascia(pa, pb, zs+0.02, tp.z1-0.03, nx, ny, h)
		if h%4 == 0 {
			c.awning(pa, pb, zs, nx, ny, h)
		}
	}
}

// fascia is a shop's sign band: a plain lit band along the wall, and on a
// wall that faces the camera a shop name from shopNames on a board of
// the text's own shape (SignTexelsPerUnit, one texel a screen pixel at
// k = 2), leaning back so the camera sees it nearly face-on, its foot just
// in front of the wall. Stretching the name over the whole band, as M3
// first did, squeezed 14 font rows into 4 screen rows and the letters
// broke up; a wall seen at an angle, or a band too small for the name,
// keeps the plain band.
func (c *facadeCtx) fascia(a, b fv, z0, z1, nx, ny float64, h uint32) {
	bg := fasciaCols[h%uint32(len(fasciaCols))]
	c.m.face(a, b, z0, z1, nx, ny, bg, bg, whiteRect)
	if ny < FasciaFaceCam {
		return
	}
	name := shopNames[(h>>4)%uint32(len(shopNames))]
	r, col := c.at.sign(name, fasciaInk, bg, 2)
	if r.uv == whiteRect {
		return // no font: the plain band is the sign
	}
	lean := FasciaLeanD * math.Pi / 180
	bw := float64(r.w) / SignTexelsPerUnit * world.PxPerUnit
	bh := float64(r.h) / SignTexelsPerUnit
	if bw > math.Hypot(b.x-a.x, b.y-a.y)-2 || bh*math.Cos(lean) > z1-z0 {
		return
	}
	db := bh * math.Sin(lean) * world.PxPerUnit
	cx, cy := (a.x+b.x)/2+nx*db, (a.y+b.y)/2+ny*db
	for _, q := range boardFoot(cx, cy, nx, ny, bw, bh) {
		if !inConvex(c.p.poly, q.x, q.y, 0) {
			return
		}
	}
	c.m.board(cx, cy, nx, ny, bw, z0, bh, r.uv, col, color.NRGBA{})
}

// awning is a sloping canopy over a shop's window, reaching AwningPx out.
func (c *facadeCtx) awning(a, b fv, z, nx, ny float64, h uint32) {
	o := AwningPx
	poly := []fv{a, b, {b.x + nx*o, b.y + ny*o}, {a.x + nx*o, a.y + ny*o}}
	if !inConvex(c.p.poly, poly[2].x, poly[2].y, 0) || !inConvex(c.p.poly, poly[3].x, poly[3].y, 0) {
		return
	}
	if c.g.polyAllowed(poly) < z+0.02 {
		return
	}
	col := awningCols[h%uint32(len(awningCols))]
	up := at(a.x, a.y, z+0.02)
	p := [4]V3{up, at(b.x, b.y, z+0.02), at(poly[2].x, poly[2].y, z-AwningDrop), at(poly[3].x, poly[3].y, z-AwningDrop)}
	c.m.quadUV(p, [4][2]float32{whiteUV, whiteUV, whiteUV, whiteUV}, [4]color.NRGBA{col, col, shadeCol(col, 0.8), shadeCol(col, 0.8)}, [3]float64{nx * 0.5, 1, ny * 0.5})
}

// roof is the tier's top: a light parapet rim round a darker roof (a
// lower tier, mostly under the one above it, shows only the rim colour).
func (c *facadeCtx) roof() {
	tp := c.tier
	c.m.topPoly(tp.poly, tp.z1, c.pal.rim)
	if c.t < len(c.p.tiers)-1 {
		return
	}
	in := inset(tp.poly, func(int) float64 { return ParapetPx })
	if in == nil {
		return
	}
	c.m.topPoly(in, tp.z1, c.pal.roof)
	c.roofPatches(in)
}

// roofPatches lays a few flat things on the roof, flush with it: a lit
// skylight (someone is still working under it), a hatch, a patch of
// newer membrane. Flat, so they cost no height.
func (c *facadeCtx) roofPatches(in []fv) {
	x0, y0, x1, y1 := bounds(in)
	s := c.p.lot.Seed
	for k := range 2 {
		h := hash4(s, uint32(k), 61, 9)
		w, d := 6+float64(h%10), 5+float64(h>>4%8)
		px := x0 + 4 + float64(h>>8%1000)/1000*math.Max(0, x1-x0-w-8)
		py := y0 + 4 + float64(h>>18%1000)/1000*math.Max(0, y1-y0-d-8)
		q := rectPoly(px, py, px+w, py+d)
		if !allIn(in, q) {
			continue
		}
		col := shadeCol(c.pal.roof, 1.25)
		switch h % 3 {
		case 0:
			col = c.pal.lit[h>>3%uint32(len(c.pal.lit))]
		case 1:
			col = shadeCol(c.pal.roof, 0.8)
		}
		c.m.topPoly(q, c.tier.z1, col)
	}
}
