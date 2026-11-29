package view

import (
	"math"
	"testing"

	"you-be-the-ball-cpn/internal/audio"
	"you-be-the-ball-cpn/internal/scene"
	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/ui"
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
		if SettingsTopY+float64(len(lines))*SettingsLineH > float64(sim.ScreenH)-22 {
			t.Errorf("page %q runs into the footer", p.Title)
		}
	}
}

func TestHeroScale(t *testing.T) {
	tests := []struct {
		name string
		w, h int
		d    float64
		want float64
	}{
		{"64px hero in a 72px ring shows 1x", 64, 64, 72, 1},
		{"64px hero in a huge area shows 2x", 64, 64, 130, 2},
		{"48px hero stays 1x when 2x would overflow", 48, 48, 72, 1},
		{"48px hero 2x when it fits", 48, 48, 96, 2},
		{"never below 1", 48, 48, 20, 1},
		{"longer side decides", 32, 24, 70, 2},
		{"empty image is harmless", 0, 0, 70, 1},
		{"small sprite grows", 16, 16, 64, 4},
		{"result is always whole", 40, 40, 100, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HeroScale(tt.w, tt.h, tt.d)
			if got != tt.want || got != math.Trunc(got) {
				t.Errorf("HeroScale(%d,%d,%v) = %v, want %v", tt.w, tt.h, tt.d, got, tt.want)
			}
		})
	}
}
