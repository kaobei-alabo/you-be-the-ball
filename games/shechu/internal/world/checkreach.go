package world

import "math"

// lattice is every point on the 4 px grid where a foot is free on a mask:
// the positions a body can stand at. Steps between neighbours are taken
// only when the box spanning both feet is free (as phys.FreeHull), so a
// path on the lattice is a path a body can really walk.
type lattice struct {
	m    *Mask
	f    Foot
	free []bool
}

const (
	latW = MaskW + 1
	latH = MaskH + 1
)

func newLattice(m *Mask, f Foot) *lattice {
	g := &lattice{m: m, f: f, free: make([]bool, latW*latH)}
	for b := range latH {
		for a := range latW {
			g.free[b*latW+a] = m.FreeBox(f.Box(latPt(a, b)))
		}
	}
	return g
}

func latPt(a, b int) Pt { return Pt{int32(a) * cellSub, int32(b) * cellSub} }

// node is the lattice node nearest p.
func latNode(p Pt) int {
	a := int(math.Round(float64(p.X) / cellSub))
	b := int(math.Round(float64(p.Y) / cellSub))
	return b*latW + a
}

// steps16 are 16 moves (lengths in cells): axis, diagonal and knight
// moves, so a path measured with them is within about 3% of the true
// shortest one. steps8 are the 8 moves of map.md's grid walker, whose
// octile lengths are up to 8% longer than true on slanting paths.
var steps8 = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

var steps16 = func() [][2]int {
	var s [][2]int
	for _, d := range [][2]int{{1, 0}, {1, 1}, {2, 1}, {1, 2}} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				v := [2]int{d[0] * sx, d[1] * sy}
				if !containsStep(s, v) {
					s = append(s, v)
				}
				v = [2]int{d[1] * sy, d[0] * sx}
				if !containsStep(s, v) {
					s = append(s, v)
				}
			}
		}
	}
	return s
}()

func containsStep(s [][2]int, v [2]int) bool {
	for _, q := range s {
		if q == v {
			return true
		}
	}
	return false
}

// canStep is whether a body may move from node n by step s. The box
// spanning both feet is exactly the union of the feet at every node of the
// lattice rectangle between them (the foot is wider than a step), so the
// step is free when all those nodes are.
func (g *lattice) canStep(n int, s [2]int) bool {
	a0, b0 := n%latW, n/latW
	a1, b1 := a0+s[0], b0+s[1]
	if a1 < 0 || b1 < 0 || a1 >= latW || b1 >= latH {
		return false
	}
	for b := min(b0, b1); b <= max(b0, b1); b++ {
		for a := min(a0, a1); a <= max(a0, a1); a++ {
			if !g.free[b*latW+a] {
				return false
			}
		}
	}
	return true
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// dist is the shortest walking distance in px from start to every node
// (+Inf where unreachable), by Dijkstra over the given steps.
func (g *lattice) dist(start int, steps [][2]int) []float64 {
	d := make([]float64, len(g.free))
	for i := range d {
		d[i] = math.Inf(1)
	}
	if start < 0 || start >= len(d) || !g.free[start] {
		return d
	}
	d[start] = 0
	q := &nodeHeap{{start, 0}}
	for len(*q) > 0 {
		it := q.pop()
		if it.d > d[it.n] {
			continue
		}
		for _, s := range steps {
			if !g.canStep(it.n, s) {
				continue
			}
			m := it.n + s[1]*latW + s[0]
			nd := it.d + MaskCell*math.Hypot(float64(s[0]), float64(s[1]))
			if nd < d[m] {
				d[m] = nd
				q.push(nodeItem{m, nd})
			}
		}
	}
	return d
}

type nodeItem struct {
	n int
	d float64
}

// nodeHeap is a binary min-heap of nodes by distance (ties by node, so
// the search is deterministic).
type nodeHeap []nodeItem

func (h nodeHeap) less(i, j int) bool { return h[i].d < h[j].d || h[i].d == h[j].d && h[i].n < h[j].n }

func (h *nodeHeap) push(it nodeItem) {
	*h = append(*h, it)
	q := *h
	for k := len(q) - 1; k > 0; {
		p := (k - 1) / 2
		if !q.less(k, p) {
			break
		}
		q[k], q[p] = q[p], q[k]
		k = p
	}
}

func (h *nodeHeap) pop() nodeItem {
	q := *h
	top := q[0]
	n := len(q) - 1
	q[0] = q[n]
	q = q[:n]
	for k := 0; ; {
		c := 2*k + 1
		if c >= n {
			break
		}
		if c+1 < n && q.less(c+1, c) {
			c++
		}
		if !q.less(c, k) {
			break
		}
		q[k], q[c] = q[c], q[k]
		k = c
	}
	*h = q
	return top
}

// checkReach: from both respawns a 社畜's foot reaches every position where
// it can stand at all, so no part of the walkable map is cut off.
func (w *World) checkReach() []error {
	var e errList
	g := newLattice(&w.Masks[LayerWalk], FootOf(KindHero))
	for t, r := range w.Respawn {
		seen := g.flood(latNode(r))
		for n, ok := range g.free {
			if ok && !seen[n] {
				e.add("respawn %d cannot reach %v px", t, ptPx(latPt(n%latW, n/latW)))
			}
		}
	}
	return e.errs
}

// flood is every node reachable from start by axis steps.
func (g *lattice) flood(start int) []bool {
	seen := make([]bool, len(g.free))
	if start < 0 || start >= len(seen) || !g.free[start] {
		return seen
	}
	stack := []int{start}
	seen[start] = true
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, s := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if g.canStep(n, s) {
				if m := n + s[1]*latW + s[0]; !seen[m] {
					seen[m] = true
					stack = append(stack, m)
				}
			}
		}
	}
	return seen
}
