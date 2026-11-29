package render

import (
	"github.com/hajimehoshi/ebiten/v2"

	"you-be-the-ball-cpn/internal/scene"
	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/ui"
)

// Menu layout constants.
const (
	titleY        = 62.0
	titleScale    = 3.0
	subtitleY     = 112.0
	menuY         = 150.0
	menuPitch     = 20.0
	hintY         = 246.0
	pauseTitleY   = 80.0
	pauseTitleSc  = 2.0
	pauseMenuY    = 126.0
	cursorMark    = "> "
	buttonGap     = 40.0
	buttonRowFrom = 244.0
)

// drawTitle paints the title screen [spec 8.3].
func (r *Renderer) drawTitle(dst *ebiten.Image, f scene.Flow) {
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, r.Art.Font, ui.GameTitle, cx, titleY, style(colGold).scaled(titleScale))
	drawShadowed(dst, r.Art.Font, ui.TitleSubtitle, cx, subtitleY, style(colText))
	r.drawMenu(dst, []string{ui.MenuStart, ui.MenuQuit}, f.Cursor, menuY)
	drawShadowed(dst, r.Art.Font, ui.MenuHint, cx, hintY, style(colDim))
}

// drawPause paints the pause menu over the frozen game.
func (r *Renderer) drawPause(dst *ebiten.Image, f scene.Flow) {
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, r.Art.Font, ui.PauseTitle, cx, pauseTitleY, style(colText).scaled(pauseTitleSc))
	r.drawMenu(dst, []string{ui.MenuResume, ui.MenuToTitle}, f.Cursor, pauseMenuY)
}

// drawMenu paints a vertical, centred menu; the selected row is gold with a
// cursor mark.
func (r *Renderer) drawMenu(dst *ebiten.Image, items []string, cursor int, y float64) {
	cx := float64(sim.ScreenW) / 2
	for i, item := range items {
		col, label := colDim, item
		if i == cursor {
			col, label = colGold, cursorMark+item
		}
		drawShadowed(dst, r.Art.Font, label, cx, y+float64(i)*menuPitch, style(col))
	}
}

// drawButtons paints a horizontal row of buttons (results screen).
func (r *Renderer) drawButtons(dst *ebiten.Image, items []string, cursor int, y float64) {
	widths := make([]float64, len(items))
	total := buttonGap * float64(len(items)-1)
	for i, it := range items {
		widths[i] = textWidth(r.Art.Font, cursorMark+it)
		total += widths[i]
	}
	x := (sim.ScreenW - total) / 2
	for i, it := range items {
		col, label := colDim, "  "+it
		if i == cursor {
			col, label = colGold, cursorMark+it
		}
		drawText(dst, r.Art.Font, label, x, y, style(col))
		x += widths[i] + buttonGap
	}
}
