package worldgen

import (
	"fmt"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Props come from world.Props only: the generator places nothing, it only
// gives each prop a look inside the footprint world chose (section 3.5).
// An OnSolid prop is a Solid inside its Foot below ClearHeight (a road
// sign's board, above it, may reach over closed ground beside the foot);
// an Overhead hangs wholly at or above OverheadY0; a Flat prop (light
// pools, painted bays) has no mesh: it is painted into the ground
// (light.go), which costs no draw.
//
// No dark pole or beam may cross the middle of a lane in the picture. The
// camera looks north, so anything tall on a street's south kerb is drawn
// reaching north over the street, h·0.7 units for a top h units up: lamps
// stay under ClearHeight and pale, posts that would reach the middle are
// short, and boards that must hang high are moved south by what they would
// reach, so they are drawn over the kerb they stand behind.

// propPieces is every prop as pieces in the prop chunks.
func propPieces(w *world.World, atl *atlas) []*piece {
	var out []*piece
	for i := range w.Props {
		p := &w.Props[i]
		x, y := p.At.PxF()
		for _, m := range propMeshes(w, p, atl) {
			if len(m.Idx) == 0 {
				continue
			}
			lo, hi := meshBounds(m)
			x0, y0 := pxOf(lo)
			x1, y1 := pxOf(hi)
			pc := newPiece(m, rectPoly(x0, y0, x1, y1), float64(lo.Y), float64(hi.Y), nil)
			pc.key = propChunkOf(x, y)
			out = append(out, pc)
		}
	}
	return out
}

// propMeshes builds one prop: nil for a flat one.
func propMeshes(w *world.World, p *world.Prop, atl *atlas) []*Mesh {
	name := fmt.Sprintf("prop%03d", p.ID)
	switch p.Class {
	case world.PropFlat:
		return nil
	case world.PropOverhead:
		m := newMesh(name+"_top", ClassOverhead, Source{SrcProp, p.ID})
		overhead(w, m, p, atl)
		return []*Mesh{m}
	case world.PropObstacle:
		m := newMesh(name, ClassSolid, Source{SrcObstacle, uint16(max(p.Obstacle, 0))})
		x0, y0, x1, y1 := footPx(p.Foot)
		m.box(x0, y0, x1, y1, 0, 1.0, poleCol, poleCol)
		return []*Mesh{m}
	}
	m := newMesh(name, ClassSolid, Source{SrcProp, p.ID})
	onSolid(w, m, p, atl)
	return []*Mesh{m}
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

// facing is a prop's front direction on the map from its Yaw.
func facing(p *world.Prop) (fx, fy float64) {
	return math.Cos(float64(p.Yaw)), math.Sin(float64(p.Yaw))
}

// onSolid draws a standing prop inside its foot.
func onSolid(w *world.World, m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	post := func(r, h float64, c color.NRGBA) { m.box(cx-r, cy-r, cx+r, cy+r, 0, h, c, shadeCol(c, 0.9)) }
	switch p.Kind {
	case world.PropKindLamp:
		lamp(m, p, atl)
	case world.PropKindSign:
		roadSign(w, m, p, atl)
	case world.PropKindStall:
		stall(m, p, atl)
	case world.PropKindLanternPost:
		post(1.5, OverheadY1+0.1, lanternPostCol)
		m.box(cx-2.5, cy-2.5, cx+2.5, cy+2.5, OverheadY1+0.1, OverheadY1+0.2, goldCol, goldCol)
	case world.PropKindArchPost:
		r := min(x1-cx, y1-cy)
		m.box(cx-r, cy-r, cx+r, cy+r, 0, 0.3, stoneCol, stoneCol)
		if northOfPair(w, p, world.PropKindArch) {
			post(r-0.5, ArchBarZ0-0.12, archCol)
		} else { // a short lantern pillar: a tall one would cross the street in the picture
			post(r-0.5, ArchStubH, archCol)
			m.box(cx-2.5, cy-2.5, cx+2.5, cy+2.5, ArchStubH, ArchStubH+0.25, lanternCol, shadeCol(lanternCol, 1.2))
		}
	case world.PropKindCanopyPost:
		post(min(x1-cx, y1-cy)-0.5, OverheadY0, canopyPostCol)
	case world.PropKindGantryPost:
		gantryPost(w, m, p, atl)
	case world.PropKindBillboardPost:
		post(min(x1-cx, y1-cy), BillboardPostH, poleLight)
	case world.PropKindTree:
		tree(m, cx, cy, min(x1-cx, y1-cy), p.Variant)
	case world.PropKindBin:
		m.box(x0+0.5, y0+0.5, x1-0.5, y1-0.5, 0, 0.42, shadeCol(binCol, 1.25), binCol)
	case world.PropKindShopFront:
		shopFront(m, p, atl)
	case world.PropKindScooter:
		scooter(m, x0, y0, x1, y1, p)
	case world.PropKindQueuer:
		queuer(m, cx, cy, min(x1-cx, y1-cy), p.Variant)
	case world.PropKindStairs:
		stairs(m, p, atl)
	case world.PropKindBusStop:
		busStop(m, p, atl)
	default:
		m.box(x0, y0, x1, y1, 0, 0.5, poleCol, poleCol)
	}
}

// lamp is a pale pole with its lane's light on top and its half's banner
// (map.md: a blue 慣老闆 or red 大餅 banner on every lamp post) facing the
// street, its back plain.
func lamp(m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	m.prism(rectPoly(cx-1, cy-1, cx+1, cy+1), 0, LampH, poleLight, shadeCol(poleLight, 0.92), nil)
	head := lampHead[laneIdx(p.Lane)]
	// The head: its lit top and the face toward the camera.
	m.flat(x0+0.8, y0+0.8, x1-0.8, y1-0.8, LampH+0.14, shadeCol(head, 1.2))
	m.face(fv{x0 + 0.8, y1 - 0.8}, fv{x1 - 0.8, y1 - 0.8}, LampH, LampH+0.14, 0, 1, head, head, whiteRect)
	fx, fy := facing(p)
	h := halfIdx(p.Half)
	if h > 1 {
		return
	}
	text := [2]string{"慣\n老\n闆", "大\n餅"}[h]
	r, col := atl.sign(text, rgb(0xffffff), teamCol[h], 1)
	if fy < FasciaFaceCam {
		r.uv, col = whiteRect, teamCol[h] // turned from the camera: a plain banner (TestTextFacesTheCamera)
	}
	// The banner hangs on the pole's street side, across the facing.
	bx, by := cx+fx*1.6, cy+fy*1.6
	w := (x1 - x0) / 2 * 0.9
	a, b := fv{bx - fy*w, by + fx*w}, fv{bx + fy*w, by - fx*w}
	m.face(a, b, BannerZ0, BannerZ1, fx, fy, col, col, r.uv)
	m.face(a, b, BannerZ0, BannerZ1, -fx, -fy, shadeCol(teamCol[h], 0.8), shadeCol(teamCol[h], 0.8), whiteRect)
}

// tree is a trunk and two stacked crowns.
func tree(m *Mesh, cx, cy, r float64, v uint8) {
	m.box(cx-1.2, cy-1.2, cx+1.2, cy+1.2, 0, 0.55, trunkCol, trunkCol)
	c := treeCols[int(v)%len(treeCols)]
	m.prism(octagon(cx, cy, r), 0.55, 1.15, shadeCol(c, 1.1), c, nil)
	m.prism(octagon(cx, cy-0.5, r*0.66), 1.15, 1.55, shadeCol(c, 1.25), shadeCol(c, 1.05), nil)
}

// scooter is a parked scooter facing its front, inside its foot.
func scooter(m *Mesh, x0, y0, x1, y1 float64, p *world.Prop) {
	c := scooterCols[int(p.Variant)%len(scooterCols)]
	cx := (x0 + x1) / 2
	m.box(cx-2.6, y0+0.5, cx+2.6, y1-0.5, 0, 0.34, c, shadeCol(c, 0.7))
	m.box(x0+0.5, y0+0.5, x1-0.5, y0+2, 0.34, 0.5, steelCol, steelCol)
	if p.Variant%2 == 0 { // a helmet on the mirror
		m.box(x1-3.5, y0+0.5, x1-0.5, y0+3, 0.5, 0.62, helmetCols[p.Variant/2%2], helmetCols[p.Variant/2%2])
	}
}

// queuer is one of 手搖飲排隊人龍: a small standing figure.
func queuer(m *Mesh, cx, cy, r float64, v uint8) {
	c := queueCols[int(v)%len(queueCols)]
	m.box(cx-r*0.5, cy-r*0.35, cx+r*0.5, cy+r*0.35, 0, 0.5, jeansCol, jeansCol)
	m.box(cx-r*0.6, cy-r*0.4, cx+r*0.6, cy+r*0.4, 0.5, 0.95, c, shadeCol(c, 0.85))
	m.box(cx-r*0.35, cy-r*0.35, cx+r*0.35, cy+r*0.35, 0.95, 1.2, skinCol, skinCol)
}

// beam is a bar BeamHalfPx wide from a to b on the map, from h0 to h1 units.
func beam(m *Mesh, a, b fv, h0, h1 float64, c color.NRGBA) {
	dx, dy := b.x-a.x, b.y-a.y
	l := max(1e-9, math.Hypot(dx, dy))
	nx, ny := -dy/l*BeamHalfPx, dx/l*BeamHalfPx
	m.prism([]fv{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}}, h0, h1, c, shadeCol(c, 0.85), nil)
}

// northOfPair is whether post p is the northern post of the overhead of
// kind k that it holds up.
func northOfPair(w *world.World, p *world.Prop, k world.PropKind) bool {
	for i := range w.Props {
		q := &w.Props[i]
		if q.Kind != k {
			continue
		}
		for _, id := range q.Posts {
			if id == p.ID {
				for _, o := range q.Posts {
					if o != p.ID && w.Props[o].At.Y < p.At.Y {
						return false
					}
				}
				return true
			}
		}
	}
	return true
}

// busStop is a bus shelter: a back panel with a lit advert, a thin roof
// and a bench, open to the street it faces; the route sign at one end.
func busStop(m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	_, fy := facing(p)
	back, front := y0, y1 // facing south: the panel at the north side
	if fy < 0 {
		back, front = y1, y0
	}
	dir := 1.0
	if fy < 0 {
		dir = -1
	}
	m.box(x0, math.Min(back, back+dir*2), x1, math.Max(back, back+dir*2), 0, 1.0, shelterGlass, shelterGlass)
	ad := shopLit[0][int(p.Variant)%4]
	m.face(fv{x0 + 6, back + dir*2}, fv{x1 - 14, back + dir*2}, 0.25, 0.85, 0, dir, ad, shadeCol(ad, 1.1), whiteRect)
	m.box(x0, y0, x1, y1, 1.0, 1.08, shelterRoof, shadeCol(shelterRoof, 0.85))
	m.box(x0+4, math.Min(back+dir*2, back+dir*5), x1-4, math.Max(back+dir*2, back+dir*5), 0, 0.28, benchCol, benchCol)
	r, col := atl.sign("公車", rgb(0xffffff), rgb(0x2a5cb8), 1)
	m.face(fv{x1 - 12, front}, fv{x1 - 2, front}, 1.08, 1.4, 0, dir, col, col, r.uv)
}
