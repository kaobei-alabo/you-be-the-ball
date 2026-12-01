package ai

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// outerMem is what an outfield AI remembers.
type outerMem struct {
	side      sim.Side
	hasTarget bool
	target    sim.ActorID
	aimErr    sim.Vec
	noSpot    int // consecutive ticks without a firing spot
	hasGoal   bool
	goal      spot
	replanAt  int
	wait      int // Playing ticks still to wait before firing, drawn at the lock
	lastFire  bool
}

func (b *Brain) nextOuter(s sim.State, me sim.Actor) sim.Input {
	m := &b.outer
	if me.Side != m.side {
		*m = outerMem{side: me.Side}
	}
	if me.Act != sim.ActIdle { // launched (or stunned): the lock is released
		*m = outerMem{side: me.Side}
		return sim.Input{}
	}
	if m.lastFire { // release Fire so the next press is a clean edge
		m.lastFire = false
		return sim.Input{}
	}
	tgt, ok := b.ensureTarget(s, me)
	if !ok {
		return sim.Input{}
	}
	b.replan(s, me, tgt)
	return b.act(s, me, tgt)
}

// ensureTarget keeps the locked target or draws a new one.
func (b *Brain) ensureTarget(s sim.State, me sim.Actor) (sim.Actor, bool) {
	m := &b.outer
	if m.hasTarget && int(m.target) < len(s.Actors) &&
		s.Actors[m.target].Zone == sim.ZoneInner && m.noSpot < ticks(NoSpotTimeoutSec) {
		return s.Actors[m.target], true
	}
	*m = outerMem{side: m.side}
	id, ok := chooseTarget(&b.rng, s, me.Pos)
	if !ok {
		return sim.Actor{}, false
	}
	ang := b.rng.Range(0, 2*math.Pi)
	rad := AimErrorPx * math.Sqrt(b.rng.Float64())
	m.hasTarget, m.target = true, id
	// The pause before shooting [spec 7.2] starts at the lock, so chasing a
	// moving firing spot never restarts it, and only counts Playing time, so
	// targets locked during the countdown do not all fire at GO [spec 17.3].
	m.wait = ticks(b.rng.Range(WaitMinSec, WaitMaxSec))
	m.aimErr = sim.Vec{X: rad * math.Cos(ang), Y: rad * math.Sin(ang)}
	return s.Actors[id], true
}

// replan refreshes the firing spot every ReplanTicks.
func (b *Brain) replan(s sim.State, me, tgt sim.Actor) {
	m := &b.outer
	if m.hasGoal && s.Tick < m.replanAt {
		return
	}
	m.replanAt = s.Tick + ReplanTicks
	if m.hasGoal {
		sp, ok := evalSpot(me.Side, m.goal.s, m.goal.move, tgt, m.aimErr, walkTicksTo(me.PathS, m.goal.s), sim.LaunchSpeed(s))
		if ok && sp.perp <= AimTolerancePx*StickyFactor {
			sp.ok = true
			m.goal = sp
			return
		}
	}
	m.goal, m.hasGoal = findSpot(me, tgt, m.aimErr, sim.LaunchSpeed(s))
}

// act walks to the goal and fires once the lock-time pause has elapsed.
func (b *Brain) act(s sim.State, me, tgt sim.Actor) sim.Input {
	m := &b.outer
	if !m.hasGoal || !m.goal.ok {
		m.noSpot++
	} else {
		m.noSpot = 0
	}
	if !m.hasGoal {
		return sim.Input{}
	}
	if s.Phase == sim.PhasePlaying && m.wait > 0 {
		m.wait--
	}
	ready := s.Phase == sim.PhasePlaying && m.wait <= 0 && !me.PrevFire
	if ready {
		// Fire from wherever we are as soon as any key choice lines up: the
		// planned spot drifts with a moving target and may never be reached.
		if sp, ok := shotFromHere(me, tgt, m.aimErr, sim.LaunchSpeed(s)); ok {
			m.lastFire = true
			in := sp.keys
			in.Fire = true
			return in
		}
	}
	if diff := m.goal.s - me.PathS; math.Abs(diff) > arriveTolPx {
		return walkKeys(me.Side, me.PathS, sign(diff))
	}
	if ready {
		m.hasGoal = false // at the spot but misaligned: re-plan next tick
	}
	return sim.Input{}
}

// shotFromHere returns the best-aimed key choice at the current position, if
// one passes within FireTolerancePx of the predicted target (the same check
// used before pressing Fire at a planned spot).
func shotFromHere(me, tgt sim.Actor, aimErr sim.Vec, speed float64) (spot, bool) {
	best, found := spot{}, false
	for mv := -1; mv <= 1; mv++ {
		sp, ok := evalSpot(me.Side, me.PathS, mv, tgt, aimErr, 0, speed)
		if ok && sp.perp <= FireTolerancePx && (!found || sp.perp < best.perp) {
			best, found = sp, true
		}
	}
	return best, found
}

func sign(x float64) int {
	if x < 0 {
		return -1
	}
	return 1
}
