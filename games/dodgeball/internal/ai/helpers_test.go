package ai

import "github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

// inner returns an idle employee at p.
func inner(p sim.Vec) sim.Actor {
	return sim.Actor{Role: sim.RoleEmployee, Zone: sim.ZoneInner, Pos: p, OutDay: -1}
}

// outerAt returns an idle outfield actor on side at path position s.
func outerAt(side sim.Side, s float64) sim.Actor {
	return sim.Actor{
		Role: sim.RoleBoss, Zone: sim.ZoneOuter, Side: side, PathS: s,
		Pos: sim.Court.Out[side].Path.At(s), OutDay: -1,
	}
}

// stateOf builds a Playing state from actors.
func stateOf(actors ...sim.Actor) sim.State {
	return sim.State{Phase: sim.PhasePlaying, Actors: actors, Rules: sim.DefaultRules()}
}

func hasVertical(in sim.Input) bool { return in.Up || in.Down }
