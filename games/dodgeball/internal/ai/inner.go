package ai

import "github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

// stay is the "do not move" candidate of a dodge.
const stay = -1

// innerMem is what an employee AI remembers between evaluations.
type innerMem struct {
	started bool
	next    int // tick of the next evaluation
	held    sim.Input
	wander  sim.Vec
	hasWand bool
}

// dirKeys maps each Dir8 to the keys that walk that way.
var dirKeys = [8]sim.Input{
	sim.DirDown:      {Down: true},
	sim.DirDownRight: {Down: true, Right: true},
	sim.DirRight:     {Right: true},
	sim.DirUpRight:   {Up: true, Right: true},
	sim.DirUp:        {Up: true},
	sim.DirUpLeft:    {Up: true, Left: true},
	sim.DirLeft:      {Left: true},
	sim.DirDownLeft:  {Down: true, Left: true},
}

// nextInner holds the previous decision until the reaction time has passed.
func (b *Brain) nextInner(s sim.State, me sim.Actor) sim.Input {
	m := &b.inner
	if m.started && s.Tick < m.next {
		return m.held
	}
	m.started = true
	m.next = s.Tick + ticks(b.rng.Range(ReactMinSec, ReactMaxSec))
	m.held = b.decideInner(s, me)
	return m.held
}

func (b *Brain) decideInner(s sim.State, me sim.Actor) sim.Input {
	others := innerPositions(s, b.self)
	ths := withCover(threatsOf(s, b.self), others)
	if len(ths) > 0 {
		if clear, _ := trajectory(me.Pos, stay, others, ths); clear < DodgeClearance &&
			b.rng.Float64() >= InnerMissRate {
			return dodge(me.Pos, others, ths)
		}
	}
	return b.wander(me.Pos)
}

// dodge picks the direction (or standing still) that keeps the most distance
// from every threat, nudged towards the court centre.
func dodge(pos sim.Vec, others []sim.Vec, ths []threat) sim.Input {
	centre := sim.Court.Inner.Center()
	best, bestScore := stay, -1e18
	for d := stay; d < 8; d++ {
		clear, end := trajectory(pos, d, others, ths)
		if score := clear - CenterBias*end.Dist(centre); score > bestScore {
			best, bestScore = d, score
		}
	}
	if best == stay {
		return sim.Input{}
	}
	return dirKeys[best]
}

// wander drifts around the court centre while nothing threatens us.
func (b *Brain) wander(pos sim.Vec) sim.Input {
	m := &b.inner
	if !m.hasWand || pos.Dist(m.wander) < WanderArrivePx || b.rng.Float64() < WanderRetarget {
		c := sim.Court.Inner.Center()
		m.wander = sim.Vec{
			X: c.X + b.rng.Range(-WanderRangeX, WanderRangeX),
			Y: c.Y + b.rng.Range(-WanderRangeY, WanderRangeY),
		}
		m.hasWand = true
	}
	if b.rng.Float64() < WanderPauseOdds {
		return sim.Input{}
	}
	return keysToward(m.wander.Sub(pos))
}

// keysToward presses the keys that head roughly along v.
func keysToward(v sim.Vec) sim.Input {
	l := v.Len()
	if l < WanderArrivePx {
		return sim.Input{}
	}
	return sim.Input{
		Left:  v.X < -keyThreshold*l,
		Right: v.X > keyThreshold*l,
		Up:    v.Y < -keyThreshold*l,
		Down:  v.Y > keyThreshold*l,
	}
}
