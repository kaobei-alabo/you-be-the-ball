package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Lane steering (architecture 4.4): no path-finding. A minion walks to a
// point MinionAhead px ahead of its projection on its lane line, at its
// own offset beside the line, clamped to how far the band lets its foot
// steer (world.Lane.SteerOff); it leaves the line only to close on its
// target, and never farther than the band either. Everything is worked
// out in the blue frame (wave.go) and only then turned back for red.

// minionWalk is minion m's walk this tick before separation, in 1/16 px:
// nothing while its target is in reach; otherwise a step at its speed
// toward its target (a unit, or a building it is near; straight at it on
// minion ground, else at the band beside it) or along its lane.
func (s *State) minionWalk(m *Minion) world.Pt {
	at := m.Body.Pos()
	st := minionStats[m.BK]
	if m.Target != 0 && s.distTo(m.Target, at) <= st.Reach {
		return world.Pt{}
	}
	ln := fwdLane(m)
	me := fwd(m.Team, at)
	var goal world.Pt
	if p, ok := s.pointOf(m.Target, at); ok && (s.isUnit(m.Target) || s.distTo(m.Target, at) <= MinionApproachR) {
		goal = fwd(m.Team, p)
		if !s.Space.Free(world.LayerMinionLane, world.FootOf(m.BK), goal) {
			goal = clampToBand(ln, goal) // off minion ground: the nearest point of the band beside it
		}
	} else {
		goal = s.laneGoal(ln, me, m.Off)
	}
	step := stepToward(me, goal, st.Speed*(1-m.St.strongest(SKSlow)))
	if m.Team == world.TeamRed {
		step = world.Pt{X: -step.X, Y: -step.Y}
	}
	return step
}

// isUnit is whether id names a 社畜 or a minion (not a building).
func (s *State) isUnit(id UnitID) bool {
	_, b := bldgIndex(id)
	return id != 0 && !b
}

// laneGoal is the point a minion at me (blue frame) walking its lane ln
// with offset off steers to. On the inside of a right-angle bend a minion
// can project onto the first leg while the point ahead on the second leg
// is where it stands already (the rule has a fixed point there, the
// world's corridor test found it); looking twice as far ahead breaks it.
func (s *State) laneGoal(ln *world.Lane, me world.Pt, off float64) world.Pt {
	d, _ := ln.Project(me)
	g := s.steerPoint(ln, d+world.MinionAhead, off)
	if world.DistPx(g, me) < 1 {
		g = s.steerPoint(ln, d+2*world.MinionAhead, off)
	}
	return g
}

// steerPoint is the point at distance d along ln, off px right of travel
// clamped to the band; if a minion's foot is not free there (beside a
// 總公司 box), it is shifted right of travel minionShift px at a time.
func (s *State) steerPoint(ln *world.Lane, d, off float64) world.Pt {
	d = max(0, min(ln.Len, d))
	f := world.FootOf(world.KindDispatch)
	lim := ln.SteerOff(d, f)
	off = max(-lim, min(lim, off))
	g := ln.Offset(d, off)
	for k := 1; k <= minionShifts && !s.Space.Free(world.LayerMinionLane, f, g); k++ {
		g = ln.Offset(d, off+minionShift*float64(k))
	}
	return g
}

// clampToBand is p moved across the lane line (keeping its distance
// along it) until a minion's foot there would be inside the band, so a
// minion closing on a target never heads for an alley.
func clampToBand(ln *world.Lane, p world.Pt) world.Pt {
	d, off := ln.Project(p)
	lim := ln.SteerOff(d, world.FootOf(world.KindDispatch))
	if math.Abs(off) <= lim {
		return p
	}
	return ln.Offset(d, max(-lim, min(lim, off)))
}

// stepToward is one tick's walk from p toward goal at speed px/s, in 1/16
// px, rounded on each axis: never past the goal, nothing under half a
// sixteenth of a pixel.
func stepToward(p, goal world.Pt, speed float64) world.Pt {
	dx, dy := float64(goal.X-p.X), float64(goal.Y-p.Y)
	n := math.Hypot(dx, dy)
	if n < 0.5 {
		return world.Pt{}
	}
	k := min(n, speed*world.Sub/TPS) / n
	return world.Pt{X: int32(math.Round(dx * k)), Y: int32(math.Round(dy * k))}
}
