package sim

import "math"

// separationIters bounds the push-apart passes that resolve employee overlap.
const separationIters = 16

// moveActors applies one tick of input to every actor: employees walk,
// outfield actors walk, aim, wind up and recover. canFire is false during
// the countdown [3.2]. Balls in flight are advanced separately (flyBalls).
func moveActors(s *State, f Frame, canFire bool) []Event {
	var evs []Event
	speed := LaunchSpeed(*s) // zones only change on a hit, never mid-tick here
	for i, a := range s.Actors {
		id := ActorID(i)
		in := f.InputFor(id)
		if a.Zone == ZoneInner {
			a = moveInner(a, in)
		} else {
			var ev Event
			a, ev = stepOuter(a, id, in, canFire, speed)
			if ev != nil {
				evs = append(evs, ev)
			}
		}
		a.PrevFire = in.Fire
		s.Actors[i] = a
	}
	separateInner(s.Actors)
	return evs
}

// moveInner walks an employee one tick in the held direction [5.1].
func moveInner(a Actor, in Input) Actor {
	d, ok := DirFromInput(in)
	a.Moving = ok
	if ok {
		a.Facing = d
		a.Pos = Court.Inner.Clamp(a.Pos.Add(d.Vec().Scale(InnerSpeed)), BodyRadius)
	}
	return a
}

// separateInner pushes overlapping employees apart, pairwise in ActorID
// order, until no pair overlaps or the pass limit is reached.
func separateInner(actors []Actor) {
	for it := 0; it < separationIters; it++ {
		moved := false
		for i := range actors {
			for j := i + 1; j < len(actors); j++ {
				if actors[i].Zone == ZoneInner && actors[j].Zone == ZoneInner {
					moved = pushApart(&actors[i], &actors[j]) || moved
				}
			}
		}
		if !moved {
			return
		}
	}
}

// pushApart separates a and b so their body circles just touch, each
// moving half the overlap (the free one takes the rest at a wall).
func pushApart(a, b *Actor) bool {
	const minGap = 2 * BodyRadius
	delta := b.Pos.Sub(a.Pos)
	d := delta.Len()
	if d >= minGap-1e-9 {
		return false
	}
	n := Vec{1, 0} // deterministic split for coincident actors
	if d > 0 {
		n = delta.Scale(1 / d)
	}
	half := (minGap - d) / 2
	newA := Court.Inner.Clamp(a.Pos.Sub(n.Scale(half)), BodyRadius)
	shortfall := half - a.Pos.Sub(newA).Dot(n) // how far a fell short at a wall
	newB := Court.Inner.Clamp(b.Pos.Add(n.Scale(half+math.Max(0, shortfall))), BodyRadius)
	a.Pos, b.Pos = newA, newB
	return true
}

// walkOuter moves an idle outfield actor along its path and re-aims it,
// using the same OuterIntent the AI plans with [5.2].
func walkOuter(a Actor, in Input) Actor {
	path := Court.Out[a.Side].Path
	move, facing := OuterIntent(a.Side, a.PathS, in)
	s := math.Max(0, math.Min(path.Len(), a.PathS+float64(move)*OuterSpeed))
	a.Moving = s != a.PathS
	a.PathS, a.Pos, a.Facing = s, path.At(s), facing
	return a
}
