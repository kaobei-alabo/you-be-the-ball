package world

// region is one convex piece of ground in whole pixels, tested exactly in
// integers. The masks are built from regions so that a cell's verdict never
// depends on floating-point rounding: the map is point-symmetric, and so is
// every mask, bit for bit.
//
// A capsule is every point within h of segment ab (a band of map.md); a
// slab is a segment with square ends, every point within h across and h
// past either end along it (a MinionLane corridor piece, "with corners").
type region struct {
	kind           regionKind
	x0, y0, x1, y1 int64 // rect, and the bounds of every kind
	ax, ay, bx, by int64 // capsule and slab
	cx, cy, r      int64 // disc
	h              int64 // capsule and slab half width
}

type regionKind uint8

const (
	regRect regionKind = iota
	regCapsule
	regSlab
	regDisc
)

func rectRegion(x0, y0, x1, y1 int64) region {
	return region{kind: regRect, x0: x0, y0: y0, x1: x1, y1: y1}
}

func discRegion(cx, cy, r int64) region {
	return region{kind: regDisc, cx: cx, cy: cy, r: r, x0: cx - r, y0: cy - r, x1: cx + r, y1: cy + r}
}

func segRegion(k regionKind, ax, ay, bx, by, h int64) region {
	g := region{kind: k, ax: ax, ay: ay, bx: bx, by: by, h: h}
	// A slab's corners reach h·√2 past an end; h·2 bounds every case.
	pad := h
	if k == regSlab {
		pad = 2 * h
	}
	g.x0, g.y0 = min(ax, bx)-pad, min(ay, by)-pad
	g.x1, g.y1 = max(ax, bx)+pad, max(ay, by)+pad
	return g
}

// shapeRegion is a walkable shape as a region, in whole pixels (every
// shape of the table has whole-pixel geometry).
func shapeRegion(s *Shape) region {
	switch {
	case s.Kind.IsBand():
		return segRegion(regCapsule, int64(s.A.X/Sub), int64(s.A.Y/Sub), int64(s.B.X/Sub), int64(s.B.Y/Sub), int64(s.HalfW/Sub))
	case s.Kind.IsCircle():
		return discRegion(int64(s.C.X/Sub), int64(s.C.Y/Sub), int64(s.R/Sub))
	}
	return rectRegion(int64(s.Rect.X0/Sub), int64(s.Rect.Y0/Sub), int64(s.Rect.X1/Sub), int64(s.Rect.Y1/Sub))
}

// touches is whether the closed square [x0,x1]x[y0,y1] meets the region's
// bounds; a cheap filter before the exact tests.
func (g *region) touches(x0, y0, x1, y1 int64) bool {
	return x0 <= g.x1 && x1 >= g.x0 && y0 <= g.y1 && y1 >= g.y0
}

// holdsSquare is whether the whole closed square lies in the region. Every
// region is convex, so its four corners decide.
func (g *region) holdsSquare(x0, y0, x1, y1 int64) bool {
	if g.kind == regRect {
		return x0 >= g.x0 && x1 <= g.x1 && y0 >= g.y0 && y1 <= g.y1
	}
	return g.holds(x0, y0) && g.holds(x1, y0) && g.holds(x0, y1) && g.holds(x1, y1)
}

// holds is whether the point lies in the closed region.
func (g *region) holds(x, y int64) bool {
	switch g.kind {
	case regRect:
		return x >= g.x0 && x <= g.x1 && y >= g.y0 && y <= g.y1
	case regDisc:
		dx, dy := x-g.cx, y-g.cy
		return dx*dx+dy*dy <= g.r*g.r
	case regCapsule:
		return capsuleHolds(x, y, g.ax, g.ay, g.bx, g.by, g.h)
	}
	return slabHolds(x, y, g.ax, g.ay, g.bx, g.by, g.h)
}

// capsuleHolds is whether (x, y) is within h of segment ab, exactly.
func capsuleHolds(x, y, ax, ay, bx, by, h int64) bool {
	dx, dy := bx-ax, by-ay
	px, py := x-ax, y-ay
	t := px*dx + py*dy
	l2 := dx*dx + dy*dy
	switch {
	case t <= 0:
		return px*px+py*py <= h*h
	case t >= l2:
		qx, qy := x-bx, y-by
		return qx*qx+qy*qy <= h*h
	}
	c := px*dy - py*dx
	return c*c <= h*h*l2
}

// slabHolds is whether (x, y) lies in the segment ab grown by h across and
// along, exactly. It is measured from the segment's midpoint, in doubled
// coordinates, so that a slab read from either end, or mirrored, holds the
// same points.
func slabHolds(x, y, ax, ay, bx, by, h int64) bool {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	px, py := 2*x-ax-bx, 2*y-ay-by // twice the offset from the midpoint
	along := abs64(px*dx + py*dy)  // 2·|along|·L
	across := abs64(px*dy - py*dx) // 2·|across|·L
	if across*across > 4*h*h*l2 {
		return false
	}
	// along ≤ (L + 2h)·L, that is along - L² ≤ 2hL.
	e := along - l2
	return e <= 0 || e*e <= 4*h*h*l2
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// regionsHoldSquare is whether the closed square lies inside the union of
// the regions, decided conservatively: true if one region holds it whole;
// otherwise, when it meets two or more regions, it is split into 1 px
// squares and each of those must lie whole in one region (architecture 3.2).
func regionsHoldSquare(rs []region, x0, y0, x1, y1 int64, near []int) bool {
	near = near[:0]
	for i := range rs {
		if rs[i].touches(x0, y0, x1, y1) {
			if rs[i].holdsSquare(x0, y0, x1, y1) {
				return true
			}
			near = append(near, i)
		}
	}
	if len(near) < 2 {
		return false
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if !anyHolds(rs, near, x, y, x+1, y+1) {
				return false
			}
		}
	}
	return true
}

func anyHolds(rs []region, near []int, x0, y0, x1, y1 int64) bool {
	for _, i := range near {
		if rs[i].holdsSquare(x0, y0, x1, y1) {
			return true
		}
	}
	return false
}
