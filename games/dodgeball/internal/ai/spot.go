package ai

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// spot is a place on the path plus the keys held when firing from it.
type spot struct {
	s    float64
	move int // -1, 0, +1: which walk key (if any) is held on the Fire tick
	keys sim.Input
	perp float64 // how far the ray misses the predicted target
	ok   bool    // perp within AimTolerancePx
}

// walkKeys returns keys that make OuterIntent walk in direction m (-1/+1).
func walkKeys(side sim.Side, s float64, m int) sim.Input {
	in, _ := spotKeys(side, s, m)
	return in
}

// spotKeys returns the keys to hold for move m at s, verified against the
// sim's own interpretation; ok is false if they would not produce move m.
func spotKeys(side sim.Side, s float64, m int) (sim.Input, bool) {
	if m == 0 {
		return sim.Input{}, true
	}
	path := sim.Court.Out[side].Path
	t := path.Tangent(s).Scale(float64(m))
	in := sim.Input{Left: t.X < -0.5, Right: t.X > 0.5, Up: t.Y < -0.5, Down: t.Y > 0.5}
	mv, _ := sim.OuterIntent(side, s, in)
	return in, mv == m
}

// predictPos is where we expect the target to be when the ball arrives,
// shifted by the deliberate aim error. walkTicks is the time we still need
// to reach the firing spot: planning ahead by it makes the AI intercept a
// moving target instead of chasing a spot that recedes as fast as it walks.
func predictPos(tgt sim.Actor, from, aimErr sim.Vec, walkTicks, speed float64) sim.Vec {
	flight := walkTicks + float64(sim.WindUpTicks) + tgt.Pos.Dist(from)/speed
	p := tgt.Pos
	if tgt.Moving {
		p = p.Add(tgt.Facing.Vec().Scale(sim.InnerSpeed * flight * PredictLead))
	}
	return sim.Court.Inner.Clamp(p, sim.BodyRadius).Add(aimErr)
}

// evalSpot scores firing from path position s holding walk choice m, after
// walkTicks more ticks of walking to get there.
func evalSpot(side sim.Side, s float64, m int, tgt sim.Actor, aimErr sim.Vec, walkTicks, speed float64) (spot, bool) {
	path := sim.Court.Out[side].Path
	if next := s + float64(m)*sim.OuterSpeed; next < 0 || next > path.Len() {
		return spot{}, false
	}
	keys, ok := spotKeys(side, s, m)
	if !ok {
		return spot{}, false
	}
	_, face := sim.OuterIntent(side, s, keys)
	o, f := path.At(s), face.Vec()
	rel := predictPos(tgt, o, aimErr, walkTicks, speed).Sub(o)
	if rel.Dot(f) < MinFireRangePx {
		return spot{}, false
	}
	perp := math.Abs(rel.X*f.Y - rel.Y*f.X)
	return spot{s: s, move: m, keys: keys, perp: perp, ok: perp <= AimTolerancePx}, true
}

// findSpot searches the path: the nearest spot that aims within tolerance,
// or failing that the one that misses by least. ok is false if no spot at
// all can see the target.
func findSpot(me, tgt sim.Actor, aimErr sim.Vec, speed float64) (spot, bool) {
	path := sim.Court.Out[me.Side].Path
	var near, closest spot
	haveNear, haveClosest := false, false
	for s := 0.0; s <= path.Len(); s += SpotStepPx {
		for m := -1; m <= 1; m++ {
			sp, ok := evalSpot(me.Side, s, m, tgt, aimErr, walkTicksTo(me.PathS, s), speed)
			if !ok {
				continue
			}
			if !haveClosest || sp.perp < closest.perp {
				closest, haveClosest = sp, true
			}
			if sp.ok && (!haveNear || math.Abs(s-me.PathS) < math.Abs(near.s-me.PathS)) {
				near, haveNear = sp, true
			}
		}
	}
	if haveNear {
		return near, true
	}
	return closest, haveClosest
}

// walkTicksTo estimates how many ticks walking from s0 to s1 takes.
func walkTicksTo(s0, s1 float64) float64 { return math.Abs(s1-s0) / sim.OuterSpeed }
