package courtgen

import (
	"image"
	"image/color"
)

const (
	plankH     = 8  // cream floor plank height
	plankLen   = 48 // cream floor plank length
	podCheck   = 16 // outfield pod carpet checker size
	hazardW    = 4  // hazard tape thickness
	thresholdW = 4  // metal door threshold thickness
	jambW      = 6  // door post width
	jambH      = 12 // door post depth
)

// paintFloor lays cream vinyl planks over r: staggered rows, a dark seam on
// each plank's top and left, a lit row under the seam, gentle per-plank
// tone changes and a faint grain.
func (c *canvas) paintFloor(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := y / plankH
		off := (row * 19) % plankLen
		for x := r.Min.X; x < r.Max.X; x++ {
			c.set(x, y, plankPixel(x+off, y, row))
		}
	}
}

func plankPixel(sx, y, row int) color.RGBA {
	plank := sx / plankLen
	lx, ly := sx%plankLen, y%plankH
	base := Floor.Mid
	if t := noise(plank, row, 1); t < 0.3 {
		base = mix(Floor.Mid, Floor.Light, 0.6)
	} else if t > 0.8 {
		base = mix(Floor.Mid, Floor.Dark, 0.5)
	}
	switch {
	case ly == 0:
		return Floor.Edge
	case lx == 0:
		return Floor.Dark
	case ly == 1:
		return Floor.Light
	case ly == plankH-1 && noise(sx>>3, row, 2) < 0.5:
		return mix(base, Floor.Dark, 0.5)
	case noise(sx, y, 3) < 0.03:
		return Floor.Dark
	}
	return base
}

// paintWall draws the back wall in r: a lit top, the wall face and a dark
// skirting line at its foot.
func (c *canvas) paintWall(r image.Rectangle) {
	tones := []color.RGBA{Wall.Light, Wall.Mid, Wall.Dark, Wall.Edge}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i := y - r.Min.Y
		if fromBottom := r.Max.Y - 1 - y; fromBottom < 2 {
			i = 3 - fromBottom
		} else if i > 1 {
			i = 1
		}
		c.fill(image.Rect(r.Min.X, y, r.Max.X, y+1), tones[i])
	}
}

// paintPods lays the grey-blue checker carpet the desks and chairs stand
// on, with a dark line along every band edge that does not touch another
// band or the inner court.
func (c *canvas) paintPods(bands []image.Rectangle, inner image.Rectangle) {
	inAny := func(x, y int) bool {
		p := image.Pt(x, y)
		if p.In(inner) {
			return true
		}
		for _, b := range bands {
			if p.In(b) {
				return true
			}
		}
		return false
	}
	for _, b := range bands {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				col := podPixel(x, y)
				if !inAny(x-1, y) || !inAny(x+1, y) || !inAny(x, y-1) || !inAny(x, y+1) {
					col = Pod.Edge
				}
				c.set(x, y, col)
			}
		}
	}
}

func podPixel(x, y int) color.RGBA {
	col := Pod.Mid
	if (x/podCheck+y/podCheck)%2 == 0 {
		col = Pod.Light
	}
	if (x+y)%4 == 0 && (x/2+y)%3 == 0 {
		col = mix(col, Pod.Dark, 0.7) // woven loop texture
	}
	return col
}

// paintGap marks an out-of-bounds opening as a doorway with no desks: bare
// cream floor, a metal threshold on the far side, an entrance mat and
// yellow-black hazard tape along the side facing the court.
func (c *canvas) paintGap(g, inner image.Rectangle) {
	courtBelow := g.Max.Y <= inner.Min.Y
	tape := image.Rect(g.Min.X, g.Min.Y, g.Max.X, g.Min.Y+hazardW)
	sill := image.Rect(g.Min.X, g.Max.Y-thresholdW, g.Max.X, g.Max.Y)
	if courtBelow {
		tape = image.Rect(g.Min.X, g.Max.Y-hazardW, g.Max.X, g.Max.Y)
		sill = image.Rect(g.Min.X, g.Min.Y, g.Max.X, g.Min.Y+thresholdW)
	}
	c.paintThreshold(sill)
	c.paintJambs(g, courtBelow)
	mw, mh := g.Dx()*2/7, g.Dy()-hazardW-thresholdW-6
	mx := g.Min.X + (g.Dx()-mw)/2
	my := g.Min.Y + thresholdW + 3
	if !courtBelow {
		my = g.Min.Y + hazardW + 3
	}
	c.paintMat(image.Rect(mx, my, mx+mw, my+mh))
	c.paintHazard(tape, courtBelow)
}

func (c *canvas) paintThreshold(r image.Rectangle) {
	tones := []color.RGBA{Threshold.Light, Threshold.Mid, Threshold.Dark}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		col := tones[min(y-r.Min.Y, len(tones)-1)]
		for x := r.Min.X; x < r.Max.X; x++ {
			if x == r.Min.X || x == r.Max.X-1 {
				c.set(x, y, Threshold.Edge)
				continue
			}
			c.set(x, y, col)
		}
	}
}

// paintJambs stands a door post at each end of the threshold, on the far
// side of the opening, so the gap reads as a doorway.
func (c *canvas) paintJambs(g image.Rectangle, courtBelow bool) {
	y0 := g.Max.Y - jambH
	if courtBelow {
		y0 = g.Min.Y
	}
	for _, x0 := range []int{g.Min.X, g.Max.X - jambW} {
		r := image.Rect(x0, y0, x0+jambW, y0+jambH)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				col := Wall.Mid
				switch {
				case x == r.Min.X || x == r.Max.X-1 || y == r.Min.Y || y == r.Max.Y-1:
					col = Wall.Edge
				case y == r.Min.Y+1 || x == r.Min.X+1:
					col = Wall.Light
				case x == r.Max.X-2:
					col = Wall.Dark
				}
				c.set(x, y, col)
			}
		}
	}
}

func (c *canvas) paintHazard(r image.Rectangle, courtBelow bool) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			col := HazardY
			if ((x+y)/4)%2 == 1 {
				col = HazardK
			}
			if (courtBelow && y == r.Min.Y) || (!courtBelow && y == r.Max.Y-1) {
				col = HazardK
			}
			c.set(x, y, col)
		}
	}
}

// paintMat draws a ribbed entrance mat with a rubber rim and a soft shadow.
func (c *canvas) paintMat(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y+2; y++ {
		for x := r.Min.X; x < r.Max.X+2; x++ {
			if !image.Pt(x, y).In(r) {
				c.darken(x, y, 0.18)
			}
		}
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c.set(x, y, matPixel(r, x, y))
		}
	}
}

func matPixel(r image.Rectangle, x, y int) color.RGBA {
	lx, ly := x-r.Min.X, y-r.Min.Y
	rx, by := r.Max.X-1-x, r.Max.Y-1-y
	switch {
	case lx == 0 || rx == 0 || ly == 0 || by == 0:
		return Mat.Edge
	case ly == 1 || lx == 1:
		return Mat.Light
	case by == 1 || rx == 1:
		return Mat.Dark
	case lx < 4 || rx < 4 || ly < 3 || by < 3:
		return Mat.Mid
	case (x+y)%3 == 0:
		return Mat.Dark // diagonal rib
	case (x+y)%3 == 1:
		return Mat.Light
	}
	return Mat.Mid
}
