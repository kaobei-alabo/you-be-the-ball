package worldgen

import (
	"fmt"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 14 game buildings, each in its four damage states. Everything is a
// Solid with the building as Source, inside the building box: a plinth over
// the whole box (so the box always looks solid, even as a ruin), then tiers
// set BldInsetPx inside it, low to the north and tall to the south, so a
// building hides little more than its own box from the camera.
//
// Buildings keep the height rule too (config.go), wherever open ground
// lies north of them, in its form for buildings (bldRule): a
// 2-unit north tier hid two thirds of a 社畜 standing legally on the
// plaza north of the blue 總公司, which looked like a ghost inside the
// building. So every part (plinth, tiers with their cap, rubble) is
// capped at what its own north edge allows; a building with only blocks
// or the border to its north is unchanged.

// buildingMeshes builds all four states of building i.
func buildingMeshes(w *world.World, i int, gap *northGap) BuildingMeshes {
	b := &w.Buildings[i]
	return BuildingMeshes{
		Intact: []Mesh{*bldState(b, i, gap, "intact", 1, 1, 0)},
		Hurt:   []Mesh{*bldState(b, i, gap, "hurt", 1, 0.8, 0.35)},
		Low:    []Mesh{*bldState(b, i, gap, "low", 0.55, 0.65, 0.5)},
		Ruin:   []Mesh{*bldRuin(b, i, gap)},
	}
}

// rectPoly is the rectangle as a polygon (counter-clockwise on the map).
func rectPoly(x0, y0, x1, y1 float64) []fv { return []fv{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}} }

// rectAllowed is the tallest top the rectangle may carry under the rule.
// It is grown by a hair first so that an edge lying exactly on a cell
// edge also answers for the open cells on its other side, as the
// conservative raster (and TestHeightRule) counts it.
func rectAllowed(gap *northGap, x0, y0, x1, y1 float64) float64 {
	const hair = 0.01 // px
	return gap.polyAllowedAt(rectPoly(x0-hair, y0-hair, x1+hair, y1+hair), bldRule)
}

// bldPlinthH is the plinth's height on b: PlinthH, or lower where the
// rule allows less over the whole box.
func bldPlinthH(b *world.Building, gap *northGap) float64 {
	x0, y0, x1, y1 := footPx(b.Box)
	return math.Min(PlinthH, rectAllowed(gap, x0, y0, x1, y1))
}

// bldTiers is the tier footprints of b, north to south, with their heights
// as designed and the most each may be under the height rule (its cap
// included).
func bldTiers(b *world.Building, gap *northGap) (polys [][]fv, hs, caps []float64) {
	x0, y0, x1, y1 := footPx(b.Box)
	x0, y0, x1, y1 = x0+BldInsetPx, y0+BldInsetPx, x1-BldInsetPx, y1-BldInsetPx
	th := tierH[min(int(b.Tier), 2)]
	n := 2
	if th[2] > 0 {
		n = 3
	}
	for k := range n {
		ya := y0 + (y1-y0)*float64(k)/float64(n)
		yb := y0 + (y1-y0)*float64(k+1)/float64(n)
		polys = append(polys, rectPoly(x0, ya, x1, yb))
		hs = append(hs, th[k])
		caps = append(caps, rectAllowed(gap, x0, ya, x1, yb)-CapH)
	}
	return polys, hs, caps
}

// bldState is one standing state: heights scaled by hs, colours darkened
// by shade and greyed by grey (0 = as built).
func bldState(b *world.Building, i int, gap *northGap, state string, hs, shade, grey float64) *Mesh {
	m := newMesh(fmt.Sprintf("bld%02d_%s", i, state), ClassSolid, Source{SrcBuilding, uint16(i)})
	t := min(int(b.Team), 1)
	tint := func(c color.NRGBA) color.NRGBA { return shadeCol(mix(c, rubbleCol, grey), shade) }
	x0, y0, x1, y1 := footPx(b.Box)
	ph := bldPlinthH(b, gap)
	m.box(x0, y0, x1, y1, 0, ph, tint(bldPlinth[t]), tint(bldPlinth[t]))
	polys, h, caps := bldTiers(b, gap)
	top, ti := 0.0, -1
	for k, p := range polys {
		hk := math.Min(max(ph+0.3, h[k]*hs), caps[k])
		if hk <= ph {
			continue // the rule leaves no room above the plinth here
		}
		m.prism(p, ph, hk, tint(shadeCol(bldWall[t], 1.25)), tint(bldWall[t]), nil)
		if hk > top {
			top, ti = hk, k
		}
	}
	if grey < 0.5 && ti >= 0 {
		cp := inset(polys[ti], func(int) float64 { return CapInsetPx })
		if cp != nil {
			m.prism(cp, top, top+CapH, tint(teamCol[t]), tint(teamCol[t]), nil)
		}
	}
	return m
}

// bldRuin is a fallen building: the plinth as rubble and three heaps, all
// inside the box, still solid, each no higher than the rule allows.
func bldRuin(b *world.Building, i int, gap *northGap) *Mesh {
	m := newMesh(fmt.Sprintf("bld%02d_ruin", i), ClassSolid, Source{SrcBuilding, uint16(i)})
	x0, y0, x1, y1 := footPx(b.Box)
	ph := bldPlinthH(b, gap)
	m.box(x0, y0, x1, y1, 0, ph, rubbleCol, shadeCol(rubbleCol, 0.85))
	x0, y0, x1, y1 = x0+BldInsetPx, y0+BldInsetPx, x1-BldInsetPx, y1-BldInsetPx
	w, h := x1-x0, y1-y0
	heaps := [3][5]float64{{0, 0, 0.55, 0.45, 1.0}, {0.4, 0.35, 1, 0.8, 0.8}, {0.1, 0.6, 0.6, 1, 0.65}}
	for k, r := range heaps {
		c := shadeCol(rubbleCol, 0.9+0.08*float64(k))
		hx0, hy0, hx1, hy1 := x0+w*r[0], y0+h*r[1], x0+w*r[2], y0+h*r[3]
		if top := math.Min(r[4], rectAllowed(gap, hx0, hy0, hx1, hy1)); top > ph {
			m.box(hx0, hy0, hx1, hy1, ph, top, c, shadeCol(c, 0.85))
		}
	}
	return m
}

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
