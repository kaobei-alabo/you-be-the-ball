package worldgen

import (
	"fmt"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 14 game buildings, each in its four damage states. Everything is a
// Solid with the building as Source, inside the building box: a plinth over
// the whole box (so the box always looks solid, even as a ruin) with a
// stripe in the team colour, then tiers set BldInsetPx inside it, low to
// the north and tall to the south, so a building hides little more than its
// own box from the camera.
//
// Looks (map.md section 4): blue's 慣老闆科技 is glass with cold light and
// blue LED; red's 大餅文化傳媒 brick with warm light and neon. A 營業所 is a
// kiosk or a shop studio (red's with its 「錄影中」 lamp), a 分公司 a
// mid-rise, a 總公司 a stepped tower: blue's with an LED ticker, red's
// with the giant pie on its roof. The company's name is on the south face.
//
// Buildings keep the height rule (config.go) wherever open ground lies
// north of them, in its form for buildings (bldRule): every part is capped
// at what its own north edge allows. A building is one Tetra3D model, so
// its parts too are laid out in the painter's order (piece.go).

// damage is how a standing state differs from the intact building.
type damage struct {
	name             string
	hs, shade, grey  float64 // heights, colour, how much greyed toward rubble
	lit              int     // percent of windows still lit
	scorch, scaffold bool
}

var damages = [3]damage{
	{"intact", 1, 1, 0, 55, false, false},
	{"hurt", 1, 0.85, 0.3, 25, true, false},
	{"low", 0.55, 0.7, 0.45, 8, true, true},
}

// buildingMeshes builds all four states of building i.
func buildingMeshes(w *world.World, i int, gap *northGap, atl *atlas) BuildingMeshes {
	b := &w.Buildings[i]
	return BuildingMeshes{
		Intact: []Mesh{*bldState(b, i, gap, atl, damages[0])},
		Hurt:   []Mesh{*bldState(b, i, gap, atl, damages[1])},
		Low:    []Mesh{*bldState(b, i, gap, atl, damages[2])},
		Ruin:   []Mesh{*bldRuin(b, i, gap, atl)},
	}
}

// rectPoly is the rectangle as a polygon.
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

// bldCtx is one standing state being built.
type bldCtx struct {
	b    *world.Building
	i, t int // building index, team (0 blue, 1 red)
	gap  *northGap
	at   *atlas
	d    damage
	ps   []*piece
	src  Source
}

// tint is a colour as the state shows it.
func (c *bldCtx) tint(col color.NRGBA) color.NRGBA {
	return shadeCol(mix(col, rubbleCol, c.d.grey), c.d.shade)
}

// add starts a new piece of the building.
func (c *bldCtx) add(name string, poly []fv, z0, z1 float64, on *piece) (*Mesh, *piece) {
	m := newMesh(fmt.Sprintf("bld%02d_%s_%s", c.i, c.d.name, name), ClassSolid, c.src)
	p := newPiece(m, poly, z0, z1, on)
	c.ps = append(c.ps, p)
	return m, p
}

// bldState is one standing state of building i.
func bldState(b *world.Building, i int, gap *northGap, atl *atlas, d damage) *Mesh {
	c := &bldCtx{b: b, i: i, t: min(int(b.Team), 1), gap: gap, at: atl, d: d, src: Source{SrcBuilding, uint16(i)}}
	x0, y0, x1, y1 := footPx(b.Box)
	ph := bldPlinthH(b, gap)
	pm, plinth := c.add("plinth", rectPoly(x0, y0, x1, y1), 0, ph, nil)
	pm.box(x0, y0, x1, y1, 0, ph, c.tint(bldPlinth[c.t]), c.tint(bldPlinth[c.t]))
	pm.face(fv{x0, y1}, fv{x1, y1}, ph-0.1, ph-0.03, 0, 1, c.tint(teamCol[c.t]), c.tint(teamCol[c.t]), whiteRect)
	polys, h, caps := bldTiers(b, gap)
	var top *piece
	var south *piece
	for k, p := range polys {
		hk := math.Min(max(ph+0.3, h[k]*d.hs), caps[k])
		if hk <= ph {
			continue // the rule leaves no room above the plinth here
		}
		m, pc := c.add(fmt.Sprintf("t%d", k), p, ph, hk, plinth)
		c.tier(m, p, ph, hk, k)
		if top == nil || hk > top.z1 {
			top = pc
		}
		south = pc
	}
	if top != nil && d.grey < 0.5 {
		c.capAndCrown(top)
	}
	if south != nil {
		c.nameSign(south)
		if d.scaffold {
			c.scaffold(south, plinth)
		}
	}
	return c.merge()
}

// merge lays the pieces out in the painter's order as one mesh.
func (c *bldCtx) merge() *Mesh {
	out := newMesh(fmt.Sprintf("bld%02d_%s", c.i, c.d.name), ClassSolid, c.src)
	for _, p := range painterOrder(c.ps) {
		out.appendMesh(p.m)
	}
	return out
}

// tier draws one tier's walls with their windows and its roof.
func (c *bldCtx) tier(m *Mesh, p []fv, z0, z1 float64, k int) {
	wall := c.tint(bldWall[c.t])
	cx, cy := centroid(p)
	for e, a := range p {
		b := p[(e+1)%len(p)]
		nx, ny, ok := m.wall(a, b, cx, cy, z0, z1, wall)
		if !ok {
			continue
		}
		c.windows(m, a, b, nx, ny, z0, z1, uint32(k*4+e))
		if c.d.scorch && ny > 0.5 {
			c.scorch(m, a, b, z0, z1, uint32(k))
		}
	}
	m.topPoly(p, z1, c.tint(bldRoof[c.t]))
}

// windows is a building's window grid: blue's in lit bands of glass, red's
// punched in brick; fewer lit as it is hurt.
func (c *bldCtx) windows(m *Mesh, a, b fv, nx, ny, z0, z1 float64, salt uint32) {
	l := math.Hypot(b.x-a.x, b.y-a.y)
	pitch, ww := 10.0, 9.0
	if c.t == 1 {
		pitch, ww = 11, 6
	}
	cols := int((l - 4) / pitch)
	floors := int((z1-z0-0.12)/BldFloorH + 1e-6)
	if cols < 1 || floors < 1 {
		return
	}
	off := (l - float64(cols)*pitch) / 2
	ux, uy := (b.x-a.x)/l, (b.y-a.y)/l
	for f := range floors {
		zb, zt := z0+float64(f)*BldFloorH+0.1, z0+float64(f+1)*BldFloorH-0.05
		for col := range cols {
			h := hash4(uint32(c.i)*977+salt, uint32(f), uint32(col), 3)
			lit := int(h%100) < c.d.lit
			if !lit && ny < 0.5 {
				continue
			}
			wc := bldDark[c.t]
			if lit {
				wc = bldLit[c.t][h>>8%uint32(len(bldLit[c.t]))]
			}
			s0 := off + float64(col)*pitch + (pitch-ww)/2
			pa, pb := fv{a.x + ux*s0, a.y + uy*s0}, fv{a.x + ux*(s0+ww), a.y + uy*(s0+ww)}
			m.face(pa, pb, zb, zt, nx, ny, shadeCol(wc, 0.85), wc, whiteRect)
		}
	}
}

// scorch is soot and a broken patch on a hurt building's south wall.
func (c *bldCtx) scorch(m *Mesh, a, b fv, z0, z1 float64, salt uint32) {
	l := b.x - a.x
	for k := range 2 {
		h := hash4(uint32(c.i), salt, uint32(k), 11)
		f := 0.15 + float64(h%60)/100
		w := l * (0.18 + float64(h>>8%10)/100)
		zb := z0 + (z1-z0)*(0.2+float64(h>>12%40)/100)
		pa := fv{a.x + l*f, a.y}
		m.face(pa, fv{pa.x + w, a.y}, zb, math.Min(z1-0.05, zb+0.45), 0, 1, sootCol, shadeCol(sootCol, 1.3), whiteRect)
	}
}

// capAndCrown is the team-coloured cap on the top tier, and on a 總公司
// its crown: red's giant pie with a slice cut out, blue's LED ticker.
func (c *bldCtx) capAndCrown(top *piece) {
	cp := inset(top.poly, func(int) float64 { return CapInsetPx })
	if cp == nil {
		return
	}
	m, capP := c.add("cap", cp, top.z1, top.z1+CapH, top)
	m.prism(cp, top.z1, top.z1+CapH, c.tint(teamCol[c.t]), c.tint(shadeCol(teamCol[c.t], 0.8)), nil)
	if c.b.Tier != world.TierHQ {
		return
	}
	if c.t == 1 {
		c.pie(capP)
		return
	}
	r, col := c.at.sign("績效好 大家好", ledInk, ledBoard, 4)
	// At the foot of the tower, under the name sign.
	x0, _, x1, y1 := bounds(top.poly)
	z := top.z0 + 0.12
	if z+0.3 < top.z1-0.9 {
		tm, _ := c.add("ticker", rectPoly(x0, y1-1, x1, y1), z, z+0.3, top)
		tm.face(fv{x0 + 3, y1}, fv{x1 - 3, y1}, z, z+0.3, 0, 1, col, col, r.uv)
	}
}

// pie is 大餅's pie: a golden disc on the roof, its top cut into slices,
// one slice missing, as high as the rule lets it be.
func (c *bldCtx) pie(on *piece) {
	x0, y0, x1, y1 := bounds(on.poly)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	r := math.Min(x1-x0, y1-y0)/2 - 2
	top := math.Min(on.z1+PieH, rectAllowed(c.gap, cx-r, cy-r, cx+r, cy+r))
	if top < on.z1+0.08 || r < 8 {
		return
	}
	n := 16
	ring := make([]fv, n)
	for k := range n {
		a := 2 * math.Pi * float64(k) / float64(n)
		ring[k] = fv{cx + r*math.Cos(a), cy + r*math.Sin(a)}
	}
	m, _ := c.add("pie", ring, on.z1, top, on)
	m.prismCols(ring, on.z1, top, pieCrust, func(int) (color.NRGBA, bool) { return pieSide, true })
	up := [3]float64{0, 1, 0}
	for k := range n {
		if k == 2 || k == 3 {
			continue // the missing slice shows the crust below
		}
		a, b := ring[k], ring[(k+1)%n]
		fill := pieFill[k/2%2]
		m.tri(at(cx, cy, top), at(a.x, a.y, top), at(b.x, b.y, top), up, fill, fill, fill)
	}
	m.tri(at(cx, cy, top), at(ring[2].x, ring[2].y, top), at(ring[4].x, ring[4].y, top), up, pieGap, pieGap, pieGap)
}

// nameSign is the company's name on the south tier's south face, under its
// top, in big pixel letters; dimmed as the building is hurt.
func (c *bldCtx) nameSign(south *piece) {
	text := bldSignText(c.b)
	r, col := c.at.sign(text, bldSignInk[c.t], bldSignBoard[c.t], 3)
	if !c.at.hasText() {
		col = bldSignBoard[c.t]
	}
	x0, _, x1, y1 := bounds(south.poly)
	w := math.Min(x1-x0-4, float64(r.w)/BldTexelsPerUnit*world.PxPerUnit)
	h := float64(r.h) / BldTexelsPerUnit
	z1 := south.z1 - 0.1
	z0 := math.Max(south.z0+0.05, z1-h)
	if z1-z0 < 0.15 {
		return
	}
	cx := (x0 + x1) / 2
	m, _ := c.add("sign", rectPoly(cx-w/2, y1-1, cx+w/2, y1), z0, z1, south)
	m.face(fv{cx - w/2, y1}, fv{cx + w/2, y1}, z0, z1, 0, 1, shadeCol(col, c.d.shade), shadeCol(col, c.d.shade), r.uv)
	if c.t == 1 && c.b.Tier == world.TierOffice && c.d.grey < 0.5 {
		// 錄影中: the studio's red lamp over the sign.
		m.face(fv{x1 - 8, y1}, fv{x1 - 3, y1}, z1-0.25, z1-0.05, 0, 1, onAirCol, onAirCol, whiteRect)
	}
}

// bldSignText is what a building's sign says.
func bldSignText(b *world.Building) string {
	co := [2]string{"慣老闆", "大餅"}[min(int(b.Team), 1)]
	switch b.Tier {
	case world.TierHQ:
		return [2]string{"慣老闆科技", "大餅文化傳媒"}[min(int(b.Team), 1)]
	case world.TierBranch:
		return co + "\n分公司"
	}
	return co + "\n營業所"
}

// scaffold is a damaged building's scaffolding: poles and planks on the
// plinth in front of its south wall, inside the box.
func (c *bldCtx) scaffold(south, plinth *piece) {
	x0, _, x1, y1 := bounds(south.poly)
	yb := y1 + 1
	ye := yb + BldInsetPx - 2
	top := plinth.z1 + (south.z1-plinth.z1)*0.9
	m, _ := c.add("scaffold", rectPoly(x0, yb, x1, ye), plinth.z1, top, plinth)
	for x := x0 + 2; x < x1-1; x += 14 {
		m.box(x, yb+1, x+1, yb+2, plinth.z1, top, scaffoldCol, scaffoldCol)
	}
	for z := plinth.z1 + 0.4; z < top; z += 0.45 {
		m.box(x0+1, yb, x1-1, ye, z, z+0.04, plankCol, plankCol)
	}
}

// bldRuin is a fallen building: the plinth as rubble, three heaps, all
// inside the box, still solid, each no higher than the rule allows, and
// a banner on the front heap: blue's 「吉屋出租」, red's 「店面頂讓」.
func bldRuin(b *world.Building, i int, gap *northGap, atl *atlas) *Mesh {
	c := &bldCtx{b: b, i: i, t: min(int(b.Team), 1), gap: gap, at: atl, d: damage{name: "ruin", hs: 0, shade: 1, grey: 1}, src: Source{SrcBuilding, uint16(i)}}
	x0, y0, x1, y1 := footPx(b.Box)
	ph := bldPlinthH(b, gap)
	pm, plinth := c.add("rubble", rectPoly(x0, y0, x1, y1), 0, ph, nil)
	pm.box(x0, y0, x1, y1, 0, ph, rubbleCol, shadeCol(rubbleCol, 0.85))
	x0, y0, x1, y1 = x0+BldInsetPx, y0+BldInsetPx, x1-BldInsetPx, y1-BldInsetPx
	w, h := x1-x0, y1-y0
	heaps := [3][5]float64{{0, 0, 0.55, 0.45, 1.0}, {0.4, 0.35, 1, 0.8, 0.8}, {0.1, 0.6, 0.6, 1, 0.65}}
	var front *piece
	for k, r := range heaps {
		col := shadeCol(rubbleCol, 0.9+0.08*float64(k))
		hx0, hy0, hx1, hy1 := x0+w*r[0], y0+h*r[1], x0+w*r[2], y0+h*r[3]
		if top := math.Min(r[4], rectAllowed(gap, hx0, hy0, hx1, hy1)); top > ph {
			m, pc := c.add(fmt.Sprintf("heap%d", k), rectPoly(hx0, hy0, hx1, hy1), ph, top, plinth)
			m.box(hx0, hy0, hx1, hy1, ph, top, col, shadeCol(col, 0.85))
			m.box(hx0+3, hy0+3, hx0+w*0.15, hy0+5, top, math.Min(top+0.1, rectAllowed(gap, hx0, hy0, hx1, hy1)), shadeCol(col, 0.7), shadeCol(col, 0.7))
			front = pc
		}
	}
	text := [2]string{"吉屋出租", "店面頂讓"}[c.t]
	r, col := atl.sign(text, ruinInk, ruinBoard, 3)
	bw := math.Min(w-4, float64(r.w)/BldTexelsPerUnit*world.PxPerUnit)
	bh := float64(r.h) / BldTexelsPerUnit
	top := math.Min(ph+0.15+bh, rectAllowed(gap, x0, y1-2, x1, y1))
	if front != nil && top > ph+0.25 {
		cx := (x0 + x1) / 2
		m, _ := c.add("banner", rectPoly(cx-bw/2, y1-1, cx+bw/2, y1+BldInsetPx-1), ph, top, plinth)
		m.box(cx-bw/2, y1+1, cx-bw/2+1, y1+2, ph, top, steelCol, steelCol)
		m.box(cx+bw/2-1, y1+1, cx+bw/2, y1+2, ph, top, steelCol, steelCol)
		m.face(fv{cx - bw/2, y1 + 2}, fv{cx + bw/2, y1 + 2}, top-bh, top, 0, 1, col, col, r.uv)
	}
	return c.merge()
}
