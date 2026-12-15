package models

import (
	"bytes"
	"fmt"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// Tetra3D v0.18.0 reads these glTF extras (what its Blender add-on
// writes). A colour channel loads only if it is named here, and an
// animation loops unless its loop mode says one-shot.
const (
	extraColourNames = "t3dVertexColorNames__"
	extraLoopMode    = "t3dLoopMode__"
	loopModeOneShot  = 2 // tetra3d.AnimationLoopModeOneshot
	armatureName     = "Armature"
)

// encodeGLB writes doc as binary glTF. The caller must already have put
// child nodes before their parents (Tetra3D v0.18.0's loader rule).
func encodeGLB(doc *gltf.Document) ([]byte, error) {
	var buf bytes.Buffer
	enc := gltf.NewEncoder(&buf)
	enc.AsBinary = true
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("models: encode glb: %w", err)
	}
	return buf.Bytes(), nil
}

// writeGLB is a skinned model as .glb bytes, in the layout Blender's
// exporter makes and Tetra3D loads: the joints, a mesh node skinned by one
// skin, and a root node "Armature" holding the root joint and the mesh
// node. Nodes come children first (post-order), because Tetra3D v0.18.0
// links a node's children while it is still creating nodes in file order
// and panics on a child with a higher index; glTF itself allows any order.
//
// cols is the palette for the triangles' slots and height the figure's
// height, for the baked shading (palette.go's shade).
func writeGLB(name string, m *mesh, cols []rgb, height float64, sk skeleton, clips []keyedClip) ([]byte, error) {

	doc := gltf.NewDocument()
	doc.Asset.Generator = "you-be-the-ball shechu models"
	doc.Materials = []*gltf.Material{{
		Name: name + "_mat",
		PBRMetallicRoughness: &gltf.PBRMetallicRoughness{
			BaseColorFactor: &[4]float64{1, 1, 1, 1},
			MetallicFactor:  gltf.Float(0),
			RoughnessFactor: gltf.Float(0.85),
		},
	}}
	prim, err := writePrimitive(doc, m, cols, height)
	if err != nil {
		return nil, err
	}
	doc.Meshes = []*gltf.Mesh{{
		Name:       name,
		Primitives: []*gltf.Primitive{prim},
		Extras:     map[string]any{extraColourNames: []any{"Col"}},
	}}
	nodeOf := writeJoints(doc, sk)
	meshNode := len(doc.Nodes)
	doc.Nodes = append(doc.Nodes, &gltf.Node{Name: name, Mesh: gltf.Index(0), Skin: gltf.Index(0)})
	root := len(doc.Nodes)
	doc.Nodes = append(doc.Nodes, &gltf.Node{Name: armatureName, Children: []int{nodeOf[0], meshNode}})
	writeSkin(doc, sk, nodeOf)
	for _, c := range clips {
		writeClip(doc, sk, nodeOf, c)
	}
	doc.Scenes[0].Name = name
	doc.Scenes[0].Nodes = []int{root}
	doc.Scene = gltf.Index(0)
	return encodeGLB(doc)
}

// writePrimitive writes the mesh's vertex attributes and indices: each
// vertex once per colour slot around it (mesh.split), coloured from cols
// and shaded.
func writePrimitive(doc *gltf.Document, m *mesh, cols []rgb, height float64) (*gltf.Primitive, error) {
	vs, idx, err := m.split()
	if err != nil {
		return nil, err
	}
	n := len(vs)
	pos, nrm := make([][3]float32, n), make([][3]float32, n)
	col := make([][4]float32, n)
	jnt, wts := make([][4]uint16, n), make([][4]float32, n)
	for k, v := range vs {
		pos[k], nrm[k] = v.p.f32(), v.n.f32()
		col[k] = cols[v.s].scale(shade(v.p, v.n, height)).linear()
		for s := range MaxWeights {
			if v.w.w[s] != 0 {
				jnt[k][s], wts[k][s] = uint16(v.w.j[s]), v.w.w[s]
			}
		}
	}
	return &gltf.Primitive{
		Attributes: gltf.PrimitiveAttributes{
			gltf.POSITION:  modeler.WritePosition(doc, pos),
			gltf.NORMAL:    modeler.WriteNormal(doc, nrm),
			gltf.COLOR_0:   modeler.WriteColor(doc, col),
			gltf.JOINTS_0:  modeler.WriteJoints(doc, jnt),
			gltf.WEIGHTS_0: modeler.WriteWeights(doc, wts),
		},
		Indices:  gltf.Index(modeler.WriteIndices(doc, idx)),
		Material: gltf.Index(0),
		Mode:     gltf.PrimitiveTriangles,
	}, nil
}

// writeJoints adds the joint nodes children first and returns the node
// index of each joint.
func writeJoints(doc *gltf.Document, sk skeleton) []int {
	children := sk.children()
	nodeOf := make([]int, len(sk))
	var visit func(i int)
	visit = func(i int) {
		for _, c := range children[i] {
			visit(c)
		}
		n := &gltf.Node{Name: sk[i].name, Translation: sk.local(i).f64()}
		for _, c := range children[i] {
			n.Children = append(n.Children, nodeOf[c])
		}
		nodeOf[i] = len(doc.Nodes)
		doc.Nodes = append(doc.Nodes, n)
	}
	visit(0)
	return nodeOf
}

// writeSkin adds the one skin. Rest rotations are identity, so each
// inverse bind matrix is the translation by minus the joint's rest
// position. qmuntal's [4][4]float32 is row-major and is stored
// column-major on write.
func writeSkin(doc *gltf.Document, sk skeleton, nodeOf []int) {
	ibm := make([][4][4]float32, len(sk))
	for i, j := range sk {
		p := j.pos.f32()
		ibm[i] = [4][4]float32{{1, 0, 0, -p[0]}, {0, 1, 0, -p[1]}, {0, 0, 1, -p[2]}, {0, 0, 0, 1}}
	}
	acc := modeler.WriteAccessor(doc, gltf.TargetNone, ibm)
	doc.Skins = []*gltf.Skin{{
		Name:                armatureName,
		InverseBindMatrices: gltf.Index(acc),
		Joints:              nodeOf,
		Skeleton:            gltf.Index(nodeOf[0]),
	}}
}

// writeClip adds one animation: a rotation channel per joint and a
// translation channel for the root, all on one shared time accessor.
func writeClip(doc *gltf.Document, sk skeleton, nodeOf []int, c keyedClip) {
	times := make([]float32, len(c.times))
	for k, t := range c.times {
		times[k] = float32(t)
	}
	in := modeler.WriteAccessor(doc, gltf.TargetNone, times)
	doc.Accessors[in].Min = []float64{float64(times[0])}
	doc.Accessors[in].Max = []float64{float64(times[len(times)-1])}
	a := &gltf.Animation{Name: c.name}
	if !c.loop {
		a.Extras = map[string]any{extraLoopMode: loopModeOneShot}
	}
	channel := func(node int, path gltf.TRSProperty, out int) {
		a.Samplers = append(a.Samplers, &gltf.AnimationSampler{Input: in, Output: out, Interpolation: gltf.InterpolationLinear})
		a.Channels = append(a.Channels, &gltf.AnimationChannel{
			Sampler: len(a.Samplers) - 1,
			Target:  gltf.AnimationChannelTarget{Node: gltf.Index(node), Path: path},
		})
	}
	for i, j := range sk {
		rot := make([][4]float32, len(c.poses))
		for k, p := range c.poses {
			q := quat(p.rot[i])
			rot[k] = [4]float32{float32(q[0]), float32(q[1]), float32(q[2]), float32(q[3])}
		}
		channel(nodeOf[i], gltf.TRSRotation, modeler.WriteAccessor(doc, gltf.TargetNone, rot))
		if j.parent < 0 {
			tr := make([][3]float32, len(c.poses))
			for k, p := range c.poses {
				tr[k] = sk.local(i).add(p.root).f32()
			}
			channel(nodeOf[i], gltf.TRSTranslation, modeler.WriteAccessor(doc, gltf.TargetNone, tr))
		}
	}
	doc.Animations = append(doc.Animations, a)
}
