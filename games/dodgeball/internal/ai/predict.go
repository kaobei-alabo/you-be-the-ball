package ai

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// threat is a ball (flying actor) or a ball about to launch (wind-up).
type threat struct {
	pos, vel sim.Vec
	delay    int     // ticks before it starts moving
	end      float64 // tick after which another employee has blocked it
}

// at is the threat's position t ticks from now.
func (th threat) at(t float64) sim.Vec {
	moved := t - float64(th.delay)
	if moved <= 0 {
		return th.pos
	}
	return th.pos.Add(th.vel.Scale(moved))
}

// threatsOf lists every flying or winding-up actor other than self.
func threatsOf(s sim.State, self sim.ActorID) []threat {
	var out []threat
	for i, a := range s.Actors {
		if sim.ActorID(i) == self {
			continue
		}
		switch a.Act {
		case sim.ActFlying:
			out = append(out, threat{pos: a.Pos, vel: a.Vel, end: math.Inf(1)})
		case sim.ActWindUp:
			v := a.Facing.Vec().Scale(sim.LaunchSpeed(s))
			out = append(out, threat{pos: a.Pos, vel: v, delay: a.ActTicks, end: math.Inf(1)})
		}
	}
	return out
}

// innerPositions are the positions of the other employees (obstacles/cover).
func innerPositions(s sim.State, self sim.ActorID) []sim.Vec {
	var out []sim.Vec
	for i, a := range s.Actors {
		if sim.ActorID(i) != self && a.Zone == sim.ZoneInner {
			out = append(out, a.Pos)
		}
	}
	return out
}

// withCover sets each threat's end to the moment it would reach a coworker,
// so standing behind someone counts as safe.
func withCover(ths []threat, others []sim.Vec) []threat {
	out := make([]threat, len(ths))
	contact := sim.ContactRadius
	for i, th := range ths {
		out[i] = th
		vv := th.vel.Dot(th.vel)
		if vv == 0 {
			continue
		}
		for _, o := range others {
			r := o.Sub(th.pos)
			u := r.Dot(th.vel) / vv
			if u < 0 || r.Sub(th.vel.Scale(u)).Len() >= contact {
				continue
			}
			out[i].end = math.Min(out[i].end, float64(th.delay)+u)
		}
	}
	return out
}

// stepInner advances an employee one tick in direction d (-1 = stay),
// honouring the court bounds and static coworkers.
func stepInner(p sim.Vec, d int, others []sim.Vec) sim.Vec {
	if d < 0 {
		return p
	}
	next := sim.Court.Inner.Clamp(p.Add(sim.Dir8(d).Vec().Scale(sim.InnerSpeed)), sim.BodyRadius)
	for _, o := range others {
		if next.Dist(o) < 2*sim.BodyRadius && next.Dist(o) < p.Dist(o) {
			return p
		}
	}
	return next
}

// trajectory simulates walking in direction d and returns the smallest
// distance to any live threat plus the final position.
func trajectory(start sim.Vec, d int, others []sim.Vec, ths []threat) (float64, sim.Vec) {
	p, minD := start, ClearanceCap
	for t := 0; t <= DodgeHorizonTick; t++ {
		if t%DodgeSampleTick == 0 {
			for _, th := range ths {
				if float64(t) < th.end {
					minD = math.Min(minD, p.Dist(th.at(float64(t))))
				}
			}
		}
		p = stepInner(p, d, others)
	}
	return minD, p
}
