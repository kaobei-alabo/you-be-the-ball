package render

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/ui"
	"you-be-the-ball-cpn/internal/view"
)

// Results layout constants.
const (
	resultTitleY     = 6.0
	resultTitleScale = 2.0
	colHeaderY       = 36.0
	colRowsY         = 52.0
	colRowPitch      = 10.0 // FontSmall rows
	colMaxRows       = 13   // rows that fit above the buttons
	colWidth         = 112.0
	colMarginX       = 16.0
	colGapX          = 16.0
)

// drawResults paints the results screen [spec 3.4, 8.3].
func (r *Renderer) drawResults(dst *ebiten.Image, v View) {
	title, col := ui.ResultInnerWinTitle, colGreen
	if v.State.Result == sim.ResultOuterWin {
		title, col = ui.ResultOuterWinTitle, colRed
	}
	drawShadowed(dst, r.Art.Font, title, sim.ScreenW/2, resultTitleY, style(col).scaled(resultTitleScale))

	sum := view.Summarize(v.State)
	r.drawColumn(dst, 0, ui.ColSurvivors, r.survivorLines(sum))
	r.drawColumn(dst, 1, ui.ColTimeline, r.outLines(sum))
	r.drawColumn(dst, 2, ui.ColHits, r.hitLines(sum))
	r.drawButtons(dst, []string{ui.MenuAgain, ui.MenuToTitle}, v.Flow.Cursor, buttonRowFrom)
}

func (r *Renderer) name(id sim.ActorID) string { return r.Chars[id].NameZH }

func (r *Renderer) survivorLines(sum view.Summary) []string {
	lines := make([]string, len(sum.Survivors))
	for i, id := range sum.Survivors {
		lines[i] = r.name(id)
	}
	return lines
}

func (r *Renderer) outLines(sum view.Summary) []string {
	lines := make([]string, len(sum.Out))
	for i, e := range sum.Out {
		lines[i] = fmt.Sprintf(ui.OutDayFormat, r.name(e.ID), e.DaysLeft)
	}
	return lines
}

func (r *Renderer) hitLines(sum view.Summary) []string {
	lines := make([]string, len(sum.Hits))
	for i, e := range sum.Hits {
		lines[i] = fmt.Sprintf(ui.HitsFormat, r.name(e.ID), e.Hits)
	}
	return lines
}

// drawColumn paints a header and its rows; extra rows collapse into a
// "…另有 N 人" line.
func (r *Renderer) drawColumn(dst *ebiten.Image, idx int, header string, lines []string) {
	x := colMarginX + float64(idx)*(colWidth+colGapX)
	drawText(dst, r.Art.Font, header, x, colHeaderY, style(colGold))
	if len(lines) == 0 {
		lines = []string{ui.NoneEntry}
	}
	if len(lines) > colMaxRows {
		more := len(lines) - (colMaxRows - 1)
		lines = append(lines[:colMaxRows-1:colMaxRows-1], fmt.Sprintf(ui.MoreFormat, more))
	}
	box := sim.Rect{X: x, W: colWidth, H: colRowPitch}
	for i, line := range lines {
		box.Y = colRowsY + float64(i)*colRowPitch
		drawInBox(dst, r.Art.FontSmall, line, box, false, style(colText))
	}
}
