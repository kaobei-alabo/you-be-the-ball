package hud

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The ability icons of the slots and the kit card: each a small drawing of
// what the ability is (a pie, a frying pan, a wet-floor sign), in a 32 x 32
// design box, drawn with vectors at any scale. Abilities still to come
// (M4) show the first character of their name on their role's colour.

// pen draws in a design box centred on (cx, cy), s screen px per design px.
type pen struct {
	dst    *ebiten.Image
	cx, cy float64
	s      float64
}

func (p pen) at(x, y float64) (float32, float32) {
	return float32(p.cx + x*p.s), float32(p.cy + y*p.s)
}

// disc is a filled circle.
func (p pen) disc(x, y, r float64, c color.Color) {
	px, py := p.at(x, y)
	vector.FillCircle(p.dst, px, py, float32(r*p.s), c, true)
}

// ring is a circle's outline w design px thick.
func (p pen) ring(x, y, r, w float64, c color.Color) {
	px, py := p.at(x, y)
	vector.StrokeCircle(p.dst, px, py, float32(r*p.s), float32(w*p.s), c, true)
}

// box is a filled rectangle.
func (p pen) box(x, y, w, h float64, c color.Color) {
	px, py := p.at(x, y)
	vector.FillRect(p.dst, px, py, float32(w*p.s), float32(h*p.s), c, true)
}

// line is a stroke w design px thick.
func (p pen) line(x0, y0, x1, y1, w float64, c color.Color) {
	ax, ay := p.at(x0, y0)
	bx, by := p.at(x1, y1)
	vector.StrokeLine(p.dst, ax, ay, bx, by, float32(w*p.s), c, true)
}

// poly is a filled polygon through the design points xy (x, y pairs).
func (p pen) poly(c color.Color, xy ...float64) {
	var path vector.Path
	for i := 0; i+1 < len(xy); i += 2 {
		x, y := p.at(xy[i], xy[i+1])
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	fillPath(p.dst, &path, c)
}

// wedge is a filled circle with the slice from a0 to a1 (radians,
// clockwise from east on the screen) left out.
func (p pen) wedge(x, y, r, a0, a1 float64, c color.Color) {
	var path vector.Path
	cx, cy := p.at(x, y)
	path.MoveTo(cx, cy)
	path.Arc(cx, cy, float32(r*p.s), float32(a1), float32(a0+2*math.Pi), vector.Clockwise)
	path.Close()
	fillPath(p.dst, &path, c)
}

// Icon colours.
var (
	icGold   = color.RGBA{0xff, 0xc8, 0x3c, 0xff}
	icCrust  = color.RGBA{0xc8, 0x82, 0x2e, 0xff}
	icSteel  = color.RGBA{0xa8, 0xae, 0xba, 0xff}
	icDark   = color.RGBA{0x30, 0x32, 0x3a, 0xff}
	icWood   = color.RGBA{0x9a, 0x64, 0x36, 0xff}
	icRed    = color.RGBA{0xe8, 0x34, 0x34, 0xff}
	icPink   = color.RGBA{0xff, 0x6e, 0xa8, 0xff}
	icCyan   = color.RGBA{0x5e, 0xe6, 0xf0, 0xff}
	icPaper  = color.RGBA{0xf4, 0xf2, 0xea, 0xff}
	icBlue   = color.RGBA{0x4a, 0x7c, 0xe0, 0xff}
	icWater  = color.RGBA{0x6c, 0xc4, 0xff, 0xff}
	icBeer   = color.RGBA{0xf0, 0xa8, 0x2a, 0xff}
	icGreen  = color.RGBA{0x52, 0xd8, 0x6a, 0xff}
	icYellow = color.RGBA{0xff, 0xd8, 0x20, 0xff}
	icInk    = color.RGBA{0x18, 0x18, 0x1c, 0xff}
	icMint   = color.RGBA{0x7a, 0xec, 0xc8, 0xff}
	icTea    = color.RGBA{0xc8, 0x96, 0x64, 0xff}
	icSky    = color.RGBA{0xb4, 0xd8, 0xff, 0xff}
)

// abilityIcon draws 社畜 c's ability slot in a design box round (cx, cy)
// at s px per design px.
func (h *HUD) abilityIcon(dst *ebiten.Image, c kit.CharID, slot int, cx, cy, s float64) {
	p := pen{dst, cx, cy, s}
	if f := iconArt[[2]int{int(c), slot}]; f != nil {
		f(p)
		return
	}
	h.standInIcon(p, c, slot)
}

// standInIcon is an ability still to come: its name's first character on
// a tile in its 社畜's role colour.
func (h *HUD) standInIcon(p pen, c kit.CharID, slot int) {
	ch := kit.Get(min(c, kit.NChars-1))
	p.box(-13, -13, 26, 26, colRole[ch.Role])
	first := string([]rune(ch.Ab[slot].Name)[:1])
	k := max(1, int(math.Round(p.s)))
	face := h.facesAt(k).name
	h.text(p.dst, first, p.cx, p.cy-ui.LineHeight(face)/2, 26*p.s, ui.Style{Face: face, Color: ui.ColText, Align: ui.AlignCenter})
}

// iconArt is the drawn icons, by 社畜 and slot.
var iconArt = map[[2]int]func(p pen){
	{int(kit.CharManager), 0}: func(p pen) { // 畫大餅: the pie with a slice gone
		p.wedge(0, 1, 13, -math.Pi/3, 0, icCrust)
		p.wedge(0, 1, 10.5, -math.Pi/3, 0, icGold)
		for _, d := range [3][2]float64{{-5, -2}, {1, 6}, {-3, 6}} {
			p.box(d[0], d[1], 2.5, 1.5, icPaper)
		}
	},
	{int(kit.CharManager), 1}: func(p pen) { // 甩鍋: a pan flung
		p.line(4, -2, 13, -11, 3.5, icWood)
		p.disc(-3, 4, 10, icSteel)
		p.disc(-3, 4, 7, icDark)
		p.line(-14, -8, -9, -12, 1.5, ui.ColText)
		p.line(-15, -3, -11, -5, 1.5, ui.ColText)
	},
	{int(kit.CharManager), 2}: func(p pen) { // 臨時開會: everyone pulled to the table
		p.box(-6, -4, 12, 8, icWood)
		for _, a := range [4]float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
			x, y := 13*math.Cos(a), 13*math.Sin(a)
			ix, iy := 8*math.Cos(a), 8*math.Sin(a)
			px, py := -math.Sin(a)*4, math.Cos(a)*4
			p.poly(icGold, ix, iy, x+px, y+py, x-px, y-py)
		}
	},
	{int(kit.CharService), 0}: func(p pen) { // 很高興為您服務: the headset
		p.ring(0, 0, 10, 3, icPink)
		p.box(-13, -2, 6, 10, icPink)
		p.box(7, -2, 6, 10, icPink)
		p.line(10, 8, 2, 13, 2, ui.ColText)
		p.disc(1, 13, 2.5, ui.ColText)
	},
	{int(kit.CharService), 1}: func(p pen) { // 幫您轉接: two arrows swapping
		p.line(-11, -5, 9, -5, 3, icCyan)
		p.poly(icCyan, 13, -5, 7, -10, 7, 0)
		p.line(11, 6, -9, 6, 3, icCyan)
		p.poly(icCyan, -13, 6, -7, 1, -7, 11)
	},
	{int(kit.CharService), 2}: func(p pen) { // 本通電話將會錄音: the recording circle and its dot
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			p.line(12*math.Cos(a), 12*math.Sin(a), 12*math.Cos(a+0.5), 12*math.Sin(a+0.5), 2.5, ui.ColText)
		}
		p.disc(0, 0, 6, icRed)
	},
	{int(kit.CharSales), 0}: func(p pen) { // 陌生開發: a business card dashing in
		for i := range 3 {
			y := -6 + 6*float64(i)
			p.line(-14, y, -6, y, 2, icGold)
		}
		p.box(-4, -8, 17, 12, icPaper)
		p.box(-4, -8, 17, 3, icBlue)
		p.box(-1, -2, 8, 1.5, icDark)
		p.box(-1, 1, 11, 1.5, icDark)
	},
	{int(kit.CharSales), 1}: func(p pen) { // 應酬: two mugs clinking
		for _, m := range [2]struct{ x, tilt float64 }{{-8, -2}, {8, 2}} {
			p.poly(icBeer, m.x-5+m.tilt, -6, m.x+5+m.tilt, -6, m.x+5, 10, m.x-5, 10)
			p.disc(m.x+m.tilt, -7, 5.5, icPaper)
		}
		p.line(-1, -13, 1, -9, 1.5, ui.ColText)
	},
	{int(kit.CharSales), 2}: func(p pen) { // 年底衝業績: the chart going up
		for i, hh := range [3]float64{8, 14, 21} {
			p.box(-12+9*float64(i), 12-hh, 6, hh, icGold)
		}
		p.line(-13, 4, 9, -10, 3, icGreen)
		p.poly(icGreen, 13, -13, 4, -12, 11, -5)
	},
	{int(kit.CharGeneral), 0}: func(p pen) { // 送水來了: the water jug
		p.box(-8, -4, 16, 16, icWater)
		p.box(-4, -10, 8, 6, icWater)
		p.box(-5, -12, 10, 3, icBlue)
		p.box(-6, 0, 4, 8, icSky)
	},
	{int(kit.CharGeneral), 1}: func(p pen) { // 小心地滑: the wet-floor sign
		p.poly(icYellow, -7, -13, 7, -13, 11, 12, -11, 12)
		p.poly(icInk, 0, -9, 7, 4, -7, 4)
		p.poly(icYellow, 0, -5, 4, 2, -4, 2)
		p.box(-0.8, -3, 1.6, 3, icInk)
		p.box(-9, 7, 18, 2, icInk)
	},
	{int(kit.CharGeneral), 2}: func(p pen) { // 全棟停電: the bulb out and a bolt
		p.disc(-3, -3, 9, icDark)
		p.box(-7, 5, 8, 6, icSteel)
		p.poly(icYellow, 6, -13, 13, -13, 9, -3, 13, -3, 3, 12, 6, 0, 2, 0)
	},
	{int(kit.CharIntern), 0}: func(p pen) { // 跑腿: bubble tea on the run
		p.poly(icTea, -5, -6, 9, -6, 7, 12, -3, 12)
		p.box(-6, -8, 16, 3, icPaper)
		p.line(4, -8, 8, -15, 2, icRed)
		for i := range 3 {
			p.disc(-1+3*float64(i), 9, 1.5, icInk)
		}
		for i := range 3 {
			y := -3 + 5*float64(i)
			p.line(-15, y, -8, y, 2, icMint)
		}
	},
	{int(kit.CharIntern), 1}: func(p pen) { // 準時下班: the clock at six
		p.disc(0, 0, 13, icRed)
		p.disc(0, 0, 11, icPaper)
		p.line(0, 0, 0, -9, 2, icInk)
		p.line(0, 0, 0, 6, 2.5, icInk)
	},
	{int(kit.CharIntern), 2}: func(p pen) { // 轉正機會: the staff badge
		p.line(-6, -14, 0, -8, 1.5, icBlue)
		p.line(6, -14, 0, -8, 1.5, icBlue)
		p.box(-9, -8, 18, 21, icPaper)
		p.box(-9, -8, 18, 5, icGold)
		p.box(-5, -1, 10, 8, icSky)
	},
	{int(kit.CharAuditor), 0}: func(p pen) { // 列管: the red seal
		p.box(-4, -14, 8, 8, icWood)
		p.box(-11, -6, 22, 18, icRed)
		p.box(-8, -3, 16, 12, color.RGBA{0xff, 0x8c, 0x8c, 0xff})
		p.box(-6, -1, 12, 8, icRed)
	},
	{int(kit.CharAuditor), 1}: func(p pen) { // 突擊檢查: the magnifying glass
		p.line(4, 4, 13, 13, 4, icWood)
		p.disc(-3, -3, 10, icSteel)
		p.disc(-3, -3, 7, color.RGBA{0xb8, 0xe0, 0xf8, 0xff})
	},
	{int(kit.CharAuditor), 2}: func(p pen) { // 帳目不符: a receipt crossed out
		p.box(-9, -13, 18, 26, icPaper)
		for i := range 4 {
			p.box(-6, -9+5*float64(i), 12, 1.5, icSteel)
		}
		p.line(-11, -11, 11, 11, 3, icRed)
		p.line(11, -11, -11, 11, 3, icRed)
	},
}
