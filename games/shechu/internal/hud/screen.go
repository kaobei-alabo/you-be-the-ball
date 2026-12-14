package hud

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// DrawScreen draws the screen HUD at 768x432 and puts it on dst k times
// larger with the nearest filter: in M1 the top bar (clock and phase), the
// bottom bar (your 社畜 and its HP) and a plain minimap (map.md section 10
// grows it from M2).
func (h *HUD) DrawScreen(dst *ebiten.Image, f *view.Frame, k int) {
	l := h.begin(dst, k)
	h.topBar(l, f)
	h.bottomBar(l, f)
	h.minimap(l, f)
	h.end(dst, l, k)
}

// begin is the 1x layer to draw on: dst itself at k = 1.
func (h *HUD) begin(dst *ebiten.Image, k int) *ebiten.Image {
	if k <= 1 {
		return dst
	}
	if h.layer == nil {
		h.layer = ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	}
	h.layer.Clear()
	return h.layer
}

// end puts the layer on dst k x k per pixel.
func (h *HUD) end(dst, l *ebiten.Image, k int) {
	if l == dst {
		return
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(float64(k), float64(k))
	dst.DrawImage(l, op)
}

// topBar is the clock and what the match is doing.
func (h *HUD) topBar(l *ebiten.Image, f *view.Frame) {
	ui.Fill(l, image.Rect(0, 0, ui.ScreenW, topBarH), colBar)
	ui.Fill(l, image.Rect(0, topBarH-1, ui.ScreenW, topBarH), colEdge)
	ui.Text(l, StrBlueTeam, 8, 7, ui.Style{Color: colTeam[0]})
	ui.Text(l, StrRedTeam, ui.ScreenW-8, 7, ui.Style{Color: colTeam[1], Align: ui.AlignRight})
	s := f.HUD.Clock / 10
	clock := fmt.Sprintf(StrMinutesFmt, s/60, s%60)
	ui.Text(l, clock+"  "+phaseName(f.Phase), ui.ScreenW/2, 7, ui.Style{Align: ui.AlignCenter})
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

// bottomBar is your 社畜's name and HP.
func (h *HUD) bottomBar(l *ebiten.Image, f *view.Frame) {
	ui.Fill(l, image.Rect(0, bottomY, miniX-2, ui.ScreenH), colBar)
	ui.Fill(l, image.Rect(0, bottomY, miniX-2, bottomY+1), colEdge)
	if f.Own < 0 {
		return
	}
	u := &f.Units[f.Own]
	ui.Text(l, charName(u.Char), 12, bottomY+8, ui.Style{Color: colGold})
	bar := image.Rect(12, bottomY+28, 212, bottomY+36)
	ui.Fill(l, bar, colHPLow)
	if u.MaxHP > 0 {
		w := bar.Dx() * int(max(0, min(u.HP, u.MaxHP))) / int(u.MaxHP)
		ui.Fill(l, image.Rect(bar.Min.X, bar.Min.Y, bar.Min.X+w, bar.Max.Y), colHP)
		ui.Text(l, fmt.Sprintf(StrHPFmt, u.HP, u.MaxHP), 220, bottomY+25, ui.Style{Color: ui.ColDim})
	}
}

// minimap is the static map, the camera's ground trapezoid and a dot per
// unit, your own in gold.
func (h *HUD) minimap(l *ebiten.Image, f *view.Frame) {
	r := image.Rect(miniX, miniY, miniX+miniW, miniY+miniH)
	ui.Fill(l, r.Inset(-1), colEdge)
	if h.mini == nil && h.miniSrc != nil {
		h.mini = ebiten.NewImageFromImage(h.miniSrc)
	}
	if h.mini != nil {
		op := &ebiten.DrawImageOptions{}
		b := h.mini.Bounds()
		op.GeoM.Scale(float64(miniW)/float64(b.Dx()), float64(miniH)/float64(b.Dy()))
		op.GeoM.Translate(miniX, miniY)
		l.DrawImage(h.mini, op)
	} else {
		ui.Fill(l, r, ui.ColPanel)
	}
	sub := l.SubImage(r).(*ebiten.Image)
	q := f.Mini.Frust
	for i := range q {
		a, b := miniPt(q[i]), miniPt(q[(i+1)%4])
		vector.StrokeLine(sub, a[0], a[1], b[0], b[1], 1, color.RGBA{0xff, 0xff, 0xff, 0xc0}, false)
	}
	for i := range f.Units {
		u := &f.Units[i]
		p := miniPt([2]float64{u.X, u.Y})
		c := colTeam[min(int(u.Team), 2)]
		if u.Mine {
			c = colGold
		}
		vector.FillRect(sub, p[0]-1.5, p[1]-1.5, 3, 3, c, false)
	}
}

// The minimap's size on the 1x screen.
const miniW, miniH = 128, 72

// miniPt is map point p on the 1x screen inside the minimap.
func miniPt(p [2]float64) [2]float32 {
	return [2]float32{float32(miniX + p[0]*miniW/world.WorldW), float32(miniY + p[1]*miniH/world.WorldH)}
}

// DrawLoading is the 「載入中」 card shown until the 3D world is ready:
// stage 0 while it is generated, 1 while it is uploaded, with done the
// share uploaded.
func (h *HUD) DrawLoading(dst *ebiten.Image, stage int, done float64, k int) {
	l := h.begin(dst, k)
	ui.Fill(l, l.Bounds(), ui.ColBack)
	r := image.Rect(ui.ScreenW/2-140, ui.ScreenH/2-44, ui.ScreenW/2+140, ui.ScreenH/2+44)
	ui.Panel(l, r)
	ui.Text(l, StrLoading, ui.ScreenW/2, float64(r.Min.Y+12), ui.Style{Face: ui.Title(), Align: ui.AlignCenter})
	sub := StrLoadWorld
	if stage > 0 {
		sub = StrLoadUpload
	}
	ui.Text(l, sub, ui.ScreenW/2, float64(r.Min.Y+46), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	bar := image.Rect(r.Min.X+20, r.Max.Y-14, r.Max.X-20, r.Max.Y-10)
	ui.Fill(l, bar, colHPLow)
	ui.Fill(l, image.Rect(bar.Min.X, bar.Min.Y, bar.Min.X+int(float64(bar.Dx())*max(0, min(done, 1))), bar.Max.Y), colGold)
	h.end(dst, l, k)
}

// DrawResult draws the result card: who won, or the lights-out draw.
func (h *HUD) DrawResult(dst *ebiten.Image, r rules.Result, k int) {
	l := h.begin(dst, k)
	ui.Dim(l)
	box := image.Rect(ui.ScreenW/2-180, ui.ScreenH/2-60, ui.ScreenW/2+180, ui.ScreenH/2+60)
	ui.Panel(l, box)
	line, col := StrDraw, color.Color(ui.ColText)
	switch r.Winner {
	case "blue":
		line, col = fmt.Sprintf(StrWinFmt, StrBlueTeam), colTeam[0]
	case "red":
		line, col = fmt.Sprintf(StrWinFmt, StrRedTeam), colTeam[1]
	}
	ui.Text(l, line, ui.ScreenW/2, float64(box.Min.Y+24), ui.Style{Face: ui.Title(), Color: col, Align: ui.AlignCenter})
	ui.Text(l, StrResultSub, ui.ScreenW/2, float64(box.Max.Y-30), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.end(dst, l, k)
}

// DrawLoadFailed is the card shown when the 3D world could not be made or
// uploaded: the match goes on without a picture, so say so plainly rather
// than show a result card in the middle of play.
func (h *HUD) DrawLoadFailed(dst *ebiten.Image, k int) {
	l := h.begin(dst, k)
	ui.Fill(l, l.Bounds(), ui.ColBack)
	r := image.Rect(ui.ScreenW/2-160, ui.ScreenH/2-36, ui.ScreenW/2+160, ui.ScreenH/2+36)
	ui.Panel(l, r)
	ui.Text(l, StrLoadFailed, ui.ScreenW/2, float64(r.Min.Y+12), ui.Style{Face: ui.Title(), Align: ui.AlignCenter})
	ui.Text(l, StrLoadHint, ui.ScreenW/2, float64(r.Min.Y+46), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.end(dst, l, k)
}

// DrawNoResult is the card for a result that cannot be read.
func (h *HUD) DrawNoResult(dst *ebiten.Image, k int) {
	l := h.begin(dst, k)
	ui.Dim(l)
	ui.Text(l, StrNoResult, ui.ScreenW/2, ui.ScreenH/2, ui.Style{Align: ui.AlignCenter})
	h.end(dst, l, k)
}
