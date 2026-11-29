package sim

import "math"

// screenRect bounds the world; a ball that never entered the court and
// leaves it is treated as out of bounds (a safety net, see flyBall).
var screenRect = Rect{0, 0, ScreenW, ScreenH}

// flyBalls advances every flying ball in ActorID order. On the first hit it
// stops (the hit-stop freezes all other balls) and reports hit = true.
func flyBalls(s *State) (evs []Event, hit bool) {
	for i := range s.Actors {
		if s.Actors[i].Act != ActFlying {
			continue
		}
		ev, h := flyBall(s, ActorID(i))
		if ev != nil {
			evs = append(evs, ev)
		}
		if h {
			return evs, true
		}
	}
	return evs, false
}

// flyBall moves ball id along this tick's segment and resolves, in path
// order, the first of: hitting an employee, or leaving the inner court.
func flyBall(s *State, id ActorID) (Event, bool) {
	a := s.Actors[id]
	p0, p1 := a.Pos, a.Pos.Add(a.Vel)
	tEnd, exiting := 1.0, a.Entered && !Court.Inner.Contains(p1)
	if exiting {
		tEnd = exitT(Court.Inner, p0, a.Vel)
	}
	if victim, t, ok := firstHit(s.Actors, p0, a.Vel, tEnd); ok {
		s.Actors[id].Pos = p0.Add(a.Vel.Scale(t))
		return registerHit(s, id, victim), true
	}
	switch {
	case exiting:
		return land(s, id, p0.Add(a.Vel.Scale(tEnd))), false
	case !a.Entered && !screenRect.Contains(p1):
		return respawn(s, id), false
	}
	a.Pos = p1
	a.Entered = a.Entered || Court.Inner.Contains(p1)
	s.Actors[id] = a
	return nil, false
}

// firstHit returns the employee whose hit circle the segment p0 + t·v,
// t ∈ [0, tEnd], touches first. Ties go to the lower ActorID.
func firstHit(actors []Actor, p0, v Vec, tEnd float64) (ActorID, float64, bool) {
	best, bestT := ActorID(-1), math.Inf(1)
	for i, a := range actors {
		if a.Zone != ZoneInner {
			continue // the boss, dogs and other balls are never hit
		}
		if t, ok := sweepCircle(p0, v, a.Pos, ContactRadius); ok && t <= tEnd && t < bestT {
			best, bestT = ActorID(i), t
		}
	}
	return best, bestT, best >= 0
}

// sweepCircle returns the smallest t ∈ [0, 1] with |p0 + t·v − c| ≤ r.
func sweepCircle(p0, v, c Vec, r float64) (float64, bool) {
	m := p0.Sub(c)
	cc := m.Dot(m) - r*r
	if cc <= 0 {
		return 0, true
	}
	a, b := v.Dot(v), 2*m.Dot(v)
	disc := b*b - 4*a*cc
	if a == 0 || disc < 0 {
		return 0, false
	}
	t := (-b - math.Sqrt(disc)) / (2 * a)
	return t, t >= 0 && t <= 1
}

// exitT returns the t ∈ [0, 1] at which p0 + t·v (p0 inside r) crosses r's
// boundary.
func exitT(r Rect, p0, v Vec) float64 {
	t := 1.0
	for _, ax := range [2]struct{ o, d, lo, hi float64 }{
		{p0.X, v.X, r.X, r.Right()},
		{p0.Y, v.Y, r.Y, r.Bottom()},
	} {
		switch {
		case ax.d > 0:
			t = math.Min(t, (ax.hi-ax.o)/ax.d)
		case ax.d < 0:
			t = math.Min(t, (ax.lo-ax.o)/ax.d)
		}
	}
	return math.Max(0, t)
}
