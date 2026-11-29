package courtgen

import (
	"image"
	"image/color"
)

// The "M" (Magna) is a polygon whose diagonals run at exactly 45°, so the
// rasterised edges are clean one-pixel steps instead of staircase blocks.
const (
	markW     = 152 // overall width
	markH     = 120 // overall height
	markLeg   = 28  // width of each upright
	markTop   = 44  // width of each top shoulder (leg + start of diagonal)
	markThick = 40  // horizontal thickness of each diagonal
	markBevel = 2   // depth of the lit / shaded bevel
	markLine  = 5   // inset of the pinstripe from the edge
)

// markPoly is the M outline, clockwise from the top-left corner.
func markPoly() [][2]float64 {
	mid := markW / 2.0
	v := mid - markTop                 // depth of the outer V
	b := v + markThick - mid + markLeg // where the inner diagonal meets a leg
	return [][2]float64{
		{0, 0}, {markTop, 0}, {mid, v}, {markW - markTop, 0}, {markW, 0},
		{markW, markH}, {markW - markLeg, markH}, {markW - markLeg, b},
		{mid, v + markThick}, {markLeg, b}, {markLeg, markH}, {0, markH},
	}
}

// inPoly is the even-odd point-in-polygon test.
func inPoly(poly [][2]float64, x, y float64) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		xi, yi, xj, yj := poly[i][0], poly[i][1], poly[j][0], poly[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			in = !in
		}
	}
	return in
}

// markMask rasterises the M at pixel centres into a markW×markH mask. The
// left half is sampled and mirrored, so the glyph is exactly symmetric even
// where a diagonal passes through pixel centres.
func markMask() [][]bool {
	poly := markPoly()
	m := make([][]bool, markH)
	for y := range m {
		m[y] = make([]bool, markW)
		for x := 0; x < markW/2; x++ {
			v := inPoly(poly, float64(x)+0.5, float64(y)+0.5)
			m[y][x], m[y][markW-1-x] = v, v
		}
	}
	return m
}

// markRect is where the M sits: centred on the court, snapped to pixels.
func markRect(r image.Rectangle) image.Rectangle {
	x0, y0 := r.Min.X+(r.Dx()-markW)/2, r.Min.Y+(r.Dy()-markH)/2
	return image.Rect(x0, y0, x0+markW, y0+markH)
}

// paintMark inlays the M at r: a soft drop shadow on the pile, a dark
// outline, a 2 px bevel (lit toward the top-left), a twill body and a pale
// pinstripe following the outline.
func (c *canvas) paintMark(r image.Rectangle) {
	m := markMask()
	get := func(x, y int) bool { return y >= 0 && y < markH && x >= 0 && x < markW && m[y][x] }
	for y := -1; y < markH+3; y++ {
		for x := -1; x < markW+3; x++ {
			gx, gy := r.Min.X+x, r.Min.Y+y
			switch {
			case get(x, y):
				c.set(gx, gy, markPixel(get, x, y))
			case get(x-2, y-2) || get(x-1, y-2) || get(x-2, y-1):
				c.darken(gx, gy, 0.22)
			}
		}
	}
}

func markPixel(get func(x, y int) bool, x, y int) color.RGBA {
	d, litSide := edgeDist(get, x, y, markLine)
	switch {
	case d == 1:
		return MarkM.Edge
	case d <= 1+markBevel && litSide:
		return MarkM.Light
	case d <= 1+markBevel:
		return MarkM.Dark
	case d == markLine:
		return MarkStripe
	case (x+2*y)%6 == 0:
		return MarkM.Dark // twill
	}
	return MarkM.Mid
}

// edgeDist is the Chebyshev distance (1..limit, or limit+1 if further) from
// (x, y) to the nearest pixel outside the mask, and whether that pixel lies
// up or to the left on balance (the lit side).
func edgeDist(get func(x, y int) bool, x, y, limit int) (int, bool) {
	for k := 1; k <= limit; k++ {
		found, tilt := false, 0
		for dy := -k; dy <= k; dy++ {
			for dx := -k; dx <= k; dx++ {
				if max(abs(dx), abs(dy)) != k || get(x+dx, y+dy) {
					continue
				}
				found = true
				tilt += dx + dy
			}
		}
		if found {
			return k, tilt <= 0
		}
	}
	return limit + 1, false
}
