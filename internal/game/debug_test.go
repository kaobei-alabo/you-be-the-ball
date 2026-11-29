package game

import (
	"testing"

	"you-be-the-ball-cpn/internal/roster"
	"you-be-the-ball-cpn/internal/scene"
	"you-be-the-ball-cpn/internal/sim"
)

func TestDebugScenes(t *testing.T) {
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		wantScene scene.Scene
		wantPhase sim.Phase
	}{
		{"hud", scene.ScenePlay, sim.PhasePlaying},
		{"countdown", scene.ScenePlay, sim.PhaseCountdown},
		{"hitstop", scene.ScenePlay, sim.PhaseHitStop},
		{"cinematic", scene.ScenePlay, sim.PhaseCinematic},
		{"results", scene.SceneResults, sim.PhaseOver},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, sc, err := debugMatch(tt.name, chars)
			if err != nil {
				t.Fatal(err)
			}
			if sc != tt.wantScene || m.state.Phase != tt.wantPhase {
				t.Errorf("scene=%v phase=%v", sc, m.state.Phase)
			}
			if tt.name == "hud" && m.state.DaysLeft() > sim.WarningDays {
				t.Errorf("hud scene should show the warning, days=%d", m.state.DaysLeft())
			}
		})
	}
	if _, _, err := debugMatch("nope", chars); err == nil {
		t.Error("unknown scene must error")
	}
}

func TestDebugStepLoopsPhase(t *testing.T) {
	chars, _ := roster.Load()
	m, _, err := debugMatch("cinematic", chars)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for i := 0; i < sim.CinematicTicks*2+3; i++ {
		m, _ = m.advance(false)
		if m.state.Phase != sim.PhaseCinematic || m.state.PhaseTicks <= 0 || m.state.PhaseTicks > sim.CinematicTicks {
			t.Fatalf("tick %d: phase=%v ticks=%d", i, m.state.Phase, m.state.PhaseTicks)
		}
		seen[m.state.PhaseTicks] = true
	}
	if len(seen) < sim.CinematicTicks {
		t.Errorf("progress should sweep the whole cinematic, saw %d values", len(seen))
	}
}
