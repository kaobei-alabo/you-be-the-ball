package models

import (
	"bytes"
	"fmt"
	"math"
	"slices"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// glbCheck is an independent structural check of a .glb against the parts
// of glTF 2.0 that generated skinned files usually get wrong, and against
// what Tetra3D v0.18.0's loader needs. Lifted from the spike's modelcheck;
// it reads only the bytes.
type glbCheck struct {
	doc  *gltf.Document
	errs []string
}

func (c *glbCheck) errf(f string, a ...any) { c.errs = append(c.errs, fmt.Sprintf(f, a...)) }

// checkGLB returns every problem found in glb; wantClips are the clip
// names it must hold, and loops says which of them loop.
func checkGLB(glb []byte, wantClips []string, loops map[string]bool) []string {
	c := &glbCheck{doc: new(gltf.Document)}
	if err := gltf.NewDecoder(bytes.NewReader(glb)).Decode(c.doc); err != nil {
		return []string{"decode: " + err.Error()}
	}
	if c.doc.Asset.Version != "2.0" {
		c.errf("asset.version %q", c.doc.Asset.Version)
	}
	c.buffers()
	c.accessors()
	parent := c.nodes()
	if len(c.errs) > 0 {
		return c.errs // the rest would index out of range
	}
	c.scene(parent)
	c.mesh()
	c.skin(parent)
	c.animations(wantClips, loops)
	return c.errs
}

func (c *glbCheck) buffers() {
	for i, b := range c.doc.Buffers {
		if len(b.Data) < b.ByteLength {
			c.errf("buffer %d: %d bytes < byteLength %d", i, len(b.Data), b.ByteLength)
		}
	}
	for i, bv := range c.doc.BufferViews {
		if bv.Buffer >= len(c.doc.Buffers) || bv.ByteOffset+bv.ByteLength > c.doc.Buffers[bv.Buffer].ByteLength {
			c.errf("bufferView %d: outside its buffer", i)
		}
		if bv.ByteStride != 0 && (bv.ByteStride < 4 || bv.ByteStride > 252 || bv.ByteStride%4 != 0) {
			c.errf("bufferView %d: byteStride %d", i, bv.ByteStride)
		}
	}
}

func (c *glbCheck) accessors() {
	for i, a := range c.doc.Accessors {
		if a.BufferView == nil || *a.BufferView >= len(c.doc.BufferViews) {
			c.errf("accessor %d: no bufferView", i)
			continue
		}
		bv := c.doc.BufferViews[*a.BufferView]
		elem := gltf.SizeOfElement(a.ComponentType, a.Type)
		stride := cmpOr(bv.ByteStride, elem)
		if a.Count < 1 {
			c.errf("accessor %d: count %d", i, a.Count)
		}
		if (bv.ByteOffset+a.ByteOffset)%4 != 0 {
			c.errf("accessor %d: not 4-byte aligned", i)
		}
		if a.ByteOffset+stride*(a.Count-1)+elem > bv.ByteLength {
			c.errf("accessor %d: runs past its bufferView", i)
		}
	}
}

func cmpOr(a, b int) int {
	if a != 0 {
		return a
	}
	return b
}

// nodes checks the hierarchy and the loader's order rule and returns each
// node's parent.
func (c *glbCheck) nodes() []int {
	parent := make([]int, len(c.doc.Nodes))
	for i := range parent {
		parent[i] = -1
	}
	names := map[string]bool{}
	for i, n := range c.doc.Nodes {
		if names[n.Name] {
			c.errf("two nodes are named %q (Tetra3D animates by name)", n.Name)
		}
		names[n.Name] = true
		for _, ch := range n.Children {
			switch {
			case ch < 0 || ch >= len(c.doc.Nodes):
				c.errf("node %d: bad child %d", i, ch)
				continue
			case parent[ch] >= 0:
				c.errf("node %d has two parents", ch)
			case ch > i:
				c.errf("node %d is a child of node %d but comes after it (Tetra3D v0.18.0 panics)", ch, i)
			}
			parent[ch] = i
		}
	}
	return parent
}

func (c *glbCheck) scene(parent []int) {
	d := c.doc
	if d.Scene == nil || *d.Scene >= len(d.Scenes) || len(d.Scenes[*d.Scene].Nodes) != 1 {
		c.errf("want a default scene with one root node")
		return
	}
	root := d.Scenes[*d.Scene].Nodes[0]
	if parent[root] >= 0 {
		c.errf("scene root %d has a parent", root)
	}
	for i := range d.Nodes {
		top := i
		for parent[top] >= 0 {
			top = parent[top]
		}
		if top != root {
			c.errf("node %d is not in the scene", i)
		}
	}
}

// mesh checks the one primitive: its attributes, colours, normals,
// indices and joint weights.
func (c *glbCheck) mesh() {
	d := c.doc
	if len(d.Meshes) != 1 || len(d.Meshes[0].Primitives) != 1 {
		c.errf("want one mesh of one primitive (one Tetra3D mesh part)")
		return
	}
	if ex, _ := d.Meshes[0].Extras.(map[string]any); ex == nil || !slices.Equal(anyStrings(ex[extraColourNames]), []string{"Col"}) {
		c.errf("mesh extras must name the colour channel %q for Tetra3D", "Col")
	}
	p := d.Meshes[0].Primitives[0]
	if p.Mode != gltf.PrimitiveTriangles || p.Material == nil || *p.Material >= len(d.Materials) {
		c.errf("primitive: mode %v, material %v", p.Mode, p.Material)
	}
	for _, a := range []string{gltf.POSITION, gltf.NORMAL, gltf.COLOR_0, gltf.JOINTS_0, gltf.WEIGHTS_0} {
		if _, ok := p.Attributes[a]; !ok {
			c.errf("primitive has no %s", a)
			return
		}
	}
	n := d.Accessors[p.Attributes[gltf.POSITION]].Count
	for name, a := range p.Attributes {
		if d.Accessors[a].Count != n {
			c.errf("%s count %d, POSITION count %d", name, d.Accessors[a].Count, n)
		}
	}
	c.positions(p)
	c.normalsAndColours(p)
	c.indices(p, n)
	c.weights(p)
}

func anyStrings(v any) []string {
	l, _ := v.([]any)
	var out []string
	for _, x := range l {
		s, _ := x.(string)
		out = append(out, s)
	}
	return out
}

func (c *glbCheck) positions(p *gltf.Primitive) {
	a := c.doc.Accessors[p.Attributes[gltf.POSITION]]
	pos, err := modeler.ReadPosition(c.doc, a, nil)
	if err != nil {
		c.errf("POSITION: %v", err)
		return
	}
	if len(a.Min) != 3 || len(a.Max) != 3 {
		c.errf("POSITION needs min and max")
		return
	}
	for k := range 3 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, v := range pos {
			lo, hi = min(lo, float64(v[k])), max(hi, float64(v[k]))
		}
		if lo != a.Min[k] || hi != a.Max[k] {
			c.errf("POSITION min/max[%d] %g/%g, data %g/%g", k, a.Min[k], a.Max[k], lo, hi)
		}
	}
}

func (c *glbCheck) normalsAndColours(p *gltf.Primitive) {
	nrm, err := modeler.ReadNormal(c.doc, c.doc.Accessors[p.Attributes[gltf.NORMAL]], nil)
	if err != nil {
		c.errf("NORMAL: %v", err)
	}
	for i, v := range nrm {
		if l := math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])); math.Abs(l-1) > 1e-3 {
			c.errf("NORMAL %d has length %.4f", i, l)
			break
		}
	}
	col, err := modeler.ReadAccessor(c.doc, c.doc.Accessors[p.Attributes[gltf.COLOR_0]], nil)
	if err != nil {
		c.errf("COLOR_0: %v", err)
		return
	}
	cs, ok := col.([][4]float32)
	if !ok {
		c.errf("COLOR_0 is %T, want float RGBA", col)
	}
	for i, v := range cs {
		if slices.ContainsFunc(v[:], func(x float32) bool { return x < 0 || x > 1 }) {
			c.errf("COLOR_0 %d outside [0, 1]: %v", i, v)
			break
		}
	}
}

func (c *glbCheck) indices(p *gltf.Primitive, n int) {
	if p.Indices == nil {
		c.errf("primitive has no indices")
		return
	}
	a := c.doc.Accessors[*p.Indices]
	if a.Type != gltf.AccessorScalar || a.ComponentType != gltf.ComponentUshort {
		c.errf("indices must be unsigned short scalars")
	}
	idx, err := modeler.ReadIndices(c.doc, a, nil)
	if err != nil || len(idx)%3 != 0 || len(idx) == 0 {
		c.errf("indices: %d of them, %v", len(idx), err)
		return
	}
	for t := 0; t < len(idx); t += 3 {
		a, b, d := idx[t], idx[t+1], idx[t+2]
		if max(a, b, d) >= uint32(n) {
			c.errf("triangle %d indexes past the %d vertices", t/3, n)
			return
		}
		if a == b || b == d || a == d {
			c.errf("triangle %d is degenerate", t/3)
			return
		}
	}
}
