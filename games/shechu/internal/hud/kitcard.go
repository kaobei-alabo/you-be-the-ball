package hud

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The kit card, shown while X is held (design.md "Keys"): your 社畜's job
// and role, then its normal attack and its three abilities, each with its
// icon, name, key and cooldown and one plain line of what it does.

// The kit card's rows.
const (
	kitTitleH = 34
	kitRowH   = 56
	kitIconX  = 30 // the icon's centre from the card's left
	kitTextX  = 56 // the text's left from the card's left
)

// kitCard draws the card of 社畜 c over the world view.
func (h *HUD) kitCard(l *ebiten.Image, c kit.CharID) { h.kitCardIn(l, c, kitCardR) }

// kitCardIn draws the card of 社畜 c in r: the full card, or beside the big
// map a narrower one whose lines run over two rows.
func (h *HUD) kitCardIn(l *ebiten.Image, c kit.CharID, r image.Rectangle) {
	if c >= kit.NChars {
		return
	}
	ch := kit.Get(c)
	ui.Panel(l, r)
	x0, y := float64(r.Min.X), float64(r.Min.Y+8)
	tw := ui.Width(ui.Title(), ch.Name)
	h.text(l, ch.Name, x0+16, y-4, tw, ui.Style{Face: ui.Title(), Color: colGold})
	reach := StrMelee
	if !ch.Melee {
		reach = StrRanged
	}
	h.text(l, StrRoles[ch.Role]+"．"+reach, x0+24+tw, y+6, 120, ui.Style{Color: ui.ColDim})
	h.text(l, StrCardHint, float64(r.Max.X-12), y+6, 160, ui.Style{Color: ui.ColDim, Align: ui.AlignRight})
	y = float64(r.Min.Y + kitTitleH + 8)
	h.kitRow(l, r, y, ch.Atk.Name, StrCardAttack+"　"+ui.KeyConfirm, kitLines[c][0], func(cx, cy float64) {
		switch {
		case ch.Melee:
			fist(l, cx, cy)
		case !attackIcon(l, c, cx, cy, atkIconScale):
			plane(l, cx, cy)
		}
	})
	for k := range 3 {
		ab := &ch.Ab[k]
		keys := fmt.Sprintf(StrCardKeyFmt, slotKeys[k][0], slotKeys[k][1]) + "　" + fmt.Sprintf(StrCardCDFmt, int(ab.CD))
		y += kitRowH
		h.kitRow(l, r, y, ab.Name, keys, kitLines[c][k+1], func(cx, cy float64) { h.abilityIcon(l, c, k, cx, cy, 1) })
	}
}

// kitRow is one move of card r with its top at y: the icon, the name in
// gold, its key and cooldown to the right, and its line under them (over
// two rows when it is too long for one).
func (h *HUD) kitRow(l *ebiten.Image, r image.Rectangle, y float64, name, keys, line string, icon func(cx, cy float64)) {
	x0 := float64(r.Min.X)
	box := image.Rect(r.Min.X+kitIconX-17, int(y)+4, r.Min.X+kitIconX+17, int(y)+38)
	ui.Fill(l, box, ui.ColBevelHi)
	ui.Fill(l, box.Inset(1), colFrame)
	icon(x0+kitIconX, y+21)
	room := float64(r.Dx()) - kitTextX - 12
	kw := ui.Width(ui.Font(), keys)
	h.text(l, name, x0+kitTextX, y+4, room-kw-12, ui.Style{Color: colGold})
	h.text(l, keys, float64(r.Max.X-12), y+4, kw, ui.Style{Color: ui.ColDim, Align: ui.AlignRight})
	one, two := wrap2(ui.Font(), line, room)
	h.text(l, one, x0+kitTextX, y+22, room, ui.Style{Color: ui.ColText})
	if two != "" {
		h.text(l, two, x0+kitTextX, y+22+ui.LineHeight(ui.Font()), room, ui.Style{Color: ui.ColText})
	}
}

// wrap2 splits s into a first row at most w px wide in face, cut after a
// comma or full stop when one falls in its last third, and the rest (cut
// with 「…」 if it is still too long).
func wrap2(face text.Face, s string, w float64) (string, string) {
	if ui.Width(face, s) <= w {
		return s, ""
	}
	r := []rune(s)
	n := len(r) - 1
	for n > 0 && ui.Width(face, string(r[:n])) > w {
		n--
	}
	for k := n; k > n*2/3; k-- {
		if strings.ContainsRune("，、；：。）", r[k-1]) {
			n = k
			break
		}
	}
	return string(r[:n]), fit(face, string(r[n:]), w)
}
