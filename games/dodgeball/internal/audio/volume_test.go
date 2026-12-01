package audio

import (
	"math"
	"testing"
)

func TestGain(t *testing.T) {
	tests := []struct {
		name         string
		master, user float64
		want         float64
	}{
		{"full", 0.8, 1, 0.8},
		{"half", 0.8, 0.5, 0.4},
		{"mute", 0.8, 0, 0},
		{"below zero clamps", 0.8, -1, 0},
		{"above one clamps", 0.8, 3, 0.8},
		{"music master", musicVolume, 0.7, musicVolume * 0.7},
	}
	for _, tt := range tests {
		if got := gain(tt.master, tt.user); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("%s: gain(%v,%v) = %v, want %v", tt.name, tt.master, tt.user, got, tt.want)
		}
	}
}

func TestSetVolumes(t *testing.T) {
	p := &Player{sfx: 1, mus: newTestEngine()}
	p.SetSFXVolume(2)
	if p.sfx != 1 {
		t.Errorf("sfx = %v, want clamped 1", p.sfx)
	}
	p.SetSFXVolume(0.3)
	if p.sfx != 0.3 {
		t.Errorf("sfx = %v, want 0.3", p.sfx)
	}
	p.SetMusicVolume(-1) // nil ebiten player must not panic
	if p.mus.user != 0 {
		t.Errorf("music user = %v, want 0", p.mus.user)
	}
	var nilP *Player
	nilP.SetMusicVolume(1)
	nilP.SetSFXVolume(1)
}
