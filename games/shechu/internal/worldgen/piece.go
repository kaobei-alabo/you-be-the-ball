package worldgen

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Tetra3D draws the triangles of one batch without testing their depth
// against each other: inside a draw the last triangle wins (only separate
// draws are depth-tested). So every batch is laid out back to front in a
// painter's order that holds for every game camera, and this file finds it.
//
// A batch is a list of pieces: convex things standing on the ground (a
// block's tier, a rooftop tank, a lamp). Each piece's own triangles are
// already in a good order (a convex prism's front faces never overlap on
// the screen, and details are emitted after the face they lie on). Between
// pieces the order comes from three facts about the game camera, which is
// always south of what it sees, far above every top, and never turns:
//   - a piece standing on another is drawn after it;
//   - if a line on the ground separates two pieces and every eye position
//     that can see them lies on one side, the piece on that side can hide
//     the other but never the reverse, so it is drawn later;
//   - otherwise (east-west neighbours the camera may see from either side)
//     the lower is drawn first, and the taller one's wall facing it is cut
//     off where the lower one would hide it anyway (lots.go), so the
//     taller is never wrong in front.
// TestPainterMatchesDepth renders batches both ways and counts the pixels
// that differ.

// piece is one convex thing in a batch.
type piece struct {
	m      *Mesh
	poly   []fv // convex ground footprint, px
	x0, y0 float64
	x1, y1 float64
	z0, z1 float64 // bottom and top, units
	on     *piece  // the piece it stands on, or nil
	key    int     // batch id (Mesh.Chunk)
}

// newPiece wraps m with its ground footprint and height range.
func newPiece(m *Mesh, poly []fv, z0, z1 float64, on *piece) *piece {
	p := &piece{m: m, poly: poly, z0: z0, z1: z1, on: on}
	p.x0, p.y0, p.x1, p.y1 = bounds(poly)
	return p
}

// The eye positions of the game camera (view's focus clamp, CamMinX …
// CamMaxY, and the eye CamDist·cos(pitch) south of the focus), and how far
// a piece may be from the eye sideways and still be seen.
const (
	eyeMinX   = 384.0
	eyeMaxX   = 2176.0
	eyeBackPx = 340.0 // 18.55 units · cos 55° · 32
	eyeMinY   = 256.0 + eyeBackPx
	eyeMaxY   = 1269.0 + eyeBackPx
	eyeSidePx = 420.0 // half the view's width at its far edge, and some
	eyeNearPx = 125.0 // the eye is at least this far south of what it sees
	eyeFarPx  = 700.0 // and at most this far
	eyeH      = 15.2  // units: the eye's height
)

// standsOn is whether p rests (through any chain) on q.
func (p *piece) standsOn(q *piece) bool {
	for s := p.on; s != nil; s = s.on {
		if s == q {
			return true
		}
	}
	return false
}

// reach is the box of ground p may cover on the screen: its footprint
// grown north by what its top can hide and sideways by the slant of the
// view's edges, in px.
func (p *piece) reach() (x0, y0, x1, y1 float64) {
	n := p.z1*world32*0.75 + 4
	s := p.z1*world32*0.45 + 4
	return p.x0 - s, p.y0 - n, p.x1 + s, p.y1 + 4
}

const world32 = 32.0

// before is the order of p and q: -1 if p must be drawn first, +1 if q
// must, 0 if either will do; hard is false for the height fallback, which
// gives way when it would close a circle with the others.
func before(p, q *piece) (order int, hard bool) {
	ax0, ay0, ax1, ay1 := p.reach()
	bx0, by0, bx1, by1 := q.reach()
	if ax1 <= bx0 || bx1 <= ax0 || ay1 <= by0 || by1 <= ay0 {
		return 0, true
	}
	switch {
	case q.standsOn(p):
		return -1, true
	case p.standsOn(q):
		return 1, true
	}
	if s, ok := sideOfEyes(p, q); ok {
		return s, true
	}
	return byHeight(p, q), false
}

// byHeight is the fallback order: the lower first.
func byHeight(p, q *piece) int {
	switch {
	case p.z1 < q.z1-1e-6:
		return -1
	case q.z1 < p.z1-1e-6:
		return 1
	}
	return 0
}

// sideOfEyes looks for a line on the ground between p and q with every eye
// that can see them on one side: the piece on the eyes' side is drawn
// later. ok is false when no such line exists, or the footprints overlap.
func sideOfEyes(p, q *piece) (int, bool) {
	clamp := func(v, lo, hi float64) float64 { return math.Min(math.Max(v, lo), hi) }
	ex0 := clamp(math.Min(p.x0, q.x0)-eyeSidePx, eyeMinX, eyeMaxX)
	ex1 := math.Max(ex0, clamp(math.Max(p.x1, q.x1)+eyeSidePx, eyeMinX, eyeMaxX))
	ey0 := clamp(math.Max(p.y1, q.y1)+eyeNearPx, eyeMinY, eyeMaxY)
	ey1 := math.Max(ey0, clamp(math.Min(p.y0, q.y0)+eyeFarPx, eyeMinY, eyeMaxY))
	eyes := [4]fv{{ex0, ey0}, {ex1, ey0}, {ex1, ey1}, {ex0, ey1}}
	try := func(nx, ny float64) (int, bool) {
		plo, phi := project(p.poly, nx, ny)
		qlo, qhi := project(q.poly, nx, ny)
		var lineAt float64
		var qHigh bool
		switch {
		case phi <= qlo+1e-9:
			lineAt, qHigh = (phi+qlo)/2, true
		case qhi <= plo+1e-9:
			lineAt, qHigh = (qhi+plo)/2, false
		default:
			return 0, false
		}
		hi, lo := 0, 0
		for _, e := range eyes {
			if d := nx*e.x + ny*e.y - lineAt; d > 0 {
				hi++
			} else if d < 0 {
				lo++
			}
		}
		switch {
		case hi == 4 && qHigh, lo == 4 && !qHigh:
			return -1, true // the eyes are on q's side: q may hide p
		case hi == 4 && !qHigh, lo == 4 && qHigh:
			return 1, true
		}
		return 0, false
	}
	axes := [][2]float64{{0, 1}, {1, 0}}
	for _, poly := range [2][]fv{p.poly, q.poly} {
		for k, a := range poly {
			b := poly[(k+1)%len(poly)]
			if nx, ny := b.y-a.y, a.x-b.x; nx != 0 || ny != 0 {
				l := math.Hypot(nx, ny)
				axes = append(axes, [2]float64{nx / l, ny / l})
			}
		}
	}
	for _, ax := range axes {
		if s, ok := try(ax[0], ax[1]); ok {
			return s, true
		}
	}
	return 0, false
}

// project is the range of poly along (nx, ny).
func project(poly []fv, nx, ny float64) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for _, v := range poly {
		d := nx*v.x + ny*v.y
		lo, hi = math.Min(lo, d), math.Max(hi, d)
	}
	return
}

// painterOrder sorts ps back to front: a topological order of the pairwise
// constraints, taking the northernmost, lowest ready piece first. The
// height fallbacks are added after the firm constraints, each only if it
// closes no circle, the clearest (largest difference in height) first; if
// the firm ones still go round (they should not), the piece that waits on
// the fewest goes first.
func painterOrder(ps []*piece) []*piece {
	n := len(ps)
	after := make([][]int, n) // after[i]: pieces that must follow i
	need := make([]int, n)
	type soft struct {
		a, b int
		dz   float64
	}
	var softs []soft
	for i := range n {
		for j := i + 1; j < n; j++ {
			o, hard := before(ps[i], ps[j])
			a, b := i, j
			if o == 1 {
				a, b = j, i
			}
			switch {
			case o == 0:
			case hard:
				after[a] = append(after[a], b)
				need[b]++
			default:
				softs = append(softs, soft{a, b, math.Abs(ps[i].z1 - ps[j].z1)})
			}
		}
	}
	slices.SortStableFunc(softs, func(x, y soft) int { return cmp.Compare(y.dz, x.dz) })
	for _, e := range softs {
		if !reaches(after, e.b, e.a) {
			after[e.a] = append(after[e.a], e.b)
			need[e.b]++
		}
	}
	return topo(ps, after, need)
}

// reaches is whether there is a path from i to j.
func reaches(after [][]int, i, j int) bool {
	seen := map[int]bool{i: true}
	stack := []int{i}
	for len(stack) > 0 {
		k := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if k == j {
			return true
		}
		for _, l := range after[k] {
			if !seen[l] {
				seen[l] = true
				stack = append(stack, l)
			}
		}
	}
	return false
}

// topo is a topological order of the constraints, the northernmost,
// lowest ready piece first.
func topo(ps []*piece, after [][]int, need []int) []*piece {
	n := len(ps)
	less := func(a, b int) bool {
		pa, pb := ps[a], ps[b]
		if pa.y1 != pb.y1 {
			return pa.y1 < pb.y1
		}
		if pa.z1 != pb.z1 {
			return pa.z1 < pb.z1
		}
		return a < b
	}
	done := make([]bool, n)
	out := make([]*piece, 0, n)
	for len(out) < n {
		best, forced := -1, -1
		for i := range n {
			if done[i] {
				continue
			}
			if need[i] == 0 && (best < 0 || less(i, best)) {
				best = i
			}
			if forced < 0 || need[i] < need[forced] || need[i] == need[forced] && less(i, forced) {
				forced = i
			}
		}
		if best < 0 {
			best = forced
		}
		done[best] = true
		out = append(out, ps[best])
		for _, j := range after[best] {
			need[j]--
		}
	}
	return out
}

// emitBatches orders each batch's pieces and returns their meshes, batch
// by batch in key order, with consecutive pieces of one source merged into
// one mesh (fewer, larger meshes; the order inside is kept).
func emitBatches(ps []*piece) []Mesh {
	byKey := map[int][]*piece{}
	var keys []int
	for _, p := range ps {
		if len(p.m.Idx) == 0 {
			continue
		}
		k := p.key*8 + int(layerOf(p.m.Class))
		if _, ok := byKey[k]; !ok {
			keys = append(keys, k)
		}
		byKey[k] = append(byKey[k], p)
	}
	var out []Mesh
	for _, k := range sortedInts(keys) {
		var cur *Mesh
		part := 0
		for _, p := range painterOrder(byKey[k]) {
			if cur != nil && cur.Src == p.m.Src && cur.Class == p.m.Class && len(cur.Pos)+len(p.m.Pos) <= maxMeshVerts {
				cur.appendMesh(p.m)
				continue
			}
			if cur != nil {
				out = append(out, *cur)
			}
			part++
			c := *p.m
			c.Pos, c.UV = append([]V3(nil), c.Pos...), append([][2]float32(nil), c.UV...)
			c.Col, c.Idx = append(c.Col[:0:0], c.Col...), append([]uint16(nil), c.Idx...)
			c.Name = fmt.Sprintf("%s_%d", p.m.Name, part)
			c.Chunk = p.key
			cur = &c
		}
		if cur != nil {
			out = append(out, *cur)
		}
	}
	return out
}

// maxMeshVerts keeps a merged mesh inside uint16 indexes.
const maxMeshVerts = 60000

// appendMesh adds o's triangles after m's.
func (m *Mesh) appendMesh(o *Mesh) {
	base := uint16(len(m.Pos))
	m.Pos = append(m.Pos, o.Pos...)
	m.UV = append(m.UV, o.UV...)
	m.Col = append(m.Col, o.Col...)
	for _, i := range o.Idx {
		m.Idx = append(m.Idx, base+i)
	}
}
