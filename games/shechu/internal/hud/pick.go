package hud

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The pick screen (1x px): a title and the countdown, the 7 x 2 grid of
// cards, a line about the hovered 社畜, both teams' line-ups, the keys.
const (
	cardW, cardH = 92, 104
	cardGap      = 6
	gridY        = 50
	faceSz       = 56
	infoY        = gridY + 2*cardH + cardGap + 6
	lineupY      = infoY + 22
	lineupH      = 96
	lineupRowH   = 22
)

// gridX is the grid's left edge, centred.
const gridX = (ui.ScreenW - (view.PickCols*cardW + (view.PickCols-1)*cardGap)) / 2

// cardRect is where card i is.
func cardRect(i int) image.Rectangle {
	x := gridX + (i%view.PickCols)*(cardW+cardGap)
	y := gridY + (i/view.PickCols)*(cardH+cardGap)
	return image.Rect(x, y, x+cardW, y+cardH)
}

// pickScreen draws the whole pick screen.
func (h *HUD) pickScreen(l *ebiten.Image, p *view.PickModel) {
	ui.Fill(l, l.Bounds(), ui.ColBack)
	h.text(l, StrPickTitle, float64(gridX), 12, 360, ui.Style{Face: ui.Title()})
	left := int(math.Ceil(max(p.Left, 0)))
	urgent := left <= 5
	col := color.Color(colGold)
	if urgent {
		col = colAlarm
	}
	rx := float64(ui.ScreenW - gridX)
	h.text(l, fmt.Sprint(left), rx-20, 10, 60, ui.Style{Face: ui.Title(), Color: col, Align: ui.AlignRight})
	h.text(l, StrSeconds, rx, 22, 20, ui.Style{Color: ui.ColDim, Align: ui.AlignRight})
	me := pickSeat(p, p.Me)
	for i := range kit.NChars {
		h.pickCard(l, p, i, me)
	}
	h.pickInfo(l, p, me)
	for t := world.TeamBlue; t <= world.TeamRed; t++ {
		h.lineup(l, p, t, me)
	}
	h.text(l, ui.Hints(ui.Hint{Key: ui.KeyMove, Does: StrHintMove}, ui.Hint{Key: ui.KeyConfirm, Does: StrHintLock}),
		ui.ScreenW/2, ui.ScreenH-20, ui.ScreenW-32, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
}

// pickSeat is seat i, or a zero seat that hovers nothing.
func pickSeat(p *view.PickModel, i int) view.PickSeat {
	if i >= 0 && i < len(p.Seats) {
		return p.Seats[i]
	}
	return view.PickSeat{Cursor: -1, Char: -1, Team: world.TeamNeutral}
}

// takenBy is the seat that locked 社畜 c, or -1.
func takenBy(p *view.PickModel, c int) int {
	for i, s := range p.Seats {
		if s.Locked && int(s.Char) == c {
			return i
		}
	}
	return -1
}

// pickCard is card i: the face, the job name, the role and 近戰/遠程
// badges; greyed with the picker's name once taken; your cursor in gold
// and your teammates' in their team colour (enemies' are not shown).
func (h *HUD) pickCard(l *ebiten.Image, p *view.PickModel, i int, me view.PickSeat) {
	r := cardRect(i)
	ch := kit.Get(kit.CharID(i))
	ui.Panel(l, r)
	fr := image.Rect(r.Min.X+(cardW-faceSz)/2, r.Min.Y+6, r.Min.X+(cardW+faceSz)/2, r.Min.Y+6+faceSz)
	by := takenBy(p, i)
	h.face(l, ch.ID, fr, ui.ColBevelLo, by >= 0)
	cx := float64(r.Min.X + cardW/2)
	nameCol := color.Color(ui.ColText)
	if by >= 0 {
		nameCol = ui.ColDisabled
	}
	h.text(l, ch.Name, cx, float64(r.Min.Y+64), cardW-8, ui.Style{Color: nameCol, Align: ui.AlignCenter})
	if by >= 0 { // the picker's name where the badges were
		s := p.Seats[by]
		band := image.Rect(r.Min.X+4, r.Min.Y+83, r.Max.X-4, r.Min.Y+83+tagH)
		ui.Fill(l, band, colFrame)
		h.text(l, s.Name, cx, float64(band.Min.Y+1), float64(band.Dx()-4), ui.Style{Color: colTeam[teamOf(s.Team)], Align: ui.AlignCenter})
	} else {
		h.badges(l, ch, r, false)
	}
	if p.Solo && ch.NeedsTeammate {
		mateBadge(l, r.Max.X-3-mateW, r.Min.Y+3)
	}
	for j, s := range p.Seats {
		if j == p.Me || s.Locked || int(s.Cursor) != i || s.Team != me.Team {
			continue
		}
		outline(l, r.Inset(2), 1, colTeam[teamOf(s.Team)])
	}
	if int(me.Cursor) == i && !me.Locked {
		outline(l, r.Inset(-2), 2, colGold)
	}
	if me.Locked && int(me.Char) == i {
		outline(l, r.Inset(-2), 2, colGold)
	}
}

// badges is the role and 近戰/遠程 tags at a card's foot.
func (h *HUD) badges(l *ebiten.Image, ch *kit.Char, r image.Rectangle, dim bool) {
	reach := StrRanged
	reachCol := color.RGBA{0x9a, 0xd0, 0xff, 0xff}
	if ch.Melee {
		reach, reachCol = StrMelee, color.RGBA{0xff, 0xb0, 0x70, 0xff}
	}
	role, rc := roleName[ch.Role], color.Color(ui.ColDim)
	if dim {
		reachCol, rc = ui.ColDisabled, ui.ColDisabled
	}
	cx, y := r.Min.X+cardW/2, r.Min.Y+83
	h.tag(l, role, cx-3, y, rc, true)
	h.tag(l, reach, cx+3, y, reachCol, false)
}

// tag is a small framed word in c; right puts its right edge on x, else
// its left edge.
func (h *HUD) tag(l *ebiten.Image, s string, x, y int, c color.Color, right bool) {
	face := ui.Font()
	w := int(ui.Width(face, s)) + 6
	if right {
		x -= w
	}
	r := image.Rect(x, y, x+w, y+tagH)
	ui.Fill(l, r, c)
	ui.Fill(l, r.Inset(1), colFrame)
	h.text(l, s, float64(x+3), float64(y+1), float64(w-4), ui.Style{Face: face, Color: c})
}

// outline is a frame t px wide just inside r.
func outline(l *ebiten.Image, r image.Rectangle, t int, c color.Color) {
	ui.Fill(l, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+t), c)
	ui.Fill(l, image.Rect(r.Min.X, r.Max.Y-t, r.Max.X, r.Max.Y), c)
	ui.Fill(l, image.Rect(r.Min.X, r.Min.Y, r.Min.X+t, r.Max.Y), c)
	ui.Fill(l, image.Rect(r.Max.X-t, r.Min.Y, r.Max.X, r.Max.Y), c)
}

// mateW, mateH are the 「需要隊友」 badge's size, 1x px: two heads on a
// small tag in a card's top-right corner, clear of the face.
const mateW, mateH = 15, 11

// mateBadge is the small mark on the card of a 社畜 that needs teammates
// (in a 1v1 random never gives it, design.md "Flow"): two people on a
// yellow-edged tag, its top-left at (x, y); the info line says the words.
func mateBadge(l *ebiten.Image, x, y int) {
	r := image.Rect(x, y, x+mateW, y+mateH)
	ui.Fill(l, r, colNeutral)
	ui.Fill(l, r.Inset(1), colFrame)
	for i, cx := range [2]float64{float64(x) + 5, float64(x) + 10} {
		c := color.Color(colNeutral)
		if i == 0 {
			c = ui.ColDim
		}
		rect(l, cx-1.5, float64(y)+2, 3, 3, c)
		rect(l, cx-2.5, float64(y)+6, 5, 3, c)
	}
}

// pickInfo is one line about the 社畜 you hover: its numbers at level 1,
// and in a 1v1 that it needs teammates (the badge's words).
func (h *HUD) pickInfo(l *ebiten.Image, p *view.PickModel, me view.PickSeat) {
	c := int(me.Cursor)
	if me.Locked {
		c = int(me.Char)
	}
	if c < 0 || c >= kit.NChars {
		return
	}
	ch := kit.Get(kit.CharID(c))
	reach := StrRanged
	if ch.Melee {
		reach = StrMelee
	}
	s := fmt.Sprintf(StrPickInfoFmt, ch.Name, roleName[ch.Role], reach, int(ch.HP), int(ch.Atk.Dmg), int(ch.Atk.Reach), int(ch.Speed))
	room := float64(ui.ScreenW - 2*gridX)
	if !p.Solo || !ch.NeedsTeammate {
		h.text(l, s, ui.ScreenW/2, infoY, room, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
		return
	}
	mate := "　" + StrNeedMate
	w, mw := ui.Width(ui.Font(), s), ui.Width(ui.Font(), mate)
	x := math.Round(ui.ScreenW/2 - (w+mw)/2)
	h.text(l, s, x, infoY, w, ui.Style{Color: ui.ColDim})
	h.text(l, mate, x+w, infoY, mw, ui.Style{Color: colNeutral})
}

// lineup is one team's panel: each of its players and their 社畜 once
// locked (your teammates' hovers shown dim), else 「選擇中」.
func (h *HUD) lineup(l *ebiten.Image, p *view.PickModel, t world.Team, me view.PickSeat) {
	half := (ui.ScreenW - 2*gridX - cardGap) / 2
	x0 := gridX + int(t)*(half+cardGap)
	r := image.Rect(x0, lineupY, x0+half, lineupY+lineupH)
	ui.Panel(l, r)
	h.text(l, teamName(t), float64(r.Min.X+10), float64(r.Min.Y+4), float64(half-20), ui.Style{Color: colTeam[t]})
	y := r.Min.Y + 22
	for j, s := range p.Seats {
		if s.Team != t {
			continue
		}
		fr := image.Rect(r.Min.X+10, y+1, r.Min.X+26, y+17)
		nameCol := color.Color(ui.ColText)
		if j == p.Me {
			nameCol = colGold
		}
		h.text(l, s.Name, float64(r.Min.X+32), float64(y+1), float64(half)*0.55-32, ui.Style{Color: nameCol})
		cx := float64(r.Min.X) + float64(half)*0.58
		switch {
		case s.Locked && s.Char >= 0:
			h.face(l, kit.CharID(s.Char), fr, colTeam[t], false)
			h.text(l, kit.Get(kit.CharID(s.Char)).Name, cx, float64(y+1), float64(r.Max.X)-cx-10, ui.Style{Color: ui.ColText})
		case s.Team == me.Team && s.Cursor >= 0 && int(s.Cursor) < kit.NChars:
			ui.Fill(l, fr, colTeamDim[t])
			h.text(l, fmt.Sprintf(StrHoverFmt, kit.Get(kit.CharID(s.Cursor)).Name), cx, float64(y+1), float64(r.Max.X)-cx-10, ui.Style{Color: ui.ColDisabled})
		default:
			ui.Fill(l, fr, colTeamDim[t])
			h.text(l, StrPicking, cx, float64(y+1), float64(r.Max.X)-cx-10, ui.Style{Color: ui.ColDisabled})
		}
		y += lineupRowH
	}
}

// roleName is what a role is called on the pick screen: the kit card's
// names, so a 社畜 is the same role on both.
var roleName = StrRoles
