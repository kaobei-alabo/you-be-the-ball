package hud

import (
	"image"
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// fakePortraits stand in for the studio's baked portraits: a plain
// colour each, so a drawing test sees where they go.
func fakePortraits() map[kit.CharID]*ebiten.Image {
	out := map[kit.CharID]*ebiten.Image{}
	for c := range kit.CharID(kit.NChars) {
		img := ebiten.NewImage(56, 56)
		img.Fill(color.RGBA{0x30 + 10*uint8(c), 0x90, 0xa0 - 5*uint8(c), 0xff})
		out[c] = img
	}
	return out
}

// fakeStudio stands in for a studio picture of stage r at k: one plain
// colour, so it scales pixel for pixel like the HUD.
func fakeStudio(r image.Rectangle, k int) *ebiten.Image {
	img := ebiten.NewImage(r.Dx()*k, r.Dy()*k)
	img.Fill(color.RGBA{0xc8, 0x70, 0xd0, 0xff})
	return img
}

// sampleLineup is SamplePick with every seat locked, in the Lineup.
func sampleLineup(long bool) *view.PickModel {
	p := view.SamplePick(long)
	for i := range p.Seats {
		p.Seats[i].Locked, p.Seats[i].Char = true, []int8{0, 5, 9, 10, 2, 13}[i]
	}
	p.Lineup, p.Left = true, 0
	return p
}

// sampleCountdown is the 3-2-1 at 2, your 業務 picked.
func sampleCountdown(long bool) *view.Frame {
	f := view.SampleBigMap(long)
	f.Phase, f.HUD.Count, f.HUD.Map, f.HUD.Card = rules.PhaseCountdown, 2, false, false
	f.HUD.Picked, f.HUD.Char = true, kit.CharSales
	return f
}

// TestStagesSitInTheirPanels: each studio stage lies inside its screen's
// panel, clear of the text around it.
func TestStagesSitInTheirPanels(t *testing.T) {
	screen := image.Rect(0, 0, ui.ScreenW, ui.ScreenH)
	side := image.Rect(sideX, gridY, sideX+sideW, sideBottom)
	if !pickStageR.In(side) || pickStageR.Max.Y > sideNameY || !side.In(screen) || side.Min.X < gridX+gridW {
		t.Errorf("the turntable %v is not inside its panel %v beside the grid", pickStageR, side)
	}
	if lineupStageR.Max.Y > lineupY || lineupStageR.Min.Y < gridY+24 {
		t.Errorf("the line-up's stage %v runs into the team names or the panels", lineupStageR)
	}
	if !mvpStageR.In(cardR) || mvpStageR.Min.X < cardR.Min.X+colMVP+colMVPW || mvpStageR.Max.Y+48 > cardR.Max.Y-8 {
		t.Errorf("the close-up %v is not in the card's right panel", mvpStageR)
	}
	if !countPanel.In(image.Rect(0, topBarH, ui.ScreenW, bottomY)) || countPanel.Overlaps(bigMapR) {
		t.Errorf("the 3-2-1 panel %v leaves the world view or covers the map", countPanel)
	}
}

// TestStageOfFollowsThePhases: the pick wants the turntable, the Lineup
// the line-up, the Ending's card the close-up, the fight none.
func TestStageOfFollowsThePhases(t *testing.T) {
	pick := &view.Frame{Phase: rules.PhasePick, Pick: view.SamplePick(false)}
	lineup := &view.Frame{Phase: rules.PhaseLineup, Pick: sampleLineup(false)}
	for _, c := range []struct {
		name string
		f    *view.Frame
		want Stage
	}{
		{"pick", pick, StagePick},
		{"lineup", lineup, StageLineup},
		{"fight", view.SampleFrame(false), StageNone},
		{"ending glide", view.SampleLights(false, 2), StageNone},
		{"ending card", view.SampleLights(false, 7), StageMVP},
		{"nil", nil, StageNone},
	} {
		if got, _ := StageOf(c.f); got != c.want {
			t.Errorf("%s: stage %d, want %d", c.name, got, c.want)
		}
	}
}
