package hud

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The announcements over the world view: the 15:00 末班捷運 train crossing
// its top, the alert line under the top bar, the 20:00 大樓熄燈 notice, and
// the Ending's banner and result card.

// The train strip's place and look (1x px).
const (
	trainY    = worldY0 + 3
	trainH    = 18
	carW      = 64
	carGap    = 4
	alertY    = worldY0 + 6
	alertBelo = trainY + trainH + 4 // the alert line while the train passes
	countY    = 120                 // the top of the 3-2-1's plate
)

// notices draws the train and the alert line (not when covered: the kit
// card or the big map is up).
func (h *HUD) notices(l *ebiten.Image, f *view.Frame, covered bool) {
	y := float64(alertY)
	if t := f.HUD.Train; t > 0 {
		h.train(l, float64(t))
		y = alertBelo
	}
	if !covered {
		h.alertLine(l, f, y)
	}
	if t := f.HUD.LightOff; t > 0 && (f.End == nil || f.End.T < view.EndGlideSecs) {
		h.lightsOut(l, float64(t))
	}
	if !inCountdown(f) { // the 3-2-1 has its own screen (countdown.go)
		h.countdown(l, f)
	}
}

// alertLine is the newest alert, one at a time, centred under the top
// bar at y (map.md section 10): its words on a thin dark strip, after a
// small marker of what it is about (the building's pip in its team's
// colour, crossed out once fallen; the train; the clock), so it reads at
// a glance and covers little of the fight.
func (h *HUD) alertLine(l *ebiten.Image, f *view.Frame, y float64) {
	var a *view.Alert
	for i := range f.Alerts {
		if f.Alerts[i].Text != "" && f.Alerts[i].Alpha > 0 {
			a = &f.Alerts[i] // newest last
		}
	}
	if a == nil {
		return
	}
	face := ui.Font()
	tw := min(ui.Width(face, a.Text), alertMaxW)
	lh := ui.LineHeight(face)
	mark := float64(alertMarkW)
	if a.Kind == view.AlertLine {
		mark = 0
	}
	w := tw + mark + 12
	x0 := math.Round(ui.ScreenW/2 - w/2)
	al := min(a.Alpha, 1)
	rect(l, x0, y-2, w, lh+4, fade(colFrame, 0.6*al)) // see-through: the fight shows under it
	h.alertMark(l, a, x0+6, y+1, lh-2, al)
	h.text(l, a.Text, x0+6+mark, y, tw, ui.Style{Color: fade(colNeutral, al), Shadow: true})
}

// The alert line's widest words and its marker's room (1x px).
const (
	alertMaxW  = 420
	alertMarkW = 16
)

// alertMark is alert a's marker in an s px square at (x, y).
func (h *HUD) alertMark(l *ebiten.Image, a *view.Alert, x, y, s float64, al float32) {
	switch a.Kind {
	case view.AlertBldgHit, view.AlertBldgDown, view.AlertUnlock:
		if a.Bldg < 0 || a.Bldg >= len(h.theWorld().Buildings) {
			return
		}
		t := h.theWorld().Buildings[a.Bldg].Team
		r := image.Rect(int(x+2), int(y), int(x+s-2), int(y+s))
		ui.Fill(l, r.Inset(-1), colFrame)
		ui.Fill(l, r, fade(colTeam[teamOf(t)], al))
		switch a.Kind {
		case view.AlertBldgDown:
			crossOut(l, r, colFrame)
		case view.AlertBldgHit:
			vector.StrokeRect(l, float32(r.Min.X)-2.5, float32(r.Min.Y)-2.5, float32(r.Dx())+5, float32(r.Dy())+5, 1, fade(colNeutral, al), false)
		}
	case view.AlertTrain:
		rect(l, x, y+2, s, s-5, fade(colTrain, al))
		rect(l, x+2, y+4, s-4, 3, fade(colNeutral, al))
		rect(l, x, y+s-4, s, 2, fade(colOrange, al))
	case view.AlertLights, view.AlertLevel:
		vector.FillCircle(l, float32(x+s/2), float32(y+s/2), float32(s/2), fade(colNeutral, al), true)
		vector.StrokeLine(l, float32(x+s/2), float32(y+s/2), float32(x+s/2), float32(y+2), 1.5, fade(colFrame, al), true)
		vector.StrokeLine(l, float32(x+s/2), float32(y+s/2), float32(x+s-3), float32(y+s/2), 1.5, fade(colFrame, al), true)
	}
}

// countdown is the 3-2-1 in big gold digits over the middle of the world
// view, then 「開工！」 as the fight begins.
func (h *HUD) countdown(l *ebiten.Image, f *view.Frame) {
	s := ""
	switch {
	case f.HUD.Count > 0 && int(f.HUD.Count) < len(digits):
		s = digits[f.HUD.Count]
	case f.HUD.Go:
		s = StrGo
	default:
		return
	}
	if h.bigFace == nil {
		h.bigFace = ui.Scaled(ui.Title(), 2) // a pixel font stays crisp at whole multiples
	}
	w, lh := ui.Width(h.bigFace, s)+32, ui.LineHeight(h.bigFace)
	r := image.Rect(ui.ScreenW/2-int(w)/2, countY, ui.ScreenW/2+int(w)/2, countY+int(lh)+8)
	ui.Panel(l, r)
	h.text(l, s, ui.ScreenW/2, float64(r.Min.Y+4), w, ui.Style{Face: h.bigFace, Color: colGold, Align: ui.AlignCenter, Shadow: true})
}

// train is the 末班捷運: a strip of lit carriages running right to left
// across the top of the world view, t of the way across.
func (h *HUD) train(l *ebiten.Image, t float64) {
	length := float64(trainCars*(carW+carGap) + 24)
	x0 := float64(ui.ScreenW) - t*(float64(ui.ScreenW)+length)
	var nose vector.Path // the cab, nose to the left
	nose.MoveTo(float32(x0), float32(trainY+trainH))
	nose.LineTo(float32(x0+10), float32(trainY))
	nose.LineTo(float32(x0+24), float32(trainY))
	nose.LineTo(float32(x0+24), float32(trainY+trainH))
	nose.Close()
	fillPath(l, &nose, colTrain)
	rect(l, x0+10, trainY+3, 10, 6, colNeutral)
	rect(l, x0+4, trainY+trainH-4, 20, 2, colOrange)
	for c := range trainCars {
		x := x0 + 24 + carGap + float64(c*(carW+carGap))
		rect(l, x, trainY, carW, trainH, colTrain)
		rect(l, x, trainY+trainH-4, carW, 2, colOrange) // the line colour
		if c == 0 {                                     // the first carriage carries the sign
			h.text(l, StrLastTrain, x+carW/2, trainY, carW-4, ui.Style{Color: colNeutral, Align: ui.AlignCenter})
			continue
		}
		for w := range 5 {
			rect(l, x+4+float64(w*12), trainY+3, 9, 7, colNeutral)
		}
	}
}

var colTrain = color.RGBA{0x2c, 0x30, 0x3c, 0xff}

// endPanelY is the top of the Ending's banner and the lights-out notice
// (1x px): high, under the top bar, so the falling 總公司 and the 社畜
// round the middle of the view stay in sight (the look review of M7).
const endPanelY = worldY0 + 8

// lightsOut is the 大樓熄燈 notice of 20:00, age t seconds: the screen
// darkens as the lights go out, and the title says why the match ended.
func (h *HUD) lightsOut(l *ebiten.Image, t float64) {
	a := min(t/1.0, 1) * 0.55
	rect(l, 0, worldY0, ui.ScreenW, bottomY-worldY0, color.RGBA{0, 0, 0, uint8(255 * a)})
	r := image.Rect(ui.ScreenW/2-170, endPanelY, ui.ScreenW/2+170, endPanelY+76)
	ui.Panel(l, r)
	h.text(l, StrLightsOut, ui.ScreenW/2, float64(r.Min.Y+10), float64(r.Dx()-16), ui.Style{Face: ui.Title(), Color: colNeutral, Align: ui.AlignCenter})
	h.text(l, StrLightsSub, ui.ScreenW/2, float64(r.Min.Y+50), float64(r.Dx()-16), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
}

// ending is the Ending: the banner during the end glide (the lights-out
// notice has its own), then the result card.
func (h *HUD) ending(l *ebiten.Image, f *view.Frame, e *view.EndModel) {
	if e.T < view.EndGlideSecs {
		if e.Reason != rules.EndLights {
			h.endBanner(l, e)
		}
		return
	}
	card := e.Card
	if card == nil {
		card = &view.ResultCard{Winner: winnerOf(e), Reason: e.Reason, MVP: -1, Me: -1}
	}
	h.card(l, card, StrResultWait)
	if h.studio == nil { // the close-up model is not loaded: the portrait
		h.mvpFace(l, card)
	}
}

// winnerOf is the Ending's winner, from the losing team.
func winnerOf(e *view.EndModel) world.Team {
	switch world.Team(e.Loser) {
	case world.TeamBlue:
		return world.TeamRed
	case world.TeamRed:
		return world.TeamBlue
	}
	return world.TeamNeutral
}

// endBanner is the line over the end glide: whose 總公司 fell, who
// forfeited, or the draw.
func (h *HUD) endBanner(l *ebiten.Image, e *view.EndModel) {
	line, col := StrDraw, color.Color(ui.ColText)
	if lt := world.Team(e.Loser); lt <= world.TeamRed {
		name := teamName(lt)
		line, col = fmt.Sprintf(StrHQDownFmt, name), colTeam[lt]
		if e.Reason == rules.EndForfeit {
			line = fmt.Sprintf(StrForfeitFmt, name)
		}
	}
	a := min(e.T/0.4, 1)
	y := endPanelY + 12 - 12*(1-a)
	r := image.Rect(ui.ScreenW/2-200, int(y), ui.ScreenW/2+200, int(y)+48)
	ui.Panel(l, r)
	h.text(l, line, ui.ScreenW/2, float64(r.Min.Y+8), float64(r.Dx()-16), ui.Style{Face: ui.Title(), Color: col, Align: ui.AlignCenter})
}

// teamName is a team's company name.
func teamName(t world.Team) string {
	if t == world.TeamRed {
		return StrRedTeam
	}
	return StrBlueTeam
}
