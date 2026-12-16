package hud

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// The ability icons of the eight ranged 社畜 (M4), drawn like the melee
// ones (icons.go): each the thing its effect shows in the fight, so the
// slot, the kit card and the effect on the street look alike.

// More icon colours.
var (
	icGrey    = color.RGBA{0x9a, 0xa0, 0xaa, 0xff}
	icCream   = color.RGBA{0xf6, 0xee, 0xd2, 0xff}
	icRule    = color.RGBA{0x6c, 0x9c, 0xd8, 0xff}
	icLedger  = color.RGBA{0x2e, 0x7a, 0x52, 0xff}
	icAmber   = color.RGBA{0xff, 0xb8, 0x40, 0xff}
	icMagenta = color.RGBA{0xff, 0x3c, 0xc8, 0xff}
	icOrange  = color.RGBA{0xff, 0x8c, 0x28, 0xff}
	icHot     = color.RGBA{0xe0, 0x40, 0xe0, 0xff} // the effect's magenta heat, off the red team's hue
	icNote    = color.RGBA{0xff, 0xe4, 0x4c, 0xff}
	icLaw     = color.RGBA{0xd8, 0xc0, 0x90, 0xff} // parchment, as the summons circle
	icShare   = color.RGBA{0xff, 0x7a, 0xd8, 0xff} // 行銷's pink, as the chain
	icCoffee  = color.RGBA{0x6a, 0x3c, 0x1c, 0xff}
	icBox     = color.RGBA{0xb0, 0x84, 0x52, 0xff}
	icSuit    = color.RGBA{0x2a, 0x2e, 0x3a, 0xff}
	icSkin    = color.RGBA{0xf0, 0xc8, 0xa0, 0xff}
	icDeadl   = color.RGBA{0xff, 0x7a, 0x2a, 0xff}
)

func init() {
	for k, f := range rangedIcons {
		iconArt[k] = f
	}
}

// rangedIcons is the drawn icons of the ranged 社畜, by 社畜 and slot.
var rangedIcons = map[[2]int]func(p pen){
	{int(kit.CharEngineer), 0}: func(p pen) { // 緊急上線: a prompt and lines of green code
		p.line(-13, -9, -6, -4, 3, icGreen)
		p.line(-6, -4, -13, 1, 3, icGreen)
		p.box(-3, -1, 10, 3, icGreen)
		for i, w := range [3]float64{22, 14, 18} {
			p.box(-13, 5+4*float64(i)-2, w, 2.5, icGreen)
		}
		p.box(0, -11, 13, 2.5, icGreen)
	},
	{int(kit.CharEngineer), 1}: func(p pen) { // 已讀不回: the grey bubble, read
		p.box(-14, -12, 28, 18, icGrey)
		p.poly(icGrey, -9, 6, -2, 6, -12, 13)
		p.line(-8, -3, -4, 1, 2.5, icInk)
		p.line(-4, 1, 2, -7, 2.5, icInk)
		p.line(1, -3, 5, 1, 2.5, icInk)
		p.line(5, 1, 11, -7, 2.5, icInk)
	},
	{int(kit.CharEngineer), 2}: func(p pen) { // 通宵加班: the monitor lit at night, the moon up
		p.box(-13, -8, 24, 16, icDark)
		p.box(-11, -6, 20, 12, icSky)
		p.box(-9, -3, 10, 2, icGreen)
		p.box(-9, 1, 14, 2, icGreen)
		p.box(-3, 8, 4, 3, icSteel)
		p.box(-8, 11, 14, 2, icSteel)
		crescent(p, 10, -11, 5, icYellow)
	},
	{int(kit.CharAccount), 0}: func(p pen) { // 退件: the red stamp and the push away
		p.box(-3, -14, 6, 7, icWood)
		p.box(-9, -7, 18, 4, icWood)
		p.box(-11, -3, 22, 7, icRed)
		p.line(-12, 10, 10, 10, 3, icRed)
		p.poly(icRed, -14, 10, -8, 5, -8, 15)
	},
	{int(kit.CharAccount), 1}: func(p pen) { // 對帳中勿擾: the ledger mat
		p.box(-12, -13, 24, 26, icCream)
		p.box(-12, -13, 24, 5, icLedger)
		for i := range 4 {
			p.box(-10, -5+4.5*float64(i), 20, 1.5, icRule)
		}
		p.box(-6, -8, 1.5, 21, icRed)
	},
	{int(kit.CharAccount), 2}: func(p pen) { // 查帳: the audit reticle on a receipt
		p.box(-8, -12, 16, 24, icPaper)
		for i := range 4 {
			p.box(-5, -8+5*float64(i), 10, 1.5, icSteel)
		}
		p.ring(0, 0, 11, 2.5, icAmber)
		for _, a := range [4]float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
			p.line(8*math.Cos(a), 8*math.Sin(a), 15*math.Cos(a), 15*math.Sin(a), 2.5, icAmber)
		}
	},
	{int(kit.CharDesigner), 0}: func(p pen) { // 可以再跳一點嗎: a splash of paint
		p.disc(0, 0, 8, icMagenta)
		p.disc(-5, -4, 5, icMagenta)
		p.disc(5, 4, 5, icMagenta)
		p.disc(-11, 7, 3, icCyan)
		p.disc(11, -9, 3.5, icYellow)
		p.disc(10, 10, 2.5, icGreen)
		p.disc(-10, -11, 2.5, icYellow)
	},
	{int(kit.CharDesigner), 1}: func(p pen) { // 改稿第 27 版: crop marks round a spot getting hot
		p.disc(0, 0, 11, icYellow)
		p.disc(0, 0, 7.5, icOrange)
		p.disc(0, 0, 4, icHot)
		for _, q := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			x, y := q[0]*13, q[1]*13
			p.line(x, y, x-q[0]*6, y, 2, ui0)
			p.line(x, y, x, y-q[1]*6, 2, ui0)
		}
	},
	{int(kit.CharDesigner), 2}: func(p pen) { // Logo 再大一點: the star in its ring, growing
		p.ring(0, 0, 12.5, 3, icMagenta)
		var xy []float64
		for i := range 10 {
			r := 9.5
			if i%2 == 1 {
				r = 4
			}
			a := -math.Pi/2 + float64(i)*math.Pi/5
			xy = append(xy, r*math.Cos(a), r*math.Sin(a))
		}
		p.poly(icGold, xy...)
	},
	{int(kit.CharHR), 0}: func(p pen) { // 員工關懷: the green plus
		p.box(-12, -4, 24, 8, icGreen)
		p.box(-4, -12, 8, 24, icGreen)
	},
	{int(kit.CharHR), 1}: func(p pen) { // 來我辦公室一下: the office door
		p.box(-9, -14, 18, 27, icWood)
		p.box(-6, -11, 12, 6, icPaper)
		p.box(-6, -2, 12, 12, color.RGBA{0x6c, 0x46, 0x26, 0xff})
		p.disc(5, 2, 1.8, icGold)
	},
	{int(kit.CharHR), 2}: func(p pen) { // 尾牙紅包: a red envelope
		p.box(-9, -13, 18, 26, icRed)
		p.poly(color.RGBA{0xb8, 0x20, 0x24, 0xff}, -9, -13, 9, -13, 0, -5)
		p.disc(0, 3, 5, icGold)
		p.box(-2, 1, 4, 4, icRed)
	},
	{int(kit.CharPM), 0}: func(p pen) { // 改需求: a sticky note slapped on, the plan changed
		p.poly(icNote, -12, -12, 12, -12, 12, 7, 6, 13, -12, 13)
		p.poly(color.RGBA{0xd8, 0xbc, 0x30, 0xff}, 12, 7, 6, 7, 6, 13)
		p.line(-7, -5, 7, -5, 2, icInk)
		p.line(-7, 0, 3, 0, 2, icInk)
		p.line(-8, 6, 8, -9, 2.5, icRed)
	},
	{int(kit.CharPM), 1}: func(p pen) { // 站立會議: the kanban board on its legs
		p.box(-13, -11, 26, 17, icPaper)
		p.box(-4.5, -9, 1.2, 13, icGrey)
		p.box(3.5, -9, 1.2, 13, icGrey)
		p.box(-11, -8, 5, 5, icNote)
		p.box(-2, -3, 5, 5, icPink)
		p.box(6, -8, 5, 5, icGreen)
		p.line(-9, 6, -11, 14, 2, icSteel)
		p.line(9, 6, 11, 14, 2, icSteel)
	},
	{int(kit.CharPM), 2}: func(p pen) { // 死線提前: the clock with its hands pushed on
		p.disc(-3, 0, 11, icDeadl)
		p.disc(-3, 0, 8.5, icPaper)
		p.line(-3, 0, -3, -6, 2, icInk)
		p.line(-3, 0, 2, 3, 2, icInk)
		p.poly(icDeadl, 7, -7, 14, 0, 7, 7)
		p.poly(icDeadl, 11, -7, 18, 0, 11, 7)
	},
	{int(kit.CharLegal), 0}: func(p pen) { // 法院傳票: the gavel over its circle
		p.ring(0, 6, 10, 2, icLaw)
		p.box(-10, -12, 14, 7, icWood)
		p.box(-6, -12, 2, 7, icGold)
		p.line(2, -6, 11, 3, 3, color.RGBA{0xc8, 0x92, 0x5a, 0xff})
	},
	{int(kit.CharLegal), 1}: func(p pen) { // 假扣押: seizure tape across
		p.poly(icYellow, -14, 2, 2, -14, 10, -14, -14, 10)
		p.poly(icYellow, -10, 14, 14, -10, 14, -2, -2, 14)
		for i := range 3 {
			o := float64(i) * 5
			p.poly(icInk, -12+o, 2-o, -10+o, -o, -6+o, -o-4, -8+o, -o-2)
		}
	},
	{int(kit.CharLegal), 2}: func(p pen) { // 競業禁止: the contract under the no sign
		p.box(-10, -13, 20, 26, icCream)
		for i := range 4 {
			p.box(-7, -9+4*float64(i), 14, 1.5, icSteel)
		}
		p.disc(6, 9, 3, icRed)
		p.ring(0, 0, 11, 2.5, icRed)
		p.line(-8, 8, 8, -8, 2.5, icRed)
	},
	{int(kit.CharMarketing), 0}: func(p pen) { // 觸及率: a post with its like
		p.box(-10, -13, 20, 26, icPaper)
		p.box(-10, -13, 20, 5, icPink)
		p.box(-7, -6, 14, 9, icSky)
		heart(p, 4, 8, 3.5, icPink)
	},
	{int(kit.CharMarketing), 1}: func(p pen) { // 限時動態: the story ring and its pin
		for i := range 12 {
			a0, a1 := float64(i)*math.Pi/6, float64(i+1)*math.Pi/6
			c := mix(icMagenta, icYellow, float32(i)/11)
			p.line(11*math.Cos(a0), 11*math.Sin(a0)+2, 11*math.Cos(a1), 11*math.Sin(a1)+2, 3, c)
		}
		p.disc(0, -6, 5, icPink)
		p.poly(icPink, -4, -4, 4, -4, 0, 4)
		p.disc(0, -6, 1.8, icPaper)
	},
	{int(kit.CharMarketing), 2}: func(p pen) { // 爆紅: the share icon
		p.line(-8, 0, 8, -9, 2.5, icShare)
		p.line(-8, 0, 8, 9, 2.5, icShare)
		p.disc(-8, 0, 5, icShare)
		p.disc(8, -9, 5, icShare)
		p.disc(8, 9, 5, icShare)
	},
	{int(kit.CharSecretary), 0}: func(p pen) { // 老闆的咖啡: a cup on its saucer, steaming
		p.box(-13, 9, 24, 3, icPaper)
		p.poly(icPaper, -10, -3, 8, -3, 6, 9, -8, 9)
		p.box(-9, -4, 16, 3, icCoffee)
		p.ring(10, 2, 3.5, 2.5, icPaper)
		p.line(-4, -7, -2, -13, 1.8, icSteel)
		p.line(2, -7, 4, -13, 1.8, icSteel)
	},
	{int(kit.CharSecretary), 1}: func(p pen) { // 幫您排開行程: the calendar page, cleared
		p.box(-11, -12, 22, 25, icPaper)
		p.box(-11, -12, 22, 6, icRed)
		p.box(-6, -14, 2, 4, icInk)
		p.box(4, -14, 2, 4, icInk)
		p.line(-6, 4, -2, 8, 3, icGreen)
		p.line(-2, 8, 7, -2, 3, icGreen)
	},
	{int(kit.CharSecretary), 2}: func(p pen) { // 董事長立牌: the cardboard chairman
		p.box(-9, -14, 18, 26, icBox)
		p.disc(0, -7, 4, icSkin)
		p.poly(icSuit, -7, 10, -6, -2, 6, -2, 7, 10)
		p.poly(icPaper, -2, -2, 2, -2, 0, 3)
		p.box(-0.8, -1, 1.6, 7, icRed)
		p.box(-11, 12, 22, 2, icWood)
	},
}

// ui0 is the white of crop marks (a light that reads on the slot's dark).
var ui0 = color.RGBA{0xf4, 0xf4, 0xf4, 0xff}

// crescent is a new moon's crescent round (x, y), r across, lit on the
// left, drawn as one polygon so it shows on any background.
func crescent(p pen, x, y, r float64, c color.Color) {
	var xy []float64
	for i := 0; i <= 8; i++ { // the outer edge, from the top round the left to the bottom
		a := math.Pi/2 + math.Pi*float64(i)/8
		xy = append(xy, x+r*math.Cos(a), y-r*math.Sin(a))
	}
	for i := 8; i >= 0; i-- { // back up the inner edge
		a := math.Pi/2 + math.Pi*float64(i)/8
		xy = append(xy, x+0.35*r+0.55*r*math.Cos(a), y-r*math.Sin(a))
	}
	p.poly(c, xy...)
}

// heart is a small heart centred on (x, y), r its lobes' radius.
func heart(p pen, x, y, r float64, c color.Color) {
	p.disc(x-r*0.7, y-r*0.3, r*0.75, c)
	p.disc(x+r*0.7, y-r*0.3, r*0.75, c)
	p.poly(c, x-r*1.4, y, x+r*1.4, y, x, y+r*1.5)
}

// attackArt is the ranged 社畜's normal attacks as design.md has them,
// drawn for the attack slot and the kit card (人資's memo is the paper
// plane every other ranged attack had before M4).
var attackArt = map[kit.CharID]func(p pen){
	kit.CharEngineer: func(p pen) { // 丟 Bug: the green pixel bug
		for _, y := range [3]float64{-6, 0, 6} {
			p.box(-13, y-1, 26, 2, color.RGBA{0x2a, 0x80, 0x3a, 0xff})
		}
		p.box(-8, -9, 16, 18, icGreen)
		p.box(-5, -14, 10, 6, color.RGBA{0x36, 0xa8, 0x4a, 0xff})
		p.box(-4, -13, 2.5, 2.5, icPaper)
		p.box(1.5, -13, 2.5, 2.5, icPaper)
	},
	kit.CharAccount: func(p pen) { // 甩發票: a receipt
		p.poly(icPaper, -9, -13, 9, -13, 9, 10, 6, 13, 3, 10, 0, 13, -3, 10, -6, 13, -9, 10)
		for i := range 4 {
			p.box(-6, -9+4.5*float64(i), 12-4*float64(i%2), 1.8, icSteel)
		}
	},
	kit.CharDesigner: func(p pen) { // 潑色塊: a blob of paint
		p.disc(-2, 1, 9, icMagenta)
		p.disc(7, -6, 4, icMagenta)
		p.disc(9, 8, 3, icCyan)
		p.disc(-11, -8, 2.5, icYellow)
	},
	kit.CharPM: func(p pen) { // 貼便利貼: a sticky note
		p.box(-11, -11, 22, 22, icNote)
		p.box(-11, -11, 22, 5, color.RGBA{0xd8, 0xbc, 0x30, 0xff})
		p.box(-7, -1, 14, 1.8, icInk)
		p.box(-7, 4, 9, 1.8, icInk)
	},
	kit.CharLegal: func(p pen) { // 存證信函: an envelope with a red seal
		p.box(-13, -8, 26, 17, icPaper)
		p.poly(icSteel, -13, -8, 13, -8, 0, 2)
		p.disc(0, 2, 4, icRed)
	},
	kit.CharMarketing: func(p pen) { // 按讚: a pink heart
		heart(p, 0, -1, 8, icPink)
	},
	kit.CharSecretary: func(p pen) { // 遞文件: a manila folder
		p.box(-13, -10, 10, 4, color.RGBA{0xc8, 0x9c, 0x54, 0xff})
		p.box(-13, -7, 26, 18, color.RGBA{0xe0, 0xb8, 0x6c, 0xff})
		p.box(-10, -9, 22, 3, icPaper)
	},
}

// attackIcon draws 社畜 c's normal attack round (cx, cy) at s px per
// design px and reports whether it has one of its own.
func attackIcon(dst *ebiten.Image, c kit.CharID, cx, cy, s float64) bool {
	f := attackArt[c]
	if f == nil {
		return false
	}
	f(pen{dst, cx, cy, s})
	return true
}
