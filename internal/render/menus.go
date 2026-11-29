package render

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"you-be-the-ball-cpn/internal/scene"
	"you-be-the-ball-cpn/internal/settings"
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

// drawRules paints one page of the rules and controls [spec 15.4]. The
// flow cursor is the page index.
func (r *Renderer) drawRules(dst *ebiten.Image, f scene.Flow) {
	pages := ui.SettingsPages
	idx := max(0, min(f.Cursor, len(pages)-1))
	page := pages[idx]
	head := ui.RulesTitle + "　" + page.Title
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

// Pause panel and settings menu layout.
const (
	panelPad       = 16.0
	panelTitleGap  = 8.0
	settingsRowY   = 46.0
	settingsPitch  = 28.0
	settingsLabelX = 64.0
	settingsBarX   = 176.0
	barCells       = settings.MaxLevel
	barCellW       = 12.0
	barCellH       = 9.0
	barCellGap     = 2.0
)

var (
	colPanel    = color.NRGBA{0x12, 0x14, 0x20, 0xff}
	colBevelHi  = color.NRGBA{0x6a, 0x72, 0x90, 0xff}
	colBevelLo  = color.NRGBA{0x04, 0x05, 0x0a, 0xff}
	colBarEmpty = color.NRGBA{0x2a, 0x2e, 0x40, 0xff}
)

// drawPanel paints an opaque dark panel with a 1 px light top-left and dark
// bottom-right bevel, plus a thin inner line.
func drawPanel(dst *ebiten.Image, x, y, w, h float64) {
	fillRect(dst, x, y, w, h, colPanel)
	fillRect(dst, x, y, w, 1, colBevelHi)
	fillRect(dst, x, y, 1, h, colBevelHi)
	fillRect(dst, x, y+h-1, w, 1, colBevelLo)
	fillRect(dst, x+w-1, y, 1, h, colBevelLo)
	fillRect(dst, x+2, y+2, w-4, 1, colBevelLo)
	fillRect(dst, x+2, y+2, 1, h-4, colBevelLo)
}

// drawPause paints the pause menu in an opaque panel sized to its contents,
// centred on the screen.
func (r *Renderer) drawPause(dst *ebiten.Image, f scene.Flow) {
	items := []string{ui.MenuResume, ui.MenuToTitle}
	face := r.Art.Font
	titleH := float64(textLineHeight(face)) * pauseTitleSc
	w := textWidth(face, ui.PauseTitle) * pauseTitleSc
	for _, it := range items {
		w = max(w, textWidth(face, cursorMark+it))
	}
	w += 2 * panelPad
	h := 2*panelPad + titleH + panelTitleGap + float64(len(items))*menuPitch
	x, y := (sim.ScreenW-w)/2, (sim.ScreenH-h)/2
	drawPanel(dst, x, y, w, h)
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, face, ui.PauseTitle, cx, y+panelPad, style(colText).scaled(pauseTitleSc))
	r.drawMenu(dst, items, f.Cursor, y+panelPad+titleH+panelTitleGap)
}

// drawSettingsMenu paints the volume bars, the rules entry and back [spec 15.4].
func (r *Renderer) drawSettingsMenu(dst *ebiten.Image, f scene.Flow) {
	face := r.Art.Font
	drawText(dst, face, ui.SettingsTitle, settingsMargin, settingsHeaderY, style(colGold))
	fillRect(dst, settingsMargin, settingsRuleY, sim.ScreenW-2*settingsMargin, 1, colDim)
	rows := []struct {
		label string
		level int // -1: no bar
	}{
		{ui.SettingsMusic, f.Vol.Music},
		{ui.SettingsSFX, f.Vol.SFX},
		{ui.SettingsRules, -1},
		{ui.SettingsBack, -1},
	}
	for i, row := range rows {
		y := settingsRowY + float64(i)*settingsPitch
		col, label := colDim, "  "+row.label
		if i == f.Cursor {
			col, label = colGold, cursorMark+row.label
		}
		drawShadowedLeft(dst, face, label, settingsLabelX-textWidth(face, cursorMark), y, style(col))
		if row.level >= 0 {
			r.drawVolumeBar(dst, settingsBarX, y, row.level, i == f.Cursor)
		}
	}
	drawShadowed(dst, face, ui.SettingsMenuHint, sim.ScreenW/2, settingsHintY, style(colDim))
}

// drawVolumeBar paints a 0..MaxLevel bar of cells followed by the number.
func (r *Renderer) drawVolumeBar(dst *ebiten.Image, x, y float64, level int, selected bool) {
	on := colGreen
	if selected {
		on = colGold
	}
	for c := 0; c < barCells; c++ {
		cx := x + float64(c)*(barCellW+barCellGap)
		if c < level {
			fillRect(dst, cx, y+2, barCellW, barCellH, on)
		} else {
			fillRect(dst, cx, y+2, barCellW, barCellH, colBarEmpty)
		}
	}
	end := x + barCells*(barCellW+barCellGap)
	drawText(dst, r.Art.Font, fmt.Sprintf("%d", level), end+4, y, style(colText))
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
