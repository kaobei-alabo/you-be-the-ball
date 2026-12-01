package render

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/settings"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// Menu layout constants for the 768×432 screen. Headings and menu items use
// the 12 px font at 2×; settings rows and hints at 1×.
const (
	titleY        = 84.0
	titleScale    = textGameTitle
	menuY         = 216.0
	menuPitch     = 36.0
	menuScale     = textHeading
	hintY         = view.SettingsFooterY
	pauseTitleY   = 112.0
	pauseTitleSc  = textHeading
	cursorMark    = "> "
	buttonGap     = 64.0
	buttonRowFrom = view.ResultsButtonY

	settingsHeaderY = 20.0
	settingsHintY   = view.SettingsFooterY
	settingsMargin  = view.SettingsTextX
	settingsRuleY   = 56.0
	settingsBullet  = "・"
)

// drawTitle paints the title screen [spec 8.3, 15.4].
func (r *Renderer) drawTitle(dst *ebiten.Image, f scene.Flow) {
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, r.Art.Font, ui.GameTitle, cx, titleY, style(colGold).scaled(titleScale))
	r.drawTitleMenu(dst, f.Cursor)
	drawShadowed(dst, r.Art.Font, ui.MenuHint, cx, hintY, style(colDim).scaled(textBody))
}

// drawTitleMenu paints the title entries [spec 19.2].
func (r *Renderer) drawTitleMenu(dst *ebiten.Image, cursor int) {
	items := []string{ui.MenuStart, ui.MenuLAN, ui.MenuSettings, ui.MenuQuit}
	r.drawMenu(dst, items, cursor, menuY)
}

// drawRules paints one page of the rules and controls [spec 15.4]. The
// flow cursor is the page index.
func (r *Renderer) drawRules(dst *ebiten.Image, f scene.Flow) {
	pages := ui.SettingsPages
	idx := max(0, min(f.Cursor, len(pages)-1))
	page := pages[idx]
	head := ui.RulesTitle + "　" + page.Title
	drawText(dst, r.Art.Font, head, settingsMargin, settingsHeaderY, style(colGold).scaled(textHeading))
	count := fmt.Sprintf(ui.SettingsPageFmt, idx+1, len(pages))
	drawText(dst, r.Art.Font, count, sim.ScreenW-settingsMargin-textWidth(r.Art.Font, count), settingsHeaderY+float64(textLineHeight(r.Art.Font)), style(colDim))
	fillRect(dst, settingsMargin, settingsRuleY, sim.ScreenW-2*settingsMargin, 1, colDim)

	measure := func(s string) float64 { return textWidth(r.Art.Font, s) }
	for i, l := range view.SettingsLines(page, measure) {
		y := view.SettingsTopY + float64(i)*view.SettingsLineH
		if l.Bullet {
			drawText(dst, r.Art.Font, settingsBullet, view.SettingsTextX-4, y, style(colGold))
		}
		drawText(dst, r.Art.Font, l.Text, view.SettingsTextX+view.SettingsBulletW, y, style(colText))
	}
	drawShadowed(dst, r.Art.Font, ui.SettingsHint, sim.ScreenW/2, settingsHintY, style(colDim))
}

// Pause panel and settings menu layout.
const (
	panelPad       = 32.0
	panelTitleGap  = 16.0
	settingsLabelX = view.SettingsLabelX
	settingsBarX   = view.SettingsBarX
	barCells       = settings.MaxLevel
	barCellW       = 20.0
	barCellH       = 10.0
	barCellGap     = 4.0
	barCellDY      = 1.0 // bars sit a pixel below the text top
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
	const b = u // bevel thickness
	fillRect(dst, x, y, w, b, colBevelHi)
	fillRect(dst, x, y, b, h, colBevelHi)
	fillRect(dst, x, y+h-b, w, b, colBevelLo)
	fillRect(dst, x+w-b, y, b, h, colBevelLo)
	fillRect(dst, x+2*b, y+2*b, w-4*b, b, colBevelLo)
	fillRect(dst, x+2*b, y+2*b, b, h-4*b, colBevelLo)
}

// drawPause paints the pause menu in an opaque panel sized to its contents,
// centred on the screen.
func (r *Renderer) drawPause(dst *ebiten.Image, f scene.Flow) {
	r.drawMenuPanel(dst, ui.PauseTitle, []string{ui.MenuResume, ui.MenuToTitle}, f.Cursor)
}

// drawMenuPanel paints a heading and a vertical menu in a centred panel.
func (r *Renderer) drawMenuPanel(dst *ebiten.Image, title string, items []string, cursor int) {
	face := r.Art.Font
	titleH := float64(textLineHeight(face)) * pauseTitleSc
	w := textWidth(face, title) * pauseTitleSc
	for _, it := range items {
		w = max(w, textWidth(face, cursorMark+it)*menuScale)
	}
	w += 2 * panelPad
	h := 2*panelPad + titleH + panelTitleGap + float64(len(items))*menuPitch
	x, y := math.Round((sim.ScreenW-w)/2), math.Round((sim.ScreenH-h)/2)
	drawPanel(dst, x, y, w, h)
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, face, title, cx, y+panelPad, style(colText).scaled(pauseTitleSc))
	r.drawMenu(dst, items, cursor, y+panelPad+titleH+panelTitleGap)
}

// drawSettingsMenu paints the volume bars, the rules entry and back [spec 15.4].
func (r *Renderer) drawSettingsMenu(dst *ebiten.Image, f scene.Flow) {
	face := r.Art.Font
	drawText(dst, face, ui.SettingsTitle, settingsMargin, settingsHeaderY, style(colGold).scaled(textHeading))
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
		y := view.SettingsRowYs(len(rows))[i]
		col, label := colDim, "  "+row.label
		if i == f.Cursor {
			col, label = colGold, cursorMark+row.label
		}
		drawShadowedLeft(dst, face, label, settingsLabelX-textWidth(face, cursorMark), y, style(col).scaled(textBody))
		if row.level >= 0 {
			r.drawVolumeBar(dst, settingsBarX, y, row.level, i == f.Cursor)
		}
	}
	drawShadowed(dst, face, ui.SettingsMenuHint, sim.ScreenW/2, settingsHintY, style(colDim).scaled(textBody))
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
			fillRect(dst, cx, y+barCellDY, barCellW, barCellH, on)
		} else {
			fillRect(dst, cx, y+barCellDY, barCellW, barCellH, colBarEmpty)
		}
	}
	end := x + barCells*(barCellW+barCellGap)
	drawText(dst, r.Art.Font, fmt.Sprintf("%d", level), end+4*u, y, style(colText).scaled(textBody))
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
		drawShadowed(dst, r.Art.Font, label, cx, y+float64(i)*menuPitch, style(col).scaled(menuScale))
	}
}

// drawButtons paints a horizontal row of buttons (results screen).
func (r *Renderer) drawButtons(dst *ebiten.Image, items []string, cursor int, y float64) {
	widths := make([]float64, len(items))
	total := buttonGap * float64(len(items)-1)
	for i, it := range items {
		widths[i] = textWidth(r.Art.Font, cursorMark+it) * menuScale
		total += widths[i]
	}
	x := (sim.ScreenW - total) / 2
	for i, it := range items {
		col, label := colDim, "  "+it
		if i == cursor {
			col, label = colGold, cursorMark+it
		}
		drawText(dst, r.Art.Font, label, x, y, style(col).scaled(menuScale))
		x += widths[i] + buttonGap
	}
}
