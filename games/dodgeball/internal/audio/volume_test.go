package audio

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/shell/sound"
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

// TestItPlaysThroughTheAppsOutput: one audio output per program, so the
// app and dodgeball share shell/sound's.
func TestItPlaysThroughTheAppsOutput(t *testing.T) {
	app := sound.Context() // the app made it first, as in cmd/party
	p, err := New()
	if err != nil {
		t.Skipf("no audio device: %v", err)
	}
	if p.ctx != app {
		t.Error("dodgeball has an audio context of its own")
	}
}

// TestTheAppsVolumesApply: the player sets the volumes once, in the app.
func TestTheAppsVolumesApply(t *testing.T) {
	defer sound.SetVolumes(1, 1)
	sound.SetVolumes(0.5, 0.25)
	e := &musicEngine{}
	e.follow()
	if want := gain(musicVolume, 0.5); math.Abs(e.applied-want) > 1e-12 {
		t.Errorf("music gain %v, want %v (the app's)", e.applied, want)
	}
	sound.SetVolumes(0, 0.25)
	e.follow()
	if e.applied != 0 {
		t.Errorf("music gain %v with the app's music off, want 0", e.applied)
	}
}
