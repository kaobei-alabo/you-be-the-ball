package worldgen

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// The atlas is the one texture every mesh but the ground shows. Its top-left
// corner is a white block, which every plain mesh samples (whiteUV), so its
// look is its vertex colours. The rest holds the sign text the meshes ask
// for: each sign a rectangle with its own board colour and letters, drawn
// with the 12 px Fusion Pixel at one texel per font pixel. Tetra3D has no
// mipmaps, so a texture shrunk on the screen loses strokes; signs are sized
// so a font pixel covers at least a screen pixel at k = 2 (64 px a unit),
// and the big ones two.
//
// A textured quad's vertex colour is white, so the atlas gives the colours.
// Without a font (Options.Font12 empty) there is no text: the same quads
// are plain boards in their board colour.

// atlas packs sign rectangles into one image, row by row.
type atlas struct {
	img   *image.NRGBA
	face  font.Face
	rects map[string]atlasRect
	x, y  int // where the next rectangle goes
	rowH  int
}

// atlasRect is one packed sign: its UVs and size in texels.
type atlasRect struct {
	uv   uvRect
	w, h int
}

// whiteBlock is the white corner's size in texels.
const whiteBlock = 8

// newAtlas starts the atlas; face may be nil (no text).
func newAtlas(face font.Face) *atlas {
	a := &atlas{img: image.NewNRGBA(image.Rect(0, 0, AtlasSize, AtlasSize)), face: face, rects: map[string]atlasRect{}}
	draw.Draw(a.img, image.Rect(0, 0, whiteBlock, whiteBlock), image.NewUniform(color.White), image.Point{}, draw.Src)
	a.x, a.rowH = whiteBlock+atlasPad, whiteBlock
	return a
}

// hasText is whether signs carry text.
func (a *atlas) hasText() bool { return a != nil && a.face != nil }

// sign is the board for text s in letters fg on bg: its atlas rectangle,
// the vertex colour to give it (white with text, bg without) and its size
// in texels (an estimate of 12 a glyph without a font). Equal keys share
// one rectangle.
func (a *atlas) sign(s string, fg, bg color.NRGBA, padX int) (atlasRect, color.NRGBA) {
	if !a.hasText() {
		n := 0
		for range s {
			n++
		}
		return atlasRect{uv: whiteRect, w: n*atlasGlyph + 2*padX, h: atlasLineH}, bg
	}
	key := s + "|" + string([]byte{fg.R, fg.G, fg.B, bg.R, bg.G, bg.B, byte(padX)})
	if r, ok := a.rects[key]; ok {
		return r, color.NRGBA{255, 255, 255, 255}
	}
	lines := splitLines(s)
	w := 0
	for _, l := range lines {
		w = max(w, font.MeasureString(a.face, l).Ceil())
	}
	w += 2 * padX
	h := atlasLineH * len(lines)
	r, ok := a.place(w, h)
	if !ok {
		return atlasRect{uv: whiteRect, w: w, h: h}, bg
	}
	a.paint(r, lines, fg, bg, padX)
	a.rects[key] = r
	return r, color.NRGBA{255, 255, 255, 255}
}

// splitLines cuts s at newlines.
func splitLines(s string) []string {
	var out []string
	cur := ""
	for _, c := range s {
		if c == '\n' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(c)
	}
	return append(out, cur)
}

// place finds room for a w x h rectangle (plus padding), or false when
// the atlas is full.
func (a *atlas) place(w, h int) (atlasRect, bool) {
	if a.x+w+atlasPad > AtlasSize {
		a.x, a.y, a.rowH = atlasPad, a.y+a.rowH+atlasPad, 0
	}
	if a.y+h+atlasPad > AtlasSize || w+2*atlasPad > AtlasSize {
		return atlasRect{}, false
	}
	x, y := a.x, a.y
	a.x += w + atlasPad
	a.rowH = max(a.rowH, h)
	f := float32(AtlasSize)
	return atlasRect{uv: uvRect{float32(x) / f, float32(y) / f, float32(x+w) / f, float32(y+h) / f}, w: w, h: h}, true
}

// paint fills r with bg (and its padding round it, so the nearest filter
// never picks a neighbour's texel) and draws the lines centred, with each
// glyph pixel either on or off: a pixel font at its own size has no grey.
func (a *atlas) paint(r atlasRect, lines []string, fg, bg color.NRGBA, padX int) {
	f := float32(AtlasSize)
	x0, y0 := int(math.Round(float64(r.uv.u0*f))), int(math.Round(float64(r.uv.v0*f)))
	full := image.Rect(x0-atlasPad/2, y0-atlasPad/2, x0+r.w+atlasPad/2, y0+r.h+atlasPad/2).Intersect(a.img.Bounds())
	draw.Draw(a.img, full, image.NewUniform(bg), image.Point{}, draw.Src)
	mask := image.NewAlpha(image.Rect(0, 0, r.w, r.h))
	d := &font.Drawer{Dst: mask, Src: image.Opaque, Face: a.face}
	asc := a.face.Metrics().Ascent.Ceil()
	for i, l := range lines {
		lw := font.MeasureString(a.face, l).Ceil()
		d.Dot = fixed.P((r.w-lw)/2, i*atlasLineH+asc+(atlasLineH-asc-a.face.Metrics().Descent.Ceil())/2)
		d.DrawString(l)
	}
	for y := range r.h {
		for x := range r.w {
			if mask.AlphaAt(x, y).A >= 128 {
				a.img.SetNRGBA(x0+x, y0+y, fg)
			}
		}
	}
}

// Far-city texture sizes in texels: the roofs and the walls of the skirt
// blocks past the map's edge, each shown once over a whole face, so one
// texel covers a few screen pixels and reads as a window or a skylight.
const (
	farRoofW, farRoofH = 96, 64
	farWallW, farWallH = 96, 36
)

// farCity paints (once) and returns the far-city roof and wall textures:
// dark roofs in blocks with a few lit skylights, and rows of windows, most
// dark, some lit warm or cold. A full atlas falls back to the white corner
// and the vertex colours.
func (a *atlas) farCity() (roof, wall uvRect) {
	if r, ok := a.rects["|farroof"]; ok {
		return r.uv, a.rects["|farwall"].uv
	}
	rr, ok1 := a.place(farRoofW, farRoofH)
	wr, ok2 := a.place(farWallW, farWallH)
	if !ok1 || !ok2 {
		return whiteRect, whiteRect
	}
	a.texels(rr, farRoofTexel)
	a.texels(wr, farWallTexel)
	a.rects["|farroof"], a.rects["|farwall"] = rr, wr
	return rr.uv, wr.uv
}

// texels fills rectangle r texel by texel from f(x, y) (x, y inside r),
// and its padding with the nearest edge texel, so nearest filtering never
// samples a neighbour.
func (a *atlas) texels(r atlasRect, f func(x, y int) color.NRGBA) {
	fs := float32(AtlasSize)
	x0, y0 := int(math.Round(float64(r.uv.u0*fs))), int(math.Round(float64(r.uv.v0*fs)))
	p := atlasPad / 2
	for y := -p; y < r.h+p; y++ {
		for x := -p; x < r.w+p; x++ {
			if X, Y := x0+x, y0+y; X >= 0 && Y >= 0 && X < AtlasSize && Y < AtlasSize {
				a.img.SetNRGBA(X, Y, f(max(0, min(x, r.w-1)), max(0, min(y, r.h-1))))
			}
		}
	}
}

// farRoofTexel is the far roofs: blocks 8 by 6 texels with dark joints,
// each a little different, a lit skylight or a water tank in some.
func farRoofTexel(x, y int) color.NRGBA {
	bx, by := x/8, y/6
	if x%8 == 0 || y%6 == 0 {
		return shadeCol(skirtCol, 0.7)
	}
	h := hash4(uint32(bx), uint32(by), 7, 11)
	switch {
	case h%5 == 0 && x%8 >= 3 && x%8 < 5 && y%6 >= 2 && y%6 < 4:
		return farLit[h%uint32(len(farLit))]
	case h%7 == 1 && x%8 >= 5 && x%8 < 7 && y%6 >= 3:
		return shadeCol(skirtCol, 1.7) // a tank
	}
	return shadeCol(skirtCol, 1.05+0.25*float64(h%4)/3)
}

// farWallTexel is the far walls: a grid of windows two texels wide with
// one-texel piers, one in five lit, floors of three texels.
func farWallTexel(x, y int) color.NRGBA {
	if x%3 == 2 || y%3 == 2 {
		return shadeCol(skirtCol, 1.1)
	}
	h := hash4(uint32(x/3), uint32(y/3), 3, 5)
	if h%5 == 0 {
		return farLit[h%uint32(len(farLit))]
	}
	return shadeCol(skirtCol, 0.8)
}

// farLit is the lit windows of the far city, warm and cold, a little dim.
var farLit = []color.NRGBA{rgb(0xc8a868), rgb(0x98b0d0), rgb(0xd0c088), rgb(0x8898b8)}
