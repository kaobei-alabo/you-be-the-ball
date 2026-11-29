package render

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"you-be-the-ball-cpn/internal/scene"
	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/ui"
	"you-be-the-ball-cpn/internal/view"
)

// Menu layout constants for the 384×216 screen.
const (
	titleY        = 42.0
	titleScale    = 3.0
	menuY         = 108.0
	menuPitch     = 18.0
	hintY         = 196.0
	pauseTitleY   = 56.0
	pauseTitleSc  = 2.0
	pauseMenuY    = 106.0
	cursorMark    = "> "
	buttonGap     = 32.0
	buttonRowFrom = 194.0

	settingsHeaderY = 10.0
	settingsHintY   = 198.0
	settingsMargin  = 20.0
	settingsRuleY   = 28.0
	settingsBullet  = "・"
)

// drawTitle paints the title screen [spec 8.3, 15.4].
func (r *Renderer) drawTitle(dst *ebiten.Image, f scene.Flow) {
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, r.Art.Font, ui.GameTitle, cx, titleY, style(colGold).scaled(titleScale))
	r.drawMenu(dst, []string{ui.MenuStart, ui.MenuSettings, ui.MenuQuit}, f.Cursor, menuY)
	drawShadowed(dst, r.Art.Font, ui.MenuHint, cx, hintY, style(colDim))
}

// drawSettings paints one page of the rules and controls [spec 15.4]. The
// flow cursor is the page index.
func (r *Renderer) drawSettings(dst *ebiten.Image, f scene.Flow) {
	pages := ui.SettingsPages
	idx := max(0, min(f.Cursor, len(pages)-1))
	page := pages[idx]
	head := ui.SettingsTitle + "　" + page.Title
	drawText(dst, r.Art.Font, head, settingsMargin, settingsHeaderY, style(colGold))
	count := fmt.Sprintf(ui.SettingsPageFmt, idx+1, len(pages))
	drawText(dst, r.Art.Font, count, sim.ScreenW-settingsMargin-textWidth(r.Art.Font, count), settingsHeaderY, style(colDim))
	fillRect(dst, settingsMargin, settingsRuleY, sim.ScreenW-2*settingsMargin, 1, colDim)

	measure := func(s string) float64 { return textWidth(r.Art.Font, s) }
	for i, l := range view.SettingsLines(page, measure) {
		y := view.SettingsTopY + float64(i)*view.SettingsLineH
		if l.Bullet {
			drawText(dst, r.Art.Font, settingsBullet, view.SettingsTextX-2, y, style(colGold))
		}
		drawText(dst, r.Art.Font, l.Text, view.SettingsTextX+view.SettingsBulletW, y, style(colText))
	}
	drawShadowed(dst, r.Art.Font, ui.SettingsHint, sim.ScreenW/2, settingsHintY, style(colDim))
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
