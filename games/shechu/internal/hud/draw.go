package hud

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The small drawing helpers every part of the HUD shares: text that is
// cut to fit its room, key caps, bars and the few shapes (padlock, badge,
// arrow) drawn with vectors.

// textRec is one piece of text as drawn, for the layout tests: the box it
// covers and the room it was given.
type textRec struct {
	s         string
	box, room image.Rectangle
}

// text draws s with the top of its line at y, aligned on x as st says,
// cut with 「…」 to at most w px. Every string a player sees goes through
// here, so a long name can never run out of its panel.
func (h *HUD) text(dst *ebiten.Image, s string, x, y, w float64, st ui.Style) {
	face := st.Face
	if face == nil {
		face = ui.Font()
		st.Face = face
	}
	s = fit(face, s, w)
	if h.log != nil {
		sw, lh := ui.Width(face, s), ui.LineHeight(face)
		x0, r0 := x, x
		switch st.Align {
		case ui.AlignCenter:
			x0, r0 = x-sw/2, x-w/2
		case ui.AlignRight:
			x0, r0 = x-sw, x-w
		}
		*h.log = append(*h.log, textRec{s: s,
			box:  image.Rect(int(math.Floor(x0)), int(y), int(math.Ceil(x0+sw)), int(y+lh)),
			room: image.Rect(int(math.Floor(r0)), int(y), int(math.Ceil(r0+w)), int(y+lh))})
	}
	// Draw from a whole pixel: a centred pixel font at half a pixel blurs.
	switch st.Align {
	case ui.AlignCenter:
		x, st.Align = math.Round(x-ui.Width(face, s)/2), ui.AlignLeft
	case ui.AlignRight:
		x, st.Align = math.Round(x-ui.Width(face, s)), ui.AlignLeft
	default:
		x = math.Round(x)
	}
	ui.Text(dst, s, x, math.Round(y), st)
}

// fit is s, cut at the end with 「…」 until it is at most w px wide in face.
func fit(face text.Face, s string, w float64) string {
	if ui.Width(face, s) <= w {
		return s
	}
	r := []rune(s)
	for n := len(r) - 1; n > 0; n-- {
		if t := string(r[:n]) + "…"; ui.Width(face, t) <= w {
			return t
		}
	}
	return ""
}

// rect fills the box at (x, y) of w x h in c (float coordinates, for the
// scaled world layer).
func rect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}

// bar is a gauge: a dark frame of t px round a track, filled share of the
// way from the left in c.
func bar(dst *ebiten.Image, x, y, w, h, t, share float64, c, frame color.Color) {
	rect(dst, x-t, y-t, w+2*t, h+2*t, frame)
	rect(dst, x, y, w, h, colHPLow)
	share = max(0, min(share, 1))
	if fw := math.Round(w * share); fw > 0 {
		rect(dst, x, y, fw, h, c)
	}
}

// keyCap is a key's name in a small bevelled cap centred on cx, top at y:
// how the app names keys (ui.KeyConfirm …).
func (h *HUD) keyCap(dst *ebiten.Image, label string, cx, y int, lit bool) {
	face := ui.Font()
	w := int(ui.Width(face, label)) + 8
	r := image.Rect(cx-w/2, y, cx-w/2+w, y+keyCapH)
	ui.Fill(dst, r, ui.ColBevelHi)
	ui.Fill(dst, r.Inset(1), ui.ColPanel)
	ui.Fill(dst, image.Rect(r.Min.X+1, r.Max.Y-2, r.Max.X-1, r.Max.Y-1), ui.ColBevelLo)
	c := color.Color(ui.ColText)
	if lit {
		c = colGold
	}
	h.text(dst, label, float64(cx), float64(y), float64(w), ui.Style{Face: face, Color: c, Align: ui.AlignCenter})
}

// fillPath fills p in c, antialiased.
func fillPath(dst *ebiten.Image, p *vector.Path, c color.Color) {
	vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
	r, g, b, a := c.RGBA()
	for i := range vs {
		vs[i].ColorR, vs[i].ColorG, vs[i].ColorB, vs[i].ColorA = float32(r)/0xffff, float32(g)/0xffff, float32(b)/0xffff, float32(a)/0xffff
		vs[i].SrcX, vs[i].SrcY = 1, 1
	}
	dst.DrawTriangles(vs, is, whitePixel(), &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

// drawArrow is the own 社畜's gold arrow, pointing down, tip at (x, y).
func drawArrow(dst *ebiten.Image, x, y, k float64) {
	var p vector.Path
	p.MoveTo(float32(x), float32(y))
	p.LineTo(float32(x-5*k), float32(y-6*k))
	p.LineTo(float32(x+5*k), float32(y-6*k))
	p.Close()
	fillPath(dst, &p, colGold)
}

// diamond is a square turned 45°, centred on (x, y), r from the centre to
// a corner: the enemy's level badge.
func diamond(dst *ebiten.Image, x, y, r float64, c color.Color) {
	var p vector.Path
	p.MoveTo(float32(x), float32(y-r))
	p.LineTo(float32(x+r), float32(y))
	p.LineTo(float32(x), float32(y+r))
	p.LineTo(float32(x-r), float32(y))
	p.Close()
	fillPath(dst, &p, c)
}

// padlock is a padlock s px per design pixel with its top-left at (x, y):
// 7 x 8 design pixels, a shackle over a body with a keyhole.
func padlock(dst *ebiten.Image, x, y, s float64, c color.Color) {
	rect(dst, x+1*s, y, 5*s, 1*s, c)            // shackle top
	rect(dst, x+1*s, y, 1*s, 3*s, c)            // left post
	rect(dst, x+5*s, y, 1*s, 3*s, c)            // right post
	rect(dst, x, y+3*s, 7*s, 5*s, c)            // body
	rect(dst, x+3*s, y+4*s, 1*s, 2*s, colFrame) // keyhole
}

var white *ebiten.Image

// whitePixel is a 3x3 white image (its middle pixel is sampled), made once.
func whitePixel() *ebiten.Image {
	if white == nil {
		white = ebiten.NewImage(3, 3)
		white.Fill(color.White)
	}
	return white
}
