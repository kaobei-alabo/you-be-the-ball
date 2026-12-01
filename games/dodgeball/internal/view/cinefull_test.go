package view

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

func TestFullEndWithinTimeline(t *testing.T) {
	e := FullEnd()
	if e <= 0.3 || e >= 1 {
		t.Fatalf("FullEnd = %v, want the full-screen part to be most of the timeline but not all", e)
	}
	if secs := e * float64(sim.CinematicTicks) / sim.TPS; secs > FullMaxSeconds+1e-9 {
		t.Errorf("full-screen part lasts %v s, cap is %v", secs, FullMaxSeconds)
	}
}

func TestCineFrameDark(t *testing.T) {
	e := FullEnd()
	tests := []struct {
		name     string
		p        float64
		min, max float64
	}{
		{"start is clear", 0, 0, 0},
		{"mid is dark", e / 2, 0.8, 1},
		{"end is clear", 1, 0, 0},
		{"carry part is lighter", (e + 1) / 2, 0, 0.6},
	}
	for _, tt := range tests {
		d := CineFrameAt(tt.p).Dark
		if d < tt.min-1e-9 || d > tt.max+1e-9 {
			t.Errorf("%s: Dark(%v) = %v, want %v..%v", tt.name, tt.p, d, tt.min, tt.max)
		}
	}
}

func TestCineRayAngleGrowsAndStartsAtZero(t *testing.T) {
	if a := CineFrameAt(0).RayAngle; a != 0 {
		t.Errorf("RayAngle(0) = %v", a)
	}
	prev := -1.0
	for p := 0.0; p <= 1; p += 0.05 {
		a := CineFrameAt(p).RayAngle
		if a < prev {
			t.Fatalf("RayAngle decreased at p=%v: %v < %v", p, a, prev)
		}
		prev = a
	}
	want := cineRaySpeed * float64(sim.CinematicTicks) / sim.TPS
	if got := CineFrameAt(1).RayAngle; math.Abs(got-want) > 1e-9 {
		t.Errorf("RayAngle(1) = %v, want %v", got, want)
	}
}

func TestCineRingScale(t *testing.T) {
	e := FullEnd()
	if s := CineFrameAt(0).RingScale; s != 0 {
		t.Errorf("ring starts at scale %v, want 0", s)
	}
	prev := 0.0
	for p := 0.0; p <= e*0.5; p += 0.01 {
		s := CineFrameAt(p).RingScale
		if s < prev-1e-9 || s > 1+1e-9 {
			t.Fatalf("ring scale not monotone in [0,1] at p=%v: %v after %v", p, s, prev)
		}
		prev = s
	}
	if s := CineFrameAt(e * 0.6).RingScale; s != 1 {
		t.Errorf("ring should be full size mid-sequence, got %v", s)
	}
}

func TestCineTextAlpha(t *testing.T) {
	e := FullEnd()
	f := func(p float64) CineFrame { return CineFrameAt(p) }
	if f(0).TitleAlpha != 0 || f(0).SubAlpha != 0 {
		t.Error("no text at the start")
	}
	if f(e*0.85).TitleAlpha != 1 {
		t.Errorf("title not fully shown late in the full-screen part: %v", f(e*0.85).TitleAlpha)
	}
	if f(e*0.85).SubAlpha < 0.9 {
		t.Errorf("subtitle not shown late: %v", f(e*0.85).SubAlpha)
	}
	if f(1).TitleAlpha != 0 || f(1).SubAlpha != 0 {
		t.Error("text must be gone during the carry")
	}
	if f(e*0.55).SubAlpha > f(e*0.85).SubAlpha {
		t.Error("subtitle should fade in, not out")
	}
}

func TestCineLetterProgress(t *testing.T) {
	e := FullEnd()
	late := CineFrameAt(e * 0.85)
	for i := 0; i < 5; i++ {
		if late.LetterAt(i) != 1 {
			t.Errorf("letter %d not settled late: %v", i, late.LetterAt(i))
		}
	}
	mid := CineFrameAt(CineTitleStart * e)
	if mid.LetterAt(0) != 0 {
		t.Errorf("first letter should start at 0, got %v", mid.LetterAt(0))
	}
	for p := 0.0; p < 1; p += 0.02 {
		fr := CineFrameAt(p)
		if fr.LetterAt(0) < fr.LetterAt(4)-1e-9 {
			t.Fatalf("letters should land left to right (p=%v)", p)
		}
	}
}

func TestCarryProgress(t *testing.T) {
	e := FullEnd()
	tests := []struct{ p, want float64 }{{0, 0}, {e, 0}, {1, 1}, {(e + 1) / 2, 0.5}}
	for _, tt := range tests {
		if got := CarryProgress(tt.p); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("CarryProgress(%v) = %v, want %v", tt.p, got, tt.want)
		}
	}
}

func TestThemeFor(t *testing.T) {
	tests := []struct {
		sc   scene.Scene
		want audio.Theme
	}{
		{scene.SceneTitle, audio.ThemeMenu},
		{scene.SceneSettings, audio.ThemeMenu},
		{scene.SceneResults, audio.ThemeMenu},
		{scene.ScenePlay, audio.ThemeMatch},
		{scene.ScenePause, audio.ThemeMatch}, // music keeps playing under the pause menu
		{scene.SceneGuestMenu, audio.ThemeMatch},
		{scene.SceneLAN, audio.ThemeMenu},
	}
	for _, tt := range tests {
		if got := ThemeFor(tt.sc); got != tt.want {
			t.Errorf("ThemeFor(%v) = %v, want %v", tt.sc, got, tt.want)
		}
	}
}

func TestSettingsPagesFit(t *testing.T) {
	m := func(s string) float64 { return EstimateWidth(s, 12) }
	if len(ui.SettingsPages) < 2 {
		t.Fatal("expected several pages")
	}
	for _, p := range ui.SettingsPages {
		lines := SettingsLines(p, m)
		if len(lines) == 0 || len(lines) > SettingsMaxLines {
			t.Errorf("page %q: %d lines, want 1..%d", p.Title, len(lines), SettingsMaxLines)
		}
		for _, l := range lines {
			if w := m(l.Text); w > SettingsTextW-SettingsBulletW {
				t.Errorf("page %q line %q is %v px wide", p.Title, l.Text, w)
			}
		}
		if SettingsTopY+float64(len(lines))*SettingsLineH > SettingsFooterY {
			t.Errorf("page %q runs into the footer", p.Title)
		}
	}
}

func TestPairLayout(t *testing.T) {
	tests := []struct {
		name               string
		w0, h0, w1, h1     int
		gap, area          float64
		wantScale          float64
		wantX0, wantX1     float64
		wantTotalW, wantMH float64
	}{
		{"fits at 1x", 52, 60, 52, 60, 2, 106, 1, 0, 54, 106, 60},
		{"today's 52x60 heroes in the 768x432 ring", 52, 60, 52, 60, 2, 256, 2, 0, 108, 212, 120},
		{"104x120 heroes in the 768x432 ring", 104, 120, 104, 120, 4, 256, 1, 0, 108, 212, 120},
		{"small art scales up 2x", 24, 30, 24, 30, 2, 106, 2, 0, 52, 100, 60},
		{"too wide still 1x", 80, 60, 80, 60, 2, 106, 1, 0, 82, 162, 60},
		{"uneven heights", 50, 56, 52, 60, 0, 106, 1, 0, 50, 102, 60},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PairLayout(tt.w0, tt.h0, tt.w1, tt.h1, tt.gap, tt.area)
			if got.Scale != tt.wantScale || got.X0 != tt.wantX0 || got.X1 != tt.wantX1 ||
				got.TotalW != tt.wantTotalW || got.MaxH != tt.wantMH {
				t.Errorf("PairLayout = %+v, want scale %v x0 %v x1 %v w %v h %v",
					got, tt.wantScale, tt.wantX0, tt.wantX1, tt.wantTotalW, tt.wantMH)
			}
		})
	}
}

func TestSettingsRowsAndResultsColumns(t *testing.T) {
	ys := SettingsRowYs(4)
	if len(ys) != 4 {
		t.Fatalf("rows = %d", len(ys))
	}
	for i := 1; i < len(ys); i++ {
		if ys[i]-ys[i-1] < FontPx {
			t.Errorf("rows %d and %d overlap", i-1, i)
		}
	}
	if last := ys[3] + FontPx; last > SettingsFooterY {
		t.Errorf("last row bottom %v runs into the footer %v", last, SettingsFooterY)
	}
	if SettingsLabelX >= SettingsBarX {
		t.Error("label column must precede the bar column")
	}

	w := ResultsColW()
	if w <= 0 {
		t.Fatalf("column width %v", w)
	}
	prevRight := 0.0
	for i := 0; i < ResultsCols; i++ {
		x := ResultsColX(i)
		if x < prevRight || x < ResultsMarginX {
			t.Errorf("column %d at %v overlaps previous (right %v)", i, x, prevRight)
		}
		prevRight = x + w
	}
	if prevRight > sim.ScreenW-ResultsMarginX {
		t.Errorf("columns end at %v, beyond the right margin", prevRight)
	}
	if bottom := ResultsRowY + ResultsMaxRows*ResultsPitch; bottom > ResultsButtonY {
		t.Errorf("results rows reach %v, too low", bottom)
	}
}
