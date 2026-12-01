package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func TestFacing4For(t *testing.T) {
	tests := []struct {
		d    sim.Dir8
		want art.Facing4
	}{
		{sim.DirDown, art.FaceDown},
		{sim.DirUp, art.FaceUp},
		{sim.DirLeft, art.FaceLeft},
		{sim.DirRight, art.FaceRight},
		{sim.DirDownLeft, art.FaceLeft},
		{sim.DirUpLeft, art.FaceLeft},
		{sim.DirDownRight, art.FaceRight},
		{sim.DirUpRight, art.FaceRight},
	}
	for _, tt := range tests {
		if got := Facing4For(tt.d); got != tt.want {
			t.Errorf("Facing4For(%d) = %d, want %d", tt.d, got, tt.want)
		}
	}
}

func TestDaysText(t *testing.T) {
	if got := DaysText(45); got != "45 天" {
		t.Errorf("DaysText(45) = %q", got)
	}
}

func TestDaysStyle(t *testing.T) {
	tests := []struct {
		name      string
		days, tck int
		want      DaysStyle
	}{
		{"normal", 45, 0, DaysStyle{Red: false, Visible: true}},
		{"just above warning", sim.WarningDays + 1, BlinkTicks, DaysStyle{Red: false, Visible: true}},
		{"warning on phase", sim.WarningDays, 0, DaysStyle{Red: true, Visible: true}},
		{"warning off phase", sim.WarningDays, BlinkTicks, DaysStyle{Red: true, Visible: false}},
		{"warning next on", 0, 2 * BlinkTicks, DaysStyle{Red: true, Visible: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DaysStyleFor(tt.days, tt.tck); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCountdownLabel(t *testing.T) {
	tests := []struct {
		ticks int
		want  string
	}{
		{sim.CountdownTicks, "3"},
		{2*sim.TPS + 1, "3"},
		{2 * sim.TPS, "2"},
		{sim.TPS + 1, "2"},
		{sim.TPS, "1"},
		{1, "1"},
	}
	for _, tt := range tests {
		got, frac := CountdownLabel(tt.ticks)
		if got != tt.want || frac <= 0 || frac > 1 {
			t.Errorf("CountdownLabel(%d) = %q, %v; want %q, frac in (0,1]", tt.ticks, got, frac, tt.want)
		}
	}
}

func TestSoundFor(t *testing.T) {
	tests := []struct {
		name string
		ev   sim.Event
		want audio.Sound
		ok   bool
	}{
		{"countdown", sim.EvCountdown{N: 3}, audio.SoundCountdown, true},
		{"go", sim.EvGo{}, audio.SoundGo, true},
		{"launch", sim.EvLaunch{}, audio.SoundLaunch, true},
		{"hit", sim.EvHit{}, audio.SoundHit, true},
		{"cinematic", sim.EvCinematic{}, audio.SoundCinematic, true},
		{"land", sim.EvLand{}, audio.SoundLand, true},
		{"out of bounds", sim.EvOutOfBounds{}, audio.SoundLand, true},
		{"inner win", sim.EvGameOver{Result: sim.ResultInnerWin}, audio.SoundWin, true},
		{"outer win", sim.EvGameOver{Result: sim.ResultOuterWin}, audio.SoundLose, true},
		{"windup silent", sim.EvWindUp{}, 0, false},
		{"reassign silent", sim.EvReassign{}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := SoundFor(tt.ev)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Errorf("got %v,%v want %v,%v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestCueSound(t *testing.T) {
	tests := []struct {
		c    scene.Cue
		want audio.Sound
		ok   bool
	}{
		{scene.CueNone, 0, false},
		{scene.CueMove, audio.SoundMenuMove, true},
		{scene.CueOK, audio.SoundMenuOK, true},
		{scene.CueBack, audio.SoundMenuBack, true},
		{scene.CuePause, audio.SoundPause, true},
	}
	for _, tt := range tests {
		got, ok := CueSound(tt.c)
		if ok != tt.ok || (ok && got != tt.want) {
			t.Errorf("CueSound(%v) = %v,%v", tt.c, got, ok)
		}
	}
}

func TestDrawOrderSortsByY(t *testing.T) {
	actors := []sim.Actor{{Pos: sim.Vec{X: 0, Y: 50}}, {Pos: sim.Vec{X: 0, Y: 10}}, {Pos: sim.Vec{X: 5, Y: 50}}, {Pos: sim.Vec{X: 0, Y: 30}}}
	got := DrawOrder(actors)
	want := []sim.ActorID{1, 3, 0, 2}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("DrawOrder = %v, want %v", got, want)
		}
	}
}

func TestRayExit(t *testing.T) {
	r := sim.Rect{X: 40, Y: 48, W: 400, H: 148}
	tests := []struct {
		name        string
		origin, dir sim.Vec
		want        sim.Vec
	}{
		{"down from top desk", sim.Vec{X: 100, Y: 36}, sim.Vec{X: 0, Y: 1}, sim.Vec{X: 100, Y: 196}},
		{"right from left desk", sim.Vec{X: 28, Y: 100}, sim.Vec{X: 1, Y: 0}, sim.Vec{X: 440, Y: 100}},
		{"left from right desk", sim.Vec{X: 452, Y: 100}, sim.Vec{X: -1, Y: 0}, sim.Vec{X: 40, Y: 100}},
		{"up from bottom desk", sim.Vec{X: 100, Y: 208}, sim.Vec{X: 0, Y: -1}, sim.Vec{X: 100, Y: 48}},
		{"diagonal exits bottom first", sim.Vec{X: 28, Y: 100}, sim.Vec{X: 1, Y: 1}.Norm(), sim.Vec{X: 124, Y: 196}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RayExit(r, tt.origin, tt.dir)
			if got.Dist(tt.want) > 1e-6 {
				t.Errorf("got %+v want %+v", got, tt.want)
			}
		})
	}
}
