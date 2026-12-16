package hud

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The area plate at the top left of the world view (map.md section 10):
// a lane gets a green road sign like the ones on its posts, both 總部 and
// the way to each over the 段 (on a street running north-south the ways
// are down to blue's and up to red's); an alley, a clearing or a base
// plaza a white-on-dark-grey street plate, a camp's clearing with who
// lives there; 宵夜街 and its plazas a yellow lantern. The alert line is
// in the middle, so the two never meet.

// The plate's place and looks (1x px).
const (
	plateX, plateY = 4, worldY0 + 4
	platePad       = 6
	plateArrowW    = 9 // a way's arrow and the gap after it
)

var (
	colSign      = color.RGBA{0x1c, 0x6c, 0x3a, 0xff} // a Taiwanese road sign's green
	colSignEdge  = color.RGBA{0xe8, 0xf0, 0xe8, 0xff}
	colAlleyBg   = color.RGBA{0x3a, 0x3e, 0x48, 0xff}
	colLantern   = color.RGBA{0xf4, 0xc8, 0x3c, 0xff}
	colLanternIn = color.RGBA{0x3c, 0x1c, 0x10, 0xff}
)

// plate draws the frame's area plate, if any.
func (h *HUD) plate(l *ebiten.Image, p *view.Plate) {
	if p == nil || p.Alpha <= 0 || p.Name == "" {
		return
	}
	face, big := ui.Font(), ui.Title()
	lh := ui.LineHeight(face)
	switch p.Kind {
	case view.PlateLane:
		h.laneSign(l, p)
	case view.PlateMarket:
		w := ui.Width(big, p.Name) + 2*platePad + 8
		hh := ui.LineHeight(big) + 8
		a := p.Alpha
		rect(l, plateX, plateY, w, hh, fadeRGBA(colLantern, a))
		rect(l, plateX+2, plateY+2, w-4, hh-4, fadeRGBA(colLanternIn, a))
		for _, x := range [2]float64{plateX + 4, plateX + w - 6} { // the lantern's tassels
			rect(l, x, plateY+hh, 2, 5, fadeRGBA(colLantern, a))
		}
		h.text(l, p.Name, plateX+w/2, plateY+3, w-2*platePad, ui.Style{Face: big, Color: fadeRGBA(colLantern, a), Align: ui.AlignCenter})
	default:
		w := max(ui.Width(big, p.Name), ui.Width(face, p.Sub)) + 2*platePad
		hh := ui.LineHeight(big) + 6
		if p.Sub != "" {
			hh += lh
		}
		rect(l, plateX, plateY, w, hh, fadeRGBA(colSignEdge, p.Alpha))
		rect(l, plateX+1, plateY+1, w-2, hh-2, fadeRGBA(colAlleyBg, p.Alpha))
		h.text(l, p.Name, plateX+platePad, plateY+3, w-2*platePad, ui.Style{Face: big, Color: fadeRGBA(colSignEdge, p.Alpha)})
		if p.Sub != "" {
			h.text(l, p.Sub, plateX+platePad, plateY+3+ui.LineHeight(big), w-2*platePad, ui.Style{Face: face, Color: fadeRGBA(colCamp, p.Alpha)})
		}
	}
}

// laneSign is the green road sign of a lane 段: the two ways over its name.
func (h *HUD) laneSign(l *ebiten.Image, p *view.Plate) {
	f, b := ui.Font(), ui.Title()
	lh := ui.LineHeight(f)
	blueW, redW := ui.Width(f, view.StrPlateBlueHQ), ui.Width(f, view.StrPlateRedHQ)
	top := plateArrowW + blueW + 12 + redW + plateArrowW
	w := max(top, ui.Width(b, p.Name)) + 2*platePad
	hh := lh + ui.LineHeight(b) + 8
	a := p.Alpha
	rect(l, plateX, plateY, w, hh, fadeRGBA(colSignEdge, a))
	rect(l, plateX+1, plateY+1, w-2, hh-2, fadeRGBA(colSign, a))
	x, y := float64(plateX+platePad), float64(plateY+3)
	white := fadeRGBA(colSignEdge, a)
	wayArrow(l, x+3, y+lh/2, p.Up, false, white)
	h.text(l, view.StrPlateBlueHQ, x+plateArrowW, y, blueW, ui.Style{Face: f, Color: white})
	sep := x + plateArrowW + blueW + 6
	rect(l, sep, y+2, 1, lh-4, white)
	h.text(l, view.StrPlateRedHQ, sep+6, y, redW, ui.Style{Face: f, Color: white})
	wayArrow(l, sep+6+redW+plateArrowW-4, y+lh/2, p.Up, true, white)
	rect(l, plateX+3, y+lh+1, w-6, 1, white)
	h.text(l, p.Name, plateX+w/2, y+lh+2, w-2*platePad, ui.Style{Face: b, Color: white, Align: ui.AlignCenter})
}

// wayArrow is a road sign's small arrow centred on (x, y): toward red's
// 總部 (right, or up on a north-south street) when red, else toward
// blue's (left, or down).
func wayArrow(l *ebiten.Image, x, y float64, up, red bool, c color.Color) {
	dx, dy := -1.0, 0.0
	switch {
	case up && red:
		dx, dy = 0, -1
	case up:
		dx, dy = 0, 1
	case red:
		dx = 1
	}
	px, py := -dy, dx
	var p vector.Path
	p.MoveTo(float32(x+dx*4), float32(y+dy*4))
	p.LineTo(float32(x-dx*3+px*4), float32(y-dy*3+py*4))
	p.LineTo(float32(x-dx*3-px*4), float32(y-dy*3-py*4))
	p.Close()
	fillPath(l, &p, c)
}

// fadeRGBA is c premultiplied to alpha a (0..1).
func fadeRGBA(c color.RGBA, a float32) color.RGBA { return fade(c, a) }
