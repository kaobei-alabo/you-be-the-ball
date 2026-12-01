package sim

// keyAxisThreshold is how aligned held keys must be with the path tangent
// to count as walking along it (cos ≈ 72°).
const keyAxisThreshold = 0.3

// OuterIntent interprets an outfield actor's held keys at arc length s on
// its side's path [spec 5.2]. It is shared by Step (movement) and the AI
// (planning), so both always agree on what a key press does.
//
//   - move is +1 / -1 to walk along the path (increasing / decreasing s),
//     or 0. Inside a corner zone either adjacent segment's direction works,
//     so holding ← then ↓ rounds the corner naturally.
//   - facing is the launch direction: the inward normal when standing still,
//     tilted 45° towards the walking direction when moving, snapped to a
//     Dir8. If that direction would not enter the inner court (possible in
//     corners), it falls back to the inward normal.
func OuterIntent(side Side, s float64, in Input) (move int, facing Dir8) {
	path := Court.Out[side].Path
	n := path.Normal(s)
	move = walkDir(path, s, keyVec(in))
	aim := n
	if move != 0 {
		aim = n.Add(path.Tangent(s).Scale(float64(move))).Norm()
	}
	facing = facingOf(aim)
	if !Court.Inner.RayHits(path.At(s), facing.Vec()) {
		facing = facingOf(n)
	}
	return move, facing
}

// keyVec sums the held arrow keys into an (unnormalised) direction.
func keyVec(in Input) Vec {
	var v Vec
	if in.Left {
		v.X--
	}
	if in.Right {
		v.X++
	}
	if in.Up {
		v.Y--
	}
	if in.Down {
		v.Y++
	}
	return v
}

// walkDir decides the walking direction along path for key vector k.
func walkDir(path Path, s float64, k Vec) int {
	if k == (Vec{}) {
		return 0
	}
	tangents := []Vec{path.Tangent(s)}
	if path.InCorner(s) {
		tangents = append(tangents,
			path.Tangent(s-path.CornerR), path.Tangent(s+path.CornerR))
	}
	fwd, back := false, false
	for _, t := range tangents {
		d := k.Norm().Dot(t)
		fwd = fwd || d > keyAxisThreshold
		back = back || d < -keyAxisThreshold
	}
	switch {
	case fwd && !back:
		return 1
	case back && !fwd:
		return -1
	default:
		return 0
	}
}

// RayHits reports whether the ray from o in direction d (non-zero) passes
// through r (slab method).
func (r Rect) RayHits(o, d Vec) bool {
	tMin, tMax := 0.0, 1e18
	for _, ax := range [2]struct{ o, d, lo, hi float64 }{
		{o.X, d.X, r.X, r.Right()},
		{o.Y, d.Y, r.Y, r.Bottom()},
	} {
		if ax.d == 0 {
			if ax.o < ax.lo || ax.o > ax.hi {
				return false
			}
			continue
		}
		t1, t2 := (ax.lo-ax.o)/ax.d, (ax.hi-ax.o)/ax.d
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		tMin, tMax = max(tMin, t1), min(tMax, t2)
		if tMin > tMax {
			return false
		}
	}
	return true
}
