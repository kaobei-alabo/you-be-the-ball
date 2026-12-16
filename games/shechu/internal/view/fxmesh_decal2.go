package view

import (
	"image/color"
	"math"
)

// The decals of the ranged 社畜 (M4), built like those of fxmesh_decal.go:
// flat at FxDecalH, a unit in radius (a strip from x 0 to x 1, half a unit
// either side), white where the effect's tint should show and in their own
// colours where the look is the thing itself (the ledger, the paint, the
// parchment, the carpet). Later triangles are painted over earlier ones.

// More effect colours, each the thing it is.
var (
	fxCream   = color.NRGBA{0xf6, 0xee, 0xd2, 0xff} // ledger paper
	fxRule    = color.NRGBA{0x6c, 0x9c, 0xd8, 0xff} // a ledger's ruled lines
	fxLedger  = color.NRGBA{0x2e, 0x7a, 0x52, 0xff} // a ledger's green cover band
	fxMagenta = color.NRGBA{0xff, 0x3c, 0xc8, 0xff}
	fxCyanInk = color.NRGBA{0x28, 0xd0, 0xf0, 0xff}
	fxLime    = color.NRGBA{0x9c, 0xf0, 0x3c, 0xff}
	fxOrange  = color.NRGBA{0xff, 0x8c, 0x28, 0xff}
	fxCarpet  = color.NRGBA{0x5a, 0x28, 0x90, 0xff} // a purple carpet: a red one under the blue team's standee read as red
	fxBox     = color.NRGBA{0xb0, 0x84, 0x52, 0xff} // cardboard
	fxSuit    = color.NRGBA{0x2a, 0x2e, 0x3a, 0xff}
	fxSkin    = color.NRGBA{0xf0, 0xc8, 0xa0, 0xff}
)

// makeDecal2 builds the M4 decal id.
func makeDecal2(b *mb, id MeshID) {
	switch id {
	case MeshCode:
		b.code()
	case MeshGlow:
		b.disc(1, 12, withA(fxWhite, 0.55), withA(fxWhite, 0))
	case MeshLedger:
		b.ledger()
	case MeshReticle:
		b.band(0.8, 0.94, 12, withA(fxWhite, 0.95), nil)
		for i := range 4 {
			a := math.Pi/4 + float64(i)*math.Pi/2
			b.tick(a, 0.5, 1.12, 0.07, withA(fxWhite, 0.95))
		}
	case MeshSplat:
		b.splat()
	case MeshCrop:
		b.crop()
	case MeshStrap:
		b.band(0.74, 0.92, 16, withA(fxWhite, 0.9), nil)
		for i := range 4 {
			a := float64(i) * math.Pi / 2
			b.tick(a, 0.66, 1, 0.16, withA(fxWhite, 1))
		}
	case MeshSummons:
		b.band(0.9, 1, 16, withA(fxWhite, 0.95), nil)
		b.band(0.7, 0.75, 16, withA(fxWhite, 0.9), nil)
		for i := range 8 {
			b.tick(2*math.Pi*float64(i)/8+math.Pi/8, 0.77, 0.88, 0.035, withA(fxWhite, 0.9))
		}
	case MeshContract:
		b.contract()
	case MeshNoCast:
		b.band(0.8, 1, 16, withA(fxWhite, 0.95), nil)
		b.bar(math.Pi/4, 0.82, 0.11, withA(fxWhite, 0.95))
	case MeshStory:
		b.story()
	case MeshCarpet:
		b.flat(withA(fxGold, 0.95), FxV{-1, FxDecalH, -0.62}, FxV{1, FxDecalH, -0.62}, FxV{1, FxDecalH, 0.62}, FxV{-1, FxDecalH, 0.62})
		b.flat(withA(fxCarpet, 0.95), FxV{-0.9, FxDecalH, -0.52}, FxV{0.9, FxDecalH, -0.52}, FxV{0.9, FxDecalH, 0.52}, FxV{-0.9, FxDecalH, 0.52})
	case MeshCardboard:
		b.cardboard()
	default:
		makeDecal3(b, id)
	}
}

// tick is a bar from radius r0 to r1 at angle a, w half wide.
func (b *mb) tick(a float64, r0, r1, w float32, c color.NRGBA) {
	ux, uz := float32(math.Cos(a)), -float32(math.Sin(a))
	px, pz := -uz*w, ux*w
	b.flat(c, FxV{ux*r0 - px, FxDecalH, uz*r0 - pz}, FxV{ux*r1 - px, FxDecalH, uz*r1 - pz},
		FxV{ux*r1 + px, FxDecalH, uz*r1 + pz}, FxV{ux*r0 + px, FxDecalH, uz*r0 + pz})
}

// rectXZ is a flat rectangle from (x0, z0) to (x1, z1).
func (b *mb) rectXZ(c color.NRGBA, x0, z0, x1, z1 float32) {
	b.flat(c, FxV{x0, FxDecalH, z0}, FxV{x1, FxDecalH, z0}, FxV{x1, FxDecalH, z1}, FxV{x0, FxDecalH, z1})
}

// code is 緊急上線's line: a faint strip under three rows of code, each
// row bars of different lengths like indented lines, and a bright head at
// x 1 where the line is being written.
func (b *mb) code() {
	b.rectXZ(withA(fxWhite, 0.16), 0, -0.5, 1, 0.5)
	rows := [3][]float32{
		{0, 0.1, 0.14, 0.32, 0.36, 0.42, 0.5, 0.7, 0.75, 0.88},
		{0.06, 0.24, 0.3, 0.38, 0.44, 0.62, 0.68, 0.74, 0.8, 0.96},
		{0.12, 0.2, 0.26, 0.5, 0.56, 0.64, 0.72, 0.82, 0.86, 0.94},
	}
	for r, segs := range rows {
		z := -0.3 + 0.3*float32(r)
		for i := 0; i+1 < len(segs); i += 2 {
			b.rectXZ(withA(fxWhite, 0.95), segs[i], z-0.09, segs[i+1], z+0.09)
		}
	}
	b.rectXZ(withA(fxWhite, 1), 0.95, -0.5, 1, 0.5)
}

// ledger is 對帳中勿擾's mat: a square of ledger paper with a green cover
// band at the top (toward −Z, the top of the screen), blue ruled lines,
// a red margin and a darker column line.
func (b *mb) ledger() {
	const h = 0.76
	b.rectXZ(withA(fxInk, 0.45), -h+0.04, -h+0.06, h+0.06, h+0.08) // its shadow
	b.rectXZ(withA(fxCream, 0.92), -h, -h, h, h)
	b.rectXZ(withA(fxLedger, 0.95), -h, -h, h, -h+0.2)
	for i := range 6 {
		z := -h + 0.34 + 0.2*float32(i)
		b.rectXZ(withA(fxRule, 0.9), -h+0.06, z, h-0.06, z+0.025)
	}
	b.rectXZ(withA(fxRed, 0.9), -h+0.3, -h+0.2, -h+0.33, h)
	b.rectXZ(withA(fxRule, 0.8), h-0.42, -h+0.2, h-0.4, h)
}

// splat is a splash of paint: a wobbly magenta blob with cyan, yellow
// and lime drops thrown round it.
func (b *mb) splat() {
	const n = 12
	r := func(i int) float32 { return 0.5 + 0.1*float32(math.Sin(float64(i)*2.7)+math.Cos(float64(i)*1.3)) }
	c := withA(fxMagenta, 0.82)
	for i := range n {
		a0, a1 := 2*math.Pi*float64(i)/n, 2*math.Pi*float64(i+1)/n
		b.triN(up, [3]FxV{{0, FxDecalH, 0}, ringPt(a0, r(i), FxDecalH), ringPt(a1, r(i+1), FxDecalH)}, [3]color.NRGBA{c, c, c})
	}
	drops := []struct {
		a, d, r float64
		c       color.NRGBA
	}{{0.3, 0.8, 0.17, fxCyanInk}, {1.9, 0.84, 0.14, fxYellow}, {3.3, 0.76, 0.16, fxLime}, {4.8, 0.86, 0.13, fxYellow}}
	for _, d := range drops {
		x, z := float32(math.Cos(d.a)*d.d), -float32(math.Sin(d.a)*d.d)
		dc := withA(d.c, 0.85)
		for i := range 8 {
			a0, a1 := 2*math.Pi*float64(i)/8, 2*math.Pi*float64(i+1)/8
			p0, p1 := ringPt(a0, float32(d.r), FxDecalH), ringPt(a1, float32(d.r), FxDecalH)
			b.flat(dc, FxV{x, FxDecalH, z}, FxV{x + p0.X, FxDecalH, z + p0.Z}, FxV{x + p1.X, FxDecalH, z + p1.Z})
		}
	}
}

// crop is a designer's four crop marks round a square three quarters of
// the radius across.
func (b *mb) crop() {
	const s, l, w = 0.72, 0.3, 0.05
	c := withA(fxWhite, 0.95)
	for _, q := range [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		x, z := q[0]*s, q[1]*s
		b.rectXZ(c, min(x, x-q[0]*l), min(z, z+q[1]*w), max(x, x-q[0]*l), max(z, z+q[1]*w))
		b.rectXZ(c, min(x, x+q[0]*w), min(z, z-q[1]*l), max(x, x+q[0]*w), max(z, z-q[1]*l))
	}
}

// contract is 競業禁止's circle: faint parchment inside a gold rim, with
// eight red seals on the rim.
func (b *mb) contract() {
	b.disc(0.86, 12, withA(fxBread, 0.16), withA(fxBread, 0.32))
	b.band(0.9, 1, 16, withA(fxGold, 0.95), nil)
	for i := range 8 { // a red seal on the rim, a small diamond
		a := 2*math.Pi*float64(i)/8 + math.Pi/8
		c, r := ringPt(a, 0.95, FxDecalH), float32(0.07)
		b.flat(withA(fxRed, 1), FxV{c.X - r, FxDecalH, c.Z}, FxV{c.X, FxDecalH, c.Z - r}, FxV{c.X + r, FxDecalH, c.Z}, FxV{c.X, FxDecalH, c.Z + r})
	}
}

// story is 限時動態's marker: a story ring shading from pink through
// orange to yellow.
func (b *mb) story() {
	const n = 12
	for i := range n {
		t := float64(i) / n
		c := withA(lerpCol(lerpCol(fxMagenta, fxOrange, min(t*2, 1)), fxYellow, max(t*2-1, 0)), 0.95)
		a0, a1 := 2*math.Pi*t, 2*math.Pi*float64(i+1)/n
		b.flat(c, ringPt(a0, 0.76, FxDecalH), ringPt(a0, 1, FxDecalH), ringPt(a1, 1, FxDecalH), ringPt(a1, 0.76, FxDecalH))
	}
}

// cardboard is the 董事長立牌 knocked flat: a brown board with the
// chairman printed on it, lying head to the north.
func (b *mb) cardboard() {
	b.rectXZ(withA(fxInk, 0.4), -0.5, -0.9, 0.58, 0.96)
	b.rectXZ(withA(fxBox, 0.98), -0.52, -0.94, 0.52, 0.9)
	b.rectXZ(withA(fxSuit, 1), -0.38, -0.3, 0.38, 0.8)
	b.rectXZ(withA(fxWhite, 1), -0.08, -0.3, 0.08, 0.3)
	b.rectXZ(withA(fxRed, 1), -0.04, -0.26, 0.04, 0.2)
	for i := range 10 {
		a0, a1 := 2*math.Pi*float64(i)/10, 2*math.Pi*float64(i+1)/10
		p0, p1 := ringPt(a0, 0.24, FxDecalH), ringPt(a1, 0.24, FxDecalH)
		b.flat(withA(fxSkin, 1), FxV{0, FxDecalH, -0.56}, FxV{p0.X, FxDecalH, -0.56 + p0.Z}, FxV{p1.X, FxDecalH, -0.56 + p1.Z})
	}
}

// lerpCol is the colour a share t of the way from a to b.
func lerpCol(a, b color.NRGBA, t float64) color.NRGBA {
	t = max(0, min(t, 1))
	f := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*(1-t) + float64(y)*t)) }
	return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), f(a.A, b.A)}
}
