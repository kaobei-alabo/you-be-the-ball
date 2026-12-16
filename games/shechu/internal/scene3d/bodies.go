package scene3d

import (
	"image"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"
)

// Why the bodies are drawn in layers (architecture, open question 13).
//
// Tetra3D v0.18.0 draws every model, and every dynamic batch, as one
// "flush" of three render passes: it clears a full-picture depth
// intermediate and draws the triangles into it (testing against the depth
// so far), copies that whole image into the depth texture, then draws the
// triangles into the colour picture wherever the intermediate was written.
// On Metal each change of target ends a render pass, and a pass costs the
// M3 Pro about 27 µs whatever its size (a scratch Ebitengine program
// drawing the same pattern: 85 µs a flush at 768x432 and 1536x864 alike,
// against 1 µs for the same triangles drawn into one target). So 60 bodies drawn one by one cost about 180 passes, and the
// teamfight showed frames every 22 ms although the CPU side took 4.7 ms.
//
// A batch is one flush, but it has two catches. Its index list is uint16
// while DynamicBatchAdd only stops at tetra3d.MaxTriangleCount, which
// Ebitengine v2.10 made about 1.4 billion: past 21,845 triangles the
// indices wrap and triangles are drawn from other bodies' corners. That
// is what the reverted M2 attempt (every body in one batch) did over the
// picture test's crowded tiles: unit pixels under solids and units away
// from their own point. And no body of a batch is depth-tested against
// another: each is tested only against what was drawn before the batch,
// the intermediate keeps whichever body drew a pixel last, and the colour
// pass paints them in Tetra3D's order by distance to the camera's
// position, not by depth, so where two overlap the farther can show
// (TestOneBatchFails).
//
// So a layer only ever holds bodies whose pictures cannot overlap: each
// body's screen rectangle (the projection of a box round every pose it can
// take, models.Model's Height and Radius) is tested against the rest of
// its layer, and a layer stays under maxLayerTris. Within a layer every pixel is drawn by at most one body, so a
// layer draws exactly what its bodies drawn one by one would, and bodies of
// different layers are depth-tested against each other as before. A
// crowded melee needs a few layers rather than one draw per body.

// bodyLayer is one batch of bodies whose screen rectangles do not overlap.
type bodyLayer struct {
	owner *tetra3d.Model
	part  *tetra3d.MeshPart
	rects []image.Rectangle
	tris  int
}

// bodyLayers draws the opaque unit bodies in as few layers as keep the
// picture what one draw per body gives (see above). Transparent bodies (a
// fading unit) and any body whose material draws differently stay single.
type bodyLayers struct {
	root   tetra3d.INode
	mat    *tetra3d.Material // the layers' material: a body's, so a flush draws it alike
	layers []*bodyLayer
	used   int
	mode   bodyMode
	order  []*inst
}

// bodyMode is how the bodies are drawn: in layers (the game), or as the
// tests' references, each on its own (as M2 shipped) or all in one batch
// (the reverted M2 attempt).
type bodyMode uint8

const (
	bodiesLayered bodyMode = iota
	bodiesSingle
	bodiesOneBatch
	bodiesOneBatchUncapped // … and past maxLayerTris, as M2 did
)

func newBodyLayers(root tetra3d.INode) *bodyLayers { return &bodyLayers{root: root} }

// layerOf is the first layer body rect r fits, opening one if none does.
func (bl *bodyLayers) layerOf(r image.Rectangle, tris int) *bodyLayer {
	for _, l := range bl.layers[:bl.used] {
		if l.tris+tris > maxLayerTris && bl.mode != bodiesOneBatchUncapped {
			continue
		}
		if bl.mode >= bodiesOneBatch || !overlapsAny(r, l.rects) {
			return l
		}
	}
	if bl.used == len(bl.layers) {
		mesh := tetra3d.NewMesh("bodies")
		part := mesh.AddMeshPart(bl.mat)
		o := tetra3d.NewModel("bodies", mesh)
		o.FrustumCulling = false
		bl.root.AddChildren(o)
		bl.layers = append(bl.layers, &bodyLayer{owner: o, part: part})
	}
	l := bl.layers[bl.used]
	l.owner.SetVisible(true, false)
	bl.used++
	return l
}

func overlapsAny(r image.Rectangle, rs []image.Rectangle) bool {
	for _, o := range rs {
		if r.Overlaps(o) {
			return true
		}
	}
	return false
}

// arrange puts this frame's bodies into layers: the bodies of ins, posed,
// on camera cam seen from e. It runs after every unit is placed and before
// the scene is drawn.
func (bl *bodyLayers) arrange(ins map[uint16]*inst, cam *tetra3d.Camera, e eye) {
	for _, l := range bl.layers {
		l.owner.DynamicBatchClear()
		l.owner.SetVisible(false, false)
		l.rects, l.tris = l.rects[:0], 0
	}
	bl.used = 0
	if bl.mode == bodiesSingle {
		return
	}
	// A fixed order (by unit id) so the same frame gives the same layers.
	bl.order = bl.order[:0]
	for _, in := range ins {
		bl.order = append(bl.order, in)
	}
	sort.Slice(bl.order, func(i, j int) bool { return bl.order[i].id < bl.order[j].id })
	for _, in := range bl.order {
		for _, b := range in.bodies {
			if !bl.batchable(b) {
				continue
			}
			r := bodyRect(cam, e, in)
			tris := len(b.Mesh().Triangles)
			l := bl.layerOf(r, tris)
			if err := l.owner.DynamicBatchAdd(l.part, b); err != nil {
				continue // drawn on its own
			}
			l.rects, l.tris = append(l.rects, r), l.tris+tris
		}
	}
}

// batchable is whether body b draws the same in a layer as alone: opaque,
// and with the layers' material in all that a flush takes from it (the
// first body seen sets it).
func (bl *bodyLayers) batchable(b *tetra3d.Model) bool {
	if b.Mesh() == nil || len(b.Mesh().MeshParts) != 1 || !b.IsVisible() || b.Shadeless {
		return false
	}
	m := b.Mesh().MeshParts[0].Material
	if m == nil {
		return false
	}
	if bl.mat == nil {
		bl.mat = m.Clone()
		bl.mat.SetShader(m.Shader()) // the same custom shader, if any
	}
	return sameFlush(m, bl.mat) && !(b.Color.A < 0.999 && m.TransparencyMode != tetra3d.TransparencyModeOpaque)
}

// sameFlush is whether materials a and b draw alike as a batch's material:
// what Tetra3D's flush reads from it (texture, filtering, blending, the
// depth mode, fog, a custom shader, and the light, tint, culling and sort
// a batch takes from its owner's material rather than each body's).
func sameFlush(a, b *tetra3d.Material) bool {
	tex := func(m *tetra3d.Material) *ebiten.Image {
		if m.UseTexture {
			return m.Texture
		}
		return nil
	}
	return tex(a) == tex(b) && a.TextureFilterMode == b.TextureFilterMode && a.Blend == b.Blend &&
		a.Blend == ebiten.BlendSourceOver && a.TransparencyMode == b.TransparencyMode &&
		a.TransparencyMode != tetra3d.TransparencyModeTransparent && a.TransparencyMode != tetra3d.TransparencyModeAlphaClip &&
		a.Fogless == b.Fogless && shader(a) == shader(b) && a.TextureMapMode == b.TextureMapMode &&
		a.Shadeless == b.Shadeless && a.Color == b.Color && a.BackfaceCulling == b.BackfaceCulling &&
		a.TriangleSortMode == b.TriangleSortMode && a.BillboardEnabled == b.BillboardEnabled &&
		a.CustomDepthFunction == nil && b.CustomDepthFunction == nil &&
		a.Visible && b.Visible
}

// shader is the custom fragment shader m draws with, nil for Tetra3D's own.
func shader(m *tetra3d.Material) *ebiten.Shader {
	if !m.FragmentShaderOn {
		return nil
	}
	return m.Shader()
}

// bodyRect is a conservative screen rectangle of in's body in any pose: the
// projection of the box round its foot point, Radius (the widest reach of
// any pose) out and Height up, each with a margin, grown by a few pixels.
// A corner at or behind the near plane makes it the whole picture.
func bodyRect(cam *tetra3d.Camera, e eye, in *inst) image.Rectangle {
	p := in.node.WorldPosition()
	rad := float64(in.tmpl.radius*max(in.tmpl.fit[0], in.tmpl.fit[1]))*(1+bodyBoundGrow) + bodyBoundPad
	top := float64(in.tmpl.height)*(1+bodyBoundGrow) + bodyBoundPad
	w, h := cam.Size()
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := range 8 {
		c := [3]float64{float64(p.X) - rad, -bodyBoundPad, float64(p.Z) - rad}
		if i&1 != 0 {
			c[0] += 2 * rad
		}
		if i&2 != 0 {
			c[1] = top
		}
		if i&4 != 0 {
			c[2] += 2 * rad
		}
		d := (c[0]-e.pos[0])*e.fwd[0] + (c[1]-e.pos[1])*e.fwd[1] + (c[2]-e.pos[2])*e.fwd[2]
		if d <= e.near {
			return image.Rect(-1<<20, -1<<20, 1<<20, 1<<20)
		}
		v := cam.WorldToScreenPixels(tetra3d.NewVector3(float32(c[0]), float32(c[1]), float32(c[2])))
		minX, maxX = min(minX, float64(v.X)), max(maxX, float64(v.X))
		minY, maxY = min(minY, float64(v.Y)), max(maxY, float64(v.Y))
	}
	r := image.Rect(int(math.Floor(minX))-bodyRectPx, int(math.Floor(minY))-bodyRectPx,
		int(math.Ceil(maxX))+bodyRectPx, int(math.Ceil(maxY))+bodyRectPx)
	if !r.Overlaps(image.Rect(0, 0, w, h)) {
		return image.Rectangle{} // off the picture: overlaps nothing
	}
	return r
}

// The layers' numbers.
const (
	// maxLayerTris keeps a layer within what one Tetra3D flush can index:
	// its index list is uint16, so past 65,535 vertices (21,845
	// triangles) the indices wrap and triangles are drawn from other
	// bodies' corners. DynamicBatchAdd does not stop there, because
	// tetra3d.MaxTriangleCount is ebiten.MaxVertexCount/3, which
	// Ebitengine v2.10 raised to about 1.4 billion.
	maxLayerTris = 20000
	// maxFlushTris is the most triangles any one Tetra3D draw (a model or
	// a batch) can hold before its uint16 indices wrap: 65,535 / 3.
	// TestEveryDrawFitsItsIndices holds every static model under it.
	maxFlushTris = 65535 / 3
	// bodyBoundGrow and bodyBoundPad widen a body's box beyond its model's
	// Height and Radius: the models check reach and height at the keys and
	// reach between them, and skinning between keys can bulge a little.
	bodyBoundGrow = 0.10
	bodyBoundPad  = 0.10 // units
	// bodyRectPx is added round each projected rectangle for rasterising.
	bodyRectPx = 2
)
