package main

import (
	"image"
	"image/color"
	"sort"
)

// newImg returns a transparent RGBA image of size w×h at the origin.
func newImg(w, h int) *image.RGBA { return image.NewRGBA(image.Rect(0, 0, w, h)) }

// Crop returns the square-or-not region r of src as a fresh image at the
// origin. Pixels outside src are transparent, so crops may overhang.
func Crop(src image.Image, r image.Rectangle) *image.RGBA {
	out := newImg(r.Dx(), r.Dy())
	b := src.Bounds()
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			p := image.Pt(r.Min.X+x+b.Min.X, r.Min.Y+y+b.Min.Y)
			if p.In(b) {
				out.Set(x, y, color.RGBAModel.Convert(src.At(p.X, p.Y)))
			}
		}
	}
	return out
}

// Downscale shrinks src to w×h by area averaging (alpha-weighted).
func Downscale(src *image.RGBA, w, h int) *image.RGBA {
	out := newImg(w, h)
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < h; y++ {
		y0, y1 := y*sh/h, (y+1)*sh/h
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < w; x++ {
			x0, x1 := x*sw/w, (x+1)*sw/w
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, b, a, n int
			for yy := y0; yy < y1 && yy < sh; yy++ {
				for xx := x0; xx < x1 && xx < sw; xx++ {
					c := src.RGBAAt(xx, yy)
					r += int(c.R) * int(c.A)
					g += int(c.G) * int(c.A)
					b += int(c.B) * int(c.A)
					a += int(c.A)
					n++
				}
			}
			if a == 0 || n == 0 {
				continue
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / n)})
		}
	}
	return out
}

// Quantize reduces the opaque pixels of img to at most n colours (median
// cut) and returns the new image plus the palette. Alpha becomes 0 or 255.
func Quantize(img *image.RGBA, n int) (*image.RGBA, []color.RGBA) {
	type px struct {
		x, y int
		c    color.RGBA
	}
	var pix []px
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.A >= 128 {
				pix = append(pix, px{x, y, c})
			}
		}
	}
	out := newImg(b.Dx(), b.Dy())
	if len(pix) == 0 || n < 1 {
		return out, nil
	}
	boxes := [][]px{pix}
	for len(boxes) < n {
		// split the box with the widest channel range
		bi, bch, brange := -1, 0, 0
		for i, bx := range boxes {
			if len(bx) < 2 {
				continue
			}
			for ch := 0; ch < 3; ch++ {
				lo, hi := 255, 0
				for _, p := range bx {
					v := chan3(p.c, ch)
					lo, hi = min(lo, v), max(hi, v)
				}
				if hi-lo > brange {
					bi, bch, brange = i, ch, hi-lo
				}
			}
		}
		if bi < 0 || brange == 0 {
			break
		}
		bx := boxes[bi]
		sort.SliceStable(bx, func(i, j int) bool { return chan3(bx[i].c, bch) < chan3(bx[j].c, bch) })
		mid := len(bx) / 2
		boxes[bi] = bx[:mid]
		boxes = append(boxes, bx[mid:])
	}
	var pal []color.RGBA
	for _, bx := range boxes {
		var r, g, bl int
		for _, p := range bx {
			r, g, bl = r+int(p.c.R), g+int(p.c.G), bl+int(p.c.B)
		}
		c := color.RGBA{uint8(r / len(bx)), uint8(g / len(bx)), uint8(bl / len(bx)), 255}
		pal = append(pal, c)
		for _, p := range bx {
			out.SetRGBA(p.x, p.y, c)
		}
	}
	return out, pal
}

func chan3(c color.RGBA, ch int) int {
	switch ch {
	case 0:
		return int(c.R)
	case 1:
		return int(c.G)
	}
	return int(c.B)
}

// Outline returns img grown by one pixel on every side with a 1px outline of
// colour col around its opaque pixels (4-neighbourhood).
func Outline(img *image.RGBA, col color.RGBA) *image.RGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := newImg(w+2, h+2)
	opaque := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < w && y < h && img.RGBAAt(x, y).A >= 128
	}
	for y := -1; y <= h; y++ {
		for x := -1; x <= w; x++ {
			switch {
			case opaque(x, y):
				out.SetRGBA(x+1, y+1, img.RGBAAt(x, y))
			case opaque(x-1, y) || opaque(x+1, y) || opaque(x, y-1) || opaque(x, y+1):
				out.SetRGBA(x+1, y+1, col)
			}
		}
	}
	return out
}

// Composite draws src over dst with src's top-left at (x, y); only opaque
// pixels (alpha>=128) are copied, so pixel art stays hard-edged. Pixels
// outside dst are ignored.
func Composite(dst, src *image.RGBA, x, y int) {
	b := src.Bounds()
	for sy := b.Min.Y; sy < b.Max.Y; sy++ {
		for sx := b.Min.X; sx < b.Max.X; sx++ {
			c := src.RGBAAt(sx, sy)
			if c.A < 128 {
				continue
			}
			p := image.Pt(x+sx-b.Min.X, y+sy-b.Min.Y)
			if p.In(dst.Bounds()) {
				dst.SetRGBA(p.X, p.Y, c)
			}
		}
	}
}

// EllipseMask clears pixels outside the ellipse inscribed in img, rounding
// the corners of a square head crop.
func EllipseMask(img *image.RGBA, power float64) *image.RGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := newImg(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) + 0.5 - float64(w)/2) / (float64(w) / 2)
			dy := (float64(y) + 0.5 - float64(h)/2) / (float64(h) / 2)
			if superEllipse(abs(dx), power)+superEllipse(abs(dy), power) <= 1 {
				out.SetRGBA(x, y, img.RGBAAt(x, y))
			}
		}
	}
	return out
}

func superEllipse(v, p float64) float64 {
	r := 1.0
	for i := 0; i < int(p); i++ {
		r *= v
	}
	return r
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// MedianColor returns the per-channel median of the opaque pixels of src
// inside r (clamped to src).
func MedianColor(src *image.RGBA, r image.Rectangle) color.RGBA {
	r = r.Intersect(src.Bounds())
	var rs, gs, bs []int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if c := src.RGBAAt(x, y); c.A >= 128 {
				rs, gs, bs = append(rs, int(c.R)), append(gs, int(c.G)), append(bs, int(c.B))
			}
		}
	}
	if len(rs) == 0 {
		return color.RGBA{}
	}
	sort.Ints(rs)
	sort.Ints(gs)
	sort.Ints(bs)
	m := len(rs) / 2
	return color.RGBA{uint8(rs[m]), uint8(gs[m]), uint8(bs[m]), 255}
}

// Shade multiplies the RGB of c by f (f<1 darkens, f>1 lightens).
func Shade(c color.RGBA, f float64) color.RGBA {
	cl := func(v float64) uint8 {
		if v > 255 {
			return 255
		}
		if v < 0 {
			return 0
		}
		return uint8(v)
	}
	return color.RGBA{cl(float64(c.R) * f), cl(float64(c.G) * f), cl(float64(c.B) * f), c.A}
}

// Luma returns the perceptual brightness of c in 0..255.
func Luma(c color.RGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

// Rotate90CW rotates img 90° clockwise (top edge becomes the right edge).
func Rotate90CW(img *image.RGBA) *image.RGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := newImg(h, w)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.SetRGBA(h-1-y, x, img.RGBAAt(x, y))
		}
	}
	return out
}

// FlipH mirrors img horizontally.
func FlipH(img *image.RGBA) *image.RGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := newImg(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.SetRGBA(w-1-x, y, img.RGBAAt(x, y))
		}
	}
	return out
}

// Fill sets rectangle r of img to c (clipped).
func Fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

// Put sets one pixel if inside img.
func Put(img *image.RGBA, x, y int, c color.RGBA) {
	if image.Pt(x, y).In(img.Bounds()) {
		img.SetRGBA(x, y, c)
	}
}

// OutlineSame draws a 1px outline of colour col around the opaque pixels of
// img, on transparent neighbours only, without growing the canvas.
func OutlineSame(img *image.RGBA, col color.RGBA) {
	b := img.Bounds()
	opaque := func(x, y int) bool {
		return image.Pt(x, y).In(b) && img.RGBAAt(x, y).A >= 128
	}
	var edge []image.Point
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !opaque(x, y) && (opaque(x-1, y) || opaque(x+1, y) || opaque(x, y-1) || opaque(x, y+1)) {
				edge = append(edge, image.Pt(x, y))
			}
		}
	}
	for _, p := range edge {
		img.SetRGBA(p.X, p.Y, col)
	}
}

// FillEllipse paints a filled ellipse centred at (cx, cy) with radii rx, ry.
func FillEllipse(img *image.RGBA, cx, cy, rx, ry float64, c color.RGBA) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			dy := (float64(y) + 0.5 - cy) / ry
			if dx*dx+dy*dy <= 1 {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

// Mix blends a toward b by t in 0..1.
func Mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
}

// Saturate scales the colour's distance from its grey by f.
func Saturate(c color.RGBA, f float64) color.RGBA {
	l := Luma(c)
	cl := func(v float64) uint8 {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v)
	}
	return color.RGBA{cl(l + (float64(c.R)-l)*f), cl(l + (float64(c.G)-l)*f), cl(l + (float64(c.B)-l)*f), c.A}
}
