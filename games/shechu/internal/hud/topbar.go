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

// topBar is map.md's top bar: each team's name, its seven building pips
// and its kills, blue from the left and red mirrored from the right, the
// two 總公司 pips nearest the clock in the middle.
func (h *HUD) topBar(l *ebiten.Image, f *view.Frame) {
	ui.Fill(l, image.Rect(0, 0, ui.ScreenW, topBarH), colBar)
	ui.Fill(l, image.Rect(0, topBarH-1, ui.ScreenW, topBarH), colEdge)
	for t := world.TeamBlue; t <= world.TeamRed; t++ {
		h.teamSide(l, f, t)
	}
	h.clock(l, f)
}

// mirror is x on blue's side, or its mirror for red's.
func mirror(t world.Team, x int) int {
	if t == world.TeamRed {
		return ui.ScreenW - x
	}
	return x
}

// teamSide is one team's name, pips and kill box.
func (h *HUD) teamSide(l *ebiten.Image, f *view.Frame, t world.Team) {
	name, align := StrBlueTeam, ui.AlignLeft
	if t == world.TeamRed {
		name, align = StrRedTeam, ui.AlignRight
	}
	x := float64(mirror(t, 6))
	h.text(l, name, x, 6, teamNameW, ui.Style{Color: colTeam[t], Align: align})
	if f.HUD.Team == t {
		w := int(min(ui.Width(nil, name), teamNameW))
		x0 := 6
		if t == world.TeamRed {
			x0 = ui.ScreenW - 6 - w
		}
		ui.Fill(l, image.Rect(x0, 23, x0+w, 25), colGold) // your team
	}
	for i := range world.NBuildings {
		h.pip(l, f.Bldg[int(t)*world.NBuildings+i], t, i)
	}
	kx := killsX0
	if t == world.TeamRed {
		kx = ui.ScreenW - killsX0 - killsW
	}
	r := image.Rect(kx, 4, kx+killsW, 24)
	ui.Panel(l, r)
	h.text(l, fmt.Sprint(f.HUD.Kills[t]), float64(kx+killsW/2), 6, killsW-4, ui.Style{Color: colTeam[t], Align: ui.AlignCenter})
}

// pip is building i of team t in the top bar: standing (filled, the HP
// lost shaded from the top), locked (dark with a padlock), or fallen
// (dimmed, crossed out). The 總公司 is the taller last one.
func (h *HUD) pip(l *ebiten.Image, b view.BldShow, t world.Team, i int) {
	w, hh := pipW, pipH
	x := pipX0 + i*pipStep
	if i == world.NBuildings-1 {
		w, hh = hqPipW, hqPipH
		x += 2
	}
	if t == world.TeamRed {
		x = ui.ScreenW - x - w
	}
	y := 5 + hqPipH - hh // standing on one line
	r := image.Rect(x, y, x+w, y+hh)
	ui.Fill(l, r.Inset(-1), colFrame)
	switch {
	case b.Fallen():
		ui.Fill(l, r, colFallen)
		crossOut(l, r, colFrame)
	case b.Locked:
		ui.Fill(l, r, colTeamDim[t])
		padlock(l, float64(r.Min.X+(w-7)/2), float64(r.Min.Y+(hh-8)/2), 1, ui.ColDim)
	default:
		ui.Fill(l, r, colTeam[t])
		lost := int(float64(hh) * (1 - float64(max(0, min(b.HP, 1)))))
		ui.Fill(l, image.Rect(x, y, x+w, y+lost), colTeamDim[t])
		for wy := max(y+lost, y+2); wy < y+hh-2; wy += 3 { // lit windows
			for wx := x + 2; wx < x+w-2; wx += 3 {
				ui.Fill(l, image.Rect(wx, wy, wx+2, wy+2), color.RGBA{0xf4, 0xf0, 0xd8, 0xff})
			}
		}
	}
}

// crossOut draws an X across r, one pixel wide.
func crossOut(l *ebiten.Image, r image.Rectangle, c color.Color) {
	n := min(r.Dx(), r.Dy())
	for i := range n {
		ui.Fill(l, image.Rect(r.Min.X+i*r.Dx()/n, r.Min.Y+i*r.Dy()/n, r.Min.X+i*r.Dx()/n+1, r.Min.Y+i*r.Dy()/n+1), c)
		ui.Fill(l, image.Rect(r.Max.X-1-i*r.Dx()/n, r.Min.Y+i*r.Dy()/n, r.Max.X-i*r.Dx()/n, r.Min.Y+i*r.Dy()/n+1), c)
	}
}

// clock is the match clock in the middle, and under it what the clock
// means: white until 14:00, orange with the 末班捷運 countdown, red from
// 15:00, and the 熄燈 countdown from 19:00. Before the fight it names the
// phase.
func (h *HUD) clock(l *ebiten.Image, f *view.Frame) {
	s := int(f.HUD.Clock) / 10
	main, sub, col := fmt.Sprintf(StrMinutesFmt, s/60, s%60), "", color.Color(ui.ColText)
	c := int(f.HUD.Clock)
	switch {
	case f.Phase < rules.PhaseFight:
		main, sub = phaseName(f.Phase), ""
	case c >= view.ClockLights:
		sub, col = StrLightsOut, colAlarm
	case c >= view.ClockLightWarn:
		left := (view.ClockLights - c + 9) / 10
		sub, col = fmt.Sprintf(StrLightWarnFmt, left/60, left%60), colAlarm
	case c >= view.ClockTrain:
		sub, col = StrLastTrain, colAlarm
	case c >= view.ClockTrainWarn:
		left := (view.ClockTrain - c + 9) / 10
		sub, col = fmt.Sprintf(StrTrainWarnFmt, left/60, left%60), colOrange
	}
	if f.Phase == rules.PhaseEnding {
		sub = StrEnding
	}
	if sub != "" {
		main += "　" + sub
	}
	const room = 320 // between the kill boxes
	h.text(l, main, ui.ScreenW/2, 6, room, ui.Style{Color: col, Align: ui.AlignCenter})
}

// phaseName is what the top bar calls a phase.
func phaseName(p rules.Phase) string {
	switch p {
	case rules.PhaseGather, rules.PhasePick, rules.PhaseLineup:
		return StrGather
	case rules.PhaseCountdown:
		return StrCountdown
	case rules.PhaseFight:
		return StrFight
	}
	return StrEnding
}
