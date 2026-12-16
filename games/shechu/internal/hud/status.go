package hud

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Status icons: what control or mark a unit is under, as a small picture
// over its head bar (and in your own status row): stars for a stun, a
// strap for a root, a crossed-out speech bubble for silence, an angry mark
// for a taunt, yellow and black tape for a seize, a snail's shell for a
// slow, an empty battery for 爆肝, the pie for a shield, a red target
// for 查帳's mark, 「查」 for 列管's flag, a coffee cup for immunity and a
// cleared calendar page for a free cast waiting. Each is drawn on a dark tile
// iconPx across, so it reads over any picture.

// iconPx is a status icon's size at 1x; iconGap the space between two.
const (
	iconPx  = 11
	iconGap = 1
)

// statusIcon draws icon ic with its top-left corner at (x, y), k px per
// design px (the design box is iconPx across).
func (h *HUD) statusIcon(dst *ebiten.Image, ic view.Icon, x, y, k float64) {
	rect(dst, x, y, iconPx*k, iconPx*k, color.RGBA{0x0c, 0x0c, 0x14, 0xd8})
	p := pen{dst, x + iconPx*k/2, y + iconPx*k/2, k * iconPx / 32}
	switch ic {
	case view.IconStun:
		for i := range 3 {
			a := float64(i)*2*math.Pi/3 - math.Pi/2
			star(p, 8*math.Cos(a), 8*math.Sin(a)+1, 6, icYellow)
		}
	case view.IconRoot:
		p.box(-12, 2, 24, 8, icWood)
		p.ring(-6, -6, 6, 3, icSteel)
		p.ring(6, -6, 6, 3, icSteel)
	case view.IconSilence:
		p.poly(icPaper, -12, -10, 12, -10, 12, 6, -2, 6, -8, 12, -7, 6, -12, 6)
		p.line(-12, 12, 12, -13, 4, icRed)
	case view.IconTaunt:
		for _, a := range [4]float64{0.4, 2, 3.6, 5.2} {
			p.line(4*math.Cos(a), 4*math.Sin(a), 12*math.Cos(a+0.3), 12*math.Sin(a+0.3), 4.5, icRed)
		}
	case view.IconSeize:
		p.box(-13, -6, 26, 12, icYellow)
		for i := range 4 {
			x0 := -12 + 7*float64(i)
			p.poly(icInk, x0, 6, x0+3, 6, x0+7, -6, x0+4, -6)
		}
	case view.IconSlow:
		p.disc(-2, 0, 10, icTea)
		p.ring(-2, 0, 5, 3, icWood)
		p.box(-12, 8, 26, 4, icSky)
	case view.IconShield:
		p.wedge(0, 0, 12, -math.Pi/3, 0, icGold)
	case view.IconMark:
		p.ring(0, 0, 10, 3, icRed)
		p.disc(0, 0, 3.5, icRed)
		p.line(-14, 0, -8, 0, 2.5, icRed)
		p.line(8, 0, 14, 0, 2.5, icRed)
	case view.IconFlag:
		p.box(-14, -14, 28, 28, icRed)
		fs := h.facesAt(max(1, int(k)))
		h.text(dst, "查", p.cx, p.cy-ui.LineHeight(fs.small)/2, iconPx*k, ui.Style{Face: fs.small, Color: ui.ColText, Align: ui.AlignCenter})
	case view.IconBurnout: // an empty battery
		p.box(-13, -7, 24, 14, icSteel)
		p.box(-11, -5, 20, 10, color.RGBA{0x0c, 0x0c, 0x14, 0xff})
		p.box(11, -3, 3, 6, icSteel)
		p.box(-10, -4, 4, 8, icRed)
	case view.IconFreeCast: // the cleared calendar page
		p.box(-11, -12, 22, 24, icPaper)
		p.box(-11, -12, 22, 6, icRed)
		p.line(-6, 3, -2, 8, 3.5, icGreen)
		p.line(-2, 8, 7, -3, 3.5, icGreen)
	case view.IconImmune:
		p.box(-10, -4, 16, 15, icPaper)
		p.ring(8, 3, 4, 3, icPaper)
		p.box(-8, -2, 12, 3, icTea)
		p.line(-5, -8, -3, -13, 2, icSteel)
		p.line(1, -8, 3, -13, 2, icSteel)
	}
}

// star is a four-point star of radius r.
func star(p pen, x, y, r float64, c color.Color) {
	q := r * 0.35
	p.poly(c, x, y-r, x+q, y-q, x+r, y, x+q, y+q, x, y+r, x-q, y+q, x-r, y, x-q, y-q)
}

// headIcons draws unit u's status icons in a row centred on cx with their
// bottom at y, k px per 1x px.
func (h *HUD) headIcons(dst *ebiten.Image, u *view.Unit, cx, y, k float64) {
	h.icons = u.Icons(h.icons[:0])
	n := float64(len(h.icons))
	if n == 0 {
		return
	}
	w := n*iconPx*k + (n-1)*iconGap*k
	x := math.Round(cx - w/2)
	for _, ic := range h.icons {
		h.statusIcon(dst, ic, x, y-iconPx*k, k)
		x += (iconPx + iconGap) * k
	}
}
