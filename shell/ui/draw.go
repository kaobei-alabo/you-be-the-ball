package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The palette, dodgeball's [spec Q16]: the app and its games look alike.
var (
	ColText     = color.RGBA{0xff, 0xff, 0xff, 0xff}
	ColDim      = color.RGBA{0xa0, 0xa8, 0xb8, 0xff}
	ColDisabled = color.RGBA{0x62, 0x68, 0x78, 0xff}
	ColGold     = color.RGBA{0xff, 0xd2, 0x5e, 0xff}
	ColRed      = color.RGBA{0xff, 0x48, 0x48, 0xff}
	ColGreen    = color.RGBA{0x7a, 0xe0, 0x8a, 0xff}
	ColShadow   = color.RGBA{0x10, 0x10, 0x18, 0xff}
	ColBack     = color.RGBA{0x1a, 0x1d, 0x2b, 0xff} // behind every app screen
	ColPanel    = color.RGBA{0x12, 0x14, 0x20, 0xff}
	ColBevelHi  = color.RGBA{0x6a, 0x72, 0x90, 0xff}
	ColBevelLo  = color.RGBA{0x04, 0x05, 0x0a, 0xff}
)

// Align is where x is on a line of text.
type Align int

const (
	AlignLeft Align = iota
	AlignCenter
	AlignRight
)

// Style is how a piece of text is drawn.
type Style struct {
	Face   text.Face // nil: Font()
	Color  color.Color
	Align  Align
	Shadow bool // a dark copy one pixel down and right, for text over pictures
}

func (s Style) face() text.Face {
	if s.Face == nil {
		return Font()
	}
	return s.Face
}

// Width is how wide s is drawn in face (nil: Font()).
func Width(face text.Face, s string) float64 {
	if face == nil {
		face = Font()
	}
	w, _ := text.Measure(s, face, 0)
	return w
}

// LineHeight is the height of a line of face (nil: Font()).
func LineHeight(face text.Face) float64 {
	if face == nil {
		face = Font()
	}
	m := face.Metrics()
	return math.Ceil(m.HAscent + m.HDescent)
}

// Text draws s with the top of its line at y.
func Text(dst *ebiten.Image, s string, x, y float64, st Style) {
	face := st.face()
	switch st.Align {
	case AlignCenter:
		x -= Width(face, s) / 2
	case AlignRight:
		x -= Width(face, s)
	}
	if st.Shadow {
		draw(dst, s, face, x+1, y+1, ColShadow)
	}
	c := st.Color
	if c == nil {
		c = ColText
	}
	draw(dst, s, face, x, y, c)
}

func draw(dst *ebiten.Image, s string, face text.Face, x, y float64, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(math.Round(x), math.Round(y)) // whole pixels keep the glyphs crisp
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, face, op)
}

// Fill paints r in c.
func Fill(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}

// Panel paints a bevelled box, dodgeball's menu panel.
func Panel(dst *ebiten.Image, r image.Rectangle) {
	Fill(dst, r, ColPanel)
	Fill(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), ColBevelHi)
	Fill(dst, image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), ColBevelHi)
	Fill(dst, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), ColBevelLo)
	Fill(dst, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), ColBevelLo)
}

// Dim darkens the whole of dst, behind an overlay.
func Dim(dst *ebiten.Image) {
	b := dst.Bounds()
	vector.FillRect(dst, 0, 0, float32(b.Dx()), float32(b.Dy()), color.RGBA{0, 0, 0, 0xa0}, false)
}
