package courtgen

import (
	"image"
	"image/color"
)

// paintPanel draws a tidy dark UI box with a bevel: a near-black outer
// frame, a lit rim on the top and left, a shadow rim on the bottom and
// right, a body that is a touch lighter in its upper half, and a faint
// inset line two pixels inside the rim.
func (c *canvas) paintPanel(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c.set(x, y, panelPixel(r, x, y))
		}
	}
}

func panelPixel(r image.Rectangle, x, y int) color.RGBA {
	lx, ly := x-r.Min.X, y-r.Min.Y
	rx, by := r.Max.X-1-x, r.Max.Y-1-y
	edge := min(lx, ly, rx, by)
	switch {
	case edge == 0:
		return Panel.Edge
	case (ly == 1 || lx == 1) && rx > 0 && by > 0:
		return Panel.Light
	case by == 1 || rx == 1:
		return Panel.Edge
	case edge == 3:
		return Panel.Dark // inset groove
	case ly < r.Dy()/2:
		return Panel.Mid
	}
	return Panel.Dark
}
