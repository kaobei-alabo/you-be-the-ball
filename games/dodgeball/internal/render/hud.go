package render

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// HUD and countdown constants.
const (
	countdownScale = textBigNumber
	countdownMinA  = 0.35 // opacity of a count digit at the end of its second
)

// drawHUD paints the deadline counter at the top [spec 8.1].
func (r *Renderer) drawHUD(dst *ebiten.Image, s sim.State) {
	days := s.DaysLeft()
	st := view.DaysStyleFor(days, s.Tick)
	if !st.Visible {
		return
	}
	col := colText
	if st.Red {
		col = colRed
	}
	hud := sim.Court.HUD
	drawShadowed(dst, r.Art.Font, view.DaysText(days), hud.Center().X, hud.Y+(hud.H-float64(textLineHeight(r.Art.Font))*textHeading)/2, style(col).scaled(textHeading))
}

// drawCountdown paints the big 3 / 2 / 1 in the middle of the court.
func (r *Renderer) drawCountdown(dst *ebiten.Image, s sim.State) {
	label, frac := view.CountdownLabel(s.PhaseTicks)
	a := countdownMinA + (1-countdownMinA)*frac
	r.drawBig(dst, label, style(colGold).scaled(countdownScale).faded(a))
}

// drawGo paints "GO" for a moment after the countdown.
func (r *Renderer) drawGo(dst *ebiten.Image, fx view.Fx) {
	if fx.GoTicks <= 0 {
		return
	}
	a := float64(fx.GoTicks) / float64(view.GoShowTicks)
	r.drawBig(dst, ui.LabelGo, style(colGreen).scaled(countdownScale).faded(a))
}

// drawBig paints s centred on the court.
func (r *Renderer) drawBig(dst *ebiten.Image, s string, st textStyle) {
	c := sim.Court.Inner.Center()
	h := float64(textLineHeight(r.Art.Font)) * st.scale
	drawShadowed(dst, r.Art.Font, s, c.X, c.Y-h/2, st)
}
