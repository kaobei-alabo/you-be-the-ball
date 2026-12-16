package hud

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// DrawScreen draws the screen HUD at 768x432 and puts it on dst k times
// larger with the nearest filter (map.md section 10): the pick grid while
// the Frame carries one; else the top bar, the bottom bar, the minimap,
// the edge arrows, the area plate, the 15:00 train and the alert line,
// and in the Ending the 大樓熄燈 notice or the end banner, then the result
// card; and while X is held the kit card, beside the big map (M5).
func (h *HUD) DrawScreen(dst *ebiten.Image, f *view.Frame, k int) {
	l := h.begin(dst, k)
	if f.Pick != nil {
		h.pickScreen(l, f.Pick)
		h.end(dst, l, k)
		h.stageOn(dst, pickStage(f.Pick), k)
		return
	}
	h.topBar(l, f)
	h.bottomBar(l, f)
	h.minimap(l, f)
	count := inCountdown(f)
	covered := count || f.HUD.Map || (f.HUD.Card && f.HUD.Picked)     // the card and the big map cover the plate and the line
	covered = covered || f.End != nil && f.Phase == rules.PhaseEnding // the banner says it: no alert line repeating it
	if !covered {
		h.plate(l, f.Plate)
	}
	h.arrows(l, f) // over the plate: an arrow matters more than a name
	h.notices(l, f, covered)
	switch e := f.End; {
	case e != nil && f.Phase == rules.PhaseEnding:
		h.ending(l, f, e)
	case count:
		h.countScreen(l, f)
	case f.HUD.Map:
		if f.HUD.Card && f.HUD.Picked {
			h.kitCardIn(l, f.HUD.Char, kitSideR)
		}
		h.bigMap(l, f)
	case f.HUD.Card && f.HUD.Picked:
		h.kitCard(l, f.HUD.Char)
	}
	h.end(dst, l, k)
	if st, r := StageOf(f); st == StageMVP {
		h.stageOn(dst, r, k)
	}
}

// DrawPick draws the pick screen alone, at k: the screen shows it while
// the 3D world is still being made.
func (h *HUD) DrawPick(dst *ebiten.Image, p *view.PickModel, k int) {
	l := h.begin(dst, k)
	h.pickScreen(l, p)
	h.end(dst, l, k)
	h.stageOn(dst, pickStage(p), k)
}

// pickStage is the pick screen's stage: the turntable, or in the Lineup
// the line-up.
func pickStage(p *view.PickModel) image.Rectangle {
	if p.Lineup {
		return lineupStageR
	}
	return pickStageR
}

// DrawLoading is the 「載入中」 card shown until the 3D world is ready:
// stage 0 while it is generated, 1 while it is uploaded, with done the
// share uploaded.
func (h *HUD) DrawLoading(dst *ebiten.Image, stage int, done float64, k int) {
	l := h.begin(dst, k)
	ui.Fill(l, l.Bounds(), ui.ColBack)
	r := image.Rect(ui.ScreenW/2-140, ui.ScreenH/2-44, ui.ScreenW/2+140, ui.ScreenH/2+44)
	ui.Panel(l, r)
	h.text(l, StrLoading, ui.ScreenW/2, float64(r.Min.Y+12), float64(r.Dx()-16), ui.Style{Face: ui.Title(), Align: ui.AlignCenter})
	sub := StrLoadWorld
	if stage > 0 {
		sub = StrLoadUpload
	}
	h.text(l, sub, ui.ScreenW/2, float64(r.Min.Y+46), float64(r.Dx()-16), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	b := image.Rect(r.Min.X+20, r.Max.Y-14, r.Max.X-20, r.Max.Y-10)
	ui.Fill(l, b, colHPLow)
	ui.Fill(l, image.Rect(b.Min.X, b.Min.Y, b.Min.X+int(float64(b.Dx())*max(0, min(done, 1))), b.Max.Y), colGold)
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
	h.text(l, StrLoadFailed, ui.ScreenW/2, float64(r.Min.Y+12), float64(r.Dx()-16), ui.Style{Face: ui.Title(), Align: ui.AlignCenter})
	h.text(l, StrLoadHint, ui.ScreenW/2, float64(r.Min.Y+46), float64(r.Dx()-16), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	h.end(dst, l, k)
}

// DrawNoResult is the card for a result that cannot be read.
func (h *HUD) DrawNoResult(dst *ebiten.Image, k int) {
	l := h.begin(dst, k)
	ui.Dim(l)
	h.text(l, StrNoResult, ui.ScreenW/2, ui.ScreenH/2, ui.ScreenW-32, ui.Style{Align: ui.AlignCenter})
	h.end(dst, l, k)
}

// DrawNotice is a short notice from the screen over the top of the world
// view, alpha 0..1 (the automatic fall to the smaller picture says
// 「畫面太吃力…」 with it): a dark strip with the words in yellow.
func (h *HUD) DrawNotice(dst *ebiten.Image, s string, alpha float64, k int) {
	if s == "" || alpha <= 0 {
		return
	}
	l := h.begin(dst, k)
	a := float32(min(alpha, 1))
	face := ui.Font()
	w := min(ui.Width(face, s), noticeMaxW) + 24
	x := float64(ui.ScreenW)/2 - w/2
	rect(l, x, noticeY, w, ui.LineHeight(face)+10, fade(colFrame, 0.8*a))
	h.text(l, s, ui.ScreenW/2, noticeY+5, w-24, ui.Style{Color: fade(colNeutral, a), Align: ui.AlignCenter, Shadow: true})
	h.end(dst, l, k)
}

// The notice's place and widest words (1x px): under the alert line.
const (
	noticeY    = worldY0 + 30
	noticeMaxW = 600
)
