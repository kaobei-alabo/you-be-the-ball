package view

import (
	"image/color"
	"math"
)

// The flying pieces: small closed solids and two-sided plates, built at
// the size they are drawn, about their own middle, wound counter-clockwise
// from outside (scene3d culls back faces, so a convex piece needs no
// sorting). Each is lit by its vertex colours the way the statics are
// (worldgen bakes their light), because effects are shadeless too.

// makeFlyer builds flying mesh id.
func makeFlyer(b *mb, id MeshID) {
	switch id {
	case MeshPie:
		b.pie()
	case MeshPan:
		b.drum(0.2, -0.03, 0.03, 12, 0, 2*math.Pi, shade(fxIron, 1.3), shade(fxIron, 0.8), fxIron)
		b.box(FxV{0.19, -0.018, -0.03}, FxV{0.48, 0.018, 0.03}, fxWood)
	case MeshSeal:
		b.box(FxV{-0.13, -0.16, -0.13}, FxV{0.13, -0.04, 0.13}, fxRed)
		b.drum(0.055, -0.04, 0.1, 8, 0, 2*math.Pi, fxWood, fxWood, fxWood)
		b.drum(0.085, 0.1, 0.16, 8, 0, 2*math.Pi, shade(fxWood, 1.15), shade(fxWood, 1.2), fxWood)
	case MeshFlag:
		b.box(FxV{-0.018, -0.4, -0.018}, FxV{0.018, 0.4, 0.018}, color.NRGBA{0xb0, 0xb4, 0xbc, 0xff})
		b.plate(FxV{0, 0, 1}, fxRed, shade(fxRed, 0.7), FxV{0.018, 0.4, 0}, FxV{0.36, 0.36, 0}, FxV{0.36, 0.1, 0}, FxV{0.018, 0.12, 0})
	case MeshMug:
		b.drum(0.075, -0.1, 0.07, 8, 0, 2*math.Pi, fxBeer, shade(fxBeer, 1.1), fxBeer)
		b.drum(0.085, 0.07, 0.11, 8, 0, 2*math.Pi, fxFoam, fxFoam, fxFoam)
		b.box(FxV{0.07, -0.06, -0.015}, FxV{0.125, 0.04, 0.015}, shade(fxBeer, 0.9))
	case MeshChart:
		b.chart()
	case MeshClock:
		b.clock()
	case MeshBolt:
		b.bolt()
	case MeshCard:
		b.box(FxV{-0.11, -0.007, -0.065}, FxV{0.11, 0.007, 0.065}, fxPaper)
		b.face(up, fxBlue, FxV{-0.11, 0.0075, -0.065}, FxV{0.11, 0.0075, -0.065}, FxV{0.11, 0.0075, -0.03}, FxV{-0.11, 0.0075, -0.03})
	case MeshPaper:
		b.box(FxV{-0.07, -0.006, -0.12}, FxV{0.07, 0.006, 0.12}, fxPaper)
		for i := range 3 {
			z := -0.07 + 0.06*float32(i)
			b.face(up, color.NRGBA{0x80, 0x84, 0x8c, 0xff}, FxV{-0.05, 0.0065, z}, FxV{0.05, 0.0065, z}, FxV{0.05, 0.0065, z + 0.015}, FxV{-0.05, 0.0065, z + 0.015})
		}
	case MeshBadge:
		b.box(FxV{-0.08, -0.008, -0.11}, FxV{0.08, 0.008, 0.11}, fxPaper)
		b.face(up, fxGold, FxV{-0.08, 0.0085, -0.11}, FxV{0.08, 0.0085, -0.11}, FxV{0.08, 0.0085, -0.06}, FxV{-0.08, 0.0085, -0.06})
		b.face(up, color.NRGBA{0x9a, 0xa8, 0xc0, 0xff}, FxV{-0.05, 0.0085, -0.03}, FxV{0.05, 0.0085, -0.03}, FxV{0.05, 0.0085, 0.07}, FxV{-0.05, 0.0085, 0.07})
	case MeshGlass:
		b.magnifier()
	case MeshDrop:
		b.drop()
	default:
		makeFlyer2(b, id)
	}
}

// pie is 畫大餅's flatbread: a golden disc with a slice gone, darker at
// its crust, three sesame seeds on top.
func (b *mb) pie() {
	const r, h = 0.3, 0.035
	b.drum(r, -h, h, 14, math.Pi/3+0.4, 2*math.Pi+0.4, fxCrust, fxBread, fxCrust)
	seed := color.NRGBA{0xfc, 0xf4, 0xd8, 0xff}
	for _, s := range [3][2]float32{{-0.12, 0.04}, {0.02, 0.13}, {-0.04, -0.1}} {
		x, z := s[0], s[1]
		b.face(up, seed, FxV{x - 0.02, h + 0.001, z - 0.01}, FxV{x + 0.02, h + 0.001, z - 0.01}, FxV{x + 0.02, h + 0.001, z + 0.01}, FxV{x - 0.02, h + 0.001, z + 0.01})
	}
}

// chart is 年底衝業績's sales chart: three rising gold bars on a base and
// a green arrow shooting up past them, seen from the front (+Z).
func (b *mb) chart() {
	for i, hgt := range [3]float32{0.12, 0.22, 0.34} {
		x0 := -0.22 + 0.16*float32(i)
		b.box(FxV{x0, -0.17, -0.035}, FxV{x0 + 0.12, -0.17 + hgt, 0.035}, fxGold)
	}
	g, back := fxGreen, shade(fxGreen, 0.6)
	b.plate(FxV{0, 0, 1}, g, back, FxV{-0.26, -0.02, 0.05}, FxV{0.1, 0.16, 0.05}, FxV{0.12, 0.12, 0.05}, FxV{-0.24, -0.06, 0.05})
	b.plate(FxV{0, 0, 1}, g, back, FxV{0.04, 0.2, 0.05}, FxV{0.24, 0.26, 0.05}, FxV{0.17, 0.07, 0.05})
}

// clock is 準時下班's wall clock at six o'clock: a white face in a red rim,
// its twelve toward −Z (the top, once the pose leans it to the camera).
func (b *mb) clock() {
	b.drum(0.2, -0.025, 0.025, 14, 0, 2*math.Pi, fxPaper, fxWhite, fxRed)
	y := float32(0.0265)
	for i := range 4 {
		a := math.Pi / 2 * float64(i)
		p := ringPt(a, 0.165, y)
		px, pz := p.Z*0.12, -p.X*0.12
		q := ringPt(a, 0.135, y)
		b.face(up, fxInk, FxV{p.X - px, y, p.Z - pz}, FxV{p.X + px, y, p.Z + pz}, FxV{q.X + px, y, q.Z + pz}, FxV{q.X - px, y, q.Z - pz})
	}
	b.face(up, fxInk, FxV{-0.014, y, -0.15}, FxV{0.014, y, -0.15}, FxV{0.014, y, 0.01}, FxV{-0.014, y, 0.01}) // the minute hand at 12
	b.face(up, fxInk, FxV{-0.02, y, -0.01}, FxV{0.02, y, -0.01}, FxV{0.02, y, 0.1}, FxV{-0.02, y, 0.1})       // the hour hand at 6
}

// bolt is 全棟停電's lightning bolt, a two-sided zigzag facing +Z.
func (b *mb) bolt() {
	c, back := fxYellow, shade(fxYellow, 0.75)
	n := FxV{0, 0, 1}
	b.plate(n, c, back, FxV{-0.06, 0.32, 0}, FxV{0.12, 0.32, 0}, FxV{0.02, 0.06, 0}, FxV{-0.13, -0.02, 0})
	b.plate(n, c, back, FxV{-0.13, -0.02, 0}, FxV{0.02, 0.06, 0}, FxV{0.13, 0.06, 0}, FxV{-0.01, -0.02, 0})
	b.plate(n, c, back, FxV{-0.01, -0.02, 0}, FxV{0.13, 0.06, 0}, FxV{-0.1, -0.32, 0})
}

// magnifier is 突擊檢查's magnifying glass, lying flat: a dark rim, a pale
// lens and a wooden handle along +X.
func (b *mb) magnifier() {
	const n = 10
	rim, lens := fxIron, color.NRGBA{0xb8, 0xe0, 0xf8, 0xff}
	for i := range n {
		a0, a1 := 2*math.Pi*float64(i)/n, 2*math.Pi*float64(i+1)/n
		b.plate(up, shade(rim, 1.3), rim, ringPt(a0, 0.11, 0), ringPt(a0, 0.15, 0), ringPt(a1, 0.15, 0), ringPt(a1, 0.11, 0))
		b.plate(up, lens, shade(lens, 0.7), FxV{0, 0, 0}, ringPt(a0, 0.11, 0), ringPt(a1, 0.11, 0))
	}
	b.box(FxV{0.15, -0.02, -0.025}, FxV{0.36, 0.02, 0.025}, fxWood)
}

// drop is 送水來了's splash: a water drop, a point up.
func (b *mb) drop() {
	ring := [4]FxV{{0.08, 0, 0}, {0, 0, -0.08}, {-0.08, 0, 0}, {0, 0, 0.08}}
	top, bottom := FxV{0, 0.18, 0}, FxV{0, -0.08, 0}
	for i := range 4 {
		a, c := ring[i], ring[(i+1)%4]
		mid := FxV{(a.X + c.X) / 2, 0, (a.Z + c.Z) / 2}
		b.face(FxV{mid.X, 0.5, mid.Z}, shade(fxWater, 1.1), a, c, top)
		b.face(FxV{mid.X, -0.5, mid.Z}, shade(fxWater, 0.7), a, c, bottom)
	}
}
