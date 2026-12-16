package models

import "math"

// v3 is a point or direction in model space: units, Y up, the figure
// standing on the origin and facing +Z (its left is +X).
type v3 [3]float64

func (a v3) add(b v3) v3      { return v3{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a v3) sub(b v3) v3      { return v3{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a v3) mul(s float64) v3 { return v3{a[0] * s, a[1] * s, a[2] * s} }
func (a v3) dot(b v3) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a v3) length() float64  { return math.Sqrt(a.dot(a)) }
func (a v3) f32() [3]float32  { return [3]float32{float32(a[0]), float32(a[1]), float32(a[2])} }
func (a v3) f64() [3]float64  { return [3]float64(a) }
func (a v3) cross(b v3) v3 {
	return v3{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func (a v3) unit() v3 {
	if l := a.length(); l > 0 {
		return a.mul(1 / l)
	}
	return a
}

// lerp3 is the point a fraction t of the way from a to b.
func lerp3(a, b v3, t float64) v3 { return a.add(b.sub(a).mul(t)) }

// smooth is the smoothstep of x from e0 to e1 (either order).
func smooth(e0, e1, x float64) float64 {
	t := min(max((x-e0)/(e1-e0), 0), 1)
	return t * t * (3 - 2*t)
}

// weights is which joints move a vertex, at most MaxWeights of them. A
// fixed array (not a map) keeps the written bytes the same on every run.
type weights struct {
	j [MaxWeights]uint8
	w [MaxWeights]float32 // sums to exactly 1 in float32
}

// one is a vertex moved by joint j alone.
func one(j int) weights { return weights{j: [2]uint8{uint8(j), 0}, w: [2]float32{1, 0}} }

// blend is a vertex moved by a with 1-t and by b with t, so a ring between
// two parts bends smoothly instead of tearing.
func blend(a, b int, t float64) weights {
	switch {
	case t <= 0.001:
		return one(a)
	case t >= 0.999:
		return one(b)
	}
	wb := float32(t)
	return weights{j: [2]uint8{uint8(a), uint8(b)}, w: [2]float32{1 - wb, wb}}
}

// has is how much joint j moves the vertex.
func (w weights) has(j int) float64 {
	var s float64
	for k := range MaxWeights {
		if int(w.j[k]) == j {
			s += float64(w.w[k])
		}
	}
	return s
}

// slot is a colour of the model's palette. Triangles carry a slot, not a
// colour, so the blue and red builds of a model have the same vertices
// and differ only in what the team slots are painted (6.5).
type slot uint8

// vert is one vertex before it is written; its colour comes from the
// triangles around it.
type vert struct {
	p, n v3
	w    weights
}

// mesh is the triangles of one model: one glTF primitive, so Tetra3D
// draws it as one mesh part. Each triangle has one colour slot; the writer
// splits a vertex only where triangles of different slots meet, so colour
// borders are crisp without a texture and shading stays smooth across them.
type mesh struct {
	v []vert
	i []uint32
	s []slot // per triangle
}

func (m *mesh) add(p v3, w weights) uint32 {
	m.v = append(m.v, vert{p: p, w: w})
	return uint32(len(m.v) - 1)
}

// tri adds a triangle of slot s turned so that its normal points away from
// inside, a point inside the (locally convex) part it belongs to.
func (m *mesh) tri(a, b, c uint32, inside v3, s slot) {
	pa, pb, pc := m.v[a].p, m.v[b].p, m.v[c].p
	n := pb.sub(pa).cross(pc.sub(pa))
	if n.length() < 1e-12 {
		return // degenerate: skip
	}
	if n.dot(pa.add(pb).add(pc).mul(1.0/3).sub(inside)) < 0 {
		b, c = c, b
	}
	m.i = append(m.i, a, b, c)
	m.s = append(m.s, s)
}

// quad is two triangles a-b-c and a-c-d of slot s.
func (m *mesh) quad(a, b, c, d uint32, inside v3, s slot) {
	m.tri(a, b, c, inside, s)
	m.tri(a, c, d, inside, s)
}

func (m *mesh) tris() int { return len(m.i) / 3 }

// centroid is triangle t's centre, for painting.
func (m *mesh) centroid(t int) v3 {
	a, b, c := m.v[m.i[3*t]].p, m.v[m.i[3*t+1]].p, m.v[m.i[3*t+2]].p
	return a.add(b).add(c).mul(1.0 / 3)
}

// quadCentre is the centre of quad a-b-c-d: both its triangles are
// painted from it, so a colour border never cuts a quad diagonally.
func (m *mesh) quadCentre(a, b, c, d uint32) v3 {
	return m.v[a].p.add(m.v[b].p).add(m.v[c].p).add(m.v[d].p).mul(0.25)
}

// mapVerts moves every vertex from index from on: how a prop modelled in
// the hand's held place is carried back to the rest pose, and how the
// big-head warp shapes the whole body.
func (m *mesh) mapVerts(from int, f func(v *vert)) {
	for k := from; k < len(m.v); k++ {
		f(&m.v[k])
	}
}

// smoothNormals sets every normal to the area-weighted mean of the faces
// around it. Parts share no vertices, so each part is smoothed on its own;
// a box's faces share none either, so a box stays flat-shaded.
func (m *mesh) smoothNormals() {
	acc := make([]v3, len(m.v))
	for k := 0; k < len(m.i); k += 3 {
		a, b, c := m.i[k], m.i[k+1], m.i[k+2]
		n := m.v[b].p.sub(m.v[a].p).cross(m.v[c].p.sub(m.v[a].p))
		acc[a], acc[b], acc[c] = acc[a].add(n), acc[b].add(n), acc[c].add(n)
	}
	for k := range m.v {
		n := acc[k].unit()
		if n.length() == 0 {
			n = v3{0, 1, 0}
		}
		m.v[k].n = n
	}
}

// outVert is a written vertex: a mesh vertex in one slot's colour.
type outVert struct {
	vert
	s slot
}

// split is the mesh as written: every vertex once per slot of the
// triangles that use it, in first-use order, so the result is the same on
// every run.
func (m *mesh) split() ([]outVert, []uint16, error) {
	type key struct {
		v uint32
		s slot
	}
	seen := make(map[key]uint16, len(m.v))
	out := make([]outVert, 0, len(m.v)+len(m.v)/4)
	idx := make([]uint16, len(m.i))
	for k, v := range m.i {
		kk := key{v, m.s[k/3]}
		n, ok := seen[kk]
		if !ok {
			if len(out) >= math.MaxUint16 {
				return nil, nil, errTooManyVerts
			}
			n = uint16(len(out))
			seen[kk] = n
			out = append(out, outVert{m.v[v], kk.s})
		}
		idx[k] = n
	}
	return out, idx, nil
}
