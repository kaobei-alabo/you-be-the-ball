package courtgen

import (
	"image"
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Floor props stand in the strips left and right of the court. Each is at
// most 12 px wide before its outline, so it fits the 16 px margin.
var (
	walnut = Ramp{rgb(0x9a6a4c), rgb(0x7d5238), rgb(0x633f2a), outlineCol}
	sofaUp = Ramp{rgb(0xa9b6e8), rgb(0x8193d4), rgb(0x6474b8), outlineCol}
	sofaB  = Ramp{rgb(0xf2a88a), rgb(0xe08a6a), rgb(0xbe6c4e), outlineCol}
)

// plantTall is a big floor plant in a white pot.
func plantTall() sprite {
	p := newPen(12, 24)
	for y := 0; y < 16; y++ {
		for x := 0; x < 12; x++ {
			dx, dy := float64(x)-5.5, float64(y)-8
			if dx*dx/36+dy*dy/72 > 1 || noise(x, y, 41) < 0.12 {
				continue
			}
			col := leafMid
			switch n := noise(x/2, y/2, 42); {
			case n < 0.3:
				col = leafDark
			case n > 0.7 || (dx < -1 && dy < -2):
				col = leafLight
			}
			p.px(x, y, col)
		}
	}
	p.rect(2, 16, 8, 2, potLight)
	p.rect(2, 18, 8, 5, potMid)
	p.rect(8, 18, 2, 5, potDark)
	p.rect(3, 23, 6, 1, potDark)
	return p.finish()
}

// bookshelf is a walnut shelf with four rows of books and a small plant.
func bookshelf() sprite {
	books := []color.RGBA{rgb(0xd45a5a), rgb(0x4a78c8), rgb(0x5aac6a), rgb(0xf0c04a), paper, rgb(0x9a7ad8)}
	p := newPen(12, 34)
	p.rect(0, 0, 12, 34, walnut.Mid)
	p.rect(0, 0, 12, 1, walnut.Light)
	for shelf := 0; shelf < 4; shelf++ {
		y0 := 2 + shelf*8
		p.rect(1, y0, 10, 6, walnut.Dark)
		for x := 1; x < 11; x++ {
			if noise(x, shelf, 43) < 0.15 {
				continue
			}
			h := 4 + int(noise(x, shelf, 44)*2)
			p.rect(x, y0+6-h, 1, h, books[int(noise(x, shelf, 45)*float64(len(books)))])
		}
		p.rect(0, y0+6, 12, 1, walnut.Light)
	}
	return p.finish()
}

// waterCooler is a cooler with a blue bottle, taps and a cup holder.
func waterCooler() sprite {
	return charSprite(pal(byte('a'), rgb(0xc4ecff), byte('A'), rgb(0x6ab8f0), byte('d'), rgb(0x3e8ac8),
		byte('w'), rgb(0xf2f3f8), byte('W'), rgb(0xc8cbd8), byte('r'), rgb(0xe0504a), byte('b'), rgb(0x4a7ae0),
		byte('k'), rgb(0x5d6078)),
		"..aaaaaa..",
		".aAAAAAAa.",
		".aAaAAAAd.",
		".aAAAAAAd.",
		".aAaAAAAd.",
		"..dAAAAd..",
		"....kk....",
		"wwwwwwwwww",
		"wwwwwwwwwW",
		"wrwwwwbwwW",
		"wkwwwwkwwW",
		"wwwwwwwwwW",
		"wWWWWWWWWW",
		"wwwwwwwwwW",
		"wwwwwwwwwW",
		"wwwwwwwwwW",
		"WWWWWWWWWW",
	)
}

// sofa is a two-seat sofa facing the court, turned to fit the side strip:
// backrest against the wall, two seat cushions, an armrest at each end.
func sofa(u Ramp, faceEast bool) sprite {
	p := newPen(12, 40)
	p.round(0, 0, 12, 40, u.Dark)
	p.round(0, 2, 5, 36, u.Mid) // backrest
	p.rect(1, 3, 1, 34, u.Light)
	p.round(0, 0, 12, 5, u.Mid) // armrests
	p.round(0, 35, 12, 5, u.Mid)
	p.rect(1, 1, 10, 1, u.Light)
	p.rect(1, 36, 10, 1, u.Light)
	for i := 0; i < 2; i++ {
		y := 5 + i*15
		p.round(5, y, 7, 15, u.Light)
		p.rect(6, y+1, 5, 1, mix(u.Light, white, 0.4))
		p.rect(5, y+14, 7, 1, u.Dark)
	}
	s := p.finish()
	if !faceEast {
		return flipH(s)
	}
	return s
}

// flipChart is a whiteboard easel with a diagram and sticky notes on it.
func flipChart() sprite {
	return charSprite(pal(byte('f'), rgb(0x9aa0b4), byte('w'), white, byte('W'), rgb(0xe4e7ef),
		byte('b'), rgb(0x4a7ae0), byte('r'), rgb(0xe05050), byte('g'), rgb(0x52b86a), byte('y'), rgb(0xf8de62),
		byte('k'), rgb(0x5d6078)),
		"ffffffffffff",
		"fwwwwwwwwwwf",
		"fwbbwwwwyywf",
		"fwbwwrrwyywf",
		"fwwbwwrwwwwf",
		"fwwwbbwwgwwf",
		"fwgwwwwwggwf",
		"fwggwwbbwwwf",
		"fwwwwwwwwwWf",
		"fWWWWWWWWWWf",
		"ffffffffffff",
		".k..kkkk..k.",
		".k........k.",
		"k..........k",
		"k..........k",
	)
}

// copier is an office copier with a paper tray and a lit panel.
func copier() sprite {
	return charSprite(pal(byte('g'), rgb(0xe8eaf0), byte('G'), rgb(0xbfc3d0), byte('d'), rgb(0x3e4052),
		byte('l'), powerLED, byte('s'), rgb(0x7ab8f0), byte('w'), paper),
		"gggggggggggg",
		"gddddddddddG",
		"gggggggssglG",
		"GGGGGGGGGGGG",
		"gwwwwwwwwwgG",
		"gggggggggggG",
		"gGGGGGGGGGgG",
		"gggggggggggG",
		"gGGGGGGGGGgG",
		"gggggggggggG",
		"GGGGGGGGGGGG",
	)
}

// marginProp is a floor prop at a fraction of a side strip's height.
type marginProp struct {
	spr sprite
	at  float64
}

// paintMargins dresses the floor strips left and right of the court. The
// strips are whatever lies outside the outfield bands, so props can never
// sit on a play area.
func (c *canvas) paintMargins(l sim.Layout) {
	top := int(l.Out[0].Desks[0].Y)
	bot := int(l.Out[0].Desks[2].Bottom())
	left := image.Rect(0, top, int(l.Out[0].Desks[1].X), bot)
	right := image.Rect(int(l.Out[1].Desks[1].Right()), top, sim.ScreenW, bot)
	layouts := [2][]marginProp{
		{{plantTall(), 0.0}, {bookshelf(), 0.15}, {waterCooler(), 0.36}, {sofa(sofaUp, true), 0.58}, {plantTall(), 1.0}},
		{{copier(), 0.0}, {plantTall(), 0.13}, {flipChart(), 0.36}, {sofa(sofaB, false), 0.58}, {plantTall(), 1.0}},
	}
	for i, m := range []image.Rectangle{left, right} {
		for _, p := range layouts[i] {
			b := p.spr.Bounds()
			if b.Dx() > m.Dx() {
				continue
			}
			x := m.Min.X + (m.Dx()-b.Dx())/2
			y := m.Min.Y + 2 + int(p.at*float64(m.Dy()-b.Dy()-4))
			c.blit(p.spr, x, y, true)
		}
	}
}
