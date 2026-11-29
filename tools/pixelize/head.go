package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// HeadPx is the head's pixel size before its outline.
const HeadPx = 12

var (
	inkColor  = color.RGBA{0x2a, 0x20, 0x30, 0xff} // outline
	eyeColor  = color.RGBA{0x1c, 0x16, 0x20, 0xff}
	glassCol  = color.RGBA{0x30, 0x30, 0x3c, 0xff}
	blushCol  = color.RGBA{0xe8, 0x90, 0x90, 0xff}
	defaultSk = color.RGBA{0xe8, 0xb8, 0x90, 0xff}
)

// Look describes per-person traits that a 12×12 downscale cannot reliably
// carry, plus where the face sits inside the (private) source photo.
type Look struct {
	Crop    image.Rectangle // square head box in source-photo pixels
	Glasses bool            // clear glasses
	Shades  bool            // sunglasses
	Beard   int             // 0 none, 1 moustache, 2 goatee/beard
	Hair    int             // 0 short, 1 bob (to chin), 2 long (to shoulders)
}

// Head holds every head view of one character.
type Head struct {
	Front    *image.RGBA // 14×14 incl. outline
	Back     *image.RGBA
	Right    *image.RGBA // side view facing right
	Closed   *image.RGBA // front view with eyes shut (carried pose)
	Hair     color.RGBA
	Skin     color.RGBA
	Look     Look
	EyeY     int
	EyeXs    [2]int
	beardCol color.RGBA
}

// BuildHead derives all head views from a photo.
func BuildHead(photo image.Image, look Look) *Head {
	crop := Crop(photo, look.Crop)
	clearBackground(crop, backgroundOf(crop))
	crop = refit(crop)
	small := Downscale(crop, HeadPx, HeadPx)
	h := &Head{Look: look}
	h.Skin = MedianColor(small, image.Rect(4, 5, 8, 9))
	if h.Skin.A == 0 {
		h.Skin = defaultSk
	}
	h.Hair = darkMedian(small, image.Rect(3, 0, 9, 3))
	h.Hair.A, h.Skin.A = 255, 255
	h.beardCol = Shade(h.Hair, 0.7)
	boosted := newImg(HeadPx, HeadPx)
	for y := 0; y < HeadPx; y++ { // slightly punchier colours read better at 12px
		for x := 0; x < HeadPx; x++ {
			c := small.RGBAAt(x, y)
			if c.A > 0 {
				c = Saturate(c, 1.1)
			}
			boosted.SetRGBA(x, y, c)
		}
	}
	small = boosted
	front, _ := Quantize(small, 10)
	front = EllipseMask(front, 2)
	h.EyeY, h.EyeXs = findEyes(front)
	h.Front = h.finishFront(front, false)
	h.Closed = h.finishFront(front, true)
	h.Back = h.buildBack()
	h.Right = h.buildSide()
	return h
}

// findEyes returns the eye row and the two eye columns: the darkest pixel of
// each half within the band where eyes sit on a head crop.
func findEyes(img *image.RGBA) (int, [2]int) {
	best := [2]float64{999, 999}
	var pos [2]image.Point
	for y := 4; y <= 7; y++ {
		for x := 1; x < HeadPx-1; x++ {
			c := img.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			side := 0
			if x >= HeadPx/2 {
				side = 1
			}
			if l := Luma(c); l < best[side] {
				best[side], pos[side] = l, image.Pt(x, y)
			}
		}
	}
	// Snap to a symmetric, readable layout: eyes on one row, 1-px dots.
	y := (pos[0].Y + pos[1].Y + 1) / 2
	if y < 5 {
		y = 5
	}
	if y > 7 {
		y = 7
	}
	xl, xr := pos[0].X, pos[1].X
	if xl < 2 || xl > 5 {
		xl = 3
	}
	if xr < 6 || xr > 9 {
		xr = 8
	}
	return y, [2]int{xl, xr}
}

func (h *Head) finishFront(face *image.RGBA, closed bool) *image.RGBA {
	img := newImg(HeadPx, HeadPx)
	Composite(img, face, 0, 0)
	y := h.EyeY
	for _, x := range h.EyeXs {
		if closed {
			Put(img, x, y, eyeColor)
			Put(img, x+1, y, eyeColor)
			continue
		}
		Put(img, x, y, eyeColor)
		Put(img, x, y+1, Mix(eyeColor, h.Skin, 0.45))
	}
	if !closed {
		Put(img, h.EyeXs[0]-1, y+2, Mix(h.Skin, blushCol, 0.5))
		Put(img, h.EyeXs[1]+1, y+2, Mix(h.Skin, blushCol, 0.5))
	}
	if h.Look.Glasses || h.Look.Shades {
		h.drawGlasses(img, y)
	}
	h.drawBeard(img, y)
	return Outline(img, inkColor)
}

func (h *Head) drawGlasses(img *image.RGBA, y int) {
	lens := glassCol
	if h.Look.Shades {
		lens = eyeColor
	}
	for _, x0 := range h.EyeXs {
		for dx := -1; dx <= 1; dx++ {
			Put(img, x0+dx, y-1, glassCol)
			Put(img, x0+dx, y+1, glassCol)
			if h.Look.Shades {
				Put(img, x0+dx, y, lens)
			}
		}
		Put(img, x0-1, y, glassCol)
		Put(img, x0+1, y, glassCol)
	}
	for x := h.EyeXs[0] + 2; x < h.EyeXs[1]-1; x++ {
		Put(img, x, y, glassCol)
	}
}

func (h *Head) drawBeard(img *image.RGBA, eyeY int) {
	mid := HeadPx / 2
	switch h.Look.Beard {
	case 1: // moustache
		for x := mid - 2; x < mid+2; x++ {
			Put(img, x, eyeY+3, h.beardCol)
		}
	case 2: // goatee: moustache + chin patch
		for x := mid - 2; x < mid+2; x++ {
			Put(img, x, eyeY+3, h.beardCol)
		}
		for y := eyeY + 4; y < HeadPx; y++ {
			for x := mid - 2; x < mid+2; x++ {
				Put(img, x, y, h.beardCol)
			}
		}
		Put(img, mid-1, eyeY+4, Mix(h.beardCol, h.Skin, 0.55)) // mouth
		Put(img, mid, eyeY+4, Mix(h.beardCol, h.Skin, 0.55))
	}
}

// roundedBlank is a hair/skin-agnostic head silhouette (opaque white).
func roundedBlank() *image.RGBA {
	return EllipseMask(solid12(color.RGBA{255, 255, 255, 255}), 3)
}

func solid12(c color.RGBA) *image.RGBA {
	img := newImg(HeadPx, HeadPx)
	Fill(img, img.Bounds(), c)
	return img
}

// paintSilhouette copies shape's opaque pixels into a new image filled by f.
func paintSilhouette(shape *image.RGBA, f func(x, y int) color.RGBA) *image.RGBA {
	img := newImg(HeadPx, HeadPx)
	for y := 0; y < HeadPx; y++ {
		for x := 0; x < HeadPx; x++ {
			if shape.RGBAAt(x, y).A > 0 {
				img.SetRGBA(x, y, f(x, y))
			}
		}
	}
	return img
}

func (h *Head) buildBack() *image.RGBA {
	hairDark := Shade(h.Hair, 0.82)
	img := paintSilhouette(roundedBlank(), func(x, y int) color.RGBA {
		switch {
		case y >= 10:
			return h.Skin // nape
		case (x+y)%5 == 0 || y == 1 && x > 4 && x < 8:
			return hairDark
		}
		return h.Hair
	})
	if h.Look.Hair >= 1 {
		for y := 10; y < HeadPx; y++ {
			for x := 1; x < HeadPx-1; x++ {
				img.SetRGBA(x, y, h.Hair)
			}
		}
	}
	return Outline(img, inkColor)
}

func (h *Head) buildSide() *image.RGBA {
	hairDark := Shade(h.Hair, 0.82)
	backTo := 5
	if h.Look.Hair >= 1 {
		backTo = 6
	}
	img := paintSilhouette(roundedBlank(), func(x, y int) color.RGBA {
		switch {
		case y <= 2 || (x <= backTo && y <= 8):
			if (x+y)%4 == 0 {
				return hairDark
			}
			return h.Hair
		case x <= 2 && h.Look.Hair >= 1:
			return h.Hair
		}
		return h.Skin
	})
	y := h.EyeY
	Put(img, 8, y, eyeColor)
	Put(img, 8, y+1, Mix(eyeColor, h.Skin, 0.45))
	Put(img, 10, y+1, Shade(h.Skin, 0.88)) // nose
	Put(img, 7, y+2, Mix(h.Skin, blushCol, 0.5))
	Put(img, 5, y+1, Shade(h.Skin, 0.82)) // ear
	if h.Look.Glasses || h.Look.Shades {
		c := glassCol
		for x := 7; x <= 10; x++ {
			Put(img, x, y-1, c)
			Put(img, x, y+1, c)
		}
		Put(img, 7, y, c)
		Put(img, 10, y, c)
		for x := 5; x <= 6; x++ {
			Put(img, x, y-1, c)
		}
		if h.Look.Shades {
			Put(img, 8, y, eyeColor)
			Put(img, 9, y, eyeColor)
		}
	}
	switch h.Look.Beard {
	case 1:
		for x := 7; x <= 10; x++ {
			Put(img, x, y+3, h.beardCol)
		}
	case 2:
		for yy := y + 3; yy < HeadPx; yy++ {
			for x := 6; x <= 11; x++ {
				if img.RGBAAt(x, yy).A > 0 {
					Put(img, x, yy, h.beardCol)
				}
			}
		}
	}
	return Outline(img, inkColor)
}

// backgroundOf estimates the photo background as the median colour of the
// crop's perimeter.
func backgroundOf(crop *image.RGBA) color.RGBA {
	b := crop.Bounds()
	t := 4
	ring := newImg(b.Dx(), b.Dy())
	Fill(ring, ring.Bounds(), color.RGBA{})
	var rs, gs, bs []int
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if x < t || y < t || x >= b.Dx()-t || y >= b.Dy()-t {
				c := crop.RGBAAt(x, y)
				if c.A > 0 {
					rs, gs, bs = append(rs, int(c.R)), append(gs, int(c.G)), append(bs, int(c.B))
				}
			}
		}
	}
	if len(rs) == 0 {
		return color.RGBA{255, 255, 255, 255}
	}
	return color.RGBA{uint8(medInt(rs)), uint8(medInt(gs)), uint8(medInt(bs)), 255}
}

func medInt(v []int) int {
	sort.Ints(v)
	return v[len(v)/2]
}

func colorDist(a, b color.RGBA) float64 {
	dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

// clearBackground makes pixels transparent when they resemble bg and are
// connected to the image border through such pixels (flood fill).
func clearBackground(img *image.RGBA, bg color.RGBA) {
	b := img.Bounds()
	seen := map[image.Point]bool{}
	var stack []image.Point
	push := func(p image.Point) {
		if p.In(b) && !seen[p] && colorDist(img.RGBAAt(p.X, p.Y), bg) < 48 {
			seen[p] = true
			stack = append(stack, p)
		}
	}
	for x := b.Min.X; x < b.Max.X; x++ {
		push(image.Pt(x, b.Min.Y))
		push(image.Pt(x, b.Max.Y-1))
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		push(image.Pt(b.Min.X, y))
		push(image.Pt(b.Max.X-1, y))
	}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		img.SetRGBA(p.X, p.Y, color.RGBA{})
		push(image.Pt(p.X+1, p.Y))
		push(image.Pt(p.X-1, p.Y))
		push(image.Pt(p.X, p.Y+1))
		push(image.Pt(p.X, p.Y-1))
	}
}

// darkMedian is the median of the darker half of the opaque pixels in r:
// hair is usually darker than anything around it.
func darkMedian(img *image.RGBA, r image.Rectangle) color.RGBA {
	var cs []color.RGBA
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.A > 0 {
				cs = append(cs, c)
			}
		}
	}
	if len(cs) == 0 {
		return color.RGBA{0x30, 0x28, 0x28, 0xff}
	}
	sort.Slice(cs, func(i, j int) bool { return Luma(cs[i]) < Luma(cs[j]) })
	return cs[len(cs)/4]
}

// refit re-crops a background-cleared head crop to the foreground's width
// (measured on the upper 80% so shoulders don't count), centred horizontally
// and starting at the top of the hair, so heads fill the 12×12 grid the same
// way whatever the photo framing. If nothing was cleared it is a no-op.
func refit(crop *image.RGBA) *image.RGBA {
	b := crop.Bounds()
	limit := b.Dy() * 8 / 10
	minX, maxX, minY := b.Max.X, b.Min.X, b.Max.Y
	for y := 0; y < limit; y++ {
		for x := 0; x < b.Dx(); x++ {
			if crop.RGBAAt(x, y).A > 0 {
				minX, maxX, minY = min(minX, x), max(maxX, x), min(minY, y)
			}
		}
	}
	w := maxX - minX + 1
	if w < b.Dx()/3 || w >= b.Dx()-2 {
		return crop
	}
	side := w * 11 / 10
	cx := (minX + maxX) / 2
	return Crop(crop, image.Rect(cx-side/2, minY, cx-side/2+side, minY+side))
}
