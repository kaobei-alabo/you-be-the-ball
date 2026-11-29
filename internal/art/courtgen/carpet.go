package courtgen

import (
	"image"
	"image/color"
)

const (
	borderW  = 9  // width of the darker border band (outline included)
	trimW    = 2  // cream trim line inside the border
	lattice  = 32 // diamond lattice period of the carpet field
	fieldGap = borderW + trimW + 1
)

// paintCarpet fills the inner court: a lavender field with a woven diamond
// lattice, a darker stitched border band, a cream trim line (the court
// boundary) and the inlaid "M".
func (c *canvas) paintCarpet(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c.set(x, y, carpetPixel(r, x, y))
		}
	}
	c.paintMark(markRect(r))
}

func carpetPixel(r image.Rectangle, x, y int) color.RGBA {
	lx, ly := x-r.Min.X, y-r.Min.Y
	rx, by := r.Max.X-1-x, r.Max.Y-1-y
	d := min(lx, ly, rx, by)
	along := lx + ly
	switch {
	case d == 0:
		return CarpetBorder.Edge
	case d == 1:
		return CarpetBorder.Light
	case d == borderW-1:
		return CarpetBorder.Dark
	case d == borderW/2 && (along/3)%2 == 0:
		return CarpetBorder.Light // running stitch
	case d < borderW:
		return CarpetBorder.Mid
	case d == borderW:
		return Trim.Light
	case d < borderW+trimW:
		return Trim.Mid
	case d == borderW+trimW:
		return Carpet.Edge
	}
	return fieldPixel(lx, ly)
}

// fieldPixel is the carpet field: 1 px light diamond lines with a dark lip
// under them, a small motif in each diamond and a sparse woven fleck.
func fieldPixel(lx, ly int) color.RGBA {
	p := ((lx+ly)%lattice + lattice) % lattice
	q := ((lx-ly)%lattice + lattice) % lattice
	switch {
	case p == 0 || q == 0:
		return Carpet.Light
	case p == 1 || q == lattice-1:
		return Carpet.Dark
	case abs(p-lattice/2)+abs(q-lattice/2) <= 2:
		if p == lattice/2 && q == lattice/2 {
			return Carpet.Light
		}
		return Carpet.Dark // diamond centre motif
	case noise(lx, ly, 7) < 0.03:
		return Carpet.Dark
	case noise(lx, ly, 8) < 0.025:
		return Carpet.Light
	}
	return Carpet.Mid
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
