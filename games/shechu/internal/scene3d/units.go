package scene3d

import (
	"bytes"
	"fmt"
	"image/color"
	"math"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// template is one loaded model: a node tree to clone per unit and its clips.
type template struct {
	name  string
	proto tetra3d.INode
	clips map[string]*tetra3d.Animation
	idle  *tetra3d.Animation
}

// loadTemplate loads a .glb from models as its own Library: Tetra3D
// animates by node name and every model uses the same joint names, so each
// model must keep its own nodes (architecture 2.9, the spike).
func loadTemplate(s models.Spec, m models.Model) (*template, error) {
	opts := tetra3d.DefaultGLTFLoadOptions()
	opts.LoadExternalTextures = false
	lib, err := tetra3d.LoadGLTFData(bytes.NewReader(m.GLB), opts)
	if err != nil {
		return nil, fmt.Errorf("scene3d: load %s: %w", s.Name(), err)
	}
	if len(lib.Scenes) == 0 {
		return nil, fmt.Errorf("scene3d: %s has no scene", s.Name())
	}
	var proto tetra3d.INode
	for _, n := range lib.Scenes[0].Root.Children(false) {
		if _, cam := n.(*tetra3d.Camera); cam {
			continue
		}
		if _, light := n.(tetra3d.ILight); light {
			continue
		}
		proto = n
		break
	}
	if proto == nil {
		return nil, fmt.Errorf("scene3d: %s has no model node", s.Name())
	}
	t := &template{name: s.Name(), proto: proto, clips: map[string]*tetra3d.Animation{}}
	for _, a := range lib.Animations {
		a.SetLoopMode(tetra3d.AnimationLoopModeLoop)
		t.clips[a.Name()] = a
	}
	t.idle = t.clips[models.ClipIdle]
	if t.idle == nil && len(lib.Animations) > 0 {
		t.idle = lib.Animations[0]
	}
	return t, nil
}

// clip is the animation for a clip name, idle for one the model lacks
// (M1's capsules have only idle and walk).
func (t *template) clip(name string) *tetra3d.Animation {
	if a := t.clips[name]; a != nil {
		return a
	}
	return t.idle
}

// inst is one unit drawn: its own node tree, animation player and markers.
type inst struct {
	spec   models.Spec
	tmpl   *template
	node   tetra3d.INode
	ap     *tetra3d.AnimationPlayer
	bodies []*tetra3d.Model // the skinned model(s), for the mask colour
	blob   *tetra3d.Model
	ring   *tetra3d.Model
	clip   *tetra3d.Animation
	seen   bool
}

// newInst clones t for one unit and puts a blob shadow and a team ring
// under it.
func newInst(s models.Spec, t *template, mk *markers) *inst {
	n := t.proto.Clone()
	in := &inst{spec: s, tmpl: t, node: n, ap: n.AnimationPlayer()}
	in.ap.SetRoot(n)
	n.ForEachChild(true, func(c tetra3d.INode, _ int) bool {
		if m, ok := c.(*tetra3d.Model); ok && m.Mesh() != nil {
			in.bodies = append(in.bodies, m)
		}
		return true
	})
	if m, ok := n.(*tetra3d.Model); ok && m.Mesh() != nil {
		in.bodies = append(in.bodies, m)
	}
	f := world.FootOf(s.Kind)
	in.blob = tetra3d.NewModel("blob", mk.blob(f))
	in.ring = tetra3d.NewModel("ring", mk.ring(f, s.Team))
	n.AddChildren(in.blob, in.ring)
	if in.clip = t.idle; in.clip != nil {
		in.ap.Play(in.clip)
	}
	return in
}

// place puts the instance where the frame's unit is and poses it.
func (in *inst) place(u *view.Unit, mask bool) {
	x, z := unitXZ(u.X, u.Y)
	in.node.SetLocalPosition(float32(x), 0, float32(z))
	in.node.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, yawOf(u.Yaw)))
	if a := in.tmpl.clip(u.Clip); a != nil {
		if a != in.clip {
			in.clip = a
			in.ap.Play(a)
		}
		if l := a.Length(); l > 0 {
			in.ap.SetPlayhead(float32(math.Mod(float64(u.ClipT*max(u.ClipSpeed, 0)), float64(l))))
		}
	}
	tint, ch := tetra3d.NewColor4(1, 1, 1, min(max(u.Alpha, 0), 1)), 0
	if mask { // one flat colour: no vertex colours, no light
		tint, ch = colour4(unitColour(u.ID)), -1
	}
	for _, b := range in.bodies {
		b.Color = tint
		b.Mesh().VertexActiveColorChannel = ch
	}
	in.blob.SetVisible(!mask, false)
	in.ring.SetVisible(!mask, false)
	in.node.SetVisible(true, false)
}

// yawOf turns the view's yaw (0 = east, counter-clockwise as seen from
// above with y south) into a rotation about Tetra3D's Y of a model that
// faces +Z: east is a quarter turn from +Z.
func yawOf(yaw float32) float32 { return math.Pi/2 + yaw }

// unitXZ is map point (x, y) px in 3D units (architecture 3.4: X = px/32 −
// 40, Z = py/32 − 22.5).
func unitXZ(x, y float64) (float64, float64) {
	return x/world.PxPerUnit - world.WorldW/2/world.PxPerUnit, y/world.PxPerUnit - float64(world.WorldH)/2/world.PxPerUnit
}

// specOf is the model a frame's unit is drawn with.
func specOf(u *view.Unit) models.Spec {
	s := models.Spec{Kind: u.Kind, Team: u.Team, LOD: models.LODPlay}
	if u.Kind == world.KindHero {
		s.Char = u.Char
		if s.Char >= kit.NChars {
			s.Char = 0
		}
	} else if u.Kind >= world.KindCopier {
		s.Team = world.TeamNeutral
	}
	return s
}

// markers makes and shares the blob and ring meshes, one per foot (and
// team, for rings).
type markers struct {
	mat   *tetra3d.Material
	blobs map[world.Foot]*tetra3d.Mesh
	rings map[[2]int]*tetra3d.Mesh
}

func newMarkers() *markers {
	m := tetra3d.NewMaterial("marker")
	m.Shadeless, m.Fogless, m.UseTexture, m.BackfaceCulling = true, true, false, false
	m.TransparencyMode = tetra3d.TransparencyModeTransparent
	m.TriangleSortMode = tetra3d.TriangleSortModeNone
	return &markers{mat: m, blobs: map[world.Foot]*tetra3d.Mesh{}, rings: map[[2]int]*tetra3d.Mesh{}}
}

// footScale is how much larger than a 24 px foot f's short side is.
func footScale(f world.Foot) float32 {
	return float32(2*min(f.HW, f.HH)) / world.Sub / world.PxPerUnit / footUnits
}

// blob is a dark disc with soft edges, BlobSegs triangles at the centre and
// a fading rim.
func (mk *markers) blob(f world.Foot) *tetra3d.Mesh {
	if m := mk.blobs[f]; m != nil {
		return m
	}
	r := 0.5 * footScale(f)
	mesh := tetra3d.NewMesh("blob")
	part := mesh.AddMeshPart(mk.mat)
	v := func(x, z, a float32) tetra3d.VertexInfo {
		vi := tetra3d.NewVertex(x, BlobY, z, 0, 0)
		vi.Colors = []tetra3d.Color4{tetra3d.NewColor4(0, 0, 0, a)}
		return vi
	}
	verts := []tetra3d.VertexInfo{v(0, 0, BlobAlpha)}
	for i := 0; i < BlobSegs; i++ {
		a := float64(i) / BlobSegs * 2 * math.Pi
		verts = append(verts, v(float32(math.Cos(a))*r, float32(math.Sin(a))*r, 0))
	}
	var idx []int
	for i := 0; i < BlobSegs; i++ {
		idx = append(idx, 0, 1+(i+1)%BlobSegs, 1+i)
	}
	mesh.AddVertices(verts...)
	part.AddTriangles(idx...)
	mesh.VertexActiveColorChannel = 0
	mesh.UpdateBounds()
	mk.blobs[f] = mesh
	return mesh
}

// ring is a flat team-coloured annulus, RingSegs×2 triangles.
func (mk *markers) ring(f world.Foot, t world.Team) *tetra3d.Mesh {
	key := [2]int{int(f.HW)<<16 | int(f.HH), int(t)}
	if m := mk.rings[key]; m != nil {
		return m
	}
	s := footScale(f)
	c := TeamRing[min(int(t), 2)]
	col := colour4(color.NRGBA{c.R, c.G, c.B, RingAlpha})
	mesh := tetra3d.NewMesh("ring")
	part := mesh.AddMeshPart(mk.mat)
	var verts []tetra3d.VertexInfo
	for i := 0; i < RingSegs; i++ {
		a := float64(i) / RingSegs * 2 * math.Pi
		cs, sn := float32(math.Cos(a)), float32(math.Sin(a))
		for _, r := range []float32{RingInner / 2 * s, RingOuter / 2 * s} {
			vi := tetra3d.NewVertex(cs*r, RingY, sn*r, 0, 0)
			vi.Colors = []tetra3d.Color4{col}
			verts = append(verts, vi)
		}
	}
	var idx []int
	for i := 0; i < RingSegs; i++ {
		j := (i + 1) % RingSegs
		idx = append(idx, 2*i, 2*j+1, 2*j, 2*i, 2*i+1, 2*j+1)
	}
	mesh.AddVertices(verts...)
	part.AddTriangles(idx...)
	mesh.VertexActiveColorChannel = 0
	mesh.UpdateBounds()
	mk.rings[key] = mesh
	return mesh
}
