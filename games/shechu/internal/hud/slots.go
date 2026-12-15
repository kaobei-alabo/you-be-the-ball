package hud

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The three ability slots of the bottom bar (map.md section 10): each the
// ability's icon in a box with its key cap J, K or L in the corner and Q,
// E or R smaller beside it, its name below the box; while it cools down the
// box dark with the seconds left in large digits and a gold line along its
// foot growing as it comes back; ability 3
// shaded with a padlock and 「3級開放」 below level 3; a refused press
// flashes the box red with 「沒有目標」; a slot coming ready flashes gold.

// slotKeys are the slots' keys: J K L, and Q E R for players on the arrows.
var slotKeys = [3][2]string{{"J", "Q"}, {"K", "E"}, {"L", "R"}}

// slotRect is slot k's icon box.
func slotRect(k int) image.Rectangle {
	x := slotsR.Min.X + k*(slotW+slotGap)
	return image.Rect(x, slotsR.Min.Y, x+slotW, slotsR.Min.Y+slotBoxH)
}

// abilitySlots draws the three slots of your 社畜.
func (h *HUD) abilitySlots(l *ebiten.Image, m *view.HUDModel) {
	for k := range m.Slots {
		h.abilitySlot(l, m.Char, k, &m.Slots[k])
	}
}

// abilitySlot draws slot k.
func (h *HUD) abilitySlot(l *ebiten.Image, c kit.CharID, k int, s *view.SlotModel) {
	r := slotRect(k)
	edge := color.Color(ui.ColBevelHi)
	switch {
	case s.NoTarget > 0:
		edge = mix(ui.ColBevelHi, colAlarm, s.NoTarget)
	case s.Fresh > 0:
		edge = mix(ui.ColBevelHi, colGold, s.Fresh)
	case s.Recast:
		edge = icPink
	case s.Free:
		edge = colHeal
	}
	ui.Fill(l, r, edge)
	frame := 1
	if s.Recast || s.Free {
		frame = 2 // a waiting return or free cast lights the whole box, readable at 1x
	}
	ui.Fill(l, r.Inset(frame), ui.ColPanel)
	cx, cy := float64(r.Min.X+r.Dx()/2+6), float64(r.Min.Y+r.Dy()/2)
	h.abilityIcon(l, c, k, cx, cy, 1)
	in := r.Inset(1)
	switch {
	case s.Locked:
		ui.Fill(l, in, colLock)
		padlock(l, cx-7, cy-14, 2, ui.ColDim)
		h.slotTag(l, r, fmt.Sprintf(StrLockedFmt, view.SlotLockLevel), ui.ColDim)
	case s.Recast: // the press is the return, whatever the cooldown says
		h.slotTag(l, r, StrRecast, icPink)
	case s.CD > 0:
		ui.Fill(l, in, colLock)
		share := 1.0
		if s.Full > 0 {
			share = min(float64(s.CD/s.Full), 1)
		}
		w := int(math.Round(float64(in.Dx()) * (1 - share)))
		ui.Fill(l, image.Rect(in.Min.X, in.Max.Y-2, in.Min.X+w, in.Max.Y), colGold) // how far it has come back
		face := ui.Title()
		if s.CD < 1 {
			face = ui.Font()
		}
		h.text(l, cdText(s.CD), cx, cy-ui.LineHeight(face)/2, float64(r.Dx()-20),
			ui.Style{Face: face, Color: ui.ColText, Align: ui.AlignCenter, Shadow: true})
	}
	switch {
	case s.NoTarget > 0 && !s.Locked:
		h.slotTag(l, r, StrNoTarget, fade(colAlarm, 0.4+0.6*s.NoTarget))
	case s.Free && !s.Locked && !s.Recast && s.CD <= 0:
		h.slotTag(l, r, StrFreeCast, colHeal)
	}
	h.slotKey(l, k, r)
	room, face, y := float64(r.Dx()+slotGap-2), ui.Font(), float64(r.Max.Y+1)
	name := slotName(s.Name, room)
	if ui.Width(face, name) > room {
		face, y = ui.FontSmall(), y+3 // a name with no short form: the 8 px font, a little lower
	}
	h.text(l, name, float64(r.Min.X+r.Dx()/2), y, room, ui.Style{Face: face, Color: ui.ColText, Align: ui.AlignCenter})
}

// slotTag is a word along the foot of slot box r, on a shade the width
// of the box (「沒有目標」, 「回到標記」, 「免冷卻」, 「3級開放」), in the
// 12 px font: the 8 px font was a few pixels of noise at 1x (the look
// review of M4). It is centred on the box, not on the icon, so four
// characters fit.
func (h *HUD) slotTag(l *ebiten.Image, r image.Rectangle, word string, c color.Color) {
	in := r.Inset(1)
	lh := ui.LineHeight(ui.Font())
	ui.Fill(l, image.Rect(in.Min.X, r.Max.Y-int(lh)-2, in.Max.X, in.Max.Y), colShade)
	h.text(l, word, float64(r.Min.X+r.Dx()/2), float64(r.Max.Y)-lh-1, float64(r.Dx()-4), ui.Style{Color: c, Align: ui.AlignCenter})
}

// slotName is the name a slot shows in room px of the 12 px font: the
// full name when it fits, else its short form (the 8 px font is hard to
// read in Chinese).
func slotName(full string, room float64) string {
	if short, ok := slotShort[full]; ok && ui.Width(ui.Font(), full) > room {
		return short
	}
	return full
}

// slotKey is the slot's key cap in its top-left corner, J, K or L, with
// Q, E or R in the small font beside it.
func (h *HUD) slotKey(l *ebiten.Image, k int, r image.Rectangle) {
	kc := image.Rect(r.Min.X+2, r.Min.Y+2, r.Min.X+14, r.Min.Y+17)
	ui.Fill(l, kc, ui.ColBevelHi)
	ui.Fill(l, kc.Inset(1), colFrame)
	h.text(l, slotKeys[k][0], float64(kc.Min.X+kc.Dx()/2), float64(kc.Min.Y), float64(kc.Dx()),
		ui.Style{Color: colGold, Align: ui.AlignCenter})
	// The second key beside the cap, not under it: the foot of the box is
	// the tag's (slotTag), in the label font.
	h.text(l, slotKeys[k][1], float64(kc.Max.X+1), float64(kc.Min.Y+2), 8,
		ui.Style{Face: ui.FontSmall(), Color: ui.ColDim})
}

// cdText is a cooldown as the slot shows it: whole seconds rounded up,
// tenths under one second.
func cdText(cd float32) string {
	if cd < 1 {
		return fmt.Sprintf(StrTenthFmt, cd)
	}
	return fmt.Sprintf(StrSecFmt, int(math.Ceil(float64(cd))))
}

// mix is a blended share t of the way from a to b.
func mix(a, b color.Color, t float32) color.RGBA {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	t = max(0, min(t, 1))
	f := func(x, y uint32) uint8 { return uint8((float32(x>>8)*(1-t) + float32(y>>8)*t)) }
	return color.RGBA{f(ar, br), f(ag, bg), f(ab, bb), 0xff}
}

// statusRow is your own status icons in the bottom bar, four to a row.
func (h *HUD) statusRow(l *ebiten.Image, m *view.HUDModel) {
	u := view.Unit{Kind: world.KindHero, Alpha: 1, Status: m.Status}
	h.icons = u.Icons(h.icons[:0])
	for i, ic := range h.icons {
		x := float64(statusR.Min.X + (i%4)*(iconPx+3))
		y := float64(statusR.Min.Y + 2 + (i/4)*(iconPx+3))
		h.statusIcon(l, ic, x, y, 1)
	}
}
