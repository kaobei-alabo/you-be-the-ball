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
	name   string
	proto  tetra3d.INode
	clips  map[string]*tetra3d.Animation
	idle   *tetra3d.Animation
	height float32 // units, the tallest of any pose (models.Model), for bodyRect
	radius float32 // units, the widest horizontal reach of any pose
	// fit stretches a standing creature across its box (creatures.go):
	// its root's scale along X and Z; {1, 1} for every other model.
	fit [2]float32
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
	t := &template{name: s.Name(), proto: proto, clips: map[string]*tetra3d.Animation{}, height: m.Height, radius: m.Radius, fit: [2]float32{1, 1}}
	for _, a := range lib.Animations {
		// The playhead is set from the view's clip time every frame, so
		// the loader's loop mode never advances anything; looping clips
		// wrap and one-shot ones hold their last pose (oneShot).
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

// oneShot is whether a clip plays once and holds its last pose (models
// marks attack, cast and die one-shot): a downed unit stays down instead
// of falling again every 0.9 s, and a hand raised to cast comes down once
// rather than waving.
func oneShot(name string) bool {
	return name == models.ClipAttack || name == models.ClipCast || name == models.ClipDie
}

// playhead is where clip a stands t seconds in: wrapped for a looping
// clip, held just before the end for a one-shot one.
func playhead(a *tetra3d.Animation, name string, t float32) float32 {
	l := a.Length()
	if l <= 0 {
		return 0
	}
	if oneShot(name) {
		return min(max(t, 0), l*0.999)
	}
	return float32(math.Mod(float64(max(t, 0)), float64(l)))
}

// ringStyle is how a unit's ring is drawn (architecture 6.7): yours gold
// and whole, an ally's whole in the team colour, an enemy's with six gaps.
type ringStyle uint8

const (
	ringAlly ringStyle = iota
	ringOwn
	ringEnemy
)

func ringOf(u *view.Unit) ringStyle {
	switch {
	case u.Kind >= world.KindCopier:
		return creatureRing(u)
	case u.Mine:
		return ringOwn
	case u.Ally:
		return ringAlly
	}
	return ringEnemy
}

// inst is one unit drawn: its own node tree, animation player and markers.
type inst struct {
	id     uint16 // the unit's, for a fixed layer order (bodyLayers)
	spec   models.Spec
	tmpl   *template
	node   tetra3d.INode
	ap     *tetra3d.AnimationPlayer
	bodies []*tetra3d.Model // the skinned model(s), for the mask colour
	blob   *tetra3d.Model
	ring   *tetra3d.Model
	plinth *tetra3d.Model // a standing creature's box (creatures.go), else nil
	style  ringStyle
	marks  *markers
	clip   *tetra3d.Animation
	seen   bool
}

// newInst clones t for one unit and puts a blob shadow and a team ring
// under it, each drawn through its batch (markBatch).
func newInst(id uint16, s models.Spec, t *template, mk *markers, mb *markBatch) *inst {
	n := t.proto.Clone()
	in := &inst{id: id, spec: s, tmpl: t, node: n, ap: n.AnimationPlayer(), marks: mk}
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
	in.ring = tetra3d.NewModel("ring", mk.ringFor(s.Kind, s.Team, t.fit, ringAlly))
	if s.Kind == world.KindHero {
		in.ring.SetLocalScale(HeroRing, 1, HeroRing) // a 社畜 stands out among the minions of its own size
	}
	n.AddChildren(in.blob, in.ring)
	if world.FixedKind(s.Kind) {
		n.SetLocalScale(t.fit[0], riseOf(s.Kind), t.fit[1])
		in.plinth = tetra3d.NewModel("plinth", mk.plinth(s.Kind, t.fit))
		n.AddChildren(in.plinth)
	}
	mb.add(in)
	if in.clip = t.idle; in.clip != nil {
		in.ap.Play(in.clip)
	}
	return in
}

// place puts the instance where the frame's unit is and poses it.
func (in *inst) place(u *view.Unit, pm placeMode) {
	mask := pm.mask
	x, z := unitXZ(u.X, u.Y)
	in.node.SetLocalPosition(float32(x), 0, float32(z))
	in.node.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, yawOf(u.Yaw)))
	if a := in.tmpl.clip(u.Clip); a != nil {
		if a != in.clip {
			in.clip = a
			in.ap.Play(a)
		}
		in.ap.SetPlayhead(playhead(a, a.Name(), u.ClipT*max(u.ClipSpeed, 0)))
	}
	if st := ringOf(u); st != in.style {
		in.style = st
		in.ring.SetMesh(in.marks.ringFor(in.spec.Kind, in.spec.Team, in.tmpl.fit, st))
	}
	tint, ch := tetra3d.NewColor4(1, 1, 1, min(max(u.Alpha, 0), 1)), 0
	solid := in.plinth != nil && mask && !pm.asUnits // a standing creature as the solid it is
	switch {
	case solid:
		tint, ch = colour4(creatureSolidColour(u.ID)), -1
	case mask: // one flat colour: no vertex colours, no light
		tint, ch = colour4(unitColour(u.ID)), -1
	}
	for _, b := range in.bodies {
		b.Color = tint
		b.Mesh().VertexActiveColorChannel = ch
	}
	if in.plinth != nil {
		in.plinth.Color = tetra3d.NewColor4(1, 1, 1, 1)
		if mask {
			in.plinth.Color = tint
		}
		in.plinth.Mesh().VertexActiveColorChannel = ch
		in.plinth.SetVisible(!u.Down, false) // a fallen one's box is gone
	}
	in.blob.SetVisible(!mask, false)
	in.ring.SetVisible(ringShown(u, mask), false)
	in.node.SetVisible(!(solid && pm.noSolids), false)
}

// ringShown is whether a unit's ring is drawn: not in mask mode, not once
// it is down, and not while its body is mostly faded (fading in or out):
// the rings are one batch with no per-ring alpha, so a ring left whole
// under a faded body reads as a ring with nobody in it.
func ringShown(u *view.Unit, mask bool) bool {
	return !mask && !u.Down && u.Alpha >= RingMinAlpha
}

// placeMode is how a pass draws its units: in mask colours or not, with
// or without the solids (the picture test's units-alone pass), and the
// standing creatures as units rather than solids (the picture test's
// check of the creatures themselves).
type placeMode struct{ mask, noSolids, asUnits bool }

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

// markBatch draws every unit's blob in one draw and every ring in another
// (Tetra3D's dynamic batching). Drawn one by one, each blended marker costs
// Tetra3D several full-picture passes (its depth and colour intermediates),
// which at 60 units and 1536x672 was most of the frame on the GPU. The
// bodies are not simply batched: one batch has no depth test between its
// bodies and, past 21,845 triangles, wraps its indices. They are drawn in
// layers of bodies that do not overlap on the screen instead (bodies.go).
type markBatch struct {
	blobs, rings, plinths *tetra3d.Model
	nPlinths              int // the plinth batch is hidden while empty: even an empty batch is a draw
}

func newMarkBatch(root tetra3d.INode, mk *markers) *markBatch {
	owner := func(name string, m *tetra3d.Mesh) *tetra3d.Model {
		o := tetra3d.NewModel(name, m)
		o.FrustumCulling = false
		root.AddChildren(o)
		return o
	}
	return &markBatch{blobs: owner("blobs", mk.blob(world.FootOf(world.KindHero))),
		rings:   owner("rings", mk.ring(world.FootOf(world.KindHero), world.TeamNeutral, ringAlly)),
		plinths: hidden(owner("plinths", mk.plinth(world.KindCopier, [2]float32{1, 1})))}
}

func hidden(m *tetra3d.Model) *tetra3d.Model { m.SetVisible(false, false); return m }

// add puts a unit's markers into the batches (a few triangles each: far
// below Tetra3D's cap for one draw).
func (mb *markBatch) add(in *inst) {
	_ = mb.blobs.DynamicBatchAdd(mb.blobs.Mesh().MeshParts[0], in.blob)
	_ = mb.rings.DynamicBatchAdd(mb.rings.Mesh().MeshParts[0], in.ring)
	if in.plinth != nil { // the plinths never overlap on the screen: one per camp, far apart
		_ = mb.plinths.DynamicBatchAdd(mb.plinths.Mesh().MeshParts[0], in.plinth)
		mb.nPlinths++
		mb.plinths.SetVisible(true, false)
	}
}

// remove takes a unit's markers out of the batches.
func (mb *markBatch) remove(in *inst) {
	mb.blobs.DynamicBatchRemove(in.blob)
	mb.rings.DynamicBatchRemove(in.ring)
	if in.plinth != nil {
		mb.plinths.DynamicBatchRemove(in.plinth)
		mb.nPlinths--
		mb.plinths.SetVisible(mb.nPlinths > 0, false)
	}
}

// markers makes and shares the blob and ring meshes, one per foot (and
// team, for rings).
type markers struct {
	mat     *tetra3d.Material
	solid   *tetra3d.Material // the plinths': opaque, shadeless, vertex colours
	blobs   map[world.Foot]*tetra3d.Mesh
	rings   map[[3]int]*tetra3d.Mesh
	plinths map[[3]int]*tetra3d.Mesh
}

func newMarkers() *markers {
	m := tetra3d.NewMaterial("marker")
	m.Shadeless, m.Fogless, m.UseTexture, m.BackfaceCulling = true, true, false, false
	m.TransparencyMode = tetra3d.TransparencyModeTransparent
	m.TriangleSortMode = tetra3d.TriangleSortModeNone
	s := tetra3d.NewMaterial("plinth")
	s.Shadeless, s.UseTexture, s.BackfaceCulling = true, false, true
	s.TransparencyMode = tetra3d.TransparencyModeOpaque
	return &markers{mat: m, solid: s, blobs: map[world.Foot]*tetra3d.Mesh{}, rings: map[[3]int]*tetra3d.Mesh{},
		plinths: map[[3]int]*tetra3d.Mesh{}}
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

// ringFor is the ring of a unit of kind k: a standing creature's
// rectangle round its box (stretched by fit), else a round one.
func (mk *markers) ringFor(k world.BodyKind, t world.Team, fit [2]float32, st ringStyle) *tetra3d.Mesh {
	if world.FixedKind(k) {
		if st < ringIdle {
			st = ringIdle
		}
		return mk.frame(k, fit, st)
	}
	return mk.ring(world.FootOf(k), t, st)
}

// ring is a flat annulus, RingSegs×2 triangles: in the team colour, gold
// for your own, and with RingGaps segments left out for an enemy, so friend
// and foe differ by shape as well as colour. A creature's is grey or
// green with every other segment left out.
func (mk *markers) ring(f world.Foot, t world.Team, st ringStyle) *tetra3d.Mesh {
	key := [3]int{int(f.HW)<<16 | int(f.HH), int(t), int(st)}
	if m := mk.rings[key]; m != nil {
		return m
	}
	s := footScale(f)
	c := TeamRing[min(int(t), 2)]
	switch {
	case st == ringOwn:
		c = OwnRing
	case st >= ringIdle:
		c = ringColour(st)
	}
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
		if (st == ringEnemy && i%(RingSegs/RingGaps) == 0) || (st >= ringIdle && i%2 == 0) {
			continue // a gap
		}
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
