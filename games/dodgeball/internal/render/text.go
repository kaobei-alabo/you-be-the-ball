// Package render draws the game with ebiten. All decisions about what to
// draw come from package view; this package only paints.
package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Palette of the UI.
var (
	colText    = color.RGBA{0xff, 0xff, 0xff, 0xff}
	colDim     = color.RGBA{0xa0, 0xa8, 0xb8, 0xff}
	colRed     = color.RGBA{0xff, 0x48, 0x48, 0xff}
	colGold    = color.RGBA{0xff, 0xd2, 0x5e, 0xff}
	colGreen   = color.RGBA{0x7a, 0xe0, 0x8a, 0xff}
	colShadow  = color.RGBA{0x10, 0x10, 0x18, 0xff}
	colBlack   = color.RGBA{0, 0, 0, 0xff}
	colAimLine = color.RGBA{0xff, 0x50, 0x50, 0xff}
)

// fitSlack is how many pixels a name may overflow its box before it is
// scaled down to fit.
const fitSlack = 4 * u

// textStyle is how one piece of text is painted.
type textStyle struct {
	scale float64
	col   color.Color
	alpha float32
}

func style(col color.Color) textStyle { return textStyle{scale: 1, col: col, alpha: 1} }

func (t textStyle) scaled(k float64) textStyle { t.scale = k; return t }

func (t textStyle) faded(a float64) textStyle { t.alpha = float32(a); return t }

func textWidth(face text.Face, s string) float64 {
	w, _ := text.Measure(s, face, 0)
	return w
}

// drawText paints s with its top-left at (x, y).
func drawText(dst *ebiten.Image, face text.Face, s string, x, y float64, st textStyle) {
	op := &text.DrawOptions{}
	op.GeoM.Scale(st.scale, st.scale)
	op.GeoM.Translate(math.Round(x), math.Round(y)) // whole pixels keep glyphs crisp
	op.ColorScale.ScaleWithColor(st.col)
	op.ColorScale.ScaleAlpha(st.alpha)
	text.Draw(dst, s, face, op)
}

// drawCentered paints s horizontally centred on cx.
func drawCentered(dst *ebiten.Image, face text.Face, s string, cx, y float64, st textStyle) {
	w := textWidth(face, s) * st.scale
	drawText(dst, face, s, cx-w/2, y, st)
}

// drawShadowed paints s centred with a one-pixel drop shadow for legibility.
func drawShadowed(dst *ebiten.Image, face text.Face, s string, cx, y float64, st textStyle) {
	shadow := st
	shadow.col = colShadow
	drawCentered(dst, face, s, cx+st.scale, y+st.scale, shadow)
	drawCentered(dst, face, s, cx, y, st)
}

// drawInBox paints s inside box, centred or left-aligned, scaling it down
// when it is clearly wider than the box.
func drawInBox(dst *ebiten.Image, face text.Face, s string, box sim.Rect, centered bool, st textStyle) {
	w := textWidth(face, s) * st.scale
	if w > box.W+fitSlack {
		st.scale *= box.W / w
		w = box.W
	}
	x := box.X
	if centered {
		x += (box.W - w) / 2
	}
	drawText(dst, face, s, x, box.Y, st)
}

// fillRect paints a solid rectangle.
func fillRect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}

// overlay darkens the whole screen with black at the given opacity (0..1).
func overlay(dst *ebiten.Image, opacity float64) {
	a := uint8(opacity * 0xff)
	fillRect(dst, 0, 0, sim.ScreenW, sim.ScreenH, color.NRGBA{0, 0, 0, a})
}

// drawShadowedLeft paints s with its top-left at (x, y) over a 1 px shadow.
func drawShadowedLeft(dst *ebiten.Image, face text.Face, s string, x, y float64, st textStyle) {
	shadow := st
	shadow.col = colShadow
	drawText(dst, face, s, x+st.scale, y+st.scale, shadow)
	drawText(dst, face, s, x, y, st)
}

// overlayColor tints the whole screen with c at the given opacity (0..1).
func overlayColor(dst *ebiten.Image, c color.NRGBA, opacity float64) {
	if opacity <= 0 {
		return
	}
	c.A = uint8(opacity * 0xff)
	fillRect(dst, 0, 0, sim.ScreenW, sim.ScreenH, c)
}
