package scene3d

import (
	"image/color"
	"math"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Shots in flight are pooled flying objects (architecture 3.5, 6.7): each
// is a small closed solid of at most ShotTris triangles that only ever
// flies well above the ground, so it never looks like something standing
// on walkable ground. A 社畜's or a 工讀生's shot is a sheet of paper in the
// team colour, a building's a larger bundle of paperwork in orange; all
// tumble as they fly.

// shotLook is how one kind of shot is drawn.
type shotLook struct {
	size  float32 // units across
	flat  float32 // its height as a share of its size: paper is flat
	spin  float32 // turns a second
	col   color.NRGBA
	teamy bool // the paper's back in the team colour
}

var shotLooks = [3]shotLook{
	view.ShotFromHero:   {size: 0.36, flat: 0.22, spin: 2.2, col: color.NRGBA{0xf4, 0xf2, 0xea, 0xff}, teamy: true},
	view.ShotFromBldg:   {size: 0.5, flat: 0.6, spin: 1.1, col: color.NRGBA{0xff, 0x9a, 0x3c, 0xff}},
	view.ShotFromMinion: {size: 0.26, flat: 0.2, spin: 3, col: color.NRGBA{0xe8, 0xe8, 0xe0, 0xff}, teamy: true},
}

// shotPool is the renderer's shot models, made as they are first needed
// and reused frame after frame.
type shotPool struct {
	root   tetra3d.INode
	mat    *tetra3d.Material
	meshes map[[2]int]*tetra3d.Mesh // by kind and team
	models []*tetra3d.Model
}

func newShotPool(root tetra3d.INode) *shotPool {
	m := tetra3d.NewMaterial("shot")
	m.Shadeless, m.Fogless, m.UseTexture = true, true, false
	m.BackfaceCulling = false // tiny and tumbling: both sides show
	m.TriangleSortMode = tetra3d.TriangleSortModeNone
	return &shotPool{root: root, mat: m, meshes: map[[2]int]*tetra3d.Mesh{}}
}

// place shows the frame's shots and hides the rest of the pool.
func (p *shotPool) place(shots []view.Shot, mask bool) {
	n := 0
	if !mask {
		for i := range shots {
			if n == len(p.models) {
				m := tetra3d.NewModel("shot", p.mesh(int(view.ShotFromBldg), world.TeamNeutral)) // the largest: its culling sphere holds any shot
				p.models = append(p.models, m)
				p.root.AddChildren(m)
			}
			p.put(p.models[n], &shots[i])
			n++
		}
	}
	for _, m := range p.models[n:] {
		m.SetVisible(false, false)
	}
}

// put poses model m as shot s.
func (p *shotPool) put(m *tetra3d.Model, s *view.Shot) {
	kind := int(min(s.Kind, view.ShotFromMinion))
	m.SetMesh(p.mesh(kind, s.Team))
	x, z := unitXZ(s.X, s.Y)
	m.SetLocalPosition(float32(x), float32(max(s.H, 0.5)), float32(z))
	turn := float32(2*math.Pi) * shotLooks[kind].spin * s.T
	head := float32(math.Atan2(s.TY-s.Y, s.TX-s.X))
	m.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, -head).Rotated(0, 0, 1, turn))
	m.SetVisible(true, false)
}

// mesh is the shot of a kind and team: an octahedron (8 triangles), flat
// for paper, its lower half in the team colour.
func (p *shotPool) mesh(kind int, t world.Team) *tetra3d.Mesh {
	key := [2]int{kind, int(t)}
	if m := p.meshes[key]; m != nil {
		return m
	}
	lk := shotLooks[kind]
	top, bottom := colour4(lk.col), colour4(lk.col)
	if lk.teamy {
		c := TeamRing[min(int(t), 2)]
		bottom = colour4(c)
	}
	r, h := lk.size/2, lk.size*lk.flat/2
	pts := [6][3]float32{{r, 0, 0}, {0, 0, -r}, {-r, 0, 0}, {0, 0, r}, {0, h, 0}, {0, -h, 0}}
	mesh := tetra3d.NewMesh("shot")
	part := mesh.AddMeshPart(p.mat)
	var verts []tetra3d.VertexInfo
	var idx []int
	for i := range 4 {
		a, b := pts[i], pts[(i+1)%4]
		for _, half := range [2]struct {
			apex [3]float32
			col  tetra3d.Color4
			up   bool
		}{{pts[4], top, true}, {pts[5], bottom, false}} {
			base := len(verts)
			tri := [3][3]float32{a, b, half.apex}
			if half.up {
				tri = [3][3]float32{b, a, half.apex}
			}
			for _, q := range tri {
				v := tetra3d.NewVertex(q[0], q[1], q[2], 0, 0)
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
	p.meshes[key] = mesh
	return mesh
}
