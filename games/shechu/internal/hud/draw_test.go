package hud

import (
	"fmt"
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// element is one thing the HUD draws, from the example values of
// view/hudsample.go, with the 1x regions it must have painted.
type element struct {
	name   string
	screen bool // a 1x screen layer (DrawScreen, DrawPick, DrawResult): its texts may not overlap
	draw   func(t *testing.T, h *HUD, dst *ebiten.Image, k int, long bool)
	marks  []image.Rectangle
}

// The 1x regions the checks look at.
var (
	topR     = image.Rect(0, 0, ui.ScreenW, topBarH)
	bottomR  = image.Rect(0, bottomY, miniX-2, ui.ScreenH)
	miniR    = image.Rect(miniX, miniY, miniX+miniW, miniY+miniH)
	worldR   = image.Rect(0, topBarH, ui.ScreenW, bottomY)
	trainR   = image.Rect(0, trainY, ui.ScreenW, trainY+trainH)
	gridR    = image.Rect(gridX, gridY, gridX+gridW, gridY+2*cardH+cardGap)
	lineupR  = image.Rect(gridX, lineupY, ui.ScreenW-gridX, lineupY+lineupH)
	centreR  = image.Rect(ui.ScreenW/2-100, 140, ui.ScreenW/2+100, 180)
	headR    = image.Rect(ui.ScreenW/2-120, topBarH+60, ui.ScreenW/2+120, topBarH+200)
	allViews = []element{
		{"fight", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleFrame(long), k)
		},
			[]image.Rectangle{topR, bottomR, miniR, atkSlotR, portraitR}},
		{"world", false, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			f := view.SampleFrame(long)
			h.DrawWorld(worldView(d, k), f, testProj{f.Cam, k}, k)
		}, []image.Rectangle{headR}},
		{"late-train", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleLate(long, false), k)
		},
			[]image.Rectangle{topR, trainR}},
		{"dead", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleLate(long, true), k)
		},
			[]image.Rectangle{slotsR, bottomR}},
		{"lights-notice", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleLights(long, 2), k)
		},
			[]image.Rectangle{centreR, topR}},
		{"ending-card", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleLights(long, 7), k)
		},
			[]image.Rectangle{cardR}},
		{"ending-hq", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			f := view.SampleLights(long, 1.5)
			f.HUD.LightOff, f.End.Reason, f.End.Loser = 0, rules.EndHQ, uint8(world.TeamRed)
			h.DrawScreen(d, f, k)
		}, []image.Rectangle{image.Rect(ui.ScreenW/2-150, endPanelY+16, ui.ScreenW/2+150, endPanelY+46)}},
		{"pick", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) { h.DrawPick(d, view.SamplePick(long), k) },
			[]image.Rectangle{gridR, lineupR}},
		{"pick-solo", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			p := view.SamplePick(long)
			p.Seats, p.Solo = p.Seats[:2], true
			f := &view.Frame{Phase: rules.PhasePick, Pick: p}
			h.DrawScreen(d, f, k)
		}, []image.Rectangle{gridR}},
		{"result", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.SetSeats(sampleNames(long), 0)
			h.DrawResult(d, sampleResult(t), k)
		}, []image.Rectangle{cardR}},
		{"slots-early", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleEarly(long, kit.CharGeneral, false), k)
		}, []image.Rectangle{slotsR, statusR}},
		{"kit-card", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleEarly(long, kit.CharService, true), k)
		}, []image.Rectangle{kitCardR}},
		{"fx-world", false, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			f := view.SampleCast(kit.CharGeneral, 1, view.CastGo, 0.5)
			f.Stamps = append(f.Stamps, view.SampleCast(kit.CharManager, 2, view.CastGo, 0.4).Stamps...)
			f.Stamps = append(f.Stamps, view.SampleCast(kit.CharService, 2, view.CastGo, 1).Stamps...)
			h.DrawWorld(worldView(d, k), f, testProj{f.Cam, k}, k)
		}, []image.Rectangle{headR}},
		{"pick-portraits", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.SetPortraits(fakePortraits())
			h.SetStudio(fakeStudio(pickStageR, k))
			h.DrawPick(d, view.SamplePick(long), k)
		}, []image.Rectangle{gridR, lineupR, pickStageR}},
		{"lineup", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawPick(d, sampleLineup(long), k)
		}, []image.Rectangle{lineupStageR, lineupR}},
		{"lineup-studio", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.SetPortraits(fakePortraits())
			h.SetStudio(fakeStudio(lineupStageR, k))
			h.DrawPick(d, sampleLineup(long), k)
		}, []image.Rectangle{lineupStageR, lineupR}},
		{"lineup-practice", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.SetPractice(fmt.Sprintf(StrPracticeMateFmt, "簡單", "普通"))
			h.DrawPick(d, sampleLineup(long), k)
		}, []image.Rectangle{lineupStageR, lineupR}},
		{"result-practice", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.SetSeats(sampleNames(long), 0)
			h.SetPractice(fmt.Sprintf(StrPracticeMateFmt, "簡單", "普通"))
			h.DrawResult(d, sampleResult(t), k)
		}, []image.Rectangle{cardR}},
		{"countdown", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, sampleCountdown(long), k)
		}, []image.Rectangle{countPanel, bigMapR, topR, bottomR}},
		{"ending-mvp", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			f := view.SampleLights(long, 7)
			h.SetPortraits(fakePortraits())
			if st, r := StageOf(f); st == StageMVP {
				h.SetStudio(fakeStudio(r, k))
			}
			h.DrawScreen(d, f, k)
		}, []image.Rectangle{cardR, mvpStageR}},
		{"result-portraits", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.SetSeats(sampleNames(long), 0)
			h.SetPortraits(fakePortraits())
			h.DrawResult(d, sampleResult(t), k)
		}, []image.Rectangle{cardR, mvpStageR}},
		{"notice", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawNotice(d, StrLowPower, 1, k)
		}, []image.Rectangle{image.Rect(ui.ScreenW/2-100, noticeY, ui.ScreenW/2+100, noticeY+16)}},
		{"loading", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) { h.DrawLoading(d, 1, 0.4, k) },
			[]image.Rectangle{centreR}},
	}
)

// sampleNames is the sample's player names, or the longest six times.
func sampleNames(long bool) []string {
	if !long {
		return view.SampleNames
	}
	return []string{view.LongName, view.LongName, view.LongName, view.LongName, view.LongName, view.LongName}
}

// sampleResult is a finished 3v3 as the rules report it.
func sampleResult(t *testing.T) rules.Result {
	r, err := rules.DecodeResult([]byte(`{"winner":"red","reason":"hq","seconds":965,"mvp":3,
		"teams":["blue","red","blue","red","blue","red"],"seats":[
		{"seat":0,"char":2,"team":"blue","kills":3,"deaths":6,"level":5},
		{"seat":1,"char":9,"team":"red","kills":4,"deaths":5,"level":6},
		{"seat":2,"char":0,"team":"blue","kills":5,"deaths":4,"level":7},
		{"seat":3,"char":13,"team":"red","kills":12,"deaths":1,"level":8},
		{"seat":4,"char":6,"team":"blue","kills":7,"deaths":2,"level":6},
		{"seat":5,"char":11,"team":"red","kills":8,"deaths":1,"level":7}]}`))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestDrawEveryElement draws every element of the HUD at both picture
// sizes, with ordinary and with the longest names, over a plain screen:
// no panic, and each part painted where it belongs. With SHECHU_PNG_DIR
// set it writes every picture there.
func TestDrawEveryElement(t *testing.T) {
	for i, e := range allViews {
		for _, k := range []int{1, 2} {
			if k == 2 && e.screen && testing.Short() && i%2 == 1 && e.name != "fight" {
				continue // a 1x layer scaled (TestHUDScalesPixelForPixel): under -short half the screens at 2x; the fight's minimap is drawn at 2x
			}
			for _, long := range []bool{false, true} {
				name := fmt.Sprintf("%s-k%d", e.name, k)
				if long {
					name += "-long"
				}
				if k == 2 && long && e.screen && testing.Short() {
					continue // the 1x layer scaled (TestHUDScalesPixelForPixel); TextFits draws it
				}
				t.Run(name, func(t *testing.T) {
					h := New(nil)
					h.SetMinimap(testMinimap())
					dst := plain(k)
					e.draw(t, h, dst, k, long)
					dump(t, name, dst)
					px := pixels(dst)
					for _, r := range e.marks {
						if c := changed(px, r, k); c < 0.05 {
							t.Errorf("%v: only %.1f%% painted", r, 100*c)
						}
					}
				})
			}
		}
	}
}
