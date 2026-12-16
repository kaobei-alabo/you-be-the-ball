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

// The pick screen (1x px): the title and the countdown; the 7 x 2 grid of
// cards on the left; beside it the hovered 社畜 turning in the studio over
// its kit; under the grid a line about it; both teams' line-ups; the keys.
const (
	cardW, cardH = 66, 104
	cardGap      = 4
	gridX        = 10
	gridY        = 44
	faceSz       = 56
	faceTop      = 4 // the face's top inside its card
	gridW        = 7*cardW + 6*cardGap
	sideX        = gridX + gridW + 8 // the side panel: stage and kit
	sideW        = ui.ScreenW - gridX - sideX
	sideStageH   = 160 // the turntable's height inside the panel
	infoY        = gridY + 2*cardH + cardGap + 10
	lineupY      = 306
	lineupH      = 96
	lineupRowH   = 22
)

// cardRect is where card i is.
func cardRect(i int) image.Rectangle {
	x := gridX + (i%view.PickCols)*(cardW+cardGap)
	y := gridY + (i/view.PickCols)*(cardH+cardGap)
	return image.Rect(x, y, x+cardW, y+cardH)
}

// faceRect is the portrait's place on card r.
func faceRect(r image.Rectangle) image.Rectangle {
	x := r.Min.X + (cardW-faceSz)/2
	return image.Rect(x, r.Min.Y+faceTop, x+faceSz, r.Min.Y+faceTop+faceSz)
}

// pickScreen draws the whole pick screen (or, in the Lineup, the
// line-up).
func (h *HUD) pickScreen(l *ebiten.Image, p *view.PickModel) {
	ui.Fill(l, l.Bounds(), ui.ColBack)
	if p.Lineup {
		h.lineupScreen(l, p)
		return
	}
	h.text(l, StrPickTitle, float64(gridX), 10, 360, ui.Style{Face: ui.Title()})
	h.timer(l, p.Left)
	me := pickSeat(p, p.Me)
	for i := range kit.NChars {
		h.pickCard(l, p, i, me)
	}
	h.pickSide(l, p, me)
	h.pickInfo(l, p, me)
	for t := world.TeamBlue; t <= world.TeamRed; t++ {
		h.lineup(l, p, t, me)
	}
	h.text(l, ui.Hints(ui.Hint{Key: ui.KeyMove, Does: StrHintMove}, ui.Hint{Key: ui.KeyConfirm, Does: StrHintLock}),
		ui.ScreenW/2, ui.ScreenH-20, ui.ScreenW-32, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
}

// timer is the seconds left to pick, red over the last five.
func (h *HUD) timer(l *ebiten.Image, left float64) {
	n := int(math.Ceil(max(left, 0)))
	col := color.Color(colGold)
	if n <= 5 {
		col = colAlarm
	}
	rx := float64(ui.ScreenW - gridX)
	h.text(l, fmt.Sprint(n), rx-20, 8, 60, ui.Style{Face: ui.Title(), Color: col, Align: ui.AlignRight})
	h.text(l, StrSeconds, rx, 20, 20, ui.Style{Color: ui.ColDim, Align: ui.AlignRight})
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
// tags; greyed with the picker's name once taken; your cursor in gold
// and your teammates' in their team colour (enemies' are not shown).
func (h *HUD) pickCard(l *ebiten.Image, p *view.PickModel, i int, me view.PickSeat) {
	r := cardRect(i)
	ch := kit.Get(kit.CharID(i))
	ui.Panel(l, r)
	by := takenBy(p, i)
	mine := by >= 0 && by == p.Me // yours stays bright: only others' picks are greyed
	h.face(l, ch.ID, faceRect(r), ui.ColBevelLo, by >= 0 && !mine)
	cx := float64(r.Min.X + cardW/2)
	nameCol := color.Color(ui.ColText)
	if by >= 0 && !mine {
		nameCol = ui.ColDisabled
	}
	h.text(l, ch.Name, cx, float64(r.Min.Y+faceTop+faceSz+3), cardW-6, ui.Style{Color: nameCol, Align: ui.AlignCenter})
	tagY := r.Max.Y - tagH - 5
	if by >= 0 { // the picker's name where the tags were
		s := p.Seats[by]
		band := image.Rect(r.Min.X+3, tagY, r.Max.X-3, tagY+tagH)
		ui.Fill(l, band, colFrame)
		name, col := s.Name, color.Color(colTeam[teamOf(s.Team)])
		if mine {
			name, col = StrPickedMine, colGold
		}
		h.text(l, name, cx, float64(band.Min.Y+1), float64(band.Dx()-4), ui.Style{Color: col, Align: ui.AlignCenter})
	} else {
		h.badges(l, ch, r, tagY)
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
	if (int(me.Cursor) == i && !me.Locked) || (me.Locked && int(me.Char) == i) {
		outline(l, r.Inset(-2), 2, colGold)
	} else if me.Cursor < 0 && !me.Locked && me.Team != world.TeamNeutral && i == firstFree(p) {
		outline(l, r.Inset(-2), 1, fade(colGold, 0.6)) // where your first press puts the cursor
	}
}

// firstFree is the first card nobody has locked, where the sim puts a
// seat's cursor on its first press (sim pickPress), or -1.
func firstFree(p *view.PickModel) int {
	for c := range kit.NChars {
		if takenBy(p, c) < 0 {
			return c
		}
	}
	return -1
}

// badges is the role and 近戰/遠程 tags at a card's foot, side by side.
func (h *HUD) badges(l *ebiten.Image, ch *kit.Char, r image.Rectangle, y int) {
	reach, reachCol := StrRanged, color.Color(colRanged)
	if ch.Melee {
		reach, reachCol = StrMelee, colMelee
	}
	cx := r.Min.X + cardW/2
	h.tag(l, roleName[ch.Role], cx-1, y, ui.ColDim, true)
	h.tag(l, reach, cx+1, y, reachCol, false)
}

// The 近戰 and 遠程 tags' colours.
var (
	colMelee  = color.RGBA{0xff, 0xb0, 0x70, 0xff}
	colRanged = color.RGBA{0x9a, 0xd0, 0xff, 0xff}
)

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
// small tag in a card's top-right corner, over the portrait's backdrop
// and clear of the face.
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

// hovered is the 社畜 your seat shows: the locked one, else the cursor's,
// else -1.
func hovered(me view.PickSeat) int {
	c := int(me.Cursor)
	if me.Locked {
		c = int(me.Char)
	}
	if c < 0 || c >= kit.NChars {
		return -1
	}
	return c
}

// pickInfo is one line under the grid about the 社畜 you hover: its
// numbers at level 1, and in a 1v1 that it needs teammates (the badge's
// words).
func (h *HUD) pickInfo(l *ebiten.Image, p *view.PickModel, me view.PickSeat) {
	c := hovered(me)
	if c < 0 {
		return
	}
	ch := kit.Get(kit.CharID(c))
	s := fmt.Sprintf(StrPickInfoFmt, int(ch.HP), int(ch.Atk.Dmg), int(ch.Atk.Reach), int(ch.Speed))
	cx, room := float64(gridX+gridW/2), float64(gridW)
	if !p.Solo || !ch.NeedsTeammate {
		h.text(l, s, cx, infoY, room, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
		return
	}
	mate := "　" + StrNeedMate
	w, mw := ui.Width(ui.Font(), s), ui.Width(ui.Font(), mate)
	x := math.Round(cx - (w+mw)/2)
	h.text(l, s, x, infoY, w, ui.Style{Color: ui.ColDim})
	h.text(l, mate, x+w, infoY, mw, ui.Style{Color: colNeutral})
}

// roleName is what a role is called on the pick screen: the kit card's
// names, so a 社畜 is the same role on both.
var roleName = StrRoles
