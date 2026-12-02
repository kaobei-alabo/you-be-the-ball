package render

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// Results layout constants.
const (
	resultTitleY     = 12.0
	resultTitleScale = textResultHead
	colHeaderY       = 72.0
	colMaxRows       = view.ResultsMaxRows // rows that fit above the buttons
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
	if v.ResultsHint != "" {
		drawShadowed(dst, r.Art.Font, v.ResultsHint, sim.ScreenW/2, view.ResultsWaitY, style(colDim))
		return
	}
	if v.Flow.Role == scene.RoleGuest {
		drawShadowed(dst, r.Art.Font, ui.WaitingHost, sim.ScreenW/2, view.ResultsWaitY, style(colDim))
		r.drawButtons(dst, []string{ui.LeaveRoom}, v.Flow.Cursor, view.ResultsButtonY)
		return
	}
	r.drawButtons(dst, []string{ui.MenuAgain, ui.MenuToTitle}, v.Flow.Cursor, view.ResultsButtonY)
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
	x := view.ResultsColX(idx)
	drawText(dst, r.Art.Font, header, x, colHeaderY, style(colGold).scaled(textBody))
	if len(lines) == 0 {
		lines = []string{ui.NoneEntry}
	}
	if len(lines) > colMaxRows {
		more := len(lines) - (colMaxRows - 1)
		lines = append(lines[:colMaxRows-1:colMaxRows-1], fmt.Sprintf(ui.MoreFormat, more))
	}
	box := sim.Rect{X: x, W: view.ResultsColW(), H: view.FontPx}
	for i, line := range lines {
		box.Y = view.ResultsRowY + float64(i)*view.ResultsPitch
		drawInBox(dst, r.Art.Font, line, box, false, style(colText).scaled(textBody))
	}
}
