package sim

import "math"

// Path is a polyline that outfield characters walk along. A position on the
// path is its arc length s ∈ [0, Len()] measured from the first point.
type Path struct {
	Points  []Vec   // len(Points) = len(Normals)+1
	Normals []Vec   // inward-facing unit normal of each segment
	CornerR float64 // arc length around each inner vertex treated as a corner
	cum     []float64
}

// NewPath builds a path from its vertices, per-segment inward normals and
// corner radius. Within cornerR of an inner vertex the inward direction is
// the diagonal between the two segments' normals, because a straight-in
// shot from a corner would run along the desks instead of into the court.
func NewPath(points, normals []Vec, cornerR float64) Path {
	cum := make([]float64, len(points))
	for i := 1; i < len(points); i++ {
		cum[i] = cum[i-1] + points[i].Dist(points[i-1])
	}
	return Path{Points: points, Normals: normals, CornerR: cornerR, cum: cum}
}

// Len is the total arc length.
func (p Path) Len() float64 { return p.cum[len(p.cum)-1] }

// Segment returns the index of the segment containing s. A point exactly on
// an inner vertex belongs to the following segment.
func (p Path) Segment(s float64) int {
	s = p.clampS(s)
	for i := 1; i < len(p.cum)-1; i++ {
		if s < p.cum[i] {
			return i - 1
		}
	}
	return len(p.cum) - 2
}

// At returns the world position at arc length s (clamped to the path).
func (p Path) At(s float64) Vec {
	s = p.clampS(s)
	i := p.Segment(s)
	segLen := p.cum[i+1] - p.cum[i]
	if segLen == 0 {
		return p.Points[i]
	}
	t := (s - p.cum[i]) / segLen
	return p.Points[i].Add(p.Points[i+1].Sub(p.Points[i]).Scale(t))
}

// Tangent returns the unit direction of travel (increasing s) at s.
func (p Path) Tangent(s float64) Vec {
	i := p.Segment(s)
	return p.Points[i+1].Sub(p.Points[i]).Norm()
}

// Normal returns the inward-facing unit direction at s: the segment normal,
// or the diagonal between adjacent normals inside a corner zone.
func (p Path) Normal(s float64) Vec {
	s = p.clampS(s)
	for v := 1; v < len(p.cum)-1; v++ {
		if s >= p.cum[v]-p.CornerR && s <= p.cum[v]+p.CornerR {
			return p.Normals[v-1].Add(p.Normals[v]).Norm()
		}
	}
	return p.Normals[p.Segment(s)]
}

// InCorner reports whether s lies in a corner zone.
func (p Path) InCorner(s float64) bool {
	s = p.clampS(s)
	for v := 1; v < len(p.cum)-1; v++ {
		if s >= p.cum[v]-p.CornerR && s <= p.cum[v]+p.CornerR {
			return true
		}
	}
	return false
}

// Nearest returns the arc length of the point on the path closest to q.
func (p Path) Nearest(q Vec) float64 {
	bestS, bestD := 0.0, math.Inf(1)
	for i := 0; i+1 < len(p.Points); i++ {
		a, b := p.Points[i], p.Points[i+1]
		ab := b.Sub(a)
		l2 := ab.Dot(ab)
		t := 0.0
		if l2 > 0 {
			t = math.Max(0, math.Min(1, q.Sub(a).Dot(ab)/l2))
		}
		if d := q.Dist(a.Add(ab.Scale(t))); d < bestD {
			bestD, bestS = d, p.cum[i]+t*math.Sqrt(l2)
		}
	}
	return bestS
}

func (p Path) clampS(s float64) float64 { return math.Max(0, math.Min(p.Len(), s)) }
