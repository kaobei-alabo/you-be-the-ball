package hud

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The result card (1x px): who won and how, then a line per player by
// team with their 社畜, kills, deaths and level, and the 本月最佳員工 tag.
var cardR = image.Rect(ui.ScreenW/2-260, 70, ui.ScreenW/2+260, 362)

// The card's columns, from its left edge.
const (
	colName   = 20
	colNameW  = 160
	colChar   = 186
	colCharW  = 66
	colKills  = 300 // right edges of the numbers
	colDeaths = 344
	colLevel  = 388
	colMVP    = 404
	colMVPW   = 80
	rowH      = 18
	teamRowH  = 17
)

// DrawResult draws the result card as a still, for the result screen
// after the match (Space, Enter or Esc dismisses it there). The names come
// from SetSeats.
func (h *HUD) DrawResult(dst *ebiten.Image, r rules.Result, k int) {
	l := h.begin(dst, k)
	c := view.CardOf(r, h.names, h.me)
	h.card(l, &c, StrResultSub)
	h.end(dst, l, k)
}

// card draws c over a dimmed screen with footer at its foot.
func (h *HUD) card(l *ebiten.Image, c *view.ResultCard, footer string) {
	ui.Dim(l)
	b := cardR
	ui.Panel(l, b)
	cx, w := float64(b.Min.X+b.Dx()/2), float64(b.Dx()-24)
	line, col := StrDraw, color.Color(ui.ColText)
	if c.Winner <= world.TeamRed {
		line, col = fmt.Sprintf(StrWinFmt, teamName(c.Winner)), colTeam[c.Winner]
	}
	h.text(l, line, cx, float64(b.Min.Y+10), w, ui.Style{Face: ui.Title(), Color: col, Align: ui.AlignCenter})
	h.text(l, howItEnded(c), cx, float64(b.Min.Y+44), w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	y := b.Min.Y + 68
	h.cardHeader(l, y)
	y += 20
	for t := world.TeamBlue; t <= world.TeamRed; t++ {
		y = h.cardTeam(l, c, t, y)
	}
	h.text(l, footer, cx, float64(b.Max.Y-24), w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
}

// howItEnded is the card's second line: the reason and the time.
func howItEnded(c *view.ResultCard) string {
	why := StrEndDraw
	switch c.Reason {
	case rules.EndHQ:
		why = fmt.Sprintf(StrEndHQFmt, teamName(other(c.Winner)))
	case rules.EndLights:
		why = StrEndLights
	case rules.EndForfeit:
		why = fmt.Sprintf(StrEndForfeitFmt, teamName(other(c.Winner)))
	}
	if c.Seconds <= 0 {
		return why
	}
	return why + "．" + fmt.Sprintf(StrMinutesFmt, c.Seconds/60, c.Seconds%60)
}

// other is the other team.
func other(t world.Team) world.Team {
	if t == world.TeamBlue {
		return world.TeamRed
	}
	return world.TeamBlue
}

// cardHeader is the column titles.
func (h *HUD) cardHeader(l *ebiten.Image, y int) {
	x := float64(cardR.Min.X)
	st := ui.Style{Color: ui.ColDim}
	h.text(l, StrColPlayer, x+colName, float64(y), colNameW, st)
	h.text(l, StrColChar, x+colChar, float64(y), colCharW, st)
	st.Align = ui.AlignRight
	h.text(l, StrColKills, x+colKills, float64(y), 40, st)
	h.text(l, StrColDeaths, x+colDeaths, float64(y), 40, st)
	h.text(l, StrColLevel, x+colLevel, float64(y), 40, st)
	ui.Fill(l, image.Rect(cardR.Min.X+12, y+16, cardR.Max.X-12, y+17), ui.ColBevelHi)
}

// cardTeam is one team's label and its players' lines from y; it returns
// the y after them.
func (h *HUD) cardTeam(l *ebiten.Image, c *view.ResultCard, t world.Team, y int) int {
	x := float64(cardR.Min.X)
	h.text(l, teamName(t), x+colName, float64(y), colNameW, ui.Style{Color: colTeam[t]})
	y += teamRowH
	for _, r := range c.Rows {
		if r.Team != t {
			continue
		}
		mine := r.Seat == c.Me
		if mine {
			ui.Fill(l, image.Rect(cardR.Min.X+8, y-1, cardR.Max.X-8, y+rowH-1), color.RGBA{0x2a, 0x2c, 0x3c, 0xff})
		}
		ui.Fill(l, image.Rect(cardR.Min.X+10, y+1, cardR.Min.X+13, y+rowH-3), colTeam[t])
		name := color.Color(ui.ColText)
		if mine {
			name = colGold
		}
		h.text(l, r.Name, x+colName, float64(y), colNameW, ui.Style{Color: name})
		h.text(l, charName(r.Char), x+colChar, float64(y), colCharW, ui.Style{Color: ui.ColText})
		st := ui.Style{Align: ui.AlignRight}
		h.text(l, fmt.Sprint(r.Kills), x+colKills, float64(y), 40, st)
		h.text(l, fmt.Sprint(r.Deaths), x+colDeaths, float64(y), 40, st)
		h.text(l, fmt.Sprint(r.Level), x+colLevel, float64(y), 40, st)
		if r.Seat == c.MVP {
			h.mvpTag(l, int(x)+colMVP, y)
		}
		y += rowH
	}
	return y + 4
}

// mvpTag is the gold 「本月最佳員工」 tag on the best player's line.
func (h *HUD) mvpTag(l *ebiten.Image, x, y int) {
	r := image.Rect(x, y, x+colMVPW, y+rowH-2)
	ui.Fill(l, r, colGold)
	h.text(l, StrMVP, float64(x+colMVPW/2), float64(y), colMVPW-4, ui.Style{Color: colFrame, Align: ui.AlignCenter})
}
