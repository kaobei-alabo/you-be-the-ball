package view

import (
	"image/color"
	"math"
)

// The flying pieces of the ranged 社畜 (M4), built like those of
// fxmesh_fly.go: closed solids and two-sided plates at their drawn size
// about their middle, lit by vertex colour. Flat things (a note, a post,
// a calendar page) lie in the XZ plane, their top toward −Z, and are
// leaned to the camera by their pose (FaceCam); upright things (a
// monitor, a door, a banner) stand in the XY plane facing +Z, the camera's
// side. A shot's piece points along +X, the way it flies.

// More flying colours.
var (
	fxBug     = color.NRGBA{0x48, 0xe0, 0x5c, 0xff}
	fxScreen  = color.NRGBA{0xb4, 0xf0, 0xff, 0xff}
	fxSmoke   = color.NRGBA{0xb4, 0xb8, 0xc2, 0xff} // pale, to show on the night street
	fxBubble  = color.NRGBA{0xa4, 0xaa, 0xb4, 0xff}
	fxNote    = color.NRGBA{0xff, 0xe4, 0x4c, 0xff}
	fxManila  = color.NRGBA{0xe0, 0xb8, 0x6c, 0xff}
	fxPinkFx  = color.NRGBA{0xff, 0x64, 0xa8, 0xff}
	fxHeal    = color.NRGBA{0x4c, 0xe0, 0x7a, 0xff}
	fxCoffee  = color.NRGBA{0x6a, 0x3c, 0x1c, 0xff}
	fxDead    = color.NRGBA{0xff, 0x6a, 0x24, 0xff} // the deadline banner
	fxGrey    = color.NRGBA{0x9a, 0x9e, 0xa8, 0xff}
	fxShareFx = color.NRGBA{0x3c, 0xd8, 0xff, 0xff}
)

// makeFlyer2 builds the M4 flying mesh id.
func makeFlyer2(b *mb, id MeshID) {
	switch id {
	case MeshBug:
		b.bug()
	case MeshPaint:
		b.drum(0.13, -0.07, 0.07, 10, 0, 2*math.Pi, shade(fxMagenta, 1.15), shade(fxMagenta, 1.3), fxMagenta)
	case MeshPlane:
		b.plane()
	case MeshNote:
		b.box(FxV{-0.13, -0.006, -0.13}, FxV{0.13, 0.006, 0.13}, fxNote)
		b.onTop(shade(fxNote, 0.82), 0.0065, -0.13, -0.13, 0.13, -0.08)
		for i := range 3 {
			z := -0.03 + 0.06*float32(i)
			b.onTop(fxGrey, 0.0065, -0.09, z, 0.09-0.04*float32(i), z+0.018)
		}
	case MeshLetter:
		b.box(FxV{-0.15, -0.007, -0.1}, FxV{0.15, 0.007, 0.1}, fxPaper)
		b.face(up, shade(fxPaper, 0.82), FxV{-0.15, 0.0075, -0.1}, FxV{0.15, 0.0075, -0.1}, FxV{0, 0.0075, 0.03})
		b.drumAt(0, 0.03, 0.04, 0.007, 0.022, fxRed)
	case MeshHeart:
		b.drumAt(-0.075, -0.04, 0.085, -0.035, 0.035, fxPinkFx)
		b.drumAt(0.075, -0.04, 0.085, -0.035, 0.035, fxPinkFx)
		b.prism(-0.035, 0.035, fxPinkFx, [2]float32{-0.158, -0.02}, [2]float32{0, 0.2}, [2]float32{0.158, -0.02})
	case MeshFolder:
		b.box(FxV{-0.16, -0.008, -0.11}, FxV{0.16, 0.008, 0.11}, fxManila)
		b.box(FxV{-0.16, -0.008, -0.145}, FxV{-0.04, 0.008, -0.11}, shade(fxManila, 0.9))
		b.onTop(fxPaper, 0.0085, -0.12, -0.1, 0.13, -0.07)
	case MeshBubble:
		b.bubble()
	case MeshMonitor:
		b.monitor()
	case MeshCloud:
		b.drumAt(0, 0, 0.14, -0.06, 0.07, fxSmoke)
		b.drumAt(-0.15, 0.02, 0.1, -0.05, 0.04, shade(fxSmoke, 0.9))
		b.drumAt(0.14, 0.03, 0.11, -0.05, 0.05, shade(fxSmoke, 0.95))
	case MeshDabs:
		b.drumAt(-0.12, 0.02, 0.07, -0.04, 0.04, fxCyanInk)
		b.drumAt(0.02, -0.08, 0.08, -0.04, 0.04, fxMagenta)
		b.drumAt(0.12, 0.07, 0.065, -0.04, 0.04, fxYellow)
	case MeshLogo:
		b.logo()
	case MeshPlus:
		b.box(FxV{-0.16, -0.055, -0.04}, FxV{0.16, 0.055, 0.04}, fxHeal)
		b.box(FxV{-0.055, -0.16, -0.04}, FxV{0.055, 0.16, 0.04}, fxHeal)
	case MeshEnvelope:
		b.box(FxV{-0.1, -0.15, -0.015}, FxV{0.1, 0.15, 0.015}, fxRed)
		b.onFront(fxGold, 0.016, -0.055, -0.03, 0.055, 0.08)
		b.onFront(fxGold, 0.016, -0.1, 0.1, 0.1, 0.115)
	case MeshDoor:
		b.box(FxV{-0.15, -0.27, -0.02}, FxV{0.15, 0.27, 0.02}, fxWood)
		b.onFront(fxPaper, 0.021, -0.1, 0.1, 0.1, 0.2)
		b.onFront(shade(fxWood, 0.75), 0.021, -0.1, -0.2, 0.1, 0.04)
		b.box(FxV{0.07, -0.05, 0.02}, FxV{0.11, -0.01, 0.05}, fxGold)
	case MeshBoard:
		b.board()
	case MeshBanner:
		b.banner()
	case MeshGavel:
		b.box(FxV{-0.15, -0.06, -0.06}, FxV{0.15, 0.06, 0.06}, shade(fxWood, 0.8))
		for _, x := range [2]float32{-0.11, 0.08} {
			b.box(FxV{x, -0.065, -0.065}, FxV{x + 0.03, 0.065, 0.065}, fxGold)
		}
		b.box(FxV{-0.022, 0.06, -0.022}, FxV{0.022, 0.38, 0.022}, shade(fxWood, 1.25))
	case MeshTape:
		b.tape()
	case MeshPost:
		b.post()
	case MeshShare:
		b.share()
	case MeshPin:
		b.pin()
	case MeshCup:
		b.cup()
	case MeshCalendar:
		b.calendar()
	default:
		makeFlyer3(b, id)
	}
}

// onTop is a flat rectangle on a flat piece's top face at height y.
func (b *mb) onTop(c color.NRGBA, y, x0, z0, x1, z1 float32) {
	b.face(up, c, FxV{x0, y, z0}, FxV{x1, y, z0}, FxV{x1, y, z1}, FxV{x0, y, z1})
}

// onFront is a flat rectangle on an upright piece's front face (+Z) at z.
func (b *mb) onFront(c color.NRGBA, z, x0, y0, x1, y1 float32) {
	b.face(FxV{0, 0, 1}, c, FxV{x0, y0, z}, FxV{x1, y0, z}, FxV{x1, y1, z}, FxV{x0, y1, z})
}

// drumAt is a closed disc of radius r from y0 to y1 centred on (x, z).
func (b *mb) drumAt(x, z, r, y0, y1 float32, c color.NRGBA) {
	from := len(b.m.Pos)
	b.drum(r, y0, y1, 10, 0, 2*math.Pi, shade(c, 1.12), shade(c, 1.25), c)
	for i := from; i < len(b.m.Pos); i++ {
		b.m.Pos[i].X += x
		b.m.Pos[i].Z += z
	}
}

// prism is the convex polygon pts (x, z pairs, any order round it) raised
// from y0 to y1: a closed solid, sides shaded by facing.
func (b *mb) prism(y0, y1 float32, c color.NRGBA, pts ...[2]float32) {
	var cx, cz float32
	for _, p := range pts {
		cx, cz = cx+p[0]/float32(len(pts)), cz+p[1]/float32(len(pts))
	}
	top, bottom := make([]FxV, len(pts)), make([]FxV, len(pts))
	for i, p := range pts {
		top[i], bottom[i] = FxV{p[0], y1, p[1]}, FxV{p[0], y0, p[1]}
	}
	b.face(up, shade(c, 1.12), top...)
	b.face(FxV{0, -1, 0}, shade(c, 0.5), bottom...)
	for i := range pts {
		a, d := pts[i], pts[(i+1)%len(pts)]
		mx, mz := (a[0]+d[0])/2-cx, (a[1]+d[1])/2-cz
		r := float32(math.Hypot(float64(mx), float64(mz)))
		b.face(FxV{mx, 0, mz}, shade(c, facing(mx, mz, r)), FxV{a[0], y0, a[1]}, FxV{d[0], y0, d[1]}, FxV{d[0], y1, d[1]}, FxV{a[0], y1, a[1]})
	}
}

// bug is 丟 Bug's pixel bug, head along +X: a green body, a darker head
// with white eyes, three pairs of legs.
func (b *mb) bug() {
	b.box(FxV{-0.12, -0.05, -0.1}, FxV{0.12, 0.06, 0.1}, fxBug)
	b.box(FxV{0.12, -0.04, -0.07}, FxV{0.2, 0.05, 0.07}, shade(fxBug, 0.7))
	for _, x := range [3]float32{-0.08, 0, 0.08} {
		b.box(FxV{x - 0.015, -0.05, -0.16}, FxV{x + 0.015, -0.02, 0.16}, shade(fxBug, 0.5))
	}
	for _, z := range [2]float32{-0.035, 0.035} {
		b.box(FxV{0.16, 0.05, z - 0.015}, FxV{0.19, 0.07, z + 0.015}, fxWhite)
	}
}

// plane is 發公文's paper plane, its nose along +X.
func (b *mb) plane() {
	nose, tail := FxV{0.22, 0, 0}, FxV{-0.16, 0, 0}
	back := shade(fxPaper, 0.7)
	b.plate(up, fxPaper, back, nose, FxV{-0.16, 0.025, -0.15}, tail)
	b.plate(up, fxPaper, back, nose, tail, FxV{-0.16, 0.025, 0.15})
	b.plate(FxV{0, 0, 1}, shade(fxPaper, 0.85), back, nose, tail, FxV{-0.13, -0.07, 0})
}

// bubble is 已讀不回's speech bubble, lying flat: a grey rounded box with
// its tail at the lower left (toward +Z, the bottom once leaned).
func (b *mb) bubble() {
	const w, h, c = 0.26, 0.15, 0.06
	pts := []FxV{{-w + c, 0, -h}, {w - c, 0, -h}, {w, 0, -h + c}, {w, 0, h - c}, {w - c, 0, h}, {-w + c, 0, h}, {-w, 0, h - c}, {-w, 0, -h + c}}
	b.plate(up, fxBubble, shade(fxBubble, 0.6), pts...)
	b.plate(up, fxBubble, shade(fxBubble, 0.6), FxV{-0.14, 0, h}, FxV{-0.03, 0, h}, FxV{-0.2, 0, h + 0.11})
}

// monitor is 通宵加班's monitor, upright, its screen lit with green code.
func (b *mb) monitor() {
	b.box(FxV{-0.2, -0.12, -0.025}, FxV{0.2, 0.14, 0.025}, color.NRGBA{0x30, 0x34, 0x40, 0xff})
	b.onFront(fxScreen, 0.026, -0.17, -0.09, 0.17, 0.11)
	for i, w := range [3]float32{0.2, 0.12, 0.24} {
		y := 0.06 - 0.06*float32(i)
		b.onFront(shade(fxBug, 0.85), 0.027, -0.14+0.03*float32(i%2), y, -0.14+0.03*float32(i%2)+w, y+0.025)
	}
	b.box(FxV{-0.03, -0.2, -0.02}, FxV{0.03, -0.12, 0.02}, fxIron)
	b.box(FxV{-0.1, -0.22, -0.05}, FxV{0.1, -0.2, 0.05}, fxIron)
}

// logo is Logo 再大一點's logo, lying flat: a gold five-point star in a
// magenta ring.
func (b *mb) logo() {
	back := shade(fxGold, 0.6)
	for i := range 5 {
		a := math.Pi/2 + 2*math.Pi*float64(i)/5
		tip := ringPt(a, 0.3, 0)
		l, r := ringPt(a-math.Pi/5, 0.13, 0), ringPt(a+math.Pi/5, 0.13, 0)
		b.plate(up, fxGold, back, FxV{0, 0, 0}, r, tip)
		b.plate(up, fxGold, back, FxV{0, 0, 0}, tip, l)
	}
	for i := range 20 {
		a0, a1 := 2*math.Pi*float64(i)/20, 2*math.Pi*float64(i+1)/20
		b.plate(up, fxMagenta, shade(fxMagenta, 0.6), ringPt(a0, 0.33, 0), ringPt(a0, 0.4, 0), ringPt(a1, 0.4, 0), ringPt(a1, 0.33, 0))
	}
}

// board is 站立會議's kanban board on its legs, with three notes on it.
func (b *mb) board() {
	b.box(FxV{-0.24, -0.14, -0.015}, FxV{0.24, 0.15, 0.015}, fxPaper)
	b.onFront(fxGrey, 0.016, -0.085, -0.12, -0.075, 0.13)
	b.onFront(fxGrey, 0.016, 0.075, -0.12, 0.085, 0.13)
	for i, c := range [3]color.NRGBA{fxNote, fxPinkFx, fxBug} {
		x := -0.2 + 0.16*float32(i)
		b.onFront(c, 0.017, x, 0.02-0.05*float32(i%2), x+0.09, 0.1-0.05*float32(i%2))
	}
	for _, x := range [2]float32{-0.2, 0.18} {
		b.box(FxV{x, -0.32, -0.012}, FxV{x + 0.025, -0.14, 0.012}, fxIron)
	}
}

// banner is 死線提前's banner, upright, a swallowtail at each end and a
// white clock at its left.
func (b *mb) banner() {
	b.box(FxV{-0.32, -0.09, -0.012}, FxV{0.32, 0.09, 0.012}, fxDead)
	n, back := FxV{0, 0, 1}, shade(fxDead, 0.7)
	for _, s := range [2]float32{-1, 1} {
		e := 0.32 * s
		b.plate(n, shade(fxDead, 0.9), back, FxV{e, 0.09, 0}, FxV{e + 0.12*s, 0.11, 0}, FxV{e + 0.06*s, 0, 0}, FxV{e, 0, 0})
		b.plate(n, shade(fxDead, 0.9), back, FxV{e, 0, 0}, FxV{e + 0.06*s, 0, 0}, FxV{e + 0.12*s, -0.11, 0}, FxV{e, -0.09, 0})
	}
	var face []FxV
	for i := range 8 {
		a := 2 * math.Pi * float64(i) / 8
		face = append(face, FxV{-0.22 + 0.075*float32(math.Cos(a)), 0.075 * float32(math.Sin(a)), 0.013})
	}
	b.face(n, fxPaper, face...)
	b.onFront(fxInk, 0.014, -0.226, -0.005, -0.214, 0.06)
	b.onFront(fxInk, 0.014, -0.226, -0.006, -0.18, 0.006)
}

// tape is 假扣押's loop of tape round a 社畜's middle: yellow and black
// segments, two-sided.
func (b *mb) tape() {
	const n, r, h = 16, 0.42, 0.06
	for i := range n {
		c := fxYellow
		if i%2 == 1 {
			c = fxInk
		}
		a0, a1 := 2*math.Pi*float64(i)/n, 2*math.Pi*float64(i+1)/n
		p0, p1 := ringPt(a0, r, 0), ringPt(a1, r, 0)
		mid := ringPt((a0+a1)/2, 1, 0)
		b.plate(mid, c, shade(c, 0.6), FxV{p0.X, -h, p0.Z}, FxV{p1.X, -h, p1.Z}, FxV{p1.X, h, p1.Z}, FxV{p0.X, h, p0.Z})
	}
}

// post is 觸及率's post, lying flat: a white card with a pink header, a
// picture, lines and a pink like.
func (b *mb) post() {
	b.box(FxV{-0.16, -0.008, -0.2}, FxV{0.16, 0.008, 0.2}, fxPaper)
	y := float32(0.0085)
	b.onTop(fxPinkFx, y, -0.16, -0.2, 0.16, -0.13)
	b.onTop(fxSky, y, -0.13, -0.1, 0.13, 0.06)
	b.onTop(fxGrey, y, -0.13, 0.09, 0.05, 0.11)
	b.face(up, fxPinkFx, FxV{0.1, y, 0.09}, FxV{0.13, y, 0.12}, FxV{0.1, y, 0.17}, FxV{0.07, y, 0.12})
}

// fxSky is a pale sky blue (a post's picture).
var fxSky = color.NRGBA{0x9c, 0xcc, 0xf4, 0xff}

// share is 爆紅's share icon, lying flat: three cyan dots joined.
func (b *mb) share() {
	dots := [3][2]float32{{-0.14, 0}, {0.12, -0.13}, {0.12, 0.13}}
	for _, d := range dots[1:] {
		dx, dz := d[0]-dots[0][0], d[1]-dots[0][1]
		l := float32(math.Hypot(float64(dx), float64(dz)))
		px, pz := -dz/l*0.025, dx/l*0.025
		a, e := dots[0], d
		b.plate(up, fxShareFx, shade(fxShareFx, 0.6), FxV{a[0] - px, 0, a[1] - pz}, FxV{e[0] - px, 0, e[1] - pz},
			FxV{e[0] + px, 0, e[1] + pz}, FxV{a[0] + px, 0, a[1] + pz})
	}
	for _, d := range dots {
		b.drumAt(d[0], d[1], 0.075, -0.03, 0.03, fxShareFx)
	}
}

// pin is 限時動態's map pin over the marker: a pink head and its point.
func (b *mb) pin() {
	b.drum(0.1, 0.06, 0.16, 10, 0, 2*math.Pi, shade(fxPinkFx, 1.15), fxWhite, fxPinkFx)
	tip := FxV{0, -0.22, 0}
	sq := [4]FxV{{0.07, 0.06, 0}, {0, 0.06, -0.07}, {-0.07, 0.06, 0}, {0, 0.06, 0.07}}
	b.face(up, fxPinkFx, sq[0], sq[1], sq[2], sq[3])
	for i := range 4 {
		a, c := sq[i], sq[(i+1)%4]
		mx, mz := (a.X+c.X)/2, (a.Z+c.Z)/2
		b.face(FxV{mx, -0.3, mz}, shade(fxPinkFx, facing(mx, mz, 0.05)), a, c, tip)
	}
}

// cup is 老闆的咖啡's cup on its saucer, with its handle and two wisps.
func (b *mb) cup() {
	b.drum(0.14, -0.11, -0.09, 12, 0, 2*math.Pi, fxPaper, fxWhite, shade(fxPaper, 0.9))
	b.drum(0.085, -0.09, 0.05, 12, 0, 2*math.Pi, fxPaper, fxWhite, fxPaper)
	var top []FxV
	for i := range 10 {
		top = append(top, ringPt(2*math.Pi*float64(i)/10, 0.07, 0.0505))
	}
	b.face(up, fxCoffee, top...)
	b.box(FxV{0.08, -0.06, -0.015}, FxV{0.125, 0.02, 0.015}, fxPaper)
	b.box(FxV{-0.04, 0.08, -0.008}, FxV{-0.025, 0.17, 0.008}, shade(fxWhite, 0.92))
	b.box(FxV{0.02, 0.1, -0.008}, FxV{0.035, 0.2, 0.008}, shade(fxWhite, 0.92))
}

// calendar is 幫您排開行程's page, lying flat: a red top with its rings,
// an empty grid and a green tick: the day cleared.
func (b *mb) calendar() {
	b.box(FxV{-0.15, -0.006, -0.17}, FxV{0.15, 0.006, 0.17}, fxPaper)
	y := float32(0.0065)
	b.onTop(fxRed, y, -0.15, -0.17, 0.15, -0.1)
	b.onTop(fxInk, y+0.0005, -0.09, -0.16, -0.07, -0.12)
	b.onTop(fxInk, y+0.0005, 0.07, -0.16, 0.09, -0.12)
	for _, x := range [2]float32{-0.05, 0.05} {
		b.onTop(fxGrey, y, x-0.004, -0.08, x+0.004, 0.15)
	}
	for _, z := range [2]float32{-0.005, 0.07} {
		b.onTop(fxGrey, y, -0.13, z-0.004, 0.13, z+0.004)
	}
	g := shade(fxHeal, 0.9)
	b.face(up, g, FxV{-0.1, y + 0.001, 0.03}, FxV{-0.07, y + 0.001, 0.0}, FxV{-0.01, y + 0.001, 0.07}, FxV{-0.04, y + 0.001, 0.1})
	b.face(up, g, FxV{-0.04, y + 0.001, 0.1}, FxV{-0.01, y + 0.001, 0.07}, FxV{0.1, y + 0.001, -0.06}, FxV{0.13, y + 0.001, -0.03})
}
