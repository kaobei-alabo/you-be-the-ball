package models

import "math"

// joint is one bone of a skeleton. Rest rotations are all identity, so a
// joint is only a parent and a rest position in model space; that keeps
// every inverse bind matrix a plain translation.
type joint struct {
	name   string
	parent int // -1 for the root; parents always come before children
	pos    v3  // rest position, model space
}

type skeleton []joint

// local is joint i's rest offset from its parent.
func (s skeleton) local(i int) v3 {
	if s[i].parent < 0 {
		return s[i].pos
	}
	return s[i].pos.sub(s[s[i].parent].pos)
}

// children is, per joint, its child joints in skeleton order.
func (s skeleton) children() [][]int {
	ch := make([][]int, len(s))
	for i, j := range s {
		if j.parent >= 0 {
			ch[j.parent] = append(ch[j.parent], i)
		}
	}
	return ch
}

// pose is a skeleton's state at one moment: a rotation per joint (Euler
// radians, about X, then Y, then Z, in the joint's own frame) and an
// offset of the root from its rest position.
type pose struct {
	rot  []v3
	root v3
}

// quat is the rotation e as a unit quaternion (x, y, z, w), the order glTF
// stores: q = qz * qy * qx.
func quat(e v3) [4]float64 {
	cx, sx := math.Cos(e[0]/2), math.Sin(e[0]/2)
	cy, sy := math.Cos(e[1]/2), math.Sin(e[1]/2)
	cz, sz := math.Cos(e[2]/2), math.Sin(e[2]/2)
	w1, x1, y1, z1 := cy*cx, cy*sx, sy*cx, -sy*sx // qy * qx
	return [4]float64{
		cz*x1 - sz*y1,
		cz*y1 + sz*x1,
		cz*z1 + sz*w1,
		cz*w1 - sz*z1,
	}
}

// m4 is a 4x4 matrix, row-major, acting on column vectors.
type m4 [4][4]float64

func identity() m4 { return m4{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}} }

func (a m4) mul(b m4) m4 {
	var r m4
	for i := range 4 {
		for j := range 4 {
			for k := range 4 {
				r[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return r
}

func (a m4) apply(p v3) v3 {
	return v3{
		a[0][0]*p[0] + a[0][1]*p[1] + a[0][2]*p[2] + a[0][3],
		a[1][0]*p[0] + a[1][1]*p[1] + a[1][2]*p[2] + a[1][3],
		a[2][0]*p[0] + a[2][1]*p[1] + a[2][2]*p[2] + a[2][3],
	}
}

// trs is translate(t) * rotate(q).
func trs(t v3, q [4]float64) m4 {
	x, y, z, w := q[0], q[1], q[2], q[3]
	return m4{
		{1 - 2*(y*y+z*z), 2 * (x*y - z*w), 2 * (x*z + y*w), t[0]},
		{2 * (x*y + z*w), 1 - 2*(x*x+z*z), 2 * (y*z - x*w), t[1]},
		{2 * (x*z - y*w), 2 * (y*z + x*w), 1 - 2*(x*x+y*y), t[2]},
		{0, 0, 0, 1},
	}
}

// skinMats is, per joint, its posed transform times its inverse bind
// matrix: what moves a rest vertex to its posed place.
func (s skeleton) skinMats(p pose) []m4 {
	q := make([][4]float64, len(s))
	for i := range s {
		q[i] = quat(p.rot[i])
	}
	return s.skinMatsQ(q, p.root)
}

// skinMatsQ is skinMats for rotations given as quaternions, as a renderer
// has them between two keys.
func (s skeleton) skinMatsQ(q [][4]float64, root v3) []m4 {
	world := make([]m4, len(s))
	out := make([]m4, len(s))
	for i, j := range s {
		t := s.local(i)
		if j.parent < 0 {
			t = t.add(root)
		}
		l := trs(t, q[i])
		if j.parent >= 0 {
			l = world[j.parent].mul(l)
		}
		world[i] = l
		out[i] = l.mul(trs(j.pos.mul(-1), [4]float64{0, 0, 0, 1}))
	}
	return out
}

// nlerp is the normalised lerp from a to b along the shorter arc, the
// way Tetra3D (and pose.go) blends two rotation keys.
func nlerp(a, b [4]float64, u float64) [4]float64 {
	sign := 1.0
	if a[0]*b[0]+a[1]*b[1]+a[2]*b[2]+a[3]*b[3] < 0 {
		sign = -1
	}
	var out [4]float64
	var l float64
	for i := range out {
		out[i] = a[i]*(1-u) + sign*b[i]*u
		l += out[i] * out[i]
	}
	l = math.Sqrt(l)
	for i := range out {
		out[i] /= l
	}
	return out
}

// between is the extent of clip kc's poses between its keys, as they are
// drawn (rotations blended by nlerp, the root's offset by lerp): fast
// motion can reach a little further there than at any key.
func (s skeleton) between(kc keyedClip, m *mesh) extent {
	e := extent{low: math.Inf(1), high: math.Inf(-1)}
	q := make([][4]float64, len(s))
	for k := 0; k+1 < len(kc.poses); k++ {
		a, b := kc.poses[k], kc.poses[k+1]
		for _, u := range betweenAt {
			for i := range s {
				q[i] = nlerp(quat(a.rot[i]), quat(b.rot[i]), u)
			}
			mats := s.skinMatsQ(q, lerp3(a.root, b.root, u))
			for _, v := range m.v {
				p := skin(v, mats)
				e.low, e.high = min(e.low, p[1]), max(e.high, p[1])
				e.reach = max(e.reach, math.Hypot(p[0], p[2]))
			}
		}
	}
	return e
}

// betweenAt is where between two keys the drawn poses are checked.
var betweenAt = []float64{0.5}

// skin is vertex v in pose mats (linear blend skinning).
func skin(v vert, mats []m4) v3 {
	var r v3
	for k, w := range v.w.w {
		if w != 0 {
			r = r.add(mats[v.w.j[k]].apply(v.p).mul(float64(w)))
		}
	}
	return r
}

// extent is how a pose spreads: the lowest and highest vertex and the
// widest horizontal reach from the vertical axis through the origin.
type extent struct{ low, high, reach float64 }

func (s skeleton) extentOf(m *mesh, p pose) extent {
	mats := s.skinMats(p)
	e := extent{low: math.Inf(1), high: math.Inf(-1)}
	for _, v := range m.v {
		q := skin(v, mats)
		e.low, e.high = min(e.low, q[1]), max(e.high, q[1])
		e.reach = max(e.reach, math.Hypot(q[0], q[2]))
	}
	return e
}
