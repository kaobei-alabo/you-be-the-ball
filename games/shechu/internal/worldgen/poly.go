package worldgen

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// fv is a ground point in map pixels (float64, so 1/16 px values are exact).
type fv struct{ x, y float64 }

// fvOf is a world point in map pixels.
func fvOf(p world.Pt) fv {
	x, y := p.PxF()
	return fv{x, y}
}

// centroid is the mean of the polygon's corners; for a convex polygon it
// lies inside, which is all the wall-direction test needs.
func centroid(p []fv) (x, y float64) {
	for _, v := range p {
		x += v.x
		y += v.y
	}
	n := float64(len(p))
	return x / n, y / n
}

// area is the polygon's area (any winding).
func area(p []fv) float64 {
	s := 0.0
	for k, a := range p {
		b := p[(k+1)%len(p)]
		s += a.x*b.y - b.x*a.y
	}
	return math.Abs(s) / 2
}

// clipHalf keeps the part of convex polygon p where nx·x + ny·y ≥ c
// (Sutherland-Hodgman against one line).
func clipHalf(p []fv, nx, ny, c float64) []fv {
	var out []fv
	for k, a := range p {
		b := p[(k+1)%len(p)]
		da, db := nx*a.x+ny*a.y-c, nx*b.x+ny*b.y-c
		if da >= 0 {
			out = append(out, a)
		}
		if (da >= 0) != (db >= 0) {
			t := da / (da - db)
			out = append(out, fv{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t})
		}
	}
	return out
}

// inset shrinks convex polygon p by d(k) px on edge k (each edge moves
// inward along its normal). The result is convex and inside p; it is nil
// when nothing is left.
func inset(p []fv, d func(k int) float64) []fv {
	cx, cy := centroid(p)
	out := p
	for k, a := range p {
		b := p[(k+1)%len(p)]
		nx, ny := a.y-b.y, b.x-a.x
		if nx*(cx-a.x)+ny*(cy-a.y) < 0 {
			nx, ny = -nx, -ny
		}
		l := math.Hypot(nx, ny)
		if l == 0 {
			continue
		}
		nx, ny = nx/l, ny/l
		out = clipHalf(out, nx, ny, nx*a.x+ny*a.y+d(k))
		if len(out) < 3 {
			return nil
		}
	}
	return out
}

// inConvex is whether (x, y) lies in convex polygon p, edges included up to
// eps px.
func inConvex(p []fv, x, y, eps float64) bool {
	cx, cy := centroid(p)
	for k, a := range p {
		b := p[(k+1)%len(p)]
		nx, ny := a.y-b.y, b.x-a.x
		if nx*(cx-a.x)+ny*(cy-a.y) < 0 {
			nx, ny = -nx, -ny
		}
		l := math.Hypot(nx, ny)
		if l == 0 {
			continue
		}
		if (nx*(x-a.x)+ny*(y-a.y))/l < -eps {
			return false
		}
	}
	return true
}

// topAt is the northernmost y of convex polygon p on the vertical line x,
// and whether the line meets p at all.
func topAt(p []fv, x float64) (float64, bool) {
	best, ok := math.Inf(1), false
	for k, a := range p {
		b := p[(k+1)%len(p)]
		lo, hi := math.Min(a.x, b.x), math.Max(a.x, b.x)
		if x < lo || x > hi {
			continue
		}
		y := a.y
		if a.x != b.x {
			y = a.y + (b.y-a.y)*(x-a.x)/(b.x-a.x)
		} else {
			y = math.Min(a.y, b.y)
		}
		best, ok = math.Min(best, y), true
	}
	return best, ok
}

// bounds is the box around p, in px.
func bounds(p []fv) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, v := range p {
		x0, y0, x1, y1 = math.Min(x0, v.x), math.Min(y0, v.y), math.Max(x1, v.x), math.Max(y1, v.y)
	}
	return
}
