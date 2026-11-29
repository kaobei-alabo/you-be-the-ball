package courtgen

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// canvas is the image being painted plus a mask of which pixels are desk,
// used for drop shadows.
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

// shade scales a colour's RGB by f.
func shade(c color.RGBA, f float64) color.RGBA {
	cl := func(v float64) uint8 { return uint8(math.Max(0, math.Min(255, math.Round(v)))) }
	return color.RGBA{cl(float64(c.R) * f), cl(float64(c.G) * f), cl(float64(c.B) * f), c.A}
}

// sprite is a small transparent image painted from a character map.
type sprite = *image.RGBA

// newSprite paints rows (one rune per pixel, '.' or ' ' transparent) with
// pal, adds a 1 px margin and outlines everything opaque with edge.
// It panics on an unknown key: sprites are fixed data, so that is a bug.
func newSprite(edge color.RGBA, pal map[byte]color.RGBA, rows ...string) sprite {
	s := image.NewRGBA(image.Rect(0, 0, len(rows[0])+2, len(rows)+2))
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			k := row[x]
			if k == '.' || k == ' ' {
				continue
			}
			col, ok := pal[k]
			if !ok {
				panic(fmt.Sprintf("courtgen: sprite key %q not in palette", k))
			}
			s.SetRGBA(x+1, y+1, col)
		}
	}
	outline(s, edge)
	return s
}

// Ported from pokesurvivor (js/world/tiles.js, outline), PolyForm
// Noncommercial License 1.0.0. Required Notice: Copyright 2026 JPTER78
// (https://github.com/JPTER78/pokesurvivor)
//
// outline draws a 1 px contour around everything opaque in s.
func outline(s sprite, col color.RGBA) {
	b := s.Bounds()
	opaque := func(x, y int) bool { return image.Pt(x, y).In(b) && s.RGBAAt(x, y).A > 0 }
	var marks []image.Point
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !opaque(x, y) && (opaque(x+1, y) || opaque(x-1, y) || opaque(x, y+1) || opaque(x, y-1)) {
				marks = append(marks, image.Pt(x, y))
			}
		}
	}
	for _, p := range marks {
		s.SetRGBA(p.X, p.Y, col)
	}
}

// blit draws s with its top-left at (x, y). With shadow, the surface just
// right of and below the sprite is darkened (a 1 px contact shadow).
func (c *canvas) blit(s sprite, x, y int, shadow bool) {
	b := s.Bounds()
	opaque := func(sx, sy int) bool { return image.Pt(sx, sy).In(b) && s.RGBAAt(sx, sy).A > 0 }
	if shadow {
		for sy := b.Min.Y; sy <= b.Max.Y; sy++ {
			for sx := b.Min.X; sx <= b.Max.X; sx++ {
				if !opaque(sx, sy) && opaque(sx-1, sy-1) && c.in(x+sx, y+sy) {
					c.set(x+sx, y+sy, shade(c.at(x+sx, y+sy), 0.8))
				}
			}
		}
	}
	for sy := b.Min.Y; sy < b.Max.Y; sy++ {
		for sx := b.Min.X; sx < b.Max.X; sx++ {
			if px := s.RGBAAt(sx, sy); px.A > 0 {
				c.set(x+sx, y+sy, px)
			}
		}
	}
}
