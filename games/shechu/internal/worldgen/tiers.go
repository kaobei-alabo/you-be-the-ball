package worldgen

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// northGap answers the height rule's one question: how far north of a
// point on closed ground is the nearest open cell? The game camera always
// looks north (section 6.3), so a block hides only ground north of it.
type northGap struct {
	last []int16 // last[j*MaskW+i]: the lowest open row ≤ j in column i, or -1
}

// noOpen is the gap used where no open cell lies north at all (the north
// border, outside the map): any height is allowed there.
const noOpen = 1e6

// newNorthGap scans the Walk mask once, column by column.
func newNorthGap(m *world.Mask) *northGap {
	g := &northGap{last: make([]int16, world.MaskW*world.MaskH)}
	for i := range world.MaskW {
		last := int16(-1)
		for j := range world.MaskH {
			if m.Open(i, j) {
				last = int16(j)
			}
			g.last[j*world.MaskW+i] = last
		}
	}
	return g
}

// at is how many px north of y (in column i) the nearest open cell ends.
// Only cells wholly north of y count, so a point on an open cell's south
// edge is 0 px from it.
func (g *northGap) at(i int, y float64) float64 {
	if i < 0 || i >= world.MaskW {
		return noOpen
	}
	r := int(math.Ceil(y/world.MaskCell)) - 1
	if r < 0 {
		return noOpen
	}
	r = min(r, world.MaskH-1)
	o := g.last[r*world.MaskW+i]
	if o < 0 {
		return noOpen
	}
	return math.Max(0, y-float64(o+1)*world.MaskCell)
}

// allowedH is the tallest top a block may have when its north face is d px
// from open ground (the rule in config.go).
func allowedH(d float64) float64 { return allowedAt(d, lotRule) }

// rule is one form of the height rule: the view ray's pitch and how much
// ground it may hide.
type rule struct{ pitchDeg, hidePx float64 }

// The two forms: lots, kerbs and skirt; and the game buildings.
var (
	lotRule = rule{RulePitchDeg, HideAllowPx}
	bldRule = rule{BldRulePitchDeg, BldHideAllowPx}
)

// allowedAt is the tallest top at d px south of open ground under r.
func allowedAt(d float64, r rule) float64 {
	return math.Tan(r.pitchDeg*math.Pi/180) * (d + r.hidePx) / world.PxPerUnit
}

// polyAllowed is the tallest flat top convex polygon p may carry. In each
// mask column the polygon spans, the binding point is its northernmost one
// there (further south the same open cell is only further away, because
// the polygon stands on closed ground), so it is enough to test each
// column at the minimum of p's north edge over that column.
func (g *northGap) polyAllowed(p []fv) float64 { return g.polyAllowedAt(p, lotRule) }

// polyAllowedAt is polyAllowed under rule r.
func (g *northGap) polyAllowedAt(p []fv, r rule) float64 {
	x0, _, x1, _ := bounds(p)
	best := math.Inf(1)
	for i := int(math.Floor(x0 / world.MaskCell)); float64(i*world.MaskCell) <= x1; i++ {
		a := math.Max(float64(i*world.MaskCell), x0)
		b := math.Min(float64((i+1)*world.MaskCell), x1)
		y := math.Inf(1)
		for _, x := range []float64{a, b} {
			if t, ok := topAt(p, x); ok {
				y = math.Min(y, t)
			}
		}
		for _, v := range p {
			if v.x >= a && v.x <= b {
				y = math.Min(y, v.y)
			}
		}
		if math.IsInf(y, 1) {
			continue
		}
		best = math.Min(best, allowedAt(g.at(i, y), r))
	}
	return best
}

// floorH rounds a height down to whole floors.
func floorH(h float64) float64 { return math.Floor(h/MassFloorH+1e-9) * MassFloorH }
