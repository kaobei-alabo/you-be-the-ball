package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// TestNoTeamForfeitsForALeaver: a person who leaves before the fight and
// never comes back is stood in for, so their team plays on whether or not
// it has computer seats of its own: no 去開會, no forfeit, long past the
// rules' sim.ForfeitAfter. (The rules' own forfeit is tested in the rules:
// with the wrapper in place a dropped link never reaches it.)
func TestNoTeamForfeitsForALeaver(t *testing.T) {
	for _, bots := range []int{4, 0} {
		setup := gametest.Setup(rules.Info.ID, []string{"blue", "red"}, bots)
		setup.Seed = 4
		g := Wrap(rules.New(rules.Picks(proofCast(2 + bots)...)))
		r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, g, setup)
		s := rules.StateOf(Unwrap(r.Match))
		r.Match.Away(1) // red's only person leaves before the fight and never comes back
		limit := int(sim.ForfeitAfter+20) * sim.TPS
		for range limit {
			r.Step(map[game.SeatID]rules.Input{})
			if err := s.CheckSolid(); err != nil {
				t.Fatalf("%d computer seats, tick %d: %v", bots, r.State.Tick, err)
			}
			if r.State.Phase == rules.PhaseEnding || r.State.Heroes[1].Flags&rules.HeroAway != 0 && r.State.Phase != rules.PhaseGather {
				t.Fatalf("%d computer seats: phase %d, red's flags %08b at tick %d", bots, r.State.Phase, r.State.Heroes[1].Flags, r.State.Tick)
			}
		}
		if r.State.Heroes[1].Flags&FlagStandIn == 0 {
			t.Errorf("%d computer seats: red's seat has no stand-in", bots)
		}
	}
}
