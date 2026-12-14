package worldgen

import (
	"fmt"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// propMeshes is one mesh per world prop. The generator places nothing: it
// only gives each prop a look inside the footprint world chose (section
// 3.5). An OnSolid prop is a Solid inside its Foot; an Overhead hangs
// wholly at or above OverheadY0, between its posts; a Flat prop is a decal.
func propMeshes(w *world.World) []Mesh {
	out := make([]Mesh, 0, len(w.Props))
	for i := range w.Props {
		if m := propMesh(w, &w.Props[i]); m != nil {
			out = append(out, *m)
		}
	}
	return out
}

// propMesh builds one prop, or nil for a kind with no look.
func propMesh(w *world.World, p *world.Prop) *Mesh {
	name := fmt.Sprintf("prop%03d", p.ID)
	switch p.Class {
	case world.PropOverhead:
		m := newMesh(name, ClassOverhead, Source{SrcProp, p.ID})
		overhead(w, m, p)
		return m
	case world.PropFlat:
		m := newMesh(name, ClassDecal, Source{SrcProp, p.ID})
		x0, y0, x1, y1 := footPx(p.Foot)
		if p.Kind == world.PropKindBays {
			m.flat(x0, y0, x1, y1, BaysY, bayCol)
		} else {
			m.flat(x0, y0, x1, y1, PoolY, poolCol[laneIdx(p.Lane)])
		}
		return m
	case world.PropObstacle:
		m := newMesh(name, ClassSolid, Source{SrcObstacle, uint16(max(p.Obstacle, 0))})
		x0, y0, x1, y1 := footPx(p.Foot)
		m.box(x0, y0, x1, y1, 0, 1.0, poleCol, poleCol)
		return m
	}
	m := newMesh(name, ClassSolid, Source{SrcProp, p.ID})
	onSolid(m, p)
	return m
}

// footPx is a box in map px.
func footPx(b world.Box) (x0, y0, x1, y1 float64) {
	return float64(b.X0) / world.Sub, float64(b.Y0) / world.Sub, float64(b.X1) / world.Sub, float64(b.Y1) / world.Sub
}

// laneIdx is a prop's lane as an index into the lamp colours (white when
// it has none).
func laneIdx(l int8) int {
	if l < 0 || l > 2 {
		return 0
	}
	return int(l)
}

// onSolid draws a standing prop as boxes inside its foot.
func onSolid(m *Mesh, p *world.Prop) {
	x0, y0, x1, y1 := footPx(p.Foot)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	post := func(r, h float64, c color.NRGBA) { m.box(cx-r, cy-r, cx+r, cy+r, 0, h, c, c) }
	switch p.Kind {
	case world.PropKindLamp:
		post(1.5, 1.9, poleCol)
		m.box(x0+0.5, y0+0.5, x1-0.5, y1-0.5, 1.9, 2.05, lampHead[laneIdx(p.Lane)], lampHead[laneIdx(p.Lane)])
	case world.PropKindSign:
		post(1.5, 1.3, poleCol)
		m.box(x0+1, y0+1, x1-1, y1-1, 1.3, 2.0, signCol, shadeCol(signCol, 0.9))
	case world.PropKindStall:
		m.box(x0+1, y0+1, x1-1, y1-1, 0, 0.9, stallCol, stallCol)
		m.box(x0, y0, x1, y1, 0.9, 1.05, awningCol, awningCol)
	case world.PropKindLanternPost:
		post(2, OverheadY1+0.1, lanternCol)
	case world.PropKindArchPost, world.PropKindCanopyPost:
		post(min(x1-cx, y1-cy), OverheadY1+0.4, poleCol)
	case world.PropKindGantryPost, world.PropKindBillboardPost:
		post(min(x1-cx, y1-cy), BoardTopY, poleCol)
	case world.PropKindTree:
		post(2, 0.7, trunkCol)
		m.box(x0, y0, x1, y1, 0.7, 1.7, treeCol, shadeCol(treeCol, 0.9))
	case world.PropKindBin:
		m.box(x0, y0, x1, y1, 0, 0.45, binCol, binCol)
	case world.PropKindShopFront:
		m.box(x0, y0, x1, y1, 0, 1.3, shopCol, shopCol)
		m.box(x0, y0, x1, y1, 1.3, 1.55, neonCol, neonCol)
	case world.PropKindScooter:
		m.box(x0+1, y0+1, x1-1, y1-1, 0, 0.4, scooterCol, scooterCol)
	case world.PropKindQueuer:
		post(min(x1-cx, y1-cy)-1, 1.5, queuerCol)
	case world.PropKindStairs:
		m.box(x0, y0, x1, y1, 0, 0.6, stairsCol, stairsCol)
	default:
		m.box(x0, y0, x1, y1, 0, 0.5, poleCol, poleCol)
	}
}

// overhead draws a prop that hangs over walkable ground: a beam from post
// to post, and for signs and billboards a board over the prop's spot.
// Every vertex is at OverheadY0 or higher.
func overhead(w *world.World, m *Mesh, p *world.Prop) {
	c, y1 := lanternCol, OverheadY1
	switch p.Kind {
	case world.PropKindArch:
		c, y1 = neonCol, OverheadY1+0.4
	case world.PropKindNeonSign, world.PropKindBillboard:
		c = poleCol
	case world.PropKindCanopy:
		x0, y0, x1, y1 := footPx(p.Foot)
		m.box(x0, y0, x1, y1, OverheadY0, OverheadY0+0.12, canopyCol, canopyCol)
		return
	}
	for k := 0; k+1 < len(p.Posts); k++ {
		a, b := w.Props[p.Posts[k]].At, w.Props[p.Posts[k+1]].At
		beam(m, fvOf(a), fvOf(b), OverheadY0, y1, c)
	}
	if p.Kind == world.PropKindNeonSign || p.Kind == world.PropKindBillboard || p.Kind == world.PropKindArch {
		x, y := p.At.PxF()
		bc := neonCol
		if p.Kind == world.PropKindBillboard {
			bc = boardCol
		}
		m.box(x-28, y-4, x+28, y+4, y1, BoardTopY, bc, bc)
	}
}

// beam is a bar BeamHalfPx wide from a to b on the map, from h0 to h1 units.
func beam(m *Mesh, a, b fv, h0, h1 float64, c color.NRGBA) {
	dx, dy := b.x-a.x, b.y-a.y
	l := max(1e-9, math.Hypot(dx, dy))
	nx, ny := -dy/l*BeamHalfPx, dx/l*BeamHalfPx
	m.prism([]fv{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}}, h0, h1, c, shadeCol(c, 0.85), nil)
}
