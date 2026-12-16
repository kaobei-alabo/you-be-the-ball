package world

import "math"

// fpoly is a convex polygon in map pixels while lots are being cut, with a
// tag on each edge (edge k runs from v[k] to v[k+1]) saying what made it.
type fpoly struct {
	v   []fvec
	tag []edgeTag
}

type fvec struct{ x, y float64 }

type edgeTag uint8

const (
	tagStraight edgeTag = iota // a block or building side
	tagDiagonal                // cut along a band
	tagArc                     // cut along a circle's tangent
)

// rectPoly is a rectangle, counter-clockwise as seen on the map (x right,
// y down): top-left, bottom-left, bottom-right, top-right.
func rectPoly(x0, y0, x1, y1 float64) fpoly {
	return fpoly{
		v:   []fvec{{x0, y0}, {x0, y1}, {x1, y1}, {x1, y0}},
		tag: []edgeTag{tagStraight, tagStraight, tagStraight, tagStraight},
	}
}

// clip keeps the part of p where n·q ≥ c (a half-plane), tagging the new
// edge along the line with t (Sutherland-Hodgman on a convex polygon).
func (p fpoly) clip(nx, ny, c float64, t edgeTag) fpoly {
	var out fpoly
	m := len(p.v)
	for k := 0; k < m; k++ {
		a, b := p.v[k], p.v[(k+1)%m]
		da, db := nx*a.x+ny*a.y-c, nx*b.x+ny*b.y-c
		if da >= 0 {
			out.v = append(out.v, a)
			out.tag = append(out.tag, p.tag[k])
		}
		if (da >= 0) != (db >= 0) {
			s := da / (da - db)
			q := fvec{a.x + (b.x-a.x)*s, a.y + (b.y-a.y)*s}
			out.v = append(out.v, q)
			if da >= 0 {
				out.tag = append(out.tag, t) // leaving: the next edge runs along the line
			} else {
				out.tag = append(out.tag, p.tag[k])
			}
		}
	}
	return out
}

// area is the polygon's area in px² (positive for either winding).
func (p fpoly) area() float64 {
	s := 0.0
	for k := range p.v {
		a, b := p.v[k], p.v[(k+1)%len(p.v)]
		s += a.x*b.y - b.x*a.y
	}
	return math.Abs(s) / 2
}

// minDist is the smallest distance from point c to the polygon (0 inside).
func (p fpoly) minDist(c fvec) float64 {
	if p.inside(c) {
		return 0
	}
	best := math.Inf(1)
	for k := range p.v {
		best = min(best, segDistF(c, p.v[k], p.v[(k+1)%len(p.v)]))
	}
	return best
}

// inside is whether c is inside or on the polygon, for either winding.
func (p fpoly) inside(c fvec) bool {
	sign := 0.0
	for k := range p.v {
		a, b := p.v[k], p.v[(k+1)%len(p.v)]
		cr := (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x)
		if cr == 0 {
			continue
		}
		if sign == 0 {
			sign = cr
		} else if (cr > 0) != (sign > 0) {
			return false
		}
	}
	return true
}

func segDistF(c, a, b fvec) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = max(0, min(1, ((c.x-a.x)*dx+(c.y-a.y)*dy)/l2))
	}
	return math.Hypot(c.x-a.x-t*dx, c.y-a.y-t*dy)
}

// polyOf is a lot's polygon in map pixels, for the checks.
func polyOf(pts []Pt) fpoly {
	p := fpoly{v: make([]fvec, len(pts)), tag: make([]edgeTag, len(pts))}
	for k, q := range pts {
		x, y := q.PxF()
		p.v[k] = fvec{x, y}
	}
	return p
}

// overlapArea is the area two convex polygons share, in px².
func overlapArea(a, b fpoly) float64 {
	// Clip a by every edge of b, kept on b's inner side.
	sign := windingSign(b)
	for k := range b.v {
		p, q := b.v[k], b.v[(k+1)%len(b.v)]
		nx, ny := -(q.y-p.y)*sign, (q.x-p.x)*sign
		a = a.clip(nx, ny, nx*p.x+ny*p.y, tagStraight)
		if len(a.v) < 3 {
			return 0
		}
	}
	return a.area()
}

// windingSign is +1 or -1 so that (-dy, dx)·sign points inside the polygon.
func windingSign(p fpoly) float64 {
	s := 0.0
	for k := range p.v {
		a, b := p.v[k], p.v[(k+1)%len(p.v)]
		s += a.x*b.y - b.x*a.y
	}
	if s < 0 {
		return -1
	}
	return 1
}

// boxPoly is a Box as a polygon in map pixels.
func boxPoly(b Box) fpoly {
	x0, y0 := Pt{b.X0, b.Y0}.PxF()
	x1, y1 := Pt{b.X1, b.Y1}.PxF()
	return rectPoly(x0, y0, x1, y1)
}
