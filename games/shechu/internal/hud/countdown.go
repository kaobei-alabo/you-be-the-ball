package hud

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The 3-2-1 (architecture 6.7): the big map with 「你在這裡」 on the right,
// so every player sees where they start, and on its left a panel with the
// count in big gold digits, your 社畜 and the keys. The fight starts with
// 「開工！」 in the middle (countdown in notice.go).

// countPanel is the 3-2-1 panel's place, where the kit card sits beside
// the big map.
var countPanel = kitSideR

// inCountdown is whether f is the 3-2-1 with its own screen.
func inCountdown(f *view.Frame) bool {
	return f.Phase == rules.PhaseCountdown && f.End == nil
}

// countScreen draws the 3-2-1 over the world view: the panel and the big
// map.
func (h *HUD) countScreen(l *ebiten.Image, f *view.Frame) {
	r := countPanel
	ui.Panel(l, r)
	cx := float64(r.Min.X + r.Dx()/2)
	w := float64(r.Dx() - 24)
	h.text(l, StrCountdown, cx, float64(r.Min.Y+12), w, ui.Style{Face: ui.Title(), Align: ui.AlignCenter})
	if n := f.HUD.Count; n > 0 && int(n) < len(digits) {
		if h.bigFace == nil {
			h.bigFace = ui.Scaled(ui.Title(), 2)
		}
		h.text(l, digits[n], cx, float64(r.Min.Y+52), w, ui.Style{Face: h.bigFace, Color: colGold, Align: ui.AlignCenter, Shadow: true})
	}
	if m := &f.HUD; m.Picked && m.Char < kit.NChars {
		ch := kit.Get(m.Char)
		fr := image.Rect(r.Min.X+20, r.Min.Y+140, r.Min.X+20+faceSz, r.Min.Y+140+faceSz)
		h.face(l, m.Char, fr, colTeam[teamOf(m.Team)], false)
		x := float64(fr.Max.X + 12)
		h.text(l, ch.Name, x, float64(fr.Min.Y+4), float64(r.Max.X-20)-x, ui.Style{Face: ui.Title(), Color: colGold})
		h.text(l, teamName(m.Team), x, float64(fr.Min.Y+36), float64(r.Max.X-20)-x, ui.Style{Color: colTeam[teamOf(m.Team)]})
	}
	h.text(l, StrCountHint, cx, float64(r.Max.Y-44), w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.text(l, StrCountKeys, cx, float64(r.Max.Y-26), w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.bigMap(l, f)
}
