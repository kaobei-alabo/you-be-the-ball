package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestTheRulesNumbersAgree: the rules' numbers config.go spells (the
// package does not import the simulation) are the rules' own.
func TestTheRulesNumbersAgree(t *testing.T) {
	cases := []struct {
		name      string
		got, want float64
	}{
		{"steps a second", tps, float64(rules.New().TPS())},
		{"seats at most", maxSeats, sim.MaxSeats},
		{"pick grid columns", pickCols, sim.PickCols},
		{"seat 0's unit id", heroID0, float64(sim.HeroID(0))},
		{"15:00 in 0.1 s", lateClock, float64(sim.LastTrain * 10)},
		{"the wave slot's progress", slotProg, world.Get().Lanes[1].Len - mustProject(world.Get().WaveSlots[world.TeamRed][1][world.SlotDispatchL])},
	}
	for _, c := range cases {
		if c.got != c.want && !(c.name == "the wave slot's progress" && c.got-c.want < 1 && c.want-c.got < 1) {
			t.Errorf("%s: config.go says %v, the rules %v", c.name, c.got, c.want)
		}
	}
	if homeHealR >= sim.HQHealR {
		t.Errorf("a seat stops %v px from its 總公司 to heal, but heals only within %v", homeHealR, sim.HQHealR)
	}
}

func mustProject(p world.Pt) float64 {
	d, _ := world.Get().Lanes[1].Project(p)
	return d
}
