package world

import (
	"math"
	"slices"
)

// Lot is one convex piece of closed ground that the 3D city stands on. The
// art may only build inside it, so a facade can never stand on walkable
// ground.
type Lot struct {
	ID     uint16
	Poly   []Pt // convex, counter-clockwise as seen on the map (x right, y down)
	Bounds Box
	Edges  []LotEdge // Edges[k] runs from Poly[k] to Poly[k+1]
	Seed   uint32    // for the look only
}

// LotEdge is one side of a lot and what lies beyond it, so the art knows
// where a kerb, a hedge or a shop front goes. Beside is ShapeNone where the
// edge faces another lot, a building or the border.
type LotEdge struct {
	A, B          Pt
	Beside        ShapeKind
	Diagonal, Arc bool
}

// lots cuts the closed ground into lots, in four steps: the map is cut on
// every rectangle and building edge into cells; the cells that are block
// ground are merged into rectangles; long rectangles are split; then every
// band and circle is carved out of them as half-planes, so the lots follow
// the diagonal streets and the round plazas, each piece still convex. A lot
// keeps lotGapPx from a band or circle, so it never touches an open cell.
func lots(w *World) []Lot {
	rects := splitLong(mergeRects(blockRects(w)))
	var pieces []fpoly
	for _, r := range rects {
		if r[2] <= Border || r[0] >= WorldW-Border || r[3] <= Border || r[1] >= WorldH-Border {
			// The border is solid whatever the shapes say: nothing to carve.
			pieces = append(pieces, rectPoly(r[0], r[1], r[2], r[3]))
			continue
		}
		pieces = append(pieces, carve(w, rectPoly(r[0], r[1], r[2], r[3]))...)
	}
	var kept []fpoly
	for _, p := range pieces {
		if p.area() >= lotMinArea {
			kept = append(kept, p)
		}
	}
	kept = append(kept, specks(w, kept)...)
	out := make([]Lot, 0, len(kept))
	for _, p := range kept {
		out = append(out, makeLot(w, uint16(len(out)), p))
	}
	return out
}

// specks are lots for the few closed cells at a kerb that no lot comes
// near: where map.md's shapes leave a hairline between them (an alley's end
// and a night-market plaza's rim), the conservative mask closes a cell or
// two, and something must be drawn there or a unit would stop at nothing.
// Each is a column of such cells, which are closed, so it is on closed
// ground.
func specks(w *World, ps []fpoly) []fpoly {
	m := &w.Masks[LayerWalk]
	lone := func(i, j int) bool {
		if m.Open(i, j) || w.nearBuilding(CellBox(i, j)) ||
			!(m.Open(i+1, j) || m.Open(i-1, j) || m.Open(i, j+1) || m.Open(i, j-1)) {
			return false
		}
		c := boxPoly(CellBox(i, j))
		near := Box{CellBox(i, j).X0 - speckPx*Sub, CellBox(i, j).Y0 - speckPx*Sub, CellBox(i, j).X1 + speckPx*Sub, CellBox(i, j).Y1 + speckPx*Sub}
		for k := range ps {
			if overlaps(near, polyBounds(ps[k])) && (overlapArea(ps[k], c) > 0 || polysNear(ps[k], c, speckPx)) {
				return false
			}
		}
		return true
	}
	var out []fpoly
	for i := range MaskW {
		for j := 0; j < MaskH; j++ {
			if !lone(i, j) {
				continue
			}
			j1 := j + 1
			for j1 < MaskH && lone(i, j1) {
				j1++
			}
			out = append(out, rectPoly(float64(i*MaskCell), float64(j*MaskCell), float64((i+1)*MaskCell), float64(j1*MaskCell)))
			j = j1
		}
	}
	return out
}

// speckPx is how far from every lot a kerb cell must be to get its own.
const speckPx = 4

// polyBounds is the box around a polygon, in 1/16 px.
func polyBounds(p fpoly) Box {
	b := Box{math.MaxInt32, math.MaxInt32, math.MinInt32, math.MinInt32}
	for _, v := range p.v {
		q := PX(v.x, v.y)
		b = Box{min(b.X0, q.X), min(b.Y0, q.Y), max(b.X1, q.X+1), max(b.Y1, q.Y+1)}
	}
	return b
}

// blockRects is the cells between every rectangle-shape and building edge
// (and the border) that lie in no rectangle shape and no building: block
// ground, before the bands and circles are carved out.
func blockRects(w *World) [][4]float64 {
	xs := []int32{0, Border, WorldW - Border, WorldW}
	ys := []int32{0, Border, WorldH - Border, WorldH}
	var solid []Box
	for i := range w.Shapes {
		if s := &w.Shapes[i]; !s.Kind.IsBand() && !s.Kind.IsCircle() {
			solid = append(solid, s.Rect)
		}
	}
	for i := range w.Buildings {
		solid = append(solid, w.Buildings[i].Box)
	}
	for _, b := range solid {
		xs = append(xs, b.X0/Sub, b.X1/Sub)
		ys = append(ys, b.Y0/Sub, b.Y1/Sub)
	}
	slices.Sort(xs)
	slices.Sort(ys)
	xs, ys = slices.Compact(xs), slices.Compact(ys)
	var out [][4]float64
	for b := 1; b < len(ys); b++ {
		for a := 1; a < len(xs); a++ {
			c := Pt{(xs[a-1] + xs[a]) * Sub / 2, (ys[b-1] + ys[b]) * Sub / 2}
			if !inAnyBox(solid, c) {
				out = append(out, [4]float64{float64(xs[a-1]), float64(ys[b-1]), float64(xs[a]), float64(ys[b])})
			}
		}
	}
	return out
}

func inAnyBox(bs []Box, p Pt) bool {
	for _, b := range bs {
		if b.Contains(p) {
			return true
		}
	}
	return false
}

// mergeRects joins rectangles that share a whole side until none do, so a
// block is a few large pieces rather than the slivers the global cut lines
// make. Rows are joined first, then columns, then again until stable.
func mergeRects(rs [][4]float64) [][4]float64 {
	for changed := true; changed; {
		changed = false
		for i := 0; i < len(rs); i++ {
			for j := 0; j < len(rs); j++ {
				if i == j {
					continue
				}
				a, b := rs[i], rs[j]
				row := a[1] == b[1] && a[3] == b[3] && a[2] == b[0]
				col := a[0] == b[0] && a[2] == b[2] && a[3] == b[1]
				if row || col {
					rs[i] = [4]float64{a[0], a[1], b[2], b[3]}
					rs = slices.Delete(rs, j, j+1)
					changed = true
					if j < i {
						i--
					}
					break
				}
			}
		}
	}
	return rs
}

// splitLong cuts every rectangle longer than LotMaxPx into equal parts on
// whole multiples of 4 px.
func splitLong(rs [][4]float64) [][4]float64 {
	var out [][4]float64
	for _, r := range rs {
		nx := int(math.Ceil((r[2] - r[0]) / LotMaxPx))
		ny := int(math.Ceil((r[3] - r[1]) / LotMaxPx))
		for b := range ny {
			for a := range nx {
				out = append(out, [4]float64{
					cut4(r[0], r[2], a, nx), cut4(r[1], r[3], b, ny),
					cut4(r[0], r[2], a+1, nx), cut4(r[1], r[3], b+1, ny),
				})
			}
		}
	}
	return out
}

// cut4 is the k-th of n equal cuts of [lo, hi], on a multiple of 4 px
// (the ends stay exact).
func cut4(lo, hi float64, k, n int) float64 {
	if k == 0 {
		return lo
	}
	if k == n {
		return hi
	}
	return math.Round((lo+(hi-lo)*float64(k)/float64(n))/4) * 4
}

// carve removes every band and circle from a rectangle, keeping convex
// pieces.
func carve(w *World, r fpoly) []fpoly {
	ps := []fpoly{r}
	for i := range w.Shapes {
		s := &w.Shapes[i]
		var next []fpoly
		for _, p := range ps {
			switch {
			case s.Kind.IsBand():
				next = append(next, carveBand(p, s)...)
			case s.Kind.IsCircle():
				next = append(next, carveCircle(p, s)...)
			default:
				next = append(next, p)
			}
		}
		ps = next
	}
	return ps
}

// carveBand is p minus the band: the pieces either side of it, and the
// pieces before and after its ends with the round end caps carved out as
// circles.
func carveBand(p fpoly, s *Shape) []fpoly {
	ax, ay := s.A.PxF()
	bx, by := s.B.PxF()
	l := math.Hypot(bx-ax, by-ay)
	ux, uy := (bx-ax)/l, (by-ay)/l
	nx, ny := -uy, ux
	h := float64(s.HalfW)/Sub + lotGapPx
	cn, cu := nx*ax+ny*ay, ux*ax+uy*ay
	if segPolyDist(fvec{ax, ay}, fvec{bx, by}, p) >= h {
		return []fpoly{p} // the band does not come near
	}
	mid := p.clip(nx, ny, cn-h, tagDiagonal).clip(-nx, -ny, -cn-h, tagDiagonal)
	out := nonEmpty(p.clip(nx, ny, cn+h, tagDiagonal), p.clip(-nx, -ny, -cn+h, tagDiagonal))
	for _, q := range nonEmpty(mid.clip(-ux, -uy, -cu, tagDiagonal)) {
		out = append(out, carveDisc(q, ax, ay, h)...)
	}
	for _, q := range nonEmpty(mid.clip(ux, uy, cu+l, tagDiagonal)) {
		out = append(out, carveDisc(q, bx, by, h)...)
	}
	return out
}

// carveCircle is p minus the disc. Far from the disc p is cut on the
// disc's box grown by lotArcGrowPx; inside that box it is cut into
// lotArcPieces wedges about the centre, each closed by the tangent at its
// middle angle, which keeps the whole disc out.
func carveCircle(p fpoly, s *Shape) []fpoly {
	cx, cy := s.C.PxF()
	return carveDisc(p, cx, cy, float64(s.R)/Sub+lotGapPx)
}

// carveDisc is p minus the disc of radius r about (cx, cy), as convex
// pieces (see carveCircle).
func carveDisc(p fpoly, cx, cy, r float64) []fpoly {
	if p.minDist(fvec{cx, cy}) >= r {
		return []fpoly{p}
	}
	g := r + lotArcGrowPx
	x0, y0, x1, y1 := cx-g, cy-g, cx+g, cy+g
	inX := p.clip(1, 0, x0, tagStraight).clip(-1, 0, -x1, tagStraight)
	inner := inX.clip(0, 1, y0, tagStraight).clip(0, -1, -y1, tagStraight)
	out := nonEmpty(
		p.clip(-1, 0, -x0, tagStraight), p.clip(1, 0, x1, tagStraight),
		inX.clip(0, -1, -y0, tagStraight), inX.clip(0, 1, y1, tagStraight),
	)
	step := 2 * math.Pi / lotArcPieces
	for k := range lotArcPieces {
		a0, a1, am := float64(k)*step, float64(k+1)*step, (float64(k)+0.5)*step
		// Keep the points left of ray a0 and right of ray a1 (y down).
		wdg := inner.clip(-math.Sin(a0), math.Cos(a0), -math.Sin(a0)*cx+math.Cos(a0)*cy, tagStraight)
		wdg = wdg.clip(math.Sin(a1), -math.Cos(a1), math.Sin(a1)*cx-math.Cos(a1)*cy, tagStraight)
		ux, uy := math.Cos(am), math.Sin(am)
		wdg = wdg.clip(ux, uy, ux*cx+uy*cy+r, tagArc)
		out = append(out, nonEmpty(wdg)...)
	}
	return out
}

func nonEmpty(ps ...fpoly) []fpoly {
	var out []fpoly
	for _, p := range ps {
		if len(p.v) >= 3 && p.area() > 1e-6 {
			out = append(out, p)
		}
	}
	return out
}

// makeLot rounds a piece to 1/16 px and works out its edges: what lies
// beside each one (sampled 2 px outside its middle) and whether it is a
// diagonal or round kerb.
func makeLot(w *World, id uint16, p fpoly) Lot {
	l := Lot{ID: id}
	var tags []edgeTag
	for k, v := range p.v {
		q := PX(v.x, v.y)
		if n := len(l.Poly); n > 0 && l.Poly[n-1] == q {
			continue
		}
		l.Poly = append(l.Poly, q)
		tags = append(tags, p.tag[k])
	}
	if n := len(l.Poly); n > 1 && l.Poly[n-1] == l.Poly[0] {
		l.Poly, tags = l.Poly[:n-1], tags[:n-1]
	}
	l.Bounds = Box{math.MaxInt32, math.MaxInt32, math.MinInt32, math.MinInt32}
	for _, q := range l.Poly {
		l.Bounds = Box{min(l.Bounds.X0, q.X), min(l.Bounds.Y0, q.Y), max(l.Bounds.X1, q.X), max(l.Bounds.Y1, q.Y)}
	}
	sign := windingSign(p)
	for k, a := range l.Poly {
		b := l.Poly[(k+1)%len(l.Poly)]
		ax, ay := a.PxF()
		bx, by := b.PxF()
		n := math.Hypot(bx-ax, by-ay)
		// Outward is the inward normal reversed.
		ox, oy := (by-ay)/n*sign, -(bx-ax)/n*sign
		e := LotEdge{A: a, B: b, Beside: ShapeNone, Arc: tags[k] == tagArc}
		e.Diagonal = !e.Arc && a.X != b.X && a.Y != b.Y
		if i := w.ShapeAt(PX((ax+bx)/2+2*ox, (ay+by)/2+2*oy)); i >= 0 {
			e.Beside = w.Shapes[i].Kind
		}
		l.Edges = append(l.Edges, e)
	}
	l.Seed = lotSeed(id, l.Bounds)
	return l
}

// lotSeed is a fixed hash of a lot, so its look never changes between runs.
func lotSeed(id uint16, b Box) uint32 {
	h := uint32(2166136261)
	for _, v := range []int32{int32(id), b.X0, b.Y0, b.X1, b.Y1} {
		h = (h ^ uint32(v)) * 16777619
	}
	return h
}
