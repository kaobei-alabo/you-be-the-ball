package hud

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The pick screen's side panel (the hovered 社畜 on the studio's
// turntable over its kit in short), the team line-ups under the grid, and
// the Lineup's own screen: both teams' 社畜 side by side in the studio.

// The side panel's rows (1x px).
const (
	sideBottom = lineupY - 8
	sideNameY  = gridY + sideStageH + 2
	sideMovesY = sideNameY + 30
	sideMoveH  = 15
	sideMoveCD = 52 // the cooldowns' column, from the panel's right
)

// pickSide is the side panel: the stage (the screen draws the studio's
// turntable on it; until the close-up models are ready, the name card
// large), then the hovered 社畜's name, role and reach, and its attack
// and three abilities with their keys and cooldowns.
func (h *HUD) pickSide(l *ebiten.Image, p *view.PickModel, me view.PickSeat) {
	r := image.Rect(sideX, gridY, sideX+sideW, sideBottom)
	ui.Panel(l, r)
	c := hovered(me)
	if c < 0 {
		h.text(l, StrPickHover, float64(r.Min.X+r.Dx()/2), float64(pickStageR.Min.Y+pickStageR.Dy()/2-6), float64(r.Dx()-16),
			ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
		return
	}
	ch := kit.Get(kit.CharID(c))
	if h.studio == nil {
		fr := image.Rect(0, 0, 2*faceSz, 2*faceSz).Add(image.Pt(pickStageR.Min.X+(pickStageR.Dx()-2*faceSz)/2, pickStageR.Min.Y+(pickStageR.Dy()-2*faceSz)/2))
		h.face(l, ch.ID, fr, ui.ColBevelLo, false)
	}
	x0, x1 := float64(r.Min.X+10), float64(r.Max.X-10)
	tw := min(ui.Width(ui.Title(), ch.Name), float64(r.Dx())-110)
	h.text(l, ch.Name, x0, sideNameY, tw, ui.Style{Face: ui.Title(), Color: colGold})
	reach, rc := StrRanged, color.Color(colRanged)
	if ch.Melee {
		reach, rc = StrMelee, colMelee
	}
	rw := ui.Width(ui.Font(), reach)
	h.text(l, reach, x1, sideNameY+10, rw, ui.Style{Color: rc, Align: ui.AlignRight})
	h.text(l, roleName[ch.Role]+"．", x1-rw, sideNameY+10, 60, ui.Style{Color: ui.ColDim, Align: ui.AlignRight})
	y := float64(sideMovesY)
	h.sideMove(l, r, y, ui.KeyConfirm, ch.Atk.Name, "")
	for k := range 3 {
		ab := &ch.Ab[k]
		y += sideMoveH
		h.sideMove(l, r, y, slotKeys[k][0], ab.Name, fmt.Sprintf(StrSideCDFmt, int(ab.CD)))
	}
}

// sideMove is one line of the side panel's kit: the key, the move's name
// and its cooldown.
func (h *HUD) sideMove(l *ebiten.Image, r image.Rectangle, y float64, key, name, cd string) {
	x0 := float64(r.Min.X + 10)
	kw := ui.Width(ui.Font(), key)
	h.text(l, key, x0, y, kw, ui.Style{Color: ui.ColDim})
	nx := x0 + max(kw, 12) + 6
	room := float64(r.Max.X-sideMoveCD) - nx - 4
	h.text(l, name, nx, y, room, ui.Style{Color: ui.ColText})
	if cd != "" {
		h.text(l, cd, float64(r.Max.X-10), y, sideMoveCD-14, ui.Style{Color: ui.ColDim, Align: ui.AlignRight})
	}
}

// lineup is one team's panel: each of its players and their 社畜 once
// locked (your teammates' hovers shown dim), else 「選擇中」.
func (h *HUD) lineup(l *ebiten.Image, p *view.PickModel, t world.Team, me view.PickSeat) {
	half := (ui.ScreenW - 2*gridX - cardGap*2) / 2
	x0 := gridX + int(t)*(half+cardGap*2)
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
		room := float64(r.Max.X) - cx - 10
		switch {
		case s.Locked && s.Char >= 0:
			h.face(l, kit.CharID(s.Char), fr, colTeam[t], false)
			h.text(l, kit.Get(kit.CharID(s.Char)).Name, cx, float64(y+1), room, ui.Style{Color: ui.ColText})
		case s.Team == me.Team && s.Cursor >= 0 && int(s.Cursor) < kit.NChars:
			ui.Fill(l, fr, colTeamDim[t])
			h.text(l, fmt.Sprintf(StrHoverFmt, kit.Get(kit.CharID(s.Cursor)).Name), cx, float64(y+1), room, ui.Style{Color: ui.ColDisabled})
		default:
			ui.Fill(l, fr, colTeamDim[t])
			h.text(l, StrPicking, cx, float64(y+1), room, ui.Style{Color: ui.ColDisabled})
		}
		y += lineupRowH
	}
}

// lineupScreen is the Lineup: the title, both team names over the
// studio's line-up (blue's on the left), and the team panels under it.
func (h *HUD) lineupScreen(l *ebiten.Image, p *view.PickModel) {
	me := pickSeat(p, p.Me)
	h.text(l, StrLineupTitle, float64(gridX), 10, 360, ui.Style{Face: ui.Title()})
	stage := lineupStageR.Inset(-4)
	ui.Panel(l, image.Rect(stage.Min.X, gridY, stage.Max.X, stage.Max.Y))
	cx := float64(stage.Min.X + stage.Dx()/2)
	half := float64(stage.Dx())/2 - 40
	h.text(l, teamName(world.TeamBlue), cx-30, gridY+8, half, ui.Style{Color: colTeam[world.TeamBlue], Align: ui.AlignRight})
	h.text(l, StrVersus, cx, gridY+8, 40, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.text(l, teamName(world.TeamRed), cx+30, gridY+8, half, ui.Style{Color: colTeam[world.TeamRed]})
	if h.studio == nil { // the close-up models are not ready: the faces
		h.lineupFaces(l, p)
	}
	for t := world.TeamBlue; t <= world.TeamRed; t++ {
		h.lineup(l, p, t, me)
	}
	hint := StrLineupHint
	if h.practice != "" {
		hint += "　" + h.practice
	}
	h.text(l, hint, ui.ScreenW/2, ui.ScreenH-20, ui.ScreenW-32, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
}

// lineupFaces stands in for the studio's line-up: each locked 社畜's face
// (lineupFaceRects), blue's left of the middle and red's right, each team
// in seat order from left to right as the panels under it list them (and
// as the studio stands them).
func (h *HUD) lineupFaces(l *ebiten.Image, p *view.PickModel) {
	rects := lineupFaceRects(p.Seats)
	for i, seat := range p.Seats {
		if !rects[i].Empty() {
			h.face(l, kit.CharID(seat.Char), rects[i], colTeam[seat.Team], false)
		}
	}
}

// lineupFaceRects is where each locked seat's face goes on the line-up
// stage (empty for the others): twice the face size, or smaller when a
// team of three would not fit its half of the stage, so the outermost
// faces never run off the panel.
func lineupFaceRects(seats []view.PickSeat) []image.Rectangle {
	const mid, gap = 30, 12 // px from the middle (VS) to the first face; between faces
	var at, n [2]int
	for _, seat := range seats {
		if seat.Team <= world.TeamRed && seat.Char >= 0 {
			n[seat.Team]++
		}
	}
	most := max(n[0], n[1], 1)
	s := min(2*faceSz, (lineupStageR.Dx()/2-mid-gap)/most-gap, lineupStageR.Dy())
	cy := lineupStageR.Min.Y + (lineupStageR.Dy()-s)/2
	cx := lineupStageR.Min.X + lineupStageR.Dx()/2
	out := make([]image.Rectangle, len(seats))
	for j, seat := range seats {
		if seat.Team > world.TeamRed || seat.Char < 0 {
			continue
		}
		i := at[seat.Team]
		at[seat.Team]++
		x := cx + mid + i*(s+gap)
		if seat.Team == world.TeamBlue {
			x = cx - mid - s - (n[seat.Team]-1-i)*(s+gap)
		}
		out[j] = image.Rect(x, cy, x+s, cy+s)
	}
	return out
}
