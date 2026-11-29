package sim

import "testing"

// playing returns a Playing-phase state holding exactly the given actors.
func playing(actors ...Actor) State {
	return State{Phase: PhasePlaying, Actors: actors, RNG: NewRNG(1), Rules: DefaultRules()}
}

// emp is an idle employee standing at (x, y).
func emp(x, y float64) Actor {
	return Actor{Role: RoleEmployee, Zone: ZoneInner, Pos: Vec{x, y}, Facing: DirDown, OutDay: -1}
}

// outerAt is an idle outfield actor standing at arc length s on side.
func outerAt(role Role, side Side, s float64) Actor {
	path := Court.Out[side].Path
	return Actor{
		Role: role, Zone: ZoneOuter, Side: side, PathS: s, Pos: path.At(s),
		Facing: facingOf(path.Normal(s)), OutDay: -1,
	}
}

// ball is an outfield actor (launched from side) flying from pos along dir.
func ball(side Side, pos, dir Vec, entered bool) Actor {
	return Actor{
		Role: RoleEmployee, Zone: ZoneOuter, Side: side, Pos: pos,
		Act: ActFlying, Vel: dir.Norm().Scale(DefaultRules().BallSpeed), Entered: entered, OutDay: 3,
	}
}

// inputs builds a Frame with in for actor id and nothing for the others.
func inputs(n int, id ActorID, in Input) Frame {
	f := Frame{Inputs: make([]Input, n)}
	f.Inputs[id] = in
	return f
}

// run steps s n times with the same frame, collecting every event.
func run(s State, n int, f Frame) (State, []Event) {
	var all []Event
	for i := 0; i < n; i++ {
		var evs []Event
		s, evs = Step(s, f)
		all = append(all, evs...)
	}
	return s, all
}

// runUntil steps with frame f until an event satisfying pred fires or limit
// ticks pass. It returns the state, the matching event and the tick count.
func runUntil(t *testing.T, s State, f Frame, limit int, pred func(Event) bool) (State, Event, int) {
	t.Helper()
	for i := 1; i <= limit; i++ {
		var evs []Event
		s, evs = Step(s, f)
		for _, e := range evs {
			if pred(e) {
				return s, e, i
			}
		}
	}
	t.Fatalf("no matching event within %d ticks", limit)
	return s, nil, 0
}

func isType[T Event](e Event) bool {
	_, ok := e.(T)
	return ok
}

func countType[T Event](evs []Event) int {
	n := 0
	for _, e := range evs {
		if isType[T](e) {
			n++
		}
	}
	return n
}
