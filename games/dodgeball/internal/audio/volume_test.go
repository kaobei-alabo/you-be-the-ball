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
