package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestDropOffEveryLane: a person who drops standing on no lane street (a
// jungle camp here), on a team the lane plan never watched, gets a
// stand-in that plays at once. It once got lane -1 and the host crashed
// (index out of range) on the stand-in's first step, two seconds after
// the drop.
func TestDropOffEveryLane(t *testing.T) {
	camp := world.PX(336, 765) // blue's side of the map, off every lane
	cases := []struct {
		name   string
		people []string
		bots   int
		seat   game.SeatID
	}{
		{"1v1", []string{"a", "b"}, 0, 1},
		{"2v2, 3 people and a computer", []string{"a", "b", "c"}, 1, 2},
		{"2v2, 4 people", []string{"a", "b", "c", "d"}, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setup := gametest.Setup(rules.Info.ID, c.people, c.bots)
			setup.Seed = 1
			g := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, Wrap(rules.New(rules.Picks(proofCast(len(setup.Seats))...))), setup)
			s := rules.StateOf(Unwrap(g.Match))
			people := func() map[game.SeatID]rules.Input {
				in := map[game.SeatID]rules.Input{}
				for i := range c.people {
					in[game.SeatID(i)] = rules.Input{}
				}
				return in
			}
			for g.State.Phase != rules.PhaseFight || g.State.Clock < 600 {
				g.Step(people())
			}
			at := camp
			if rules.TeamsOf(setup)[c.seat] == world.TeamRed {
				at = at.Mirror()
			}
			s.Tick++
			s.Space.Place(&s.Heroes[c.seat].Body, at, at, s.Tick)
			g.Step(people())
			if l, _ := laneAt(pxPt(g.State.Heroes[c.seat].X, g.State.Heroes[c.seat].Y)); l >= 0 {
				t.Fatalf("the 社畜 stands on lane %d, not off every lane", l)
			}
			from := g.State.Heroes[c.seat]
			g.Match.Away(c.seat)
			moved := false
			for step := range dropGrace + 10*sim.TPS {
				in := people()
				delete(in, c.seat)
				g.Step(in)
				if err := s.CheckSolid(); err != nil {
					t.Fatalf("step %d: %v", step, err)
				}
				h := g.State.Heroes[c.seat]
				moved = moved || h.Flags&FlagStandIn != 0 && (h.X != from.X || h.Y != from.Y)
			}
			if !moved {
				t.Error("the stand-in never walked the 社畜 off the camp")
			}
		})
	}
}
