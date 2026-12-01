package ai

import "github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

// targetWeight is spec 7.2: w = 1 / (1 + (d/R)^2). Distance 0 weighs 1,
// R weighs 0.5, 2R weighs 0.2.
func targetWeight(d float64) float64 {
	r := d / TargetFalloff
	return 1 / (1 + r*r)
}

// pickWeighted samples an index in proportion to weights. It returns -1 for
// an empty or all-zero list.
func pickWeighted(rng *sim.RNG, weights []float64) int {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	if total <= 0 {
		return -1
	}
	x := rng.Float64() * total
	for i, w := range weights {
		if x < w {
			return i
		}
		x -= w
	}
	return len(weights) - 1
}

// chooseTarget draws one inner actor, weighting by distance from from.
// P1 gets no special treatment [Q7].
func chooseTarget(rng *sim.RNG, s sim.State, from sim.Vec) (sim.ActorID, bool) {
	var ids []sim.ActorID
	var ws []float64
	for i, a := range s.Actors {
		if a.Zone == sim.ZoneInner {
			ids = append(ids, sim.ActorID(i))
			ws = append(ws, targetWeight(a.Pos.Dist(from)))
		}
	}
	k := pickWeighted(rng, ws)
	if k < 0 {
		return 0, false
	}
	return ids[k], true
}
