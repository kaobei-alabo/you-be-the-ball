package main

import (
	"fmt"
	"image"
	"image/color"
)

// Canvas is a small sprite being assembled from parts. Each painted pixel
// remembers its material's outline colour so the final outline pass can
// give every edge the darker hue of the fill it borders. Pixels are either
// fully opaque or fully transparent: there is no anti-aliasing.
type Canvas struct {
	W, H int
	pix  []color.RGBA // A==0 means transparent
	ol   []color.RGBA
}

// NewCanvas returns an empty w×h canvas.
func NewCanvas(w, h int) *Canvas {
	return &Canvas{W: w, H: h, pix: make([]color.RGBA, w*h), ol: make([]color.RGBA, w*h)}
}

func (c *Canvas) in(x, y int) bool { return x >= 0 && y >= 0 && x < c.W && y < c.H }

// Ink is one painted colour plus the outline its material wants.
type Ink struct {
	Col, Outline color.RGBA
}

// InkOf returns tone t of r.
func InkOf(r Ramp, t Tone) Ink { return Ink{r.At(t), r.Outline} }

// Put paints one pixel; out-of-bounds writes are ignored so parts may
// overhang the frame edge.
func (c *Canvas) Put(x, y int, k Ink) {
	if !c.in(x, y) {
		return
	}
	c.pix[y*c.W+x] = k.Col
	c.ol[y*c.W+x] = k.Outline
}

// Set paints tone t of ramp r at (x, y).
func (c *Canvas) Set(x, y int, r Ramp, t Tone) { c.Put(x, y, InkOf(r, t)) }

// Erase clears one pixel.
func (c *Canvas) Erase(x, y int) {
	if c.in(x, y) {
		c.pix[y*c.W+x] = color.RGBA{}
	}
}

// Opaque reports whether (x, y) is painted.
func (c *Canvas) Opaque(x, y int) bool { return c.in(x, y) && c.pix[y*c.W+x].A != 0 }

// At returns the colour at (x, y).
func (c *Canvas) At(x, y int) color.RGBA {
	if !c.in(x, y) {
		return color.RGBA{}
	}
	return c.pix[y*c.W+x]
}

// Rect fills [x0,x1]×[y0,y1] (inclusive) with k.
func (c *Canvas) Rect(x0, y0, x1, y1 int, k Ink) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.Put(x, y, k)
		}
	}
}

// Legend maps a mask character to an ink. The character '#' is special: it
// takes the light, mid or dark tone of Auto by its position in the mask.
type Legend struct {
	Inks map[rune]Ink
	Auto *Ramp
}

// Mask paints rows of characters with their top-left at (x0, y0). '.' and
// ' ' are transparent. '#' cells are shaded from the top-left: light where
// the mask has no cell above or to the left, dark where it has none below
// or to the right.
func (c *Canvas) Mask(x0, y0 int, rows []string, lg Legend) {
	filled := func(x, y int) bool {
		if y < 0 || y >= len(rows) || x < 0 || x >= len(rows[y]) {
			return false
		}
		ch := rows[y][x]
		return ch != '.' && ch != ' '
	}
	for y, row := range rows {
		for x, ch := range []rune(row) {
			switch {
			case ch == '.' || ch == ' ':
				continue
			case ch == '#' && lg.Auto != nil:
				t := ToneMid
				switch {
				case !filled(x, y-1) || !filled(x-1, y):
					t = ToneLight
				case !filled(x, y-2) && x < len(row)/2 && filled(x, y+1):
					t = ToneLight // sheen band on the lit side
				case !filled(x, y+1) || !filled(x+1, y):
					t = ToneDark
				}
				c.Set(x0+x, y0+y, *lg.Auto, t)
			default:
				k, ok := lg.Inks[ch]
				if !ok {
					panic(fmt.Sprintf("mask: no ink for %q in row %q", ch, row))
				}
				c.Put(x0+x, y0+y, k)
			}
		}
	}
}

// Outlined returns a copy of c with a 1 px outline around every painted
// region: each transparent pixel touching a painted one (4-neighbourhood,
// so corners stay round) takes the darkest outline among its neighbours.
func (c *Canvas) Outlined() *Canvas {
	out := c.clone()
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if c.Opaque(x, y) {
				continue
			}
			var best color.RGBA
			found := false
			for _, d := range [4]image.Point{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
				nx, ny := x+d.X, y+d.Y
				if !c.Opaque(nx, ny) {
					continue
				}
				o := c.ol[ny*c.W+nx]
				if !found || luma(o) < luma(best) {
					best, found = o, true
				}
			}
			if found {
				out.Put(x, y, Ink{best, best})
			}
		}
	}
	return out
}

func (c *Canvas) clone() *Canvas {
	out := NewCanvas(c.W, c.H)
	copy(out.pix, c.pix)
	copy(out.ol, c.ol)
	return out
}

// Image converts the canvas to an RGBA image.
func (c *Canvas) Image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			img.SetRGBA(x, y, c.pix[y*c.W+x])
		}
	}
	return img
}

func luma(c color.RGBA) int { return 299*int(c.R) + 587*int(c.G) + 114*int(c.B) }

// FlipH returns img mirrored left-to-right.
func FlipH(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.SetRGBA(b.Dx()-1-x, y, img.RGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

// RotateCW returns img turned 90° clockwise (its top ends up on the right).
func RotateCW(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.SetRGBA(h-1-y, x, img.RGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

// Blit copies the opaque pixels of src onto dst with src's origin at (x, y).
func Blit(dst *image.RGBA, src image.Image, x, y int) {
	b := src.Bounds()
	for sy := b.Min.Y; sy < b.Max.Y; sy++ {
		for sx := b.Min.X; sx < b.Max.X; sx++ {
			c := color.RGBAModel.Convert(src.At(sx, sy)).(color.RGBA)
			if c.A == 0 {
				continue
			}
			dst.SetRGBA(x+sx-b.Min.X, y+sy-b.Min.Y, c)
		}
	}
}
