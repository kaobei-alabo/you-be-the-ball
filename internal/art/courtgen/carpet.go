package courtgen

import (
	"image"
	"image/color"
)

// markBlock is the size in pixels of one cell of markGlyph.
const markBlock = 6

// markGlyph is the "M" (Magna) woven into the carpet, one rune per block.
var markGlyph = []string{
	"####.........####",
	"#####.......#####",
	"######.....######",
	"#######...#######",
	"####.###.###.####",
	"####..#####..####",
	"####...###...####",
	"####....#....####",
	"####.........####",
	"####.........####",
	"####.........####",
	"####.........####",
}

// carpetBorder is the width of the darker border band inside the tape line.
const carpetBorder = 5

// paintCarpet fills the inner court: quarter-turned carpet tiles in two
// tones with a woven texture, a darker border band, a cream tape line and
// the big embossed M in the middle.
func (c *canvas) paintCarpet(r image.Rectangle) {
	mark := markRect(r)
	inMark := func(x, y int) bool {
		if !image.Pt(x, y).In(mark) {
			return false
		}
		return markGlyph[(y-mark.Min.Y)/markBlock][(x-mark.Min.X)/markBlock] == '#'
	}
	tapeR := r.Inset(carpetBorder)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			lx, ly := x-r.Min.X, y-r.Min.Y
			ramp := CarpetA
			if (lx/tile+ly/tile)%2 == 1 {
				ramp = CarpetB
			}
			if !image.Pt(x, y).In(tapeR) {
				ramp = CarpetBorder
			}
			col := weave(ramp, lx, ly, (lx/tile+ly/tile)%2 == 1)
			if inMark(x, y) {
				col = weave(MarkM, lx, ly, false)
				switch {
				case !inMark(x, y-1) || !inMark(x-1, y):
					col = MarkM.Light
				case !inMark(x, y+1) || !inMark(x+1, y):
					col = MarkM.Dark
				}
			} else if inMark(x-1, y-1) || inMark(x, y-1) {
				col = MarkM.Edge // the M's drop shadow on the pile
			}
			c.set(x, y, col)
		}
	}
	c.paintTape(tapeR)
}

// weave is the carpet's woven texture: a sparse twill in the ramp's dark
// tone with a light fleck, rotated by 90° on alternate (turned) tiles.
func weave(ramp Ramp, lx, ly int, turned bool) color.RGBA {
	a, b := lx, ly
	if turned {
		a, b = ly, lx
	}
	switch {
	case b%4 == 0 && (a+b/4)%4 != 3:
		return ramp.Dark
	case b%4 == 2 && (a+1)%8 == 0:
		return ramp.Light
	}
	return ramp.Mid
}

// markRect is where the M sits: centred on the court, snapped to pixels.
func markRect(r image.Rectangle) image.Rectangle {
	w, h := len(markGlyph[0])*markBlock, len(markGlyph)*markBlock
	x0, y0 := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	return image.Rect(x0, y0, x0+w, y0+h)
}

// paintTape draws the 2 px court line along r's edge with a dark lip
// outside it and its lit/shaded sides inside.
func (c *canvas) paintTape(r image.Rectangle) {
	for y := r.Min.Y - 1; y <= r.Max.Y; y++ {
		for x := r.Min.X - 1; x <= r.Max.X; x++ {
			dx := min(x-r.Min.X, r.Max.X-1-x)
			dy := min(y-r.Min.Y, r.Max.Y-1-y)
			d := min(dx, dy)
			switch {
			case d == -1:
				c.set(x, y, Tape.Edge)
			case d == 0:
				c.set(x, y, Tape.Light)
			case d == 1:
				c.set(x, y, Tape.Dark)
			}
		}
	}
}
