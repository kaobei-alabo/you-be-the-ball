package courtgen

import (
	"image"
	"image/color"
	"math"
)

// canvas is the image being painted plus a mask of which pixels are desk,
// used for drop shadows and to tuck chairs behind desks.
type canvas struct {
	img  *image.RGBA
	desk []bool
}

func newCanvas(w, h int) *canvas {
	return &canvas{img: image.NewRGBA(image.Rect(0, 0, w, h)), desk: make([]bool, w*h)}
}

func (c *canvas) in(x, y int) bool { return image.Pt(x, y).In(c.img.Bounds()) }

func (c *canvas) set(x, y int, col color.RGBA) {
	if c.in(x, y) {
		c.img.SetRGBA(x, y, col)
	}
}

func (c *canvas) at(x, y int) color.RGBA { return c.img.RGBAAt(x, y) }

func (c *canvas) isDesk(x, y int) bool {
	return c.in(x, y) && c.desk[y*c.img.Bounds().Dx()+x]
}

func (c *canvas) markDesk(x, y int) {
	if c.in(x, y) {
		c.desk[y*c.img.Bounds().Dx()+x] = true
	}
}

func (c *canvas) fill(r image.Rectangle, col color.RGBA) {
	r = r.Intersect(c.img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c.img.SetRGBA(x, y, col)
		}
	}
}

// darken blends the pixel at (x, y) toward the shadow tint by a.
func (c *canvas) darken(x, y int, a float64) {
	if c.in(x, y) {
		c.img.SetRGBA(x, y, mix(c.at(x, y), shadowTint, a))
	}
}

// shade scales a colour's RGB by f.
func shade(c color.RGBA, f float64) color.RGBA {
	return color.RGBA{clamp8(float64(c.R) * f), clamp8(float64(c.G) * f), clamp8(float64(c.B) * f), c.A}
}

// mix returns a + (b-a)·t per channel, opaque.
func mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(p, q uint8) uint8 { return clamp8(float64(p) + (float64(q)-float64(p))*t) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
}

func clamp8(v float64) uint8 { return uint8(math.Max(0, math.Min(255, math.Round(v)))) }

// blit draws s with its top-left at (x, y). With shadow, the surface just
// right of and below the sprite gets a soft 2 px contact shadow.
func (c *canvas) blit(s sprite, x, y int, shadow bool) {
	c.blitIf(s, x, y, shadow, func(int, int) bool { return true })
}

// blitBehindDesks draws s only where there is no desk, so a chair standing
// behind a desk is hidden by it.
func (c *canvas) blitBehindDesks(s sprite, x, y int) {
	c.blitIf(s, x, y, true, func(px, py int) bool { return !c.isDesk(px, py) })
}

func (c *canvas) blitIf(s sprite, x, y int, shadow bool, ok func(int, int) bool) {
	b := s.Bounds()
	opaque := func(sx, sy int) bool { return image.Pt(sx, sy).In(b) && s.RGBAAt(sx, sy).A > 0 }
	if shadow {
		for sy := b.Min.Y; sy <= b.Max.Y+1; sy++ {
			for sx := b.Min.X; sx <= b.Max.X+1; sx++ {
				if opaque(sx, sy) || !ok(x+sx, y+sy) {
					continue
				}
				switch {
				case opaque(sx-1, sy-1):
					c.darken(x+sx, y+sy, 0.28)
				case opaque(sx-2, sy-2) || opaque(sx-1, sy-2):
					c.darken(x+sx, y+sy, 0.14)
				}
			}
		}
	}
	for sy := b.Min.Y; sy < b.Max.Y; sy++ {
		for sx := b.Min.X; sx < b.Max.X; sx++ {
			if px := s.RGBAAt(sx, sy); px.A > 0 && ok(x+sx, y+sy) {
				c.set(x+sx, y+sy, px)
			}
		}
	}
}
