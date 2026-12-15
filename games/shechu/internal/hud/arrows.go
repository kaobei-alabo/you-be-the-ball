package hud

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The edge arrows (map.md section 10), placed by the view (view.Arrow):
// each in the team colour of what it points at, its shape telling friend
// from foe as the head bars do: an ally a small square badge with a
// chevron, an enemy a large diamond with a solid point and its distance,
// your building under attack a house with a pulsing yellow edge. A
// flagged enemy's carries 稽核's red 「查」 seal, blinking.

// arrows draws every edge arrow of the frame.
func (h *HUD) arrows(l *ebiten.Image, f *view.Frame) {
	pulse := math.Mod(f.R/tps*blinkHz, 1) < 0.5
	for i := range f.HUD.Arrows {
		a := &f.HUD.Arrows[i]
		c := colTeam[teamOf(a.Team)]
		switch a.Kind {
		case view.ArrowEnemy:
			arrowTip(l, a, a.R+view.ArrowTip, c, true)
			diamond(l, a.X, a.Y, a.R, c)
			diamond(l, a.X, a.Y, a.R-2, colFrame)
			h.arrowFace(l, a.Char, a.X, a.Y, 14)
			h.arrowDist(l, a)
		case view.ArrowAlly:
			arrowTip(l, a, a.R+view.ArrowTip, c, false)
			rect(l, a.X-a.R, a.Y-a.R, 2*a.R, 2*a.R, c)
			h.arrowFace(l, a.Char, a.X, a.Y, 2*a.R-4)
		case view.ArrowBldg:
			edge := c
			if pulse {
				edge = colNeutral
			}
			arrowTip(l, a, a.R+view.ArrowTip, colOutline, true) // a dark outline, so the house stands apart from scenery
			house(l, a.X, a.Y, a.R+1, colOutline, colOutline)
			arrowTip(l, a, a.R+view.ArrowTip-1, edge, true)
			house(l, a.X, a.Y, a.R, edge, c)
		}
		if a.Flag && !a.Blink {
			h.flagSeal(l, a.X+a.R*0.7, a.Y-a.R*0.7)
		}
	}
}

// arrowTip is the point of arrow a reaching tip px from its centre: a
// solid triangle (enemies, buildings) or a two-stroke chevron (allies).
func arrowTip(l *ebiten.Image, a *view.Arrow, tip float64, c color.Color, solid bool) {
	ux, uy := math.Cos(a.Ang), math.Sin(a.Ang)
	px, py := -uy, ux
	tx, ty := a.X+ux*tip, a.Y+uy*tip
	back, wide := a.R-3, a.R*0.62
	if solid {
		var p vector.Path
		p.MoveTo(float32(tx), float32(ty))
		p.LineTo(float32(a.X+ux*back+px*wide), float32(a.Y+uy*back+py*wide))
		p.LineTo(float32(a.X+ux*back-px*wide), float32(a.Y+uy*back-py*wide))
		p.Close()
		fillPath(l, &p, c)
		return
	}
	for _, s := range [2]float64{1, -1} {
		vector.StrokeLine(l, float32(tx), float32(ty), float32(a.X+ux*back+s*px*wide), float32(a.Y+uy*back+s*py*wide), 3, c, true)
	}
}

// arrowFace is a 社畜's portrait n px square centred on (x, y): the baked
// one, or until portraits are baked (M7) the role's colour with the job's
// first character (業, 工, 主 …, as the name card has), so two arrows
// say which two teammates they mean.
func (h *HUD) arrowFace(l *ebiten.Image, c kit.CharID, x, y, n float64) {
	if c >= kit.NChars {
		return
	}
	r := image.Rect(int(math.Round(x-n/2)), int(math.Round(y-n/2)), int(math.Round(x+n/2)), int(math.Round(y+n/2)))
	if img := h.portraits[c]; img != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
		b := img.Bounds()
		op.GeoM.Scale(float64(r.Dx())/float64(b.Dx()), float64(r.Dy())/float64(b.Dy()))
		op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
		l.DrawImage(img, op)
		return
	}
	ui.Fill(l, r, colRole[kit.Get(c).Role])
	face := ui.Font()
	first := string([]rune(kit.Get(c).Name)[:1])
	h.text(l, first, x, math.Round(y-ui.LineHeight(face)/2), n+4, ui.Style{Face: face, Color: ui.ColText, Align: ui.AlignCenter, Shadow: true})
}

// arrowDist is an enemy arrow's distance, on the side toward the middle
// of the screen, so it stays inside the world view.
func (h *HUD) arrowDist(l *ebiten.Image, a *view.Arrow) {
	s := fmt.Sprintf(StrDistFmt, int(math.Round(float64(a.Dist)/32)))
	lh := ui.LineHeight(ui.Font())
	ux, uy := math.Cos(a.Ang), math.Sin(a.Ang)
	x, y := a.X-ux*(a.R+12), a.Y-uy*(a.R+4)-lh/2
	if math.Abs(uy) > 0.7 { // top or bottom edge: under or over the badge
		x, y = a.X, a.Y-uy*(a.R+lh/2+2)-lh/2
	}
	h.text(l, s, x, y, 40, ui.Style{Color: ui.ColText, Align: ui.AlignCenter, Shadow: true})
}

// house is a little building, r px from its middle to its edge: a roof
// over a wall with two lit windows, framed in edge.
func house(l *ebiten.Image, x, y, r float64, edge, fill color.Color) {
	var p vector.Path
	p.MoveTo(float32(x), float32(y-r))
	p.LineTo(float32(x+r), float32(y-r*0.15))
	p.LineTo(float32(x+r*0.8), float32(y-r*0.15))
	p.LineTo(float32(x+r*0.8), float32(y+r))
	p.LineTo(float32(x-r*0.8), float32(y+r))
	p.LineTo(float32(x-r*0.8), float32(y-r*0.15))
	p.LineTo(float32(x-r), float32(y-r*0.15))
	p.Close()
	fillPath(l, &p, edge)
	rect(l, x-r*0.55, y-r*0.05, r*1.1, r*0.85, fill)
	for _, wx := range [2]float64{-0.35, 0.12} {
		rect(l, x+wx*r, y+r*0.1, r*0.25, r*0.25, color.RGBA{0xf4, 0xf0, 0xd8, 0xff})
	}
}

// flagSeal is 稽核's square red 「查」 seal centred on (x, y).
func (h *HUD) flagSeal(l *ebiten.Image, x, y float64) {
	face := ui.Font()
	lh := ui.LineHeight(face)
	n := math.Round(lh + 2)
	x0, y0 := math.Round(x-n/2), math.Round(y-n/2)
	rect(l, x0-1, y0-1, n+2, n+2, ui.ColText)
	rect(l, x0, y0, n, n, colSeal)
	h.text(l, StrFlag, x0+n/2, y0+1, n, ui.Style{Face: face, Color: ui.ColText, Align: ui.AlignCenter})
}

// colOutline is the 1 px dark edge round the house arrow.
var colOutline = color.RGBA{0x10, 0x10, 0x14, 0xff}

// colSeal is the 「查」 seal's ink (the seal of the effects, view's fxRed).
var colSeal = color.RGBA{0xe0, 0x28, 0x2c, 0xff}
