package courtgen

import (
	"fmt"
	"image"
	"image/color"
)

// sprite is a small transparent image: a desk item, chair or floor prop.
type sprite = *image.RGBA

// outlineCol is the soft near-black every sprite is outlined with.
var outlineCol = rgb(0x2e2a3c)

// pen paints a sprite pixel by pixel; finish adds a 1 px margin and the
// outline. Coordinates are in the sprite's own space (0,0 top-left).
type pen struct{ img *image.RGBA }

func newPen(w, h int) *pen { return &pen{image.NewRGBA(image.Rect(0, 0, w, h))} }

func (p *pen) px(x, y int, c color.RGBA) {
	if image.Pt(x, y).In(p.img.Bounds()) {
		p.img.SetRGBA(x, y, c)
	}
}

// rect fills w×h pixels at (x, y).
func (p *pen) rect(x, y, w, h int, c color.RGBA) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			p.px(i, j, c)
		}
	}
}

// round fills a w×h rectangle with its four corner pixels left out.
func (p *pen) round(x, y, w, h int, c color.RGBA) {
	p.rect(x+1, y, w-2, h, c)
	p.rect(x, y+1, w, h-2, c)
}

// finish returns the painted sprite with a 1 px margin, outlined.
func (p *pen) finish() sprite {
	b := p.img.Bounds()
	s := image.NewRGBA(image.Rect(0, 0, b.Dx()+2, b.Dy()+2))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if c := p.img.RGBAAt(x, y); c.A > 0 {
				s.SetRGBA(x+1, y+1, c)
			}
		}
	}
	outline(s, outlineCol)
	return s
}

// charSprite paints rows (one rune per pixel, '.' transparent) with pal and
// outlines the result. It panics on an unknown key: sprites are fixed data,
// so that is a programming error caught by the tests.
func charSprite(pal map[byte]color.RGBA, rows ...string) sprite {
	p := newPen(len(rows[0]), len(rows))
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			k := row[x]
			if k == '.' {
				continue
			}
			col, ok := pal[k]
			if !ok {
				panic(fmt.Sprintf("courtgen: sprite key %q not in palette", k))
			}
			p.px(x, y, col)
		}
	}
	return p.finish()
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

// flipH returns a horizontally mirrored copy of s.
func flipH(s sprite) sprite {
	b := s.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.SetRGBA(b.Max.X-1-x+b.Min.X, y, s.RGBAAt(x, y))
		}
	}
	return out
}
