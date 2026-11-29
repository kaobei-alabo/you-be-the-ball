// Package courtgen draws the 480×270 court background procedurally from
// sim.Layout, so the art can never drift from the physics geometry [spec 4.3].
// It is plain image/color code (no ebiten) so tests and the preview tool can
// use it directly.
package courtgen

import (
	"image"
	"image/color"
	"math"

	"you-be-the-ball-cpn/internal/sim"
)

// Palette. Exported so tests can assert on what lands where.
var (
	PanelCol   = color.RGBA{0x1d, 0x1a, 0x24, 0xff} // HUD and roster strips
	PanelEdge  = color.RGBA{0x34, 0x2f, 0x40, 0xff}
	FloorA     = color.RGBA{0x74, 0x6e, 0x82, 0xff}
	FloorB     = color.RGBA{0x6c, 0x66, 0x7a, 0xff}
	FloorGrout = color.RGBA{0x5c, 0x56, 0x6a, 0xff}
	WallCol    = color.RGBA{0xa9, 0x9a, 0xc0, 0xff}
	WallTrim   = color.RGBA{0x3e, 0x36, 0x52, 0xff}
	OutFloor   = color.RGBA{0x4c, 0x46, 0x5a, 0xff} // out-of-bounds gap
	CarpetA    = color.RGBA{0x46, 0x56, 0x8c, 0xff}
	CarpetB    = color.RGBA{0x4d, 0x5e, 0x96, 0xff}
	CarpetEdge = color.RGBA{0x2c, 0x36, 0x5c, 0xff}
	CarpetLine = color.RGBA{0xe8, 0xe4, 0xd0, 0xff} // court tape
	MarkM      = color.RGBA{0xd6, 0xde, 0xf6, 0xff}
	MarkMShade = color.RGBA{0x2c, 0x36, 0x5c, 0xff}
	WoodTop    = color.RGBA{0xc4, 0x9a, 0x62, 0xff}
	WoodGrain  = color.RGBA{0xb6, 0x8c, 0x56, 0xff}
	WoodLip    = color.RGBA{0x8f, 0x66, 0x38, 0xff}
	WoodEdge   = color.RGBA{0x5e, 0x3f, 0x22, 0xff}
	hazardY    = color.RGBA{0xf2, 0xc2, 0x2e, 0xff}
	hazardK    = color.RGBA{0x2a, 0x24, 0x30, 0xff}
)

const tile = 16

// Generate renders the background for layout l at l's screen size.
func Generate(l sim.Layout) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, sim.ScreenW, sim.ScreenH))
	fill(img, img.Bounds(), PanelCol)
	hud, ros := irect(l.HUD), irect(l.Roster)
	drawFloor(img, image.Rect(0, hud.Max.Y, sim.ScreenW, ros.Min.Y))
	fill(img, image.Rect(0, hud.Max.Y, sim.ScreenW, hud.Max.Y+4), WallTrim) // wall base trim under the HUD
	fill(img, image.Rect(0, hud.Max.Y+4, sim.ScreenW, hud.Max.Y+5), WallCol)
	fill(img, image.Rect(0, hud.Max.Y-1, sim.ScreenW, hud.Max.Y), PanelEdge)
	fill(img, image.Rect(0, ros.Min.Y, sim.ScreenW, ros.Min.Y+1), PanelEdge)
	drawMargins(img, l)
	for _, g := range l.Gaps {
		drawGap(img, irect(g), l)
	}
	drawCarpet(img, irect(l.Inner))
	for _, o := range l.Out {
		for i, d := range o.Desks {
			drawDesk(img, irect(d), i == 1)
		}
	}
	return img
}

// irect rounds a sim rectangle to pixels.
func irect(r sim.Rect) image.Rectangle {
	return image.Rect(int(math.Round(r.X)), int(math.Round(r.Y)), int(math.Round(r.Right())), int(math.Round(r.Bottom())))
}

func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func put(img *image.RGBA, x, y int, c color.RGBA) {
	if image.Pt(x, y).In(img.Bounds()) {
		img.SetRGBA(x, y, c)
	}
}

// drawFloor lays 16×16 checkered floor tiles with grout lines.
func drawFloor(img *image.RGBA, r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := FloorA
			if (x/tile+y/tile)%2 == 1 {
				c = FloorB
			}
			if x%tile == 0 || y%tile == 0 {
				c = FloorGrout
			}
			img.SetRGBA(x, y, c)
		}
	}
}

// drawMargins dresses the 16px floor strips left and right of the court with
// a few office props: plants and a water cooler.
func drawMargins(img *image.RGBA, l sim.Layout) {
	left := image.Rect(0, irect(l.HUD).Max.Y+5, irect(l.Out[0].Desks[1]).Min.X, irect(l.Roster).Min.Y)
	right := image.Rect(irect(l.Out[1].Desks[1]).Max.X, left.Min.Y, sim.ScreenW, left.Max.Y)
	for i, m := range []image.Rectangle{left, right} {
		cx := m.Min.X + m.Dx()/2
		for _, y := range []int{m.Min.Y + 20, m.Min.Y + 90} {
			drawPlant(img, cx, y+10)
		}
		drawCooler(img, cx, m.Min.Y+150-i*40)
	}
}

func drawPlant(img *image.RGBA, cx, baseY int) {
	pot := color.RGBA{0xa8, 0x5a, 0x3c, 0xff}
	leaf := color.RGBA{0x3f, 0x9a, 0x4e, 0xff}
	leafL := color.RGBA{0x62, 0xc0, 0x6a, 0xff}
	fill(img, image.Rect(cx-3, baseY-4, cx+3, baseY+1), WoodEdge)
	fill(img, image.Rect(cx-2, baseY-3, cx+2, baseY), pot)
	for _, p := range [][2]int{{-4, -9}, {-2, -12}, {0, -10}, {2, -12}, {4, -9}, {-1, -7}, {1, -7}} {
		fill(img, image.Rect(cx+p[0]-1, baseY+p[1], cx+p[0]+2, baseY+p[1]+4), leaf)
		put(img, cx+p[0], baseY+p[1], leafL)
	}
}

func drawCooler(img *image.RGBA, cx, y int) {
	body := color.RGBA{0xd8, 0xdc, 0xe8, 0xff}
	water := color.RGBA{0x6a, 0xb8, 0xf0, 0xff}
	fill(img, image.Rect(cx-5, y, cx+5, y+14), WoodEdge)
	fill(img, image.Rect(cx-4, y-6, cx+4, y), water)
	fill(img, image.Rect(cx-4, y+1, cx+4, y+13), body)
	fill(img, image.Rect(cx-2, y+4, cx+2, y+6), color.RGBA{0x3c, 0x7a, 0xc8, 0xff})
	put(img, cx-3, y-5, color.RGBA{0xc8, 0xe8, 0xff, 0xff})
}

// drawGap marks an out-of-bounds opening: bare darker floor, hazard tape on
// the court side and dashed tape on its ends. No desks, ever.
func drawGap(img *image.RGBA, g image.Rectangle, l sim.Layout) {
	fill(img, g, OutFloor)
	for y := g.Min.Y; y < g.Max.Y; y++ {
		for x := g.Min.X; x < g.Max.X; x++ {
			if (x/tile+y/tile)%2 == 1 && x%tile != 0 && y%tile != 0 {
				img.SetRGBA(x, y, Shade(OutFloor, 0.93))
			}
		}
	}
	in := irect(l.Inner)
	var tape image.Rectangle
	if g.Min.Y < in.Min.Y {
		tape = image.Rect(g.Min.X, g.Max.Y-4, g.Max.X, g.Max.Y)
	} else {
		tape = image.Rect(g.Min.X, g.Min.Y, g.Max.X, g.Min.Y+4)
	}
	for y := tape.Min.Y; y < tape.Max.Y; y++ {
		for x := tape.Min.X; x < tape.Max.X; x++ {
			c := hazardY
			if ((x+y)/4)%2 == 1 {
				c = hazardK
			}
			img.SetRGBA(x, y, c)
		}
	}
	// dashed boundary where the gap meets the desk wings
	for y := g.Min.Y; y < g.Max.Y; y += 4 {
		fill(img, image.Rect(g.Min.X, y, g.Min.X+1, y+2), hazardY)
		fill(img, image.Rect(g.Max.X-1, y, g.Max.X, y+2), hazardY)
	}
}

// drawCarpet fills the inner court with woven carpet, tape border and the
// big "M" mark.
func drawCarpet(img *image.RGBA, r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := CarpetA
			if (x/2+y/2)%2 == 0 {
				c = CarpetB
			}
			img.SetRGBA(x, y, c)
		}
	}
	inset := r.Inset(3)
	for x := inset.Min.X; x < inset.Max.X; x++ {
		put(img, x, inset.Min.Y, CarpetLine)
		put(img, x, inset.Max.Y-1, CarpetLine)
	}
	for y := inset.Min.Y; y < inset.Max.Y; y++ {
		put(img, inset.Min.X, y, CarpetLine)
		put(img, inset.Max.X-1, y, CarpetLine)
	}
	for x := r.Min.X; x < r.Max.X; x++ { // inner shadow
		put(img, x, r.Min.Y, CarpetEdge)
		put(img, x, r.Max.Y-1, CarpetEdge)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		put(img, r.Min.X, y, CarpetEdge)
		put(img, r.Max.X-1, y, CarpetEdge)
	}
	drawM(img, r)
}

// drawM paints a big blocky "M" (Magna) centred on r, with a 1px shadow.
func drawM(img *image.RGBA, r image.Rectangle) {
	w, h := 168, 104
	x0, y0 := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	const stroke = 18.0
	cx := float64(x0) + float64(w)/2
	lx, rx := float64(x0)+stroke/2, float64(x0+w)-stroke/2
	top, bot := float64(y0), float64(y0+h)
	vy := top + float64(h)*0.62 // where the diagonals meet
	inM := func(px, py float64) bool {
		if py < top || py >= bot {
			return false
		}
		if math.Abs(px-lx) <= stroke/2 || math.Abs(px-rx) <= stroke/2 {
			return true
		}
		return segDist(px, py, lx, top, cx, vy) <= stroke/2.2 ||
			segDist(px, py, rx, top, cx, vy) <= stroke/2.2
	}
	for _, shadow := range []bool{true, false} {
		for y := y0; y < y0+h+1; y++ {
			for x := x0; x < x0+w+1; x++ {
				if shadow {
					if inM(float64(x)-0.5, float64(y)-0.5) {
						put(img, x+1, y+1, MarkMShade)
					}
				} else if inM(float64(x)+0.5, float64(y)+0.5) {
					put(img, x, y, MarkM)
				}
			}
		}
	}
}

func segDist(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// drawDesk paints one desk strip: wood top, front lip on the court side and
// objects (monitors, cups, laptops, plants, papers) on a 16px pitch.
func drawDesk(img *image.RGBA, r image.Rectangle, vertical bool) {
	fill(img, r, WoodEdge)
	top := r.Inset(1)
	fill(img, top, WoodTop)
	if vertical {
		for x := top.Min.X + 3; x < top.Max.X; x += 5 {
			fill(img, image.Rect(x, top.Min.Y, x+1, top.Max.Y), WoodGrain)
		}
	} else {
		for y := top.Min.Y + 3; y < top.Max.Y; y += 5 {
			fill(img, image.Rect(top.Min.X, y, top.Max.X, y+1), WoodGrain)
		}
	}
	slots := deskSlots(r, vertical)
	for i, p := range slots {
		drawProp(img, deskKinds[(i+p.X/tile+p.Y/tile)%len(deskKinds)], p)
	}
}

var deskKinds = []int{propMonitor, propCup, propMonitor, propMonitorCup, propLaptop, propMonitor, propPlant, propMonitorCup, propPapers, propLaptop}

// deskSlots returns the top-left of each 12×14 prop cell along a desk strip,
// centred across the band.
func deskSlots(r image.Rectangle, vertical bool) []image.Point {
	var out []image.Point
	const pw, ph = 12, 14
	if vertical {
		x := r.Min.X + (r.Dx()-pw)/2
		for y := r.Min.Y + 2; y+ph <= r.Max.Y-1; y += tile {
			out = append(out, image.Pt(x, y+1))
		}
		return out
	}
	y := r.Min.Y + (r.Dy()-ph)/2
	for x := r.Min.X + 2; x+pw <= r.Max.X-1; x += tile {
		out = append(out, image.Pt(x+1, y))
	}
	return out
}

const (
	propMonitor = iota
	propCup
	propMonitorCup
	propLaptop
	propPlant
	propPapers
)

func drawProp(img *image.RGBA, kind int, p image.Point) {
	bezel := color.RGBA{0x24, 0x22, 0x2e, 0xff}
	screen := color.RGBA{0x58, 0xc8, 0xe8, 0xff}
	glint := color.RGBA{0xc8, 0xf4, 0xff, 0xff}
	key := color.RGBA{0xdc, 0xdc, 0xe4, 0xff}
	white := color.RGBA{0xf4, 0xf4, 0xf0, 0xff}
	coffee := color.RGBA{0x5a, 0x34, 0x1c, 0xff}
	monitor := func(dx int) {
		fill(img, image.Rect(p.X+dx, p.Y, p.X+dx+10, p.Y+8), bezel)
		fill(img, image.Rect(p.X+dx+1, p.Y+1, p.X+dx+9, p.Y+7), screen)
		put(img, p.X+dx+2, p.Y+2, glint)
		put(img, p.X+dx+3, p.Y+2, glint)
		fill(img, image.Rect(p.X+dx+4, p.Y+8, p.X+dx+6, p.Y+9), bezel)
		fill(img, image.Rect(p.X+dx+1, p.Y+10, p.X+dx+9, p.Y+13), key)
		fill(img, image.Rect(p.X+dx+1, p.Y+12, p.X+dx+9, p.Y+13), Shade(key, 0.8))
	}
	cup := func(dx, dy int) {
		fill(img, image.Rect(p.X+dx, p.Y+dy, p.X+dx+4, p.Y+dy+4), WoodEdge)
		fill(img, image.Rect(p.X+dx+1, p.Y+dy+1, p.X+dx+3, p.Y+dy+3), coffee)
		put(img, p.X+dx+4, p.Y+dy+1, white)
		put(img, p.X+dx+4, p.Y+dy+2, white)
		fill(img, image.Rect(p.X+dx, p.Y+dy+3, p.X+dx+4, p.Y+dy+4), white)
	}
	switch kind {
	case propMonitor:
		monitor(1)
	case propCup:
		cup(4, 4)
		fill(img, image.Rect(p.X+6, p.Y+6, p.X+11, p.Y+12), white)
		fill(img, image.Rect(p.X+7, p.Y+8, p.X+10, p.Y+9), key)
		fill(img, image.Rect(p.X+7, p.Y+10, p.X+10, p.Y+11), key)
	case propMonitorCup:
		monitor(0)
		cup(9, 8)
	case propLaptop:
		fill(img, image.Rect(p.X+2, p.Y+1, p.X+10, p.Y+7), bezel)
		fill(img, image.Rect(p.X+3, p.Y+2, p.X+9, p.Y+6), Shade(screen, 0.85))
		fill(img, image.Rect(p.X+1, p.Y+7, p.X+11, p.Y+12), key)
		fill(img, image.Rect(p.X+2, p.Y+8, p.X+10, p.Y+9), Shade(key, 0.75))
	case propPlant:
		fill(img, image.Rect(p.X+4, p.Y+8, p.X+8, p.Y+12), color.RGBA{0xa8, 0x5a, 0x3c, 0xff})
		for _, q := range [][2]int{{3, 3}, {5, 1}, {7, 3}, {5, 5}} {
			fill(img, image.Rect(p.X+q[0], p.Y+q[1], p.X+q[0]+3, p.Y+q[1]+4), color.RGBA{0x3f, 0x9a, 0x4e, 0xff})
		}
	case propPapers:
		fill(img, image.Rect(p.X+2, p.Y+2, p.X+9, p.Y+10), Shade(white, 0.9))
		fill(img, image.Rect(p.X+4, p.Y+4, p.X+11, p.Y+12), white)
		for y := p.Y + 6; y < p.Y+11; y += 2 {
			fill(img, image.Rect(p.X+5, y, p.X+10, y+1), color.RGBA{0xa0, 0xa8, 0xc0, 0xff})
		}
	}
}

// Shade scales a colour's RGB by f.
func Shade(c color.RGBA, f float64) color.RGBA {
	cl := func(v float64) uint8 { return uint8(math.Max(0, math.Min(255, v))) }
	return color.RGBA{cl(float64(c.R) * f), cl(float64(c.G) * f), cl(float64(c.B) * f), c.A}
}
