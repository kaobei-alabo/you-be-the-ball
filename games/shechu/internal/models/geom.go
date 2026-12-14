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

// vert is one vertex before it is written.
type vert struct {
	p, n v3
	c    rgb
	w    weights
}

// mesh is the triangles of one model: one glTF primitive, so Tetra3D
// draws it as one mesh part.
type mesh struct {
	v []vert
	i []uint16
}

func (m *mesh) add(v vert) uint16 {
	if len(m.v) >= math.MaxUint16 {
		panic("models: too many vertices for 16-bit indices")
	}
	m.v = append(m.v, v)
	return uint16(len(m.v) - 1)
}

// tri adds a triangle turned so that its normal points away from inside,
// a point inside the (convex) part it belongs to.
func (m *mesh) tri(a, b, c uint16, inside v3) {
	pa, pb, pc := m.v[a].p, m.v[b].p, m.v[c].p
	n := pb.sub(pa).cross(pc.sub(pa))
	if n.length() < 1e-12 {
		return // degenerate: skip
	}
	if n.dot(pa.add(pb).add(pc).mul(1.0/3).sub(inside)) < 0 {
		b, c = c, b
	}
	m.i = append(m.i, a, b, c)
}

func (m *mesh) tris() int { return len(m.i) / 3 }

// smoothNormals sets every normal to the area-weighted mean of the faces
// around it. Parts share no vertices, so each part is smoothed on its own.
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

// ring is one horizontal cross-section of a lathe: an ellipse of radii
// rx, rz at height y. A ring of zero radius is a pole.
type ring struct {
	y, rx, rz float64
	w         weights
}

// lathe adds a closed round part about the vertical axis through (cx, cz):
// rings from bottom to top, the first and last usually poles. col picks
// each vertex's colour from its unit direction out of the axis, so a part
// can carry a face mark or hair without a separate floating shell (Tetra3D
// sorts the triangles of one mesh only roughly, so shells over shells
// tear).
func (m *mesh) lathe(cx, cz float64, rings []ring, segs int, col func(dir v3, y float64) rgb) {
	idx := make([][]uint16, len(rings))
	mid := v3{cx, (rings[0].y + rings[len(rings)-1].y) / 2, cz}
	for k, r := range rings {
		n := segs
		if r.rx == 0 && r.rz == 0 {
			n = 1
		}
		for s := 0; s < n; s++ {
			a := 2 * math.Pi * float64(s) / float64(segs)
			d := v3{math.Sin(a), 0, math.Cos(a)}
			p := v3{cx + r.rx*d[0], r.y, cz + r.rz*d[2]}
			dir := p.sub(mid).unit()
			idx[k] = append(idx[k], m.add(vert{p: p, c: col(dir, r.y), w: r.w}))
		}
	}
	for k := 0; k+1 < len(rings); k++ {
		lo, hi := idx[k], idx[k+1]
		inside := v3{cx, (rings[k].y + rings[k+1].y) / 2, cz}
		for s := 0; s < segs; s++ {
			s2 := (s + 1) % segs
			switch {
			case len(lo) == 1:
				m.tri(lo[0], hi[s], hi[s2], inside)
			case len(hi) == 1:
				m.tri(lo[s], lo[s2], hi[0], inside)
			default:
				m.tri(lo[s], lo[s2], hi[s2], inside)
				m.tri(lo[s], hi[s2], hi[s], inside)
			}
		}
	}
}

// capsule is the rings of a vertical capsule from y0 to y1 (the rounded
// ends included) with radii rx, rz and lats bands per end. wAt gives the
// weights at a height.
func capsule(y0, y1, rx, rz float64, lats int, wAt func(y float64) weights) []ring {
	capR := math.Min(rx, rz)
	if 2*capR > y1-y0 {
		capR = (y1 - y0) / 2
	}
	var rs []ring
	end := func(yc float64, from, to int, sign float64) {
		for k := from; k != to; k += int(sign) {
			th := math.Pi / 2 * float64(k) / float64(lats) // 0 at the pole
			y := yc + sign*capR*math.Cos(th)*-1
			rs = append(rs, ring{y: y, rx: rx * math.Sin(th), rz: rz * math.Sin(th), w: wAt(y)})
		}
	}
	end(y0+capR, 0, lats+1, 1) // bottom pole up to the equator
	end(y1-capR, lats, -1, -1) // equator up to the top pole
	return rs
}

// ellipsoid is the rings of an ellipsoid about height cy with radii
// rx, ry, rz and lats bands from pole to pole.
func ellipsoid(cy, rx, ry, rz float64, lats int, w weights) []ring {
	rs := make([]ring, 0, lats+1)
	for k := 0; k <= lats; k++ {
		th := math.Pi * float64(lats-k) / float64(lats) // pi at the bottom
		rs = append(rs, ring{y: cy + ry*math.Cos(th), rx: rx * math.Sin(th), rz: rz * math.Sin(th), w: w})
	}
	return rs
}
