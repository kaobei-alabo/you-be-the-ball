package worldgen

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// lotMeshes is one Solid mesh per lot of the world: the city blocks. Each
// stands wholly inside its lot's convex polygon, which world has proved to
// lie on closed cells, so nothing drawn here can stand on walkable ground.
func lotMeshes(w *world.World, g *northGap) []Mesh {
	out := make([]Mesh, 0, len(w.Lots))
	for i := range w.Lots {
		out = append(out, *lotMesh(w, &w.Lots[i], g))
	}
	return out
}

// lotMesh builds one lot: a pavement slab over the whole polygon, then a
// block set back from the streets, as tall as the lot's seed asks and the
// height rule allows, and on big lots an upper tier set back again.
func lotMesh(w *world.World, l *world.Lot, g *northGap) *Mesh {
	m := newMesh(fmt.Sprintf("lot%03d", l.ID), ClassSolid, Source{SrcLot, l.ID})
	poly := make([]fv, len(l.Poly))
	for k, p := range l.Poly {
		poly[k] = fvOf(p)
	}
	cx, cy := centroid(poly)
	half := halfIdx(w.HalfOf(world.PX(cx, cy)))
	street := func(k int) bool { return l.Edges[k].Beside != world.ShapeNone }
	pv := pavement[half]
	m.prism(poly, 0, PavementH, pv, shadeCol(pv, 0.9), street)

	mass := inset(poly, func(k int) float64 { return insetOf(l.Edges[k].Beside) })
	if mass == nil || area(mass) < MassMinArea {
		return m
	}
	s := l.Seed
	wall, roof := blockWall[half][s%4], blockRoof[half][(s>>2)%4]
	want := MassMinH + float64((s>>4)%10)*MassFloorH
	h := floorH(min(want, MassMaxH, g.polyAllowed(mass)))
	if h < MassMinH {
		return m
	}
	m.prism(mass, PavementH, h, roof, wall, nil)
	if area(mass) < TierMinArea || (s>>8)%3 == 0 {
		return m
	}
	up := inset(mass, func(int) float64 { return TierInsetPx })
	if up == nil {
		return m
	}
	hu := floorH(min(h+TierUpH, MassMaxH, g.polyAllowed(up)))
	if hu >= h+MassFloorH {
		m.prism(up, h, hu, shadeCol(roof, 1.06), shadeCol(wall, 1.04), nil)
	}
	return m
}

// insetOf is how far a block stands back from what lies beyond a lot edge.
func insetOf(k world.ShapeKind) float64 {
	switch k {
	case world.ShapeNone:
		return InsetLotPx
	case world.ShapeAlley:
		return InsetAlleyPx
	case world.ShapeMarket:
		return InsetMarketPx
	}
	return InsetStreetPx
}
