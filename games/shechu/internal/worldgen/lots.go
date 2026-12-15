package worldgen

import (
	"fmt"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The city blocks. Every lot of the world is a pavement slab over its
// whole convex polygon (world has proved it lies on closed cells), with a
// building standing on it, set back from the streets: shops at street level
// where the lot faces a street, offices above, stepped back on the north
// side where the height rule (tiers.go) asks, and a roof with tanks, air
// conditioners and tin additions. Everything stays inside the lot polygon,
// so nothing drawn here stands on walkable ground.

// lotStyle is what a lot is built as.
type lotStyle uint8

const (
	styleGlass  lotStyle = iota // blue half: a glass office block, cold light
	styleBrick                  // red half: a brick walk-up, warm light
	styleConc                   // either: a concrete office block, mixed light
	styleHouse                  // a 透天 row of narrow shophouses
	styleYard                   // too small to build on: a planter yard
	styleBorder                 // outside the playable area: a backdrop block
)

// lotPlan is one lot as it will be built.
type lotPlan struct {
	lot   *world.Lot
	idx   int
	poly  []fv
	half  int
	style lotStyle
	shops bool // the lowest tier has shop fronts on its street sides
	tiers []tierPlan
}

// tierPlan is one stacked prism of a lot's building.
type tierPlan struct {
	poly   []fv
	z0, z1 float64
	shop   bool
	clips  []wallClip // walls cut where a neighbour hides them (piece.go)
}

// wallClip is a stretch of a tier's wall, along one axis-aligned edge,
// that a neighbouring block hides below z.
type wallClip struct {
	edge   int // the tier's edge index
	s0, s1 float64
	z      float64
}

// lotPieces builds every lot as pieces for the painter's sort.
func lotPieces(w *world.World, g *northGap, atl *atlas) []*piece {
	plans := make([]*lotPlan, len(w.Lots))
	for i := range w.Lots {
		plans[i] = planLot(w, i, g)
	}
	clipNeighbours(plans)
	var out []*piece
	for _, p := range plans {
		out = append(out, buildLot(w, p, g, atl)...)
	}
	return out
}

// lotHalf is the half a lot's middle is in, as a palette index.
func lotHalf(w *world.World, poly []fv) int {
	cx, cy := centroid(poly)
	return halfIdx(w.HalfOf(world.PX(cx, cy)))
}

// planLot decides a lot's style, its building's footprint and tiers.
func planLot(w *world.World, i int, g *northGap) *lotPlan {
	l := &w.Lots[i]
	p := &lotPlan{lot: l, idx: i, poly: make([]fv, len(l.Poly))}
	for k, v := range l.Poly {
		p.poly[k] = fvOf(v)
	}
	p.half = lotHalf(w, p.poly)
	p.style = styleOf(p, l.Seed)
	mass := inset(p.poly, func(k int) float64 { return insetOf(l.Edges[k].Beside) })
	if mass == nil || area(mass) < MassMinArea || thickness(mass) < TierMinThickPx || p.style == styleYard {
		p.style = styleYard
		return p
	}
	want := wantH(p.style, l.Seed)
	if southOfRound(w, l, p.poly) {
		want = math.Min(want, RoundSouthMaxH)
	}
	base := PavementH
	street := false
	for _, e := range l.Edges {
		street = street || facesStreet(e.Beside)
	}
	if street && p.style != styleBorder && (l.Seed>>12)%5 != 0 {
		if h := math.Min(PavementH+ShopH, g.polyAllowed(mass)); h >= PavementH+ShopH-1e-9 {
			p.tiers = append(p.tiers, tierPlan{poly: mass, z0: base, z1: h, shop: true})
			base, p.shops = h, true
		}
	}
	p.tiers = append(p.tiers, terraces(mass, base, want, g)...)
	if len(p.tiers) == 0 {
		p.style = styleYard
	}
	return p
}

// southOfRound is whether lot l stands south of 宵夜圓環, bordering it or
// within RoundSouthR px of its centre: the busiest fighting ground of the
// map, which a tall block there would hide from the camera looking north
// over it (the look review of M3: a tower on the south-west wedge covered
// the fighters on the round's rim).
func southOfRound(w *world.World, l *world.Lot, poly []fv) bool {
	cx, cy := centroid(poly)
	for i := range w.Shapes {
		sh := &w.Shapes[i]
		if sh.Kind != world.ShapeRoundabout {
			continue
		}
		rx, ry := sh.C.PxF()
		if cy <= ry {
			continue
		}
		if math.Hypot(cx-rx, cy-ry) <= RoundSouthR {
			return true
		}
		for _, e := range l.Edges {
			if e.Beside == world.ShapeRoundabout {
				return true
			}
		}
	}
	return false
}

// thickness is how thin convex poly is: the least, over its edges, of how
// far its farthest vertex lies from that edge's line.
func thickness(poly []fv) float64 {
	best := math.Inf(1)
	for k, a := range poly {
		b := poly[(k+1)%len(poly)]
		l := math.Hypot(b.x-a.x, b.y-a.y)
		if l == 0 {
			continue
		}
		far := 0.0
		for _, v := range poly {
			far = math.Max(far, math.Abs((b.x-a.x)*(v.y-a.y)-(b.y-a.y)*(v.x-a.x))/l)
		}
		best = math.Min(best, far)
	}
	return best
}

// facesStreet is whether a lot edge beside k gets shop fronts.
func facesStreet(k world.ShapeKind) bool {
	switch k {
	case world.ShapeNone, world.ShapeAlley, world.ShapeClearing:
		return false
	}
	return true
}

// styleOf picks a lot's style from where it is, its size and its seed.
func styleOf(p *lotPlan, seed uint32) lotStyle {
	x0, y0, x1, y1 := bounds(p.poly)
	if x1 <= world.Border || x0 >= world.WorldW-world.Border || y1 <= world.Border || y0 >= world.WorldH-world.Border {
		return styleBorder
	}
	if area(p.poly) < YardMaxArea || math.Min(x1-x0, y1-y0) < YardMinSide {
		return styleYard
	}
	switch r := seed % 10; {
	case r < 3:
		return styleHouse
	case r < 5:
		return styleConc
	}
	if p.half == 1 {
		return styleBrick
	}
	return styleGlass
}

// wantH is the height a style asks for, before the height rule.
func wantH(s lotStyle, seed uint32) float64 {
	f := float64((seed>>4)%8) / 7
	r := styleHeights[s]
	return r[0] + (r[1]-r[0])*f
}

// terraces stacks tiers on poly from base up to want: each as tall as the
// height rule allows over its footprint, the next set back from the north
// until it may rise at least two more floors.
func terraces(poly []fv, base, want float64, g *northGap) []tierPlan {
	var out []tierPlan
	cur := poly
	for k := 0; k < MaxTiers && cur != nil; k++ {
		if thickness(cur) < TierMinThickPx {
			break // a sliver: drawn, it is a paper-thin wall with windows
		}
		a := floorH(math.Min(want, g.polyAllowed(cur)))
		if a >= base+MassFloorH-1e-9 {
			out = append(out, tierPlan{poly: cur, z0: base, z1: a})
			base = a
		}
		if a >= want-1e-9 {
			break
		}
		cur = setBack(cur, base+2*MassFloorH, g)
	}
	return out
}

// setBack moves poly's north side south until the rule lets it reach h,
// or nil if too little would be left.
func setBack(poly []fv, h float64, g *northGap) []fv {
	_, y0, _, y1 := bounds(poly)
	for s := SetbackStepPx; y1-(y0+s) >= TierMinDepthPx; s += SetbackStepPx {
		q := clipHalf(poly, 0, 1, y0+s)
		if len(q) < 3 || area(q) < MassMinArea {
			return nil
		}
		if g.polyAllowed(q) >= h-1e-9 {
			return q
		}
	}
	return nil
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

// clipNeighbours finds, for every east- or west-facing wall of every tier,
// the stretches a neighbouring lot's block stands right in front of, and
// how high it hides them from any game camera (piece.go). The wall is
// built only above that, so the taller block, drawn after the lower one,
// never paints over it.
func clipNeighbours(ps []*lotPlan) {
	type ref struct{ p, t int }
	var all []ref
	for i, p := range ps {
		for t := range p.tiers {
			all = append(all, ref{i, t})
		}
	}
	for _, a := range all {
		ta := &ps[a.p].tiers[a.t]
		cx, _ := centroid(ta.poly)
		for k, v := range ta.poly {
			u := ta.poly[(k+1)%len(ta.poly)]
			if math.Abs(u.x-v.x) > 1e-6 {
				continue // only walls running north-south
			}
			east := v.x > cx
			for _, b := range all {
				if b.p == a.p {
					continue
				}
				if c, ok := hides(&ps[b.p].tiers[b.t], v.x, math.Min(u.y, v.y), math.Max(u.y, v.y), east); ok {
					c.edge = k
					ta.clips = append(ta.clips, c)
				}
			}
		}
	}
}

// hides is the stretch of a north-south wall at x from y0 to y1 (facing
// east if east) that tier t stands in front of, and the height below which
// it hides the wall from every eye: a ray to the wall at height z passes
// over t at z + (eyeH − z)·gap/eyeSidePx at the least.
func hides(t *tierPlan, x, y0, y1 float64, east bool) (wallClip, bool) {
	tx0, ty0, tx1, ty1 := bounds(t.poly)
	gap := tx0 - x
	if !east {
		gap = x - tx1
	}
	s0, s1 := math.Max(y0, ty0), math.Min(y1, ty1)
	if gap < -0.01 || gap > ClipGapPx || s1-s0 < 1 {
		return wallClip{}, false
	}
	gap = math.Max(gap, 0)
	f := gap / eyeSidePx
	z := (t.z1 - eyeH*f) / (1 - f)
	if z <= 0 {
		return wallClip{}, false
	}
	return wallClip{s0: s0, s1: s1, z: z}, true
}

// buildLot makes a lot's pieces: the slab, the tiers, the roof clutter.
func buildLot(w *world.World, p *lotPlan, g *northGap, atl *atlas) []*piece {
	src := Source{SrcLot, p.lot.ID}
	name := fmt.Sprintf("lot%03d", p.lot.ID)
	slab := newMesh(name+"_slab", ClassSolid, src)
	buildSlab(slab, p)
	sp := newPiece(slab, p.poly, 0, PavementH, nil)
	out := []*piece{sp}
	if p.style == styleYard {
		y := newMesh(name+"_yard", ClassSolid, src)
		if yardPlanter(y, p, g) {
			out = append(out, newPiece(y, p.poly, PavementH, PavementH+YardH, sp))
		}
		return out
	}
	on := sp
	for t := range p.tiers {
		tp := &p.tiers[t]
		m := newMesh(fmt.Sprintf("%s_t%d", name, t), ClassSolid, src)
		buildTier(w, m, p, t, g, atl)
		pc := newPiece(m, tp.poly, tp.z0, tp.z1, on)
		out = append(out, pc)
		on = pc
	}
	out = append(out, roofClutter(p, on, g, name, src)...)
	return out
}

// buildSlab is the pavement: the lot's polygon at PavementH, its street
// sides painted as kerbs in the half's colour (map.md: blue-painted curbs on
// blue's half, red on red's), the top a little lighter at the kerb.
func buildSlab(m *Mesh, p *lotPlan) {
	l := p.lot
	pv := pavement[p.half]
	street := func(k int) bool { return l.Edges[k].Beside != world.ShapeNone }
	m.prismCols(p.poly, 0, PavementH, pv, func(k int) (color.NRGBA, bool) {
		return curbCol[p.half], street(k)
	})
	// The kerb stone along each street side: a strip on the slab's top.
	for k, e := range l.Edges {
		if !street(k) {
			continue
		}
		a, b := fvOf(e.A), fvOf(e.B)
		strip := inStrip(p.poly, a, b, CurbStripPx)
		if strip != nil {
			m.topPoly(strip, PavementH, curbTop[p.half])
		}
	}
}

// inStrip is the part of convex poly within d px of its edge a→b.
func inStrip(poly []fv, a, b fv, d float64) []fv {
	cx, cy := centroid(poly)
	nx, ny := a.y-b.y, b.x-a.x
	if nx*(cx-a.x)+ny*(cy-a.y) < 0 {
		nx, ny = -nx, -ny
	}
	l := math.Hypot(nx, ny)
	if l == 0 {
		return nil
	}
	nx, ny = nx/l, ny/l
	q := clipHalf(poly, -nx, -ny, -(nx*a.x + ny*a.y + d))
	if len(q) < 3 {
		return nil
	}
	return q
}

// yardPlanter is a lot too small to build on: a low planter box with a
// hedge, inside its polygon, if the rule allows it.
func yardPlanter(m *Mesh, p *lotPlan, g *northGap) bool {
	in := inset(p.poly, func(int) float64 { return YardInsetPx })
	if in == nil || area(in) < 60 {
		return false
	}
	h := math.Min(PavementH+YardH, g.polyAllowed(in))
	if h <= PavementH+0.05 {
		return false
	}
	m.prism(in, PavementH, h, hedgeCol[p.lot.Seed%3], planterCol, nil)
	return true
}
