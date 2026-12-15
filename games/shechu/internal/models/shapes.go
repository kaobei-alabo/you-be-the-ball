package models

import "math"

// paint picks the colour slot of one triangle, or of the two triangles
// of a quad, from its centre (rest model space, before any warp). Painting per triangle instead of per vertex is
// what gives crisp eyes, ties and collars without textures; a part puts
// its rings and segments where its colour borders are.
type paint func(c v3) slot

// solid paints every triangle s.
func solid(s slot) paint { return func(v3) slot { return s } }

// even is n azimuths evenly round a circle, the first at the front (+Z),
// so a part that is the same all round has a vertex straight ahead.
func even(n int) []float64 {
	a := make([]float64, n)
	for k := range a {
		a[k] = 2 * math.Pi * float64(k) / float64(n)
	}
	return a
}

// mirrored is the azimuths 0, ±each of half (radians, increasing, below
// π) and π: denser where half is dense, which puts detail on the face and
// shirt front and spares the back.
func mirrored(half ...float64) []float64 {
	a := []float64{0}
	a = append(a, half...)
	a = append(a, math.Pi)
	for k := len(half) - 1; k >= 0; k-- {
		a = append(a, 2*math.Pi-half[k])
	}
	return a
}

// deg is degrees in radians, for tables of angles.
func deg(d ...float64) []float64 {
	out := make([]float64, len(d))
	for k, x := range d {
		out[k] = x * math.Pi / 180
	}
	return out
}

// ring is one cross-section of a tube: an ellipse round centre c,
// perpendicular to the tube's axis, with radii rx (across, roughly X) and
// rz (roughly Z, or up for a level tube). A ring of zero radii is a point.
type ring struct {
	c      v3
	rx, rz float64
	w      weights
}

// tube is a lathe along the polyline of its rings' centres: a limb, a
// torso, a strap, a prop. capLo and capHi close the ends with a fan whose
// tip is pushed out along the axis by that much (0 flat; negative: open).
// around are the azimuths of each ring's vertices (0 = the frame's front).
// A closed tube joins its last ring back to its first (a glasses frame).
func (m *mesh) tube(rs []ring, around []float64, capLo, capHi float64, closed bool, p paint) {
	n := len(rs)
	idx := make([][]uint32, n)
	axes := make([]v3, n)
	for k := range rs {
		prev, next := max(k-1, 0), min(k+1, n-1)
		if closed {
			prev, next = (k+n-1)%n, (k+1)%n
		}
		axes[k] = rs[next].c.sub(rs[prev].c).unit()
	}
	var u, w v3
	for k, r := range rs {
		u, w = tubeFrame(axes[k], w, k == 0)
		for _, a := range around {
			q := r.c.add(u.mul(r.rx * math.Sin(a))).add(w.mul(r.rz * math.Cos(a)))
			idx[k] = append(idx[k], m.add(q, r.w))
		}
	}
	segs := len(around)
	band := func(k, k2 int) {
		inside := rs[k].c.add(rs[k2].c).mul(0.5)
		for s := range segs {
			s2 := (s + 1) % segs
			a, b, c, d := idx[k][s], idx[k][s2], idx[k2][s2], idx[k2][s]
			m.quad(a, b, c, d, inside, p(m.quadCentre(a, b, c, d)))
		}
	}
	for k := 0; k+1 < n; k++ {
		band(k, k+1)
	}
	if closed {
		band(n-1, 0)
		return
	}
	end := func(k int, out v3, h float64) {
		tip := m.add(rs[k].c.add(out.mul(h)), rs[k].w)
		inside := rs[k].c.sub(out.mul(0.01 + h))
		for s := range segs {
			a, b := idx[k][s], idx[k][(s+1)%segs]
			m.tri(tip, a, b, inside, p(m.v[tip].p.add(m.v[a].p).add(m.v[b].p).mul(1.0/3)))
		}
	}
	if capLo >= 0 {
		end(0, axes[0].mul(-1), capLo)
	}
	if capHi >= 0 {
		end(n-1, axes[n-1], capHi)
	}
}

// tubeFrame is the across (u) and front (w) directions of a ring on axis
// d. The first ring's front is +Z for an upright axis and up for a level
// one; each later ring carries the previous front along (parallel
// transport), so a bending tube never twists.
func tubeFrame(d, prevW v3, first bool) (u, w v3) {
	if first {
		w = v3{0, 0, 1}
		if math.Abs(d[1]) <= 0.5 {
			w = v3{0, 1, 0}
		}
	} else {
		w = prevW
	}
	w = w.sub(d.mul(w.dot(d)))
	if w.length() < 1e-6 { // the axis turned onto the old front: pick any
		w = v3{1, 0, 0}.sub(d.mul(d[0]))
	}
	w = w.unit()
	return d.cross(w).unit(), w
}

// sphere is an ellipsoid round c with radii r, its vertices at the given
// azimuths (0 = +Z, towards +X) and polar angles (0 = top, π = bottom;
// both ends are poles). k, if not nil, scales the radius per direction:
// how hair gets its volume without a shell over the scalp. k is given the
// azimuth in (-π, π], as headDir paints by, whatever range around uses
// (mirrored and even run to 2π): a haircut's |az| must mean the same on
// both sides, or the 社畜's right half of the face takes the side hair's
// volume and bulges over its own hair and glasses.
func (m *mesh) sphere(c, r v3, around, polar []float64, w weights, k func(az, pol float64) float64, p paint) {
	at := func(az, pol float64) v3 {
		s := 1.0
		if k != nil {
			s = k(math.Remainder(az, 2*math.Pi), pol)
		}
		d := v3{math.Sin(pol) * math.Sin(az), math.Cos(pol), math.Sin(pol) * math.Cos(az)}
		return c.add(v3{d[0] * r[0] * s, d[1] * r[1] * s, d[2] * r[2] * s})
	}
	segs := len(around)
	rows := make([][]uint32, len(polar))
	for l, pol := range polar {
		if l == 0 || l == len(polar)-1 {
			rows[l] = []uint32{m.add(at(0, pol), w)}
			continue
		}
		for _, az := range around {
			rows[l] = append(rows[l], m.add(at(az, pol), w))
		}
	}
	tp := func(a, b, d uint32) slot { return p(m.v[a].p.add(m.v[b].p).add(m.v[d].p).mul(1.0 / 3)) }
	for l := 0; l+1 < len(rows); l++ {
		lo, hi := rows[l], rows[l+1]
		for s := range segs {
			s2 := (s + 1) % segs
			switch {
			case len(lo) == 1:
				m.tri(lo[0], hi[s], hi[s2], c, tp(lo[0], hi[s], hi[s2]))
			case len(hi) == 1:
				m.tri(lo[s], lo[s2], hi[0], c, tp(lo[s], lo[s2], hi[0]))
			default:
				m.quad(lo[s], lo[s2], hi[s2], hi[s], c, p(m.quadCentre(lo[s], lo[s2], hi[s2], hi[s])))
			}
		}
	}
}

// polarRows is n+1 polar angles evenly from the top pole to the bottom.
func polarRows(n int) []float64 {
	p := make([]float64, n+1)
	for k := range p {
		p[k] = math.Pi * float64(k) / float64(n)
	}
	return p
}

// face names the six faces of a box.
type face uint8

const (
	facePX face = iota // +X
	faceNX
	facePY // top
	faceNY // bottom
	facePZ // front
	faceNZ // back
	nFaces
)

// faces is a set of box faces.
type faces uint8

func (f faces) has(x face) bool { return f&(1<<x) != 0 }

// without is every face but these.
func without(fs ...face) faces {
	all := faces(1<<nFaces - 1)
	for _, f := range fs {
		all &^= 1 << f
	}
	return all
}

// box is an axis-aligned box from lo to hi, moved by xf (nil: as is),
// flat-shaded, with only the faces in keep. col picks each face's slot.
func (m *mesh) box(lo, hi v3, xf func(v3) v3, w weights, keep faces, col func(face) slot) {
	if xf == nil {
		xf = func(p v3) v3 { return p }
	}
	x0, y0, z0, x1, y1, z1 := lo[0], lo[1], lo[2], hi[0], hi[1], hi[2]
	quads := [nFaces][4]v3{
		facePX: {{x1, y0, z1}, {x1, y0, z0}, {x1, y1, z0}, {x1, y1, z1}},
		faceNX: {{x0, y0, z0}, {x0, y0, z1}, {x0, y1, z1}, {x0, y1, z0}},
		facePY: {{x0, y1, z1}, {x1, y1, z1}, {x1, y1, z0}, {x0, y1, z0}},
		faceNY: {{x0, y0, z0}, {x1, y0, z0}, {x1, y0, z1}, {x0, y0, z1}},
		facePZ: {{x0, y0, z1}, {x1, y0, z1}, {x1, y1, z1}, {x0, y1, z1}},
		faceNZ: {{x1, y0, z0}, {x0, y0, z0}, {x0, y1, z0}, {x1, y1, z0}},
	}
	inside := xf(lo.add(hi).mul(0.5))
	for f := range nFaces {
		if !keep.has(f) {
			continue
		}
		var id [4]uint32
		for k, q := range quads[f] {
			id[k] = m.add(xf(q), w)
		}
		m.quad(id[0], id[1], id[2], id[3], inside, col(f))
	}
}

// allFaces paints a box one slot.
func allFaces(s slot) func(face) slot { return func(face) slot { return s } }

// xform is a rigid placement: rotate about X, then Y, then Z (radians),
// then move by t. It is how props and creature parts are set at an angle.
func xform(rx, ry, rz float64, t v3) func(v3) v3 {
	cx, sx := math.Cos(rx), math.Sin(rx)
	cy, sy := math.Cos(ry), math.Sin(ry)
	cz, sz := math.Cos(rz), math.Sin(rz)
	return func(p v3) v3 {
		p = v3{p[0], cx*p[1] - sx*p[2], sx*p[1] + cx*p[2]}
		p = v3{cy*p[0] + sy*p[2], p[1], -sy*p[0] + cy*p[2]}
		p = v3{cz*p[0] - sz*p[1], sz*p[0] + cz*p[1], p[2]}
		return p.add(t)
	}
}
