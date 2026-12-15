package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// TestATeamWithComputerSeatsNeverForfeits: computer seats are never away,
// so when the only person of a side leaves for good, that side plays on
// with its computer seats (spec: 練習模式); without computer seats the
// same leaving forfeits after sim.ForfeitAfter, as before.
func TestATeamWithComputerSeatsNeverForfeits(t *testing.T) {
	cases := []struct {
		name    string
		bots    int
		forfeit bool
	}{
		{"two people and four computer seats", 4, false},
		{"two people alone", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setup := gametest.Setup(rules.Info.ID, []string{"blue", "red"}, c.bots)
			setup.Seed = 4
			g := Wrap(rules.New(rules.Picks(proofCast(2 + c.bots)...)))
			r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, g, setup)
			s := rules.StateOf(Unwrap(r.Match))
			r.Match.Away(1)                             // red's only person leaves before the fight and never comes back
			limit := int(sim.ForfeitAfter+20) * sim.TPS // the Gather and the 3-2-1 too
			for range limit {
				r.Step(map[game.SeatID]rules.Input{})
				if err := s.CheckSolid(); err != nil {
					t.Fatalf("tick %d: %v", r.State.Tick, err)
				}
				if r.State.Phase == rules.PhaseEnding {
					break
				}
			}
			ended := r.State.Phase == rules.PhaseEnding
			if ended != c.forfeit {
				t.Errorf("ended %v %d s after red's person left, want %v", ended, limit/sim.TPS, c.forfeit)
			}
			if ended && r.State.End>>2 != rules.EndForfeit {
				t.Errorf("the match ended by %d, not by forfeit", r.State.End>>2)
			}
		})
	}
}
