package worldgen

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Signs and the props that carry text. A sign's text is on its front
// only, reading left to right from in front; its back is blank. Boards lean
// back FasciaLeanD so the camera, 55° up, sees them nearly face-on.

// board adds a sign board: its bottom edge centred on (cx, cy) map px at
// z0 units, w px wide, h units long up its slope, leaning back from its
// front (fx, fy); the front shows atlas rectangle r in colour col, the
// back (if back is not transparent) a plain colour.
func (m *Mesh) board(cx, cy, fx, fy, w, z0, h float64, r uvRect, col, back color.NRGBA) {
	lean := FasciaLeanD * math.Pi / 180
	tx, ty := -fy, fx // along the board, to the right of someone facing it… either way: face() sorts it out
	dz := h * math.Cos(lean)
	db := h * math.Sin(lean) * world.PxPerUnit
	a := fv{cx - tx*w/2, cy - ty*w/2}
	b := fv{cx + tx*w/2, cy + ty*w/2}
	at2, bt := fv{a.x - fx*db, a.y - fy*db}, fv{b.x - fx*db, b.y - fy*db}
	p := [4]V3{at(a.x, a.y, z0), at(b.x, b.y, z0), at(bt.x, bt.y, z0+dz), at(at2.x, at2.y, z0+dz)}
	nf := [3]float64{fx * math.Cos(lean), math.Sin(lean), fy * math.Cos(lean)}
	uv := [4][2]float32{{r.u0, r.v1}, {r.u1, r.v1}, {r.u1, r.v0}, {r.u0, r.v0}}
	if (b.x-a.x)*fy+(b.y-a.y)*(-fx) < 0 {
		uv = [4][2]float32{{r.u1, r.v1}, {r.u0, r.v1}, {r.u0, r.v0}, {r.u1, r.v0}}
	}
	m.quadUV(p, uv, [4]color.NRGBA{col, col, col, col}, nf)
	if back.A != 0 {
		w4 := [4][2]float32{whiteUV, whiteUV, whiteUV, whiteUV}
		m.quadUV(p, w4, [4]color.NRGBA{back, back, back, back}, [3]float64{-nf[0], -nf[1], -nf[2]})
	}
}

// boardFoot is the ground under a board (as board lays it out), px.
func boardFoot(cx, cy, fx, fy, w, h float64) []fv {
	lean := FasciaLeanD * math.Pi / 180
	db := h * math.Sin(lean) * world.PxPerUnit
	tx, ty := -fy, fx
	a := fv{cx - tx*w/2, cy - ty*w/2}
	b := fv{cx + tx*w/2, cy + ty*w/2}
	return []fv{a, b, {b.x - fx*db, b.y - fy*db}, {a.x - fx*db, a.y - fy*db}}
}

// overClosed is whether every Walk cell under convex poly is closed.
func overClosed(w *world.World, poly []fv) bool {
	m := &w.Masks[world.LayerWalk]
	x0, y0, x1, y1 := bounds(poly)
	for j := int(math.Floor(y0 / 4)); j <= int(math.Floor(y1/4)); j++ {
		for i := int(math.Floor(x0 / 4)); i <= int(math.Floor(x1/4)); i++ {
			if m.Open(i, j) && polyMeetsCell(poly, i, j) {
				return false
			}
		}
	}
	return true
}

// polyMeetsCell is whether convex poly meets cell (i, j)'s open square.
func polyMeetsCell(poly []fv, i, j int) bool {
	sq := [4]float64{float64(i * 4), float64(j * 4), float64(i*4 + 4), float64(j*4 + 4)}
	for k := 1; k+1 < len(poly); k++ {
		if triMeetsOpenBox([3]fv{poly[0], poly[k], poly[k+1]}, sq) {
			return true
		}
	}
	return false
}

// roadSign is a green two-way sign (map.md section 2): a pale post in its
// foot, and above ClearHeight a board as wide as its text, over closed
// ground only (narrowed where a side street opens under it), white letters
// on green in front and a blank grey back.
func roadSign(w *world.World, m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	fx, fy := facing(p)
	r, col := atl.sign(p.Text, signInk, signCol, 4)
	wpx := float64(r.w) / SignTexelsPerUnit * world.PxPerUnit
	h := float64(r.h) / SignTexelsPerUnit
	if fy < -0.3 {
		wpx = 0 // facing away: the camera would see only its back, drawn over the street
	}
	for ; wpx >= SignMinPx; wpx -= 8 {
		if overClosed(w, boardFoot(cx, cy, fx, fy, wpx, h)) {
			break
		}
	}
	if wpx < SignMinPx {
		// No room overhead, or facing away: a small sign under
		// ClearHeight, its back (toward the camera) blank.
		m.box(cx-1, cy-1, cx+1, cy+1, 0, 1.6, poleLight, poleLight)
		m.box(x0+1, y0+1, x1-1, y1-1, 1.6, 2.1, signCol, shadeCol(signCol, 0.9))
		return
	}
	m.box(cx-1.3, cy-1.3, cx+1.3, cy+1.3, 0, SignZ0+0.05, poleLight, shadeCol(poleLight, 0.9))
	if fy < FasciaFaceCam {
		// Seen at an angle (the north-south legs of 上路 and 下路): with
		// nearest filtering and no mipmaps a turned board of one-texel
		// strokes only breaks up, so it is a plain green board.
		r.uv, col = whiteRect, signCol
	}
	m.board(cx, cy, fx, fy, wpx, SignZ0, h, r.uv, col, signBack)
}

// stall is a 宵夜街 food cart set into the block edge: a body, a lit
// counter, a striped canopy on poles and the stall's name facing the street.
func stall(m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	v := int(p.Variant)
	body := stallCols[v%len(stallCols)]
	m.box(x0+2, y0+2, x1-2, y1-2, 0, 0.54, counterCol, body)
	fx, fy := facing(p)
	// Two poles at the back hold the canopy.
	bx, by := cx-fx*(x1-x0)*0.3, cy-fy*(y1-y0)*0.3
	for _, s := range []float64{-1, 1} {
		px, py := bx-fy*s*(x1-x0)*0.3, by+fx*s*(y1-y0)*0.3
		m.box(px-0.6, py-0.6, px+0.6, py+0.6, 0.54, 0.92, poleLight, poleLight)
	}
	aw := awningCols[v%len(awningCols)]
	m.box(x0, y0, x1, y1, 0.92, 1.0, shadeCol(aw, 1.15), aw)
	r, col := atl.sign(p.Text, stallInk, stallSignCol, 1)
	if fy < FasciaFaceCam {
		r.uv, col = whiteRect, stallSignCol // turned from the camera: a plain board (TestTextFacesTheCamera)
	}
	half := (x1 - x0) / 2
	m.board(cx+fx*(half-4), cy+fy*(half-4), fx, fy, half*1.15, 1.0, 0.3, r.uv, col, shadeCol(stallSignCol, 0.6))
	// A lantern at a front corner.
	lx, ly := cx+fx*half*0.6, cy+fy*half*0.6
	ox, oy := -fy*half*0.6, fx*half*0.6
	m.box(lx+ox-1.2, ly+oy-1.2, lx+ox+1.2, ly+oy+1.2, 0.7, 0.9, lanternCol, shadeCol(lanternCol, 1.2))
}

// shopFront is a landmark's shop (便利商店, 紀念館, 早餐店): a front as wide
// as its foot, low where the street lies just north of it (so it hides no
// more of the street than a block would), its name on a board facing its
// front; one that faces north, away from the camera, wears its name on its
// roof, reading from the south.
func shopFront(m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	_, fy := facing(p)
	hi := 1.3
	if fy < -0.5 {
		hi = 0.5
	}
	look := landmarkLooks[int(p.Variant)%len(landmarkLooks)]
	m.box(x0, y0, x1, y1, 0, hi, look.roof, look.wall)
	if fy > 0.5 {
		m.face(fv{x0 + 4, y1}, fv{x1 - 4, y1}, 0.04, 0.72, 0, 1, look.glass, shadeCol(look.glass, 0.85), whiteRect)
		m.face(fv{x0, y1}, fv{x1, y1}, 0.74, 0.88, 0, 1, look.stripe, look.stripe, whiteRect)
		r, col := atl.sign(p.Text, look.ink, look.sign, 3)
		m.face(fv{x0 + 2, y1}, fv{x1 - 2, y1}, 0.9, hi-0.04, 0, 1, col, col, r.uv)
		return
	}
	// Facing away: the name on the roof, top of the letters to the north.
	r, col := atl.sign(p.Text, look.ink, look.sign, 3)
	p4 := [4]V3{at(x0+2, y1-1, hi), at(x1-2, y1-1, hi), at(x1-2, y0+1, hi), at(x0+2, y0+1, hi)}
	m.quadUV(p4, [4][2]float32{{r.uv.u0, r.uv.v1}, {r.uv.u1, r.uv.v1}, {r.uv.u1, r.uv.v0}, {r.uv.u0, r.uv.v0}},
		[4]color.NRGBA{col, col, col, col}, [3]float64{0, 1, 0})
}

// stairs is the 捷運 exit (or the studio's back door): a low housing with a
// dark mouth on its front, a glass top, and its name on a board on the
// south side, in two lines.
func stairs(m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	look := landmarkLooks[3+int(p.Variant)%2]
	m.box(x0, y0, x1, y1, 0, 0.62, look.roof, look.wall)
	fx, fy := facing(p)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	if math.Abs(fx) > 0.5 {
		x := x1
		if fx < 0 {
			x = x0
		}
		m.face(fv{x, cy - 8}, fv{x, cy + 8}, 0.02, 0.5, fx, 0, stairMouth, stairMouth, whiteRect)
	}
	m.box(x0+3, y0+3, x1-3, y1-3, 0.62, 0.7, look.glass, look.glass)
	text := splitLabel(p.Text)
	r, col := atl.sign(text, look.ink, look.sign, 2)
	wpx := math.Min(x1-x0-4, float64(r.w)/SignTexelsPerUnit*world.PxPerUnit)
	m.board(cx, y1-2, 0, 1, wpx, 0.7, float64(r.h)/SignTexelsPerUnit, r.uv, col, shadeCol(look.sign, 0.5))
	if p.Variant == 1 { // 錄影中: the red lamp
		m.box(cx-2, y0+4, cx+2, y0+8, 0.7, 0.9, lanternCol, shadeCol(lanternCol, 1.3))
	}
	_ = fy
}

// splitLabel breaks a landmark's name at its space into two lines.
func splitLabel(s string) string {
	out := []rune(s)
	for i, c := range out {
		if c == ' ' {
			out[i] = '\n'
			return string(out)
		}
	}
	return s
}

// gantryPost is a post of the 巨無霸雞排 sign: the northern one a pale
// pylon up to the sign, the southern one (which would be drawn as a pole
// across 中路) a low lit 雞排 box.
func gantryPost(w *world.World, m *Mesh, p *world.Prop, atl *atlas) {
	x0, y0, x1, y1 := footPx(p.Foot)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	r := min(x1-cx, y1-cy)
	if northernPost(w, p) {
		m.box(cx-r, cy-r, cx+r, cy+r, 0, NeonZ0+0.1, poleLight, shadeCol(poleLight, 0.9))
		return
	}
	m.box(cx-r, cy-r, cx+r, cy+r, 0, 0.7, neonCol, shadeCol(neonCol, 0.85))
}

// northernPost is whether gantry post p is the northern of the two.
func northernPost(w *world.World, p *world.Prop) bool {
	for i := range w.Props {
		q := &w.Props[i]
		if q.Kind == world.PropKindGantryPost && q.ID != p.ID && q.At.Y < p.At.Y {
			return false
		}
	}
	return true
}
