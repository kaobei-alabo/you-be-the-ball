package ai

import (
	"math"

	"you-be-the-ball-cpn/internal/sim"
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
	waiting   bool
	fireAt    int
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
		sp, ok := evalSpot(me.Side, m.goal.s, m.goal.move, tgt, m.aimErr)
		if ok && sp.perp <= AimTolerancePx*StickyFactor {
			sp.ok = true
			m.goal = sp
			return
		}
	}
	m.goal, m.hasGoal = findSpot(me, tgt, m.aimErr)
}

// act walks to the goal, waits, then fires.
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
	if diff := m.goal.s - me.PathS; math.Abs(diff) > arriveTolPx {
		m.waiting = false
		return walkKeys(me.Side, me.PathS, sign(diff))
	}
	if !m.waiting {
		m.waiting = true
		m.fireAt = s.Tick + ticks(b.rng.Range(WaitMinSec, WaitMaxSec))
	}
	if s.Phase != sim.PhasePlaying || s.Tick < m.fireAt || me.PrevFire {
		return sim.Input{}
	}
	sp, ok := evalSpot(me.Side, me.PathS, m.goal.move, tgt, m.aimErr)
	if !ok || sp.perp > FireTolerancePx {
		m.hasGoal, m.waiting = false, false
		return sim.Input{}
	}
	m.lastFire = true
	in := sp.keys
	in.Fire = true
	return in
}

func sign(x float64) int {
	if x < 0 {
		return -1
	}
	return 1
}
