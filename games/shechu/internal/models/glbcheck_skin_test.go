package models

import (
	"math"
	"slices"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// weights checks JOINTS_0 and WEIGHTS_0: types, at most MaxWeights
// joints a vertex, no joint twice, joints inside the skin, sums of 1.
func (c *glbCheck) weights(p *gltf.Primitive) {
	ja, wa := c.doc.Accessors[p.Attributes[gltf.JOINTS_0]], c.doc.Accessors[p.Attributes[gltf.WEIGHTS_0]]
	if ja.Type != gltf.AccessorVec4 || ja.Normalized || (ja.ComponentType != gltf.ComponentUbyte && ja.ComponentType != gltf.ComponentUshort) {
		c.errf("JOINTS_0 must be VEC4 of unsigned byte or short, not normalised")
	}
	if wa.Type != gltf.AccessorVec4 || wa.ComponentType != gltf.ComponentFloat {
		c.errf("WEIGHTS_0 must be VEC4 float")
	}
	js, err1 := modeler.ReadJoints(c.doc, ja, nil)
	ws, err2 := modeler.ReadWeights(c.doc, wa, nil)
	if err1 != nil || err2 != nil || len(c.doc.Skins) != 1 {
		c.errf("joints %v, weights %v, %d skins", err1, err2, len(c.doc.Skins))
		return
	}
	nj := len(c.doc.Skins[0].Joints)
	for v := range js {
		var sum float32
		var used []uint16
		for k := range 4 {
			w := ws[v][k]
			switch {
			case w < 0:
				c.errf("vertex %d: negative weight", v)
			case w > 0 && (int(js[v][k]) >= nj || slices.Contains(used, js[v][k])):
				c.errf("vertex %d: joint %d bad or used twice", v, js[v][k])
			case w > 0:
				used = append(used, js[v][k])
			}
			sum += w
		}
		if len(used) > MaxWeights {
			c.errf("vertex %d: %d joints, at most %d", v, len(used), MaxWeights)
		}
		// The glTF validator's bound for float weights.
		if math.Abs(float64(sum)-1) > 2e-7*float64(max(len(used), 1))+1e-7 {
			c.errf("vertex %d: weights sum to %.9f", v, sum)
			return
		}
	}
}

// skin checks the one skin: its joints, its skeleton root and that every
// inverse bind matrix undoes its joint's rest transform.
func (c *glbCheck) skin(parent []int) {
	d := c.doc
	if len(d.Skins) != 1 {
		return // reported by weights
	}
	s := d.Skins[0]
	if s.InverseBindMatrices == nil || s.Skeleton == nil {
		c.errf("skin needs inverse bind matrices and a skeleton root")
		return
	}
	for _, j := range s.Joints {
		if d.Nodes[j].Mesh != nil {
			c.errf("joint node %d has a mesh", j)
		}
		k := j
		for k >= 0 && k != *s.Skeleton {
			k = parent[k]
		}
		if k < 0 {
			c.errf("skeleton root %d is not above joint %d", *s.Skeleton, j)
		}
	}
	a := d.Accessors[*s.InverseBindMatrices]
	if a.Type != gltf.AccessorMat4 || a.ComponentType != gltf.ComponentFloat || a.Count != len(s.Joints) {
		c.errf("inverse bind matrices must be MAT4 float, one per joint")
		return
	}
	if d.BufferViews[*a.BufferView].Target != gltf.TargetNone {
		c.errf("inverse bind matrices' bufferView must have no target")
	}
	r := &rig{}
	if err := r.readNodes(d); err != nil {
		c.errf("%v", err)
		return
	}
	ibm, _ := modeler.ReadInverseBindMatrices(d, a, nil)
	g := r.globals(r.rest)
	for k, j := range s.Joints {
		var m m4
		for row := range 4 {
			for col := range 4 {
				m[row][col] = float64(ibm[k][row][col])
			}
		}
		prod := g[j].mul(m)
		for e := range 16 {
			if math.Abs(prod[e/4][e%4]-identity()[e/4][e%4]) > 1e-5 {
				c.errf("joint %q: global x inverse bind is not identity at rest", d.Nodes[j].Name)
				break
			}
		}
	}
}

// animations checks the clips: the names wanted, the loop flags Tetra3D
// reads, a rotation channel on every joint, times, unit quaternions and
// output counts.
func (c *glbCheck) animations(want []string, loops map[string]bool) {
	d := c.doc
	var names []string
	for _, a := range d.Animations {
		names = append(names, a.Name)
		ex, _ := a.Extras.(map[string]any)
		if oneShot := ex != nil && ex[extraLoopMode] != nil; oneShot == loops[a.Name] {
			c.errf("clip %q: loop flag wrong (one-shot %v)", a.Name, oneShot)
		}
		rotated := map[int]bool{}
		for _, ch := range a.Channels {
			if ch.Target.Node == nil || ch.Sampler >= len(a.Samplers) {
				c.errf("clip %q: bad channel", a.Name)
				continue
			}
			if ch.Target.Path == gltf.TRSRotation {
				rotated[*ch.Target.Node] = true
			}
			c.sampler(a.Name, a.Samplers[ch.Sampler], ch.Target.Path)
		}
		if len(d.Skins) == 1 {
			for _, j := range d.Skins[0].Joints {
				if !rotated[j] {
					c.errf("clip %q: joint %q has no rotation channel", a.Name, d.Nodes[j].Name)
				}
			}
		}
	}
	if !slices.Equal(names, want) {
		c.errf("clips %v, want %v", names, want)
	}
}

func (c *glbCheck) sampler(clip string, s *gltf.AnimationSampler, path gltf.TRSProperty) {
	in, err := modeler.ReadAccessor(c.doc, c.doc.Accessors[s.Input], nil)
	ts, ok := in.([]float32)
	if err != nil || !ok || len(ts) < 2 {
		c.errf("clip %q: input times %T %v", clip, in, err)
		return
	}
	a := c.doc.Accessors[s.Input]
	if len(a.Min) != 1 || len(a.Max) != 1 || a.Min[0] != float64(ts[0]) || a.Max[0] != float64(ts[len(ts)-1]) {
		c.errf("clip %q: input min/max missing or wrong", clip)
	}
	for k := 1; k < len(ts); k++ {
		if ts[k] <= ts[k-1] || ts[0] < 0 {
			c.errf("clip %q: times not strictly increasing", clip)
			break
		}
	}
	if s.Interpolation != gltf.InterpolationLinear {
		c.errf("clip %q: interpolation %v", clip, s.Interpolation)
	}
	out, err := modeler.ReadAccessor(c.doc, c.doc.Accessors[s.Output], nil)
	switch v := out.(type) {
	case [][4]float32:
		if path != gltf.TRSRotation || len(v) != len(ts) {
			c.errf("clip %q: %d rotation keys for %d times", clip, len(v), len(ts))
		}
		for _, q := range v {
			if l := math.Sqrt(float64(q[0]*q[0] + q[1]*q[1] + q[2]*q[2] + q[3]*q[3])); math.Abs(l-1) > 1e-5 {
				c.errf("clip %q: quaternion of length %.6f", clip, l)
				break
			}
		}
	case [][3]float32:
		if path != gltf.TRSTranslation || len(v) != len(ts) {
			c.errf("clip %q: %d translation keys for %d times", clip, len(v), len(ts))
		}
	default:
		c.errf("clip %q: output %T %v", clip, out, err)
	}
}
