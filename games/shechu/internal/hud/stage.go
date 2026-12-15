package hud

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The studio's stages: where on a screen the studio's 3D picture goes
// (the pick screen's turntable, the line-up, the 本月最佳員工 close-up).
// The screen asks StageOf which picture a frame wants and at what size,
// renders it at k times that size and hands it over with SetStudio; the
// HUD draws it straight on dst at k, after its own 1x layer, so a 3D
// picture is as sharp as the screen is, never scaled up.

// Stage is which studio picture a screen shows.
type Stage uint8

// The stages.
const (
	StageNone   Stage = iota
	StagePick         // the hovered 社畜 turning, beside its kit
	StageLineup       // both teams' 社畜 side by side
	StageMVP          // 本月最佳員工, in the result card
)

// Where each stage is on the 1x screen.
var (
	pickStageR   = image.Rect(sideX+4, gridY+4, sideX+sideW-4, gridY+sideStageH)
	lineupStageR = image.Rect(gridX+4, gridY+30, ui.ScreenW-gridX-4, lineupY-6)
	mvpStageR    = image.Rect(mvpX+6, cardR.Min.Y+30, mvpX+mvpW-6, cardR.Min.Y+30+mvpStageH)
)

// StageOf is the studio picture frame f wants and its 1x rectangle:
// during Pick the turntable, during Lineup the line-up, in the Ending
// once the result card is up the close-up; else StageNone.
func StageOf(f *view.Frame) (Stage, image.Rectangle) {
	switch {
	case f == nil:
	case f.Pick != nil && f.Pick.Lineup:
		return StageLineup, lineupStageR
	case f.Pick != nil:
		return StagePick, pickStageR
	case f.Phase == rules.PhaseEnding && f.End != nil && f.End.T >= view.EndGlideSecs && f.End.Card != nil && f.End.Card.MVP >= 0:
		return StageMVP, mvpStageR
	}
	return StageNone, image.Rectangle{}
}

// SetStudio gives the HUD the studio picture to draw on this frame's
// stage (StageOf), k times its 1x size; nil draws none.
func (h *HUD) SetStudio(img *ebiten.Image) { h.studio = img }

// stageOn draws the studio picture on dst at k, fitted into stage r
// (1x px) and centred, after the 1x layer is on dst.
func (h *HUD) stageOn(dst *ebiten.Image, r image.Rectangle, k int) {
	img := h.studio
	if img == nil || r.Empty() {
		return
	}
	b := img.Bounds()
	rw, rh := float64(r.Dx()*k), float64(r.Dy()*k)
	s := min(rw/float64(b.Dx()), rh/float64(b.Dy()))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	if s != 1 {
		op.Filter = ebiten.FilterLinear
		op.GeoM.Scale(s, s)
	}
	x := float64(r.Min.X*k) + math.Round((rw-float64(b.Dx())*s)/2)
	y := float64(r.Min.Y*k) + math.Round((rh-float64(b.Dy())*s)/2)
	op.GeoM.Translate(x, y)
	dst.DrawImage(img, op)
}
