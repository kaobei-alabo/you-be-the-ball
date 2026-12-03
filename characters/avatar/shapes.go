package avatar

import "math"

// vec is a point in pixel space (pixel centres sit at .5).
type Vec struct{ X, Y float64 }

// Shape reports whether a pixel centre lies inside. Shapes are tested at
// pixel centres, so edges stay hard (no anti-aliasing).
type Shape func(v Vec) bool

// ellipseS is an axis-aligned ellipse.
func Ellipse(cx, cy, rx, ry float64) Shape {
	return func(v Vec) bool {
		dx, dy := (v.X-cx)/rx, (v.Y-cy)/ry
		return dx*dx+dy*dy <= 1
	}
}

// rectS covers whole pixels x0..x1, y0..y1 (inclusive).
func Box(x0, y0, x1, y1 int) Shape {
	return func(v Vec) bool {
		return v.X > float64(x0) && v.X < float64(x1+1) && v.Y > float64(y0) && v.Y < float64(y1+1)
	}
}

// roundRectS is rectS with corners of radius r cut round.
func RoundBox(x0, y0, x1, y1 int, r float64) Shape {
	fx0, fy0, fx1, fy1 := float64(x0), float64(y0), float64(x1+1), float64(y1+1)
	return func(v Vec) bool {
		if v.X < fx0 || v.X > fx1 || v.Y < fy0 || v.Y > fy1 {
			return false
		}
		cx := math.Max(fx0+r, math.Min(fx1-r, v.X))
		cy := math.Max(fy0+r, math.Min(fy1-r, v.Y))
		return math.Hypot(v.X-cx, v.Y-cy) <= r
	}
}

// polyS is a polygon (even-odd rule).
func Poly(pts ...Vec) Shape {
	return func(v Vec) bool {
		in := false
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			a, b := pts[i], pts[j]
			if (a.Y > v.Y) != (b.Y > v.Y) && v.X < (b.X-a.X)*(v.Y-a.Y)/(b.Y-a.Y)+a.X {
				in = !in
			}
		}
		return in
	}
}

// capsuleS is a segment a→b thickened to radius r.
func Capsule(a, b Vec, r float64) Shape {
	return func(v Vec) bool { return segDist(v, a, b) <= r }
}

func segDist(p, a, b Vec) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2))
	}
	return math.Hypot(p.X-a.X-t*dx, p.Y-a.Y-t*dy)
}

// lockS is a tapered lock (of hair or fur) along the quadratic curve
// root→ctrl→tip: width w at the root, narrowing to a point at the tip.
func Lock(root, ctrl, tip Vec, w float64) Shape {
	const steps = 40
	pts := make([]Vec, steps+1)
	rad := make([]float64, steps+1)
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := range pts {
		s := float64(i) / steps
		u := 1 - s
		pts[i] = Vec{
			u*u*root.X + 2*u*s*ctrl.X + s*s*tip.X,
			u*u*root.Y + 2*u*s*ctrl.Y + s*s*tip.Y,
		}
		rad[i] = w / 2 * math.Pow(u, 0.7)
		x0, y0 = math.Min(x0, pts[i].X-w), math.Min(y0, pts[i].Y-w)
		x1, y1 = math.Max(x1, pts[i].X+w), math.Max(y1, pts[i].Y+w)
	}
	return func(v Vec) bool {
		if v.X < x0 || v.X > x1 || v.Y < y0 || v.Y > y1 {
			return false
		}
		for i, q := range pts {
			dx, dy := v.X-q.X, v.Y-q.Y
			if dx*dx+dy*dy <= rad[i]*rad[i] {
				return true
			}
		}
		return false
	}
}

// and is the intersection of shapes.
func All(ss ...Shape) Shape {
	return func(v Vec) bool {
		for _, s := range ss {
			if !s(v) {
				return false
			}
		}
		return true
	}
}

// or is the union of shapes.
func Any(ss ...Shape) Shape {
	return func(v Vec) bool {
		for _, s := range ss {
			if s(v) {
				return true
			}
		}
		return false
	}
}

// minus is a without b.
func Minus(a, b Shape) Shape { return func(v Vec) bool { return a(v) && !b(v) } }

// above keeps the half-plane y < y0.
func Above(y0 float64) Shape { return func(v Vec) bool { return v.Y < y0 } }

// below keeps the half-plane y > y0.
func Below(y0 float64) Shape { return func(v Vec) bool { return v.Y > y0 } }

// leftOf keeps the half-plane x < x0.
func LeftOf(x0 float64) Shape { return func(v Vec) bool { return v.X < x0 } }

// rightOf keeps the half-plane x > x0.
func RightOf(x0 float64) Shape { return func(v Vec) bool { return v.X > x0 } }

// mirrorX reflects a point about the vertical line x = cx.
func MirrorX(v Vec, cx float64) Vec { return Vec{2*cx - v.X, v.Y} }

// V is the point (x, y).
func V(x, y float64) Vec { return Vec{x, y} }
