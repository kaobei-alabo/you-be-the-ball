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
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// bottomBar is map.md's ability bar: your portrait with its level, your
// name and job, the health bar with numbers and the experience bar; then
// the three ability slots (slots.go), the attack slot with its key cap and
// your status icons. Dead, the slots give way to the respawn countdown; at
// a meeting, to 「去開會」.
func (h *HUD) bottomBar(l *ebiten.Image, f *view.Frame) {
	ui.Fill(l, image.Rect(0, bottomY, ui.ScreenW, ui.ScreenH), colBar)
	ui.Fill(l, image.Rect(0, bottomY, ui.ScreenW, bottomY+1), colEdge)
	m := &f.HUD
	if !m.Picked {
		return
	}
	team := min(int(m.Team), 2)
	h.face(l, m.Char, portraitR, colGold, m.Dead || m.Away)
	h.levelTag(l, m.Level)
	x := float64(hpBarR.Min.X)
	job := charName(m.Char)
	jw := ui.Width(nil, job)
	h.text(l, job, x, 368, jw, ui.Style{Color: ui.ColText})
	h.text(l, m.Name, x+jw+8, 368, float64(hpBarR.Max.X)-x-jw-8, ui.Style{Color: colTeam[team]})
	shieldBar(l, x, float64(hpBarR.Min.Y), float64(hpBarR.Dx()), float64(hpBarR.Dy()), 1, m.HP, m.MaxHP, m.Shield, colHP, colFrame)
	hp := fmt.Sprintf(StrHPFmt, max(m.HP, 0), m.MaxHP)
	h.text(l, hp, float64(hpBarR.Min.X+hpBarR.Dx()/2), float64(hpBarR.Min.Y), float64(hpBarR.Dx()-4),
		ui.Style{Face: ui.FontSmall(), Align: ui.AlignCenter, Shadow: true})
	xp := float64(m.XPPct) / 100
	xpLine := fmt.Sprintf(StrXPFmt, m.XPPct)
	if int(m.Level) >= len(kit.XPCum) {
		xp, xpLine = 1, StrXPMax
	}
	bar(l, x, float64(xpBarR.Min.Y), float64(xpBarR.Dx()), float64(xpBarR.Dy()), 1, xp, colXP, colFrame)
	h.text(l, xpLine, x, 410, float64(xpBarR.Dx()), ui.Style{Color: ui.ColDim})
	switch {
	case m.Away:
		h.slotNotice(l, StrMeeting, "")
	case m.Dead:
		h.slotNotice(l, StrRespawn, fmt.Sprint(int(math.Ceil(float64(m.Respawn)))))
	default:
		h.abilitySlots(l, m)
		h.attackSlot(l, m)
		h.statusRow(l, m)
	}
}

// levelTag is the level number on the portrait's bottom-right corner.
func (h *HUD) levelTag(l *ebiten.Image, lvl uint8) {
	r := image.Rect(portraitR.Max.X-14, portraitR.Max.Y-12, portraitR.Max.X+2, portraitR.Max.Y+2)
	ui.Fill(l, r, colGold)
	ui.Fill(l, r.Inset(1), colFrame)
	h.text(l, levelText(lvl), float64(r.Min.X+r.Dx()/2), float64(r.Min.Y), float64(r.Dx()-2),
		ui.Style{Face: ui.FontSmall(), Color: colGold, Align: ui.AlignCenter})
}

// slotNotice fills the slots' place with a line and an optional big
// number: the respawn countdown, or 「去開會」.
func (h *HUD) slotNotice(l *ebiten.Image, line, big string) {
	r := image.Rect(slotsR.Min.X, slotsR.Min.Y, atkSlotR.Max.X, slotsR.Max.Y)
	ui.Panel(l, r)
	h.text(l, line, float64(r.Min.X+12), float64(r.Min.Y+17), 120, ui.Style{Color: ui.ColDim})
	if big != "" {
		h.text(l, big, float64(r.Max.X-16), float64(r.Min.Y+9), 80, ui.Style{Face: ui.Title(), Color: ui.ColText, Align: ui.AlignRight})
	}
}

// attackSlot is the normal attack: a fist for melee, what a ranged 社畜
// throws (a bug, a receipt, a heart …, else a paper plane), the wait to the next swing as a dark fan, lit while held, and
// the 空白鍵 key cap under it.
func (h *HUD) attackSlot(l *ebiten.Image, m *view.HUDModel) {
	r := atkSlotR
	edge := ui.ColBevelHi
	if m.AtkHeld {
		edge = colGold
	}
	ui.Fill(l, r, edge)
	ui.Fill(l, r.Inset(1), ui.ColPanel)
	cx, cy := float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+r.Dy()/2)-2
	switch {
	case kit.Get(m.Char).Melee:
		fist(l, cx, cy)
	case !attackIcon(l, m.Char, cx, cy, atkIconScale):
		plane(l, cx, cy)
	}
	if m.AtkWait > 0 {
		fan(l, cx, cy+2, float64(r.Dx()/2-1), float64(m.AtkWait))
	}
	h.keyCap(l, ui.KeyConfirm, r.Min.X+r.Dx()/2, r.Max.Y+2, m.AtkHeld)
}

// atkIconScale is the attack slot's icon at screen px per design px: the
// 32 px design box drawn about 24 px across, the fist's size.
const atkIconScale = 0.75

// fist is the melee attack's icon centred on (cx, cy): a clenched hand
// of blocks, the app's pixel look.
func fist(l *ebiten.Image, cx, cy float64) {
	x, y := cx-9, cy-8
	for i := range 4 { // fingers
		rect(l, x+float64(i)*4+2, y, 3, 6, colGold)
	}
	rect(l, x+2, y+5, 15, 9, colGold)   // palm
	rect(l, x-1, y+7, 4, 5, colGold)    // thumb
	rect(l, x+5, y+14, 9, 4, ui.ColDim) // cuff
	for i := range 3 {
		rect(l, x+float64(i)*4+5, y+1, 1, 4, colFrame)
	}
}

// plane is the ranged attack's icon: a paper plane flying up and right.
func plane(l *ebiten.Image, cx, cy float64) {
	var p vector.Path
	p.MoveTo(float32(cx+11), float32(cy-9))
	p.LineTo(float32(cx-11), float32(cy+1))
	p.LineTo(float32(cx-2), float32(cy+3))
	p.LineTo(float32(cx+1), float32(cy+10))
	p.Close()
	fillPath(l, &p, ui.ColText)
	var q vector.Path
	q.MoveTo(float32(cx+11), float32(cy-9))
	q.LineTo(float32(cx-2), float32(cy+3))
	q.LineTo(float32(cx+1), float32(cy+10))
	q.Close()
	fillPath(l, &q, ui.ColDim)
}

// fan darkens share of a circle of radius r round (cx, cy), clockwise
// from the top: the time still to wait.
func fan(l *ebiten.Image, cx, cy, r, share float64) {
	share = max(0, min(share, 1))
	var p vector.Path
	p.MoveTo(float32(cx), float32(cy))
	a0 := -math.Pi / 2
	p.Arc(float32(cx), float32(cy), float32(r), float32(a0), float32(a0+2*math.Pi*share), vector.Clockwise)
	p.Close()
	fillPath(l, &p, colShade)
}

// face is a 社畜's portrait in r with a frame in c: the baked portrait when
// there is one, else a name card (a tile in the role's colour with the
// job's first character). dim greys it (dead, away, taken).
func (h *HUD) face(l *ebiten.Image, c kit.CharID, r image.Rectangle, frame color.Color, dim bool) {
	ui.Fill(l, r.Inset(-1), frame)
	in := r
	if img := h.portraits[c]; img != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
		b := img.Bounds()
		op.GeoM.Scale(float64(in.Dx())/float64(b.Dx()), float64(in.Dy())/float64(b.Dy()))
		op.GeoM.Translate(float64(in.Min.X), float64(in.Min.Y))
		l.DrawImage(img, op)
	} else {
		h.nameCard(l, c, in)
	}
	if dim {
		ui.Fill(l, in, colShade)
	}
}

// nameCard is the stand-in portrait: a head and shoulders on the role's
// colour with the job's first character on the chest. A large one (a pick
// card, whose name is written under it) is drawn on the portraits' own
// backdrop and without the letter, so the portrait arriving a moment
// later reads as the same face sharpening, not a placeholder swapped out.
func (h *HUD) nameCard(l *ebiten.Image, c kit.CharID, r image.Rectangle) {
	ch := kit.Get(min(c, kit.NChars-1))
	big := r.Dx() >= 48
	ui.Fill(l, r, colRole[ch.Role])
	cx := float64(r.Min.X + r.Dx()/2)
	s := float64(r.Dx()) / 56
	vector.FillCircle(l, float32(cx), float32(float64(r.Min.Y)+17*s), float32(10*s), colHair, true)
	vector.FillCircle(l, float32(cx), float32(float64(r.Min.Y)+20*s), float32(9*s), colSkin, true)
	rect(l, float64(r.Min.X)+8*s, float64(r.Min.Y)+31*s, float64(r.Dx())-16*s, float64(r.Max.Y)-float64(r.Min.Y)-31*s, colSuit)
	if big {
		return
	}
	first := string([]rune(ch.Name)[:1])
	face := ui.Font()
	h.text(l, first, cx, float64(r.Max.Y)-ui.LineHeight(face)+2*s, float64(r.Dx()), ui.Style{Face: face, Color: ui.ColText, Align: ui.AlignCenter})
}

// The name card's colours: one per role, and the person.
var (
	colRole = [...]color.RGBA{
		kit.RoleTank:     {0x3c, 0x5a, 0x6e, 0xff},
		kit.RoleFighter:  {0x6e, 0x4a, 0x32, 0xff},
		kit.RoleAssassin: {0x4e, 0x36, 0x66, 0xff},
		kit.RoleMarksman: {0x34, 0x5e, 0x3e, 0xff},
		kit.RoleMage:     {0x2e, 0x42, 0x78, 0xff},
		kit.RoleSupport:  {0x6a, 0x5a, 0x2c, 0xff},
	}
	colSkin = color.RGBA{0xf0, 0xc8, 0xa0, 0xff}
	colHair = color.RGBA{0x2a, 0x22, 0x1e, 0xff}
	colSuit = color.RGBA{0x22, 0x24, 0x30, 0xff}
)

// teamOf is a team as an index into the team colours.
func teamOf(t world.Team) int { return min(int(t), 2) }
