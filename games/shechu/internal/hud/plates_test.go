package hud

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// TestNoEmptyBarsBeforeTheFight: a building shows its padlock while
// locked, and a bar only in the fight (or its Ending) once really
// damaged; a frame of the waiting room, whose records are still zero,
// shows none.
func TestNoEmptyBarsBeforeTheFight(t *testing.T) {
	for _, c := range []struct {
		name  string
		phase rules.Phase
		b     view.BldShow
		want  bool
	}{
		{"gather, zero record", rules.PhaseGather, view.BldShow{}, false},
		{"pick, zero record", rules.PhasePick, view.BldShow{}, false},
		{"countdown, locked", rules.PhaseCountdown, view.BldShow{Locked: true, HP: 1}, true},
		{"countdown, zero record", rules.PhaseCountdown, view.BldShow{}, false},
		{"fight, whole", rules.PhaseFight, view.BldShow{HP: 1}, false},
		{"fight, locked", rules.PhaseFight, view.BldShow{Locked: true, HP: 1}, true},
		{"fight, hurt", rules.PhaseFight, view.BldShow{HP: 0.4, State: view.BldHurt}, true},
		{"fight, ruin", rules.PhaseFight, view.BldShow{State: view.BldRuin}, false},
		{"ending, hurt", rules.PhaseEnding, view.BldShow{HP: 0.4}, true},
	} {
		f := &view.Frame{Phase: c.phase}
		if got := bldPlate(f, &c.b); got != c.want {
			t.Errorf("%s: plate %v, want %v", c.name, got, c.want)
		}
	}
}

// TestShoutsKeepClearOfNames: a shout that would cover a 社畜's name or
// bar moves up above it (and above a second one stacked over it); one
// clear of every name stays where it is.
func TestShoutsKeepClearOfNames(t *testing.T) {
	h := &HUD{nameBoxes: []nameBox{{100, 200, 160, 215}, {110, 180, 150, 195}}}
	for _, c := range []struct {
		name    string
		x, y, w float64
		want    float64
	}{
		{"clear", 300, 205, 40, 205},
		{"on the name", 130, 205, 40, 180 - 12 - 1},
		{"above both already", 130, 150, 40, 150},
	} {
		if got := h.clearOfNames(c.x, c.y, c.w, 12); got != c.want {
			t.Errorf("%s: y %.0f, want %.0f", c.name, got, c.want)
		}
	}
}
