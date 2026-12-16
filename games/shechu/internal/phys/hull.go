package phys

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// hull is the box spanning foot f at a and at b: everything a straight move
// from a to b passes over lies inside it.
func hull(f world.Foot, a, b world.Pt) world.Box {
	return world.Box{
		X0: min(a.X, b.X) - f.HW, Y0: min(a.Y, b.Y) - f.HH,
		X1: max(a.X, b.X) + f.HW, Y1: max(a.Y, b.Y) + f.HH,
	}
}

// overlaps is whether two half-open boxes share any point.
func overlaps(a, b world.Box) bool {
	return a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1
}

// inMap is whether p lies on the map. Everything off it is solid anyway
// (the border is), and refusing such points first keeps every sum below
// far from int32 overflow whatever a caller passes.
func inMap(p world.Pt) bool {
	return p.X >= 0 && p.Y >= 0 && p.X <= world.WorldW*world.Sub && p.Y <= world.WorldH*world.Sub
}

// cheb is the longer of d's two components: the number of 1/16 px steps
// along the longer axis.
func cheb(d world.Pt) int32 { return max(abs32(d.X), abs32(d.Y)) }

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// clampMove shortens d, keeping its direction, so that no component is
// longer than the map: a longer move hits the border anyway, and the sums
// stay small. Division truncates toward zero, so -d clamps to exactly the
// negation of d's clamp (mirror symmetry).
func clampMove(d world.Pt) world.Pt {
	n := int64(cheb(d))
	if d.X == -1<<31 || d.Y == -1<<31 {
		n = 1 << 31 // abs32 overflows only here
	}
	if n <= maxMove {
		return d
	}
	return world.Pt{X: int32(int64(d.X) * maxMove / n), Y: int32(int64(d.Y) * maxMove / n)}
}

// along is the point k/n of the way along d from p, each component
// truncated toward zero. As k grows each component's distance from p never
// shrinks and never changes sign, so the hulls from p are nested: that is
// what makes bisection over k exact.
func along(p, d world.Pt, k, n int32) world.Pt {
	return world.Pt{
		X: p.X + int32(int64(d.X)*int64(k)/int64(n)),
		Y: p.Y + int32(int64(d.Y)*int64(k)/int64(n)),
	}
}

// farthest is the largest k in [0, n] for which ok(k) holds, given that
// ok(0) holds and ok is true up to some k and false after it (nested
// hulls). It asks ok about log2(n) times.
func farthest(n int32, ok func(int32) bool) int32 {
	if ok(n) {
		return n
	}
	lo, hi := int32(0), n // ok(lo), !ok(hi)
	for hi-lo > 1 {
		mid := lo + (hi-lo)/2
		if ok(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

// reach is the farthest point along d from p whose hull from p is free.
// p must be free. It is the core of Slide's axis moves and of Sweep.
func (s *Space) reach(l world.Layer, f world.Foot, p, d world.Pt) world.Pt {
	n := cheb(d)
	if n == 0 {
		return p
	}
	k := farthest(n, func(k int32) bool {
		return s.FreeHull(l, f, p, along(p, d, k, n))
	})
	return along(p, d, k, n)
}

// dist2 is |b-a|² in (1/16 px)², as a float64 so that it cannot overflow.
// Each product is converted on its own so no machine fuses it into an FMA:
// the result is the same on every machine.
func dist2(a, b world.Pt) float64 {
	dx, dy := float64(b.X)-float64(a.X), float64(b.Y)-float64(a.Y)
	return float64(dx*dx) + float64(dy*dy)
}
