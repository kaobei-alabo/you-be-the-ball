package models

import (
	"bytes"
	"fmt"
	"math"
	"sort"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// Pose is m's vertices skinned on the CPU at t seconds into clip, for the
// tests that every pose stays inside the foot and on the ground. It reads
// only the .glb bytes, not the generator's own data, so it checks what the
// renderer will actually load. A looping clip wraps t; a one-shot clip
// holds its ends.
func Pose(m Model, clip string, t float32) ([][3]float32, error) {
	r, err := loadRig(m.GLB)
	if err != nil {
		return nil, err
	}
	return r.pose(clip, float64(t))
}

// rig is a skinned .glb read back for posing.
type rig struct {
	pos       [][3]float32
	joints    [][4]uint16
	weights   [][4]float32
	ibm       []m4
	jointNode []int
	parent    []int // per node, -1 for a root
	rest      []nodeTRS
	clips     map[string]rigClip
}

type nodeTRS struct {
	t v3
	r [4]float64
}

type rigClip struct {
	length float64
	loop   bool
	chans  []rigChan
}

type rigChan struct {
	node  int
	rot   bool // else translation
	times []float32
	vals  [][4]float32 // translations use the first three
}

// loadRig decodes glb and reads the one skinned primitive, its skin and
// its animations.
func loadRig(glb []byte) (*rig, error) {
	doc := new(gltf.Document)
	if err := gltf.NewDecoder(bytes.NewReader(glb)).Decode(doc); err != nil {
		return nil, fmt.Errorf("models: decode glb: %w", err)
	}
	r := &rig{clips: map[string]rigClip{}}
	if err := r.readNodes(doc); err != nil {
		return nil, err
	}
	if err := r.readMesh(doc); err != nil {
		return nil, err
	}
	for _, a := range doc.Animations {
		c, err := readClip(doc, a)
		if err != nil {
			return nil, err
		}
		r.clips[a.Name] = c
	}
	return r, nil
}

func (r *rig) readNodes(doc *gltf.Document) error {
	r.parent = make([]int, len(doc.Nodes))
	r.rest = make([]nodeTRS, len(doc.Nodes))
	for i := range r.parent {
		r.parent[i] = -1
	}
	for i, n := range doc.Nodes {
		for _, c := range n.Children {
			if c < 0 || c >= len(doc.Nodes) {
				return fmt.Errorf("models: node %d has a bad child %d", i, c)
			}
			r.parent[c] = i
		}
		q := n.RotationOrDefault()
		r.rest[i] = nodeTRS{t: v3(n.TranslationOrDefault()), r: q}
	}
	return nil
}

func (r *rig) readMesh(doc *gltf.Document) error {
	if len(doc.Skins) != 1 || len(doc.Meshes) != 1 || len(doc.Meshes[0].Primitives) != 1 {
		return fmt.Errorf("models: want one skin and one mesh of one primitive")
	}
	p := doc.Meshes[0].Primitives[0]
	for _, a := range []string{gltf.POSITION, gltf.JOINTS_0, gltf.WEIGHTS_0} {
		if _, ok := p.Attributes[a]; !ok {
			return fmt.Errorf("models: the primitive has no %s", a)
		}
	}
	if doc.Skins[0].InverseBindMatrices == nil {
		return fmt.Errorf("models: the skin has no inverse bind matrices")
	}
	var err error
	acc := func(a string) *gltf.Accessor { return doc.Accessors[p.Attributes[a]] }
	if r.pos, err = modeler.ReadPosition(doc, acc(gltf.POSITION), nil); err != nil {
		return err
	}
	if r.joints, err = modeler.ReadJoints(doc, acc(gltf.JOINTS_0), nil); err != nil {
		return err
	}
	if r.weights, err = modeler.ReadWeights(doc, acc(gltf.WEIGHTS_0), nil); err != nil {
		return err
	}
	s := doc.Skins[0]
	ibm, err := modeler.ReadInverseBindMatrices(doc, doc.Accessors[*s.InverseBindMatrices], nil)
	if err != nil {
		return err
	}
	r.jointNode = s.Joints
	for _, b := range ibm {
		var m m4
		for i := range 4 {
			for j := range 4 {
				m[i][j] = float64(b[i][j])
			}
		}
		r.ibm = append(r.ibm, m)
	}
	return nil
}

func readClip(doc *gltf.Document, a *gltf.Animation) (rigClip, error) {
	c := rigClip{loop: true}
	if ex, ok := a.Extras.(map[string]any); ok && ex[extraLoopMode] != nil {
		c.loop = false
	}
	for _, ch := range a.Channels {
		s := a.Samplers[ch.Sampler]
		in, err := modeler.ReadAccessor(doc, doc.Accessors[s.Input], nil)
		if err != nil {
			return c, err
		}
		out, err := modeler.ReadAccessor(doc, doc.Accessors[s.Output], nil)
		if err != nil {
			return c, err
		}
		rc := rigChan{node: *ch.Target.Node, rot: ch.Target.Path == gltf.TRSRotation, times: in.([]float32)}
		switch v := out.(type) {
		case [][4]float32:
			rc.vals = v
		case [][3]float32:
			for _, x := range v {
				rc.vals = append(rc.vals, [4]float32{x[0], x[1], x[2], 0})
			}
		default:
			return c, fmt.Errorf("models: animation %q: output %T", a.Name, out)
		}
		c.length = max(c.length, float64(rc.times[len(rc.times)-1]))
		c.chans = append(c.chans, rc)
	}
	return c, nil
}

// pose skins every vertex at t seconds into the named clip.
func (r *rig) pose(name string, t float64) ([][3]float32, error) {
	c, ok := r.clips[name]
	if !ok {
		return nil, fmt.Errorf("models: no clip %q", name)
	}
	if c.loop && c.length > 0 {
		t = math.Mod(t, c.length)
		if t < 0 {
			t += c.length
		}
	}
	local := append([]nodeTRS(nil), r.rest...)
	for _, ch := range c.chans {
		v := ch.sample(t)
		if ch.rot {
			local[ch.node].r = v
		} else {
			local[ch.node].t = v3{v[0], v[1], v[2]}
		}
	}
	g := r.globals(local)
	mats := make([]m4, len(r.jointNode))
	for k, n := range r.jointNode {
		mats[k] = g[n].mul(r.ibm[k])
	}
	out := make([][3]float32, len(r.pos))
	for i, p := range r.pos {
		var q v3
		for k, w := range r.weights[i] {
			if w != 0 {
				q = q.add(mats[r.joints[i][k]].apply(v3{float64(p[0]), float64(p[1]), float64(p[2])}).mul(float64(w)))
			}
		}
		out[i] = q.f32()
	}
	return out, nil
}

// globals is every node's transform in model space.
func (r *rig) globals(local []nodeTRS) []m4 {
	g := make([]m4, len(local))
	done := make([]bool, len(local))
	var f func(i int) m4
	f = func(i int) m4 {
		if !done[i] {
			g[i] = trs(local[i].t, local[i].r)
			if p := r.parent[i]; p >= 0 {
				g[i] = f(p).mul(g[i])
			}
			done[i] = true
		}
		return g[i]
	}
	for i := range local {
		f(i)
	}
	return g
}

// sample is the channel's value at t, linear between keys (normalised
// lerp along the shorter arc for rotations, as Tetra3D does), holding the
// first and last key outside them.
func (ch rigChan) sample(t float64) [4]float64 {
	k := sort.Search(len(ch.times), func(i int) bool { return float64(ch.times[i]) >= t })
	at := func(i int) [4]float64 {
		v := ch.vals[i]
		return [4]float64{float64(v[0]), float64(v[1]), float64(v[2]), float64(v[3])}
	}
	if k == 0 {
		return at(0)
	}
	if k >= len(ch.times) {
		return at(len(ch.times) - 1)
	}
	t0, t1 := float64(ch.times[k-1]), float64(ch.times[k])
	u := (t - t0) / (t1 - t0)
	a, b := at(k-1), at(k)
	sign := 1.0
	if ch.rot && a[0]*b[0]+a[1]*b[1]+a[2]*b[2]+a[3]*b[3] < 0 {
		sign = -1
	}
	var out [4]float64
	var l float64
	for i := range out {
		out[i] = a[i]*(1-u) + sign*b[i]*u
		l += out[i] * out[i]
	}
	if ch.rot {
		l = math.Sqrt(l)
		for i := range out {
			out[i] /= l
		}
	}
	return out
}
