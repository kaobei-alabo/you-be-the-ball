package scene3d

import (
	"fmt"
	"image/color"
	"slices"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// The static world is worldgen's meshes merged into batches, one Tetra3D
// model per (chunk, group, texture), so Tetra3D culls a region at a time and
// each batch is one draw (architecture 6.6); the ground is one per tile. Buildings are one model each,
// so a fallen one can later swap to its ruin without touching the rest.

// group is how a batch is drawn.
type group uint8

const (
	groupGround   group = iota // textured with a ground tile, opaque
	groupSolid                 // vertex colours, opaque (lots, kerbs, props, skirt, buildings)
	groupOverhead              // vertex colours, opaque, above ClearHeight
	groupDecal                 // vertex colours with alpha, blended over the ground
	nGroups
)

// groupOf is the group a worldgen mesh is drawn in.
func groupOf(m *worldgen.Mesh) group {
	switch m.Class {
	case worldgen.ClassGround:
		return groupGround
	case worldgen.ClassDecal:
		return groupDecal
	case worldgen.ClassOverhead:
		return groupOverhead
	}
	return groupSolid
}

// groundChunk is the chunk of every ground batch: the ground is batched
// per tile over the whole map (batchesOf).
const groundChunk = -1

// batchKey identifies one static batch.
type batchKey struct {
	chunk int
	g     group
	tex   int // the ground tile, or -1 for the atlas
}

// batch is the meshes of one key, waiting to be built.
type batch struct {
	key    batchKey
	name   string
	meshes []*worldgen.Mesh
}

// batchesOf groups the scene's meshes, in a fixed order (by key), so the
// upload runs the same way every time.
func batchesOf(s *worldgen.Scene) []batch {
	byKey := map[batchKey]*batch{}
	var keys []batchKey
	for i := range s.Meshes {
		m := &s.Meshes[i]
		k := batchKey{chunk: m.Chunk, g: groupOf(m), tex: -1}
		if k.g == groupGround {
			// One batch per ground tile, not per chunk: the ground is a
			// few flat quads at Y = 0 that never overlap, so merged they
			// draw the same, and each Tetra3D draw is three render passes
			// (bodies.go), which 20 chunk pieces in view made a third of
			// the frame's. Culling them saved nothing (2 triangles each).
			k.chunk, k.tex = groundChunk, int(m.Src.Index)
		}
		b := byKey[k]
		if b == nil {
			b = &batch{key: k, name: fmt.Sprintf("static_c%02d_g%d_t%d", k.chunk, k.g, k.tex)}
			byKey[k] = b
			keys = append(keys, k)
		}
		b.meshes = append(b.meshes, m)
	}
	slices.SortFunc(keys, func(a, b batchKey) int {
		if a.g != b.g {
			return int(a.g) - int(b.g)
		}
		if a.chunk != b.chunk {
			return a.chunk - b.chunk
		}
		return a.tex - b.tex
	})
	out := make([]batch, 0, len(keys))
	for _, k := range keys {
		out = append(out, *byKey[k])
	}
	return out
}

// The four damage states of a building (worldgen.BuildingMeshes), in
// view.BldShow.State order.
var bldStateNames = [4]string{"", "_hurt", "_low", "_ruin"}

// buildingBatch is building i's meshes in damage state st as one batch.
func buildingBatch(s *worldgen.Scene, i, st int) batch {
	b := batch{key: batchKey{chunk: -1, g: groupSolid, tex: -1}, name: fmt.Sprintf("building%02d%s", i, bldStateNames[st])}
	bm := &s.Buildings[i]
	ms := [4][]worldgen.Mesh{bm.Intact, bm.Hurt, bm.Low, bm.Ruin}[st]
	if len(ms) == 0 {
		ms = bm.Intact // a state the art does not have yet looks intact
	}
	for j := range ms {
		b.meshes = append(b.meshes, &ms[j])
	}
	return b
}

// colour4 is c as Tetra3D's colour, not premultiplied.
func colour4(c color.NRGBA) tetra3d.Color4 {
	return tetra3d.NewColor4(float32(c.R)/255, float32(c.G)/255, float32(c.B)/255, float32(c.A)/255)
}

// buildModel merges b's meshes into one Tetra3D model with the material.
// Vertex colour channel 0 is the look, channel 1 the picture test's ID
// colour of each mesh's Source (mask.go). worldgen's UVs have v down;
// Tetra3D's have v up, so v is flipped here.
func buildModel(b batch, mat *tetra3d.Material) *tetra3d.Model {
	n := 0
	for _, m := range b.meshes {
		n += len(m.Pos)
	}
	verts := make([]tetra3d.VertexInfo, 0, n)
	idx := make([]int, 0, n)
	for _, m := range b.meshes {
		base := len(verts)
		id := colour4(sourceColour(m.Src, m.Class))
		for i, p := range m.Pos {
			v := tetra3d.NewVertex(p.X, p.Y, p.Z, 0, 0)
			if i < len(m.UV) {
				v.U, v.V = m.UV[i][0], 1-m.UV[i][1]
			}
			look := tetra3d.NewColor4(1, 1, 1, 1)
			if i < len(m.Col) {
				look = colour4(m.Col[i])
			}
			v.Colors = []tetra3d.Color4{look, id}
			verts = append(verts, v)
		}
		for t := 0; t+2 < len(m.Idx); t += 3 {
			a, bb, c := base+int(m.Idx[t]), base+int(m.Idx[t+1]), base+int(m.Idx[t+2])
			if flipWinding {
				bb, c = c, bb
			}
			idx = append(idx, a, bb, c)
		}
	}
	mesh := tetra3d.NewMesh(b.name)
	part := mesh.AddMeshPart(mat)
	if len(verts) > 0 {
		mesh.AddVertices(verts...)
	}
	if len(idx) > 0 {
		part.AddTriangles(idx...)
	}
	mesh.VertexActiveColorChannel = 0
	mesh.UpdateBounds()
	return tetra3d.NewModel(b.name, mesh)
}

// flipWinding turns worldgen's counter-clockwise fronts into Tetra3D's
// fronts. worldgen's frame (X east, Y up, Z south) is right-handed and
// Tetra3D culls clockwise screen triangles, so the order is reversed.
const flipWinding = false

// materials are the static materials, one per group (ground: one per tile).
type materials struct {
	ground [4]*tetra3d.Material
	solid  *tetra3d.Material
	top    *tetra3d.Material
	decal  *tetra3d.Material
}

// newMaterials makes the materials; tiles are filled in as they upload.
func newMaterials() *materials {
	mk := func(name string) *tetra3d.Material {
		m := tetra3d.NewMaterial(name)
		m.Shadeless = true
		m.Fogless = true
		m.UseTexture = false
		m.TriangleSortMode = tetra3d.TriangleSortModeNone // depth-tested: no sort needed
		m.TransparencyMode = tetra3d.TransparencyModeOpaque
		return m
	}
	ms := &materials{solid: mk("solid"), top: mk("overhead"), decal: mk("decal")}
	ms.decal.TransparencyMode = tetra3d.TransparencyModeTransparent
	ms.decal.TriangleSortMode = tetra3d.TriangleSortModeBackToFront
	for i := range ms.ground {
		ms.ground[i] = mk(fmt.Sprintf("ground%d", i))
		ms.ground[i].UseTexture = true
		ms.ground[i].TextureFilterMode = tetra3d.TextureFilterBilinear
	}
	return ms
}

// of is the material of a batch key.
func (ms *materials) of(k batchKey) *tetra3d.Material {
	switch k.g {
	case groupGround:
		return ms.ground[max(0, min(k.tex, 3))]
	case groupOverhead:
		return ms.top
	case groupDecal:
		return ms.decal
	}
	return ms.solid
}
