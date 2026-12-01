package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// Settings page layout [spec 15.4, 16.1] on the 768×432 screen with the
// 12 px font drawn at 1×.
const (
	SettingsTextX    = 40.0 // left edge of the text column
	SettingsBulletW  = 20.0 // indent of paragraph text behind the bullet
	SettingsTextW    = sim.ScreenW - 2*SettingsTextX
	SettingsLineH    = 20.0 // body line pitch
	SettingsTopY     = 68.0 // first body line
	SettingsFooterY  = sim.ScreenH - 36.0
	SettingsMaxLines = 16 // whole lines between SettingsTopY and SettingsFooterY
)

// Settings menu (volume rows) layout.
const (
	SettingsRowY   = 92.0 // first row
	SettingsPitch  = 40.0 // row pitch
	SettingsLabelX = 128.0
	SettingsBarX   = 352.0
)

// SettingsRowYs returns the top Y of each of n settings menu rows.
func SettingsRowYs(n int) []float64 {
	ys := make([]float64, n)
	for i := range ys {
		ys[i] = SettingsRowY + float64(i)*SettingsPitch
	}
	return ys
}

// Results screen: three equal columns between side margins.
const (
	ResultsMarginX = 32.0
	ResultsGapX    = 24.0
	ResultsCols    = 3
	ResultsRowY    = 104.0 // first row
	ResultsPitch   = 18.0  // body rows (1× font)
	ResultsMaxRows = 13    // rows that fit above the buttons
	ResultsButtonY = sim.ScreenH - 44.0
)

// ResultsColW is the width of one results column.
func ResultsColW() float64 {
	return math.Floor((sim.ScreenW - 2*ResultsMarginX - (ResultsCols-1)*ResultsGapX) / ResultsCols)
}

// ResultsColX is the left edge of results column idx.
func ResultsColX(idx int) float64 {
	return ResultsMarginX + float64(idx)*(ResultsColW()+ResultsGapX)
}

// SettingsLine is one wrapped line; Bullet marks the first line of a
// paragraph.
type SettingsLine struct {
	Text   string
	Bullet bool
}

// SettingsLines wraps a page's paragraphs to the text column using measure
// (pixel width of a string in the body font).
func SettingsLines(p ui.SettingsPage, measure func(string) float64) []SettingsLine {
	var lines []SettingsLine
	for _, para := range p.Body {
		for i, l := range WrapLines(para, SettingsTextW-SettingsBulletW, measure) {
			lines = append(lines, SettingsLine{Text: l, Bullet: i == 0})
		}
	}
	return lines
}
