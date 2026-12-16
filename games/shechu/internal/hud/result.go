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
// team with their face, 社畜, kills, assists, deaths and level and the
// 本月最佳員工 tag; on its right the 本月最佳員工 panel, where the screen
// puts the studio's close-up (stage.go) or, in the still, the portrait.
var cardR = image.Rect(ui.ScreenW/2-340, 64, ui.ScreenW/2+340, 362)

// The card's columns, from its left edge, and the MVP panel.
const (
	colName   = 20
	colNameW  = 150
	colFace   = 176 // the row's 16 px face
	colChar   = 196
	colCharW  = 56
	colKills  = 292 // right edges of the numbers
	colAssist = 332
	colDeaths = 372
	colLevel  = 412
	colMVP    = 418
	colMVPW   = 80
	rowH      = 18
	teamRowH  = 17
	mvpW      = 168
	mvpX      = ui.ScreenW/2 + 340 - mvpW - 8
	mvpStageH = 176
	cardLeftW = mvpX - (ui.ScreenW/2 - 340) // the card left of the panel
)

// DrawResult draws the result card as a still, for the result screen
// after the match (Space, Enter or Esc dismisses it there). The names come
// from SetSeats.
func (h *HUD) DrawResult(dst *ebiten.Image, r rules.Result, k int) {
	l := h.begin(dst, k)
	c := view.CardOf(r, h.names, h.me)
	h.card(l, &c, StrResultSub)
	h.mvpFace(l, &c)
	h.end(dst, l, k)
}

// card draws c over a dimmed screen with footer at its foot.
func (h *HUD) card(l *ebiten.Image, c *view.ResultCard, footer string) {
	ui.Dim(l)
	b := cardR
	ui.Panel(l, b)
	cx, w := float64(b.Min.X+cardLeftW/2), float64(cardLeftW-24)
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
	if h.practice != "" {
		h.text(l, h.practice, cx, float64(b.Max.Y-42), w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	}
	h.text(l, footer, cx, float64(b.Max.Y-24), w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.mvpPanel(l, c)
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
	h.text(l, StrColChar, x+colFace, float64(y), colCharW+colChar-colFace, st)
	st.Align = ui.AlignRight
	h.text(l, StrColKills, x+colKills, float64(y), 40, st)
	h.text(l, StrColAssists, x+colAssist, float64(y), 40, st)
	h.text(l, StrColDeaths, x+colDeaths, float64(y), 40, st)
	h.text(l, StrColLevel, x+colLevel, float64(y), 40, st)
	ui.Fill(l, image.Rect(cardR.Min.X+12, y+16, mvpX-8, y+17), ui.ColBevelHi)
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
			ui.Fill(l, image.Rect(cardR.Min.X+8, y-1, mvpX-6, y+rowH-1), color.RGBA{0x2a, 0x2c, 0x3c, 0xff})
		}
		ui.Fill(l, image.Rect(cardR.Min.X+10, y+1, cardR.Min.X+13, y+rowH-3), colTeam[t])
		name := color.Color(ui.ColText)
		if mine {
			name = colGold
		}
		h.text(l, r.Name, x+colName, float64(y), colNameW, ui.Style{Color: name})
		h.face(l, r.Char, image.Rect(int(x)+colFace, y, int(x)+colFace+16, y+16), colTeam[t], false)
		h.text(l, charName(r.Char), x+colChar, float64(y), colCharW, ui.Style{Color: ui.ColText})
		st := ui.Style{Align: ui.AlignRight}
		h.text(l, fmt.Sprint(r.Kills), x+colKills, float64(y), 40, st)
		h.text(l, fmt.Sprint(r.Assist), x+colAssist, float64(y), 40, st)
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

// mvpPanel is the card's right panel: 「本月最佳員工」 over the stage, and
// under it the player, the 社畜 and the numbers; 「本月從缺」 when the
// match had none.
func (h *HUD) mvpPanel(l *ebiten.Image, c *view.ResultCard) {
	r := image.Rect(mvpX, cardR.Min.Y+8, mvpX+mvpW, cardR.Max.Y-8)
	ui.Fill(l, r, ui.ColBevelLo)
	ui.Fill(l, r.Inset(1), colMVPBack)
	cx, w := float64(r.Min.X+mvpW/2), float64(mvpW-12)
	h.text(l, StrMVP, cx, float64(r.Min.Y+6), w, ui.Style{Color: colGold, Align: ui.AlignCenter})
	row := mvpRow(c)
	if row == nil {
		h.text(l, StrNoMVP, cx, float64(mvpStageR.Min.Y+mvpStageH/2-8), w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
		return
	}
	y := float64(mvpStageR.Max.Y + 4)
	name := color.Color(ui.ColText)
	if row.Seat == c.Me {
		name = colGold
	}
	h.text(l, row.Name, cx, y, w, ui.Style{Color: name, Align: ui.AlignCenter})
	h.text(l, charName(row.Char), cx, y+16, w, ui.Style{Color: colTeam[teamOf(row.Team)], Align: ui.AlignCenter})
	h.text(l, fmt.Sprintf(StrMVPLineFmt, row.Kills, row.Assist), cx, y+32, w, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
}

// colMVPBack is the panel's ground: a little warmer than the card's.
var colMVPBack = color.RGBA{0x22, 0x20, 0x2a, 0xff}

// mvpRow is the 本月最佳員工's line of the card, or nil.
func mvpRow(c *view.ResultCard) *view.ResultRow {
	for i := range c.Rows {
		if c.Rows[i].Seat == c.MVP && c.MVP >= 0 {
			return &c.Rows[i]
		}
	}
	return nil
}

// mvpFace is the still's stand-in for the close-up: the 本月最佳員工's
// portrait at twice its size in the middle of the stage.
func (h *HUD) mvpFace(l *ebiten.Image, c *view.ResultCard) {
	row := mvpRow(c)
	if row == nil {
		return
	}
	s := 2 * faceSz
	x := mvpStageR.Min.X + (mvpStageR.Dx()-s)/2
	y := mvpStageR.Min.Y + (mvpStageR.Dy()-s)/2
	h.face(l, row.Char, image.Rect(x, y, x+s, y+s), colGold, false)
}
