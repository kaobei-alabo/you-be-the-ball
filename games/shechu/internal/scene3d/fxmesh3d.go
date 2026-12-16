package scene3d

import (
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The effect meshes in Tetra3D: view's effect meshes as they are, and the
// plain shots' paper octahedra. Each is made once per renderer, on first
// use (a few hundred triangles in all, so no upload slice is needed).

// fxMesh is view's effect mesh id in Tetra3D: decals with the blended
// ground material, flying pieces with the culled air material.
func (p *shotPool) fxMesh(id view.MeshID) *tetra3d.Mesh {
	if m := p.fx[id]; m != nil {
		return m
	}
	src := &view.Meshes()[id]
	mat := p.airMat
	if src.Class == view.FxDecal {
		mat = p.groundMat
	}
	mesh := tetra3d.NewMesh("fx_" + src.Name)
	part := mesh.AddMeshPart(mat)
	verts := make([]tetra3d.VertexInfo, len(src.Pos))
	for i, v := range src.Pos {
		verts[i] = tetra3d.NewVertex(v.X, v.Y, v.Z, 0, 0)
		verts[i].Colors = []tetra3d.Color4{colour4(src.Col[i])}
	}
	idx := make([]int, len(src.Idx))
	for i, k := range src.Idx {
		idx[i] = int(k)
	}
	mesh.AddVertices(verts...)
	part.AddTriangles(idx...)
	mesh.VertexActiveColorChannel = 0
	mesh.UpdateBounds()
	p.fx[id] = mesh
	return mesh
}

// mesh is the plain shot of a kind and team: an octahedron (8 triangles),
// flat for paper, its lower half in the team colour, every face wound to
// face out (the air material culls back faces).
func (p *shotPool) mesh(kind int, t world.Team) *tetra3d.Mesh {
	key := [2]int{kind, int(t)}
	if m := p.shots[key]; m != nil {
		return m
	}
	lk := shotLooks[kind]
	top, bottom := colour4(lk.col), colour4(lk.col)
	if lk.teamy {
		bottom = colour4(TeamRing[min(int(t), 2)])
	}
	r, h := lk.size/2, lk.size*lk.flat/2
	ring := [4]tetra3d.Vector3{{X: r}, {Z: -r}, {X: -r}, {Z: r}}
	mesh := tetra3d.NewMesh("shot")
	part := mesh.AddMeshPart(p.airMat)
	var verts []tetra3d.VertexInfo
	var idx []int
	for i := range 4 {
		a, b := ring[i], ring[(i+1)%4]
		for _, half := range [2]struct {
			apex tetra3d.Vector3
			col  tetra3d.Color4
		}{{tetra3d.Vector3{Y: h}, top}, {tetra3d.Vector3{Y: -h}, bottom}} {
			tri := [3]tetra3d.Vector3{a, b, half.apex}
			n := b.Sub(a).Cross(half.apex.Sub(a))
			centre := a.Add(b).Add(half.apex)
			if n.Dot(centre) < 0 { // outward is away from the middle
				tri[1], tri[2] = tri[2], tri[1]
			}
			base := len(verts)
			for _, q := range tri {
				v := tetra3d.NewVertex(q.X, q.Y, q.Z, 0, 0)
				v.Colors = []tetra3d.Color4{half.col}
				verts = append(verts, v)
			}
			idx = append(idx, base, base+1, base+2)
		}
	}
	mesh.AddVertices(verts...)
	part.AddTriangles(idx...)
	mesh.VertexActiveColorChannel = 0
	mesh.UpdateBounds()
	p.shots[key] = mesh
	return mesh
}
