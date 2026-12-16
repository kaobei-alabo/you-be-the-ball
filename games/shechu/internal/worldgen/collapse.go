package worldgen

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Collapse is the Ending animation of a fallen 總公司: the tower sinks
// straight down into its box, tilting at most CollapseTiltD toward the north
// (away from the camera). Sample(t) gives the vertex positions at t
// seconds, in the order of the building's Intact meshes, mesh after mesh;
// every vertex below ClearHeight is clamped inside the building box at
// every sample, so nothing leans over the plaza where units stand.
type Collapse struct {
	Dur  float32 // seconds
	base []V3    // the intact tower's vertices
	// box is the building box in units, zc its middle north-south.
	x0, z0, x1, z1, zc float32
	top                float32 // the highest vertex at rest
}

// newCollapse is the collapse of the building whose intact meshes are ms
// and whose box is b.
func newCollapse(ms []Mesh, b world.Box) Collapse {
	x0, y0, x1, y1 := footPx(b)
	c := Collapse{Dur: CollapseS, x0: unitX(x0), z0: unitZ(y0), x1: unitX(x1), z1: unitZ(y1)}
	c.zc = (c.z0 + c.z1) / 2
	for i := range ms {
		for _, p := range ms[i].Pos {
			c.base = append(c.base, p)
			c.top = max(c.top, p.Y)
		}
	}
	return c
}

// Sample writes the tower's vertices at t seconds into dst (grown as
// needed) and returns it. Before 0 it stands; after Dur it is wholly below
// the ground.
func (c *Collapse) Sample(t float32, dst []V3) []V3 {
	dst = dst[:0]
	p := 0.0
	if c.Dur > 0 {
		p = math.Min(1, math.Max(0, float64(t/c.Dur)))
	}
	sink := float32(p * p * (3 - 2*p) * float64(c.top+0.3))
	a := CollapseTiltD * math.Pi / 180 * math.Min(1, 2*p)
	sa, ca := float32(math.Sin(a)), float32(math.Cos(a))
	for _, v := range c.base {
		y := v.Y - sink
		dz := v.Z - c.zc
		o := V3{v.X, dz*sa + y*ca, c.zc + dz*ca - y*sa}
		if o.Y < world.ClearHeight {
			o.X = min(max(o.X, c.x0), c.x1)
			o.Z = min(max(o.Z, c.z0), c.z1)
		}
		dst = append(dst, o)
	}
	return dst
}
