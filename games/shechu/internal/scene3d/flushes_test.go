package scene3d

import (
	"image"
	"math"
	"testing"

	"github.com/solarlune/tetra3d"
)

// TestEveryDrawFitsItsIndices: no model Tetra3D draws in one flush holds
// more triangles than its uint16 indices can reach (maxFlushTris), the
// limit the reverted M2 batch passed without an error (bodies.go). Merging
// static batches (the ground per tile) must keep to it too.
func TestEveryDrawFitsItsIndices(t *testing.T) {
	r := testRenderer(t)
	if maxLayerTris > maxFlushTris {
		t.Errorf("a body layer may hold %d triangles, over the %d one draw can index", maxLayerTris, maxFlushTris)
	}
	check := func(m *tetra3d.Model) {
		if n := len(m.Mesh().Triangles); n > maxFlushTris {
			t.Errorf("%s: %d triangles in one draw, over %d", m.Name(), n, maxFlushTris)
		}
	}
	for _, ms := range r.g.byGroup {
		for _, m := range ms {
			check(m)
		}
	}
	for i := range r.g.bldg {
		for _, m := range r.g.bldg[i] {
			check(m)
		}
	}
	for _, tm := range r.g.tmpls {
		tm.proto.ForEachChild(true, func(n tetra3d.INode, _ int) bool {
			if m, ok := n.(*tetra3d.Model); ok && m.Mesh() != nil {
				check(m)
			}
			return true
		})
	}
}

// TestGroundIsOneDrawPerTile: the ground is one model per ground tile, and
// merging its chunk pieces cannot change the picture: every piece is flat
// at Y = 0 and no two pieces cover the same ground, so inside the one draw
// (where Tetra3D does not depth-test triangles against each other) no
// triangle is ever drawn over another.
func TestGroundIsOneDrawPerTile(t *testing.T) {
	r := testRenderer(t)
	ground := r.g.byGroup[groupGround]
	if len(ground) == 0 || len(ground) > len(r.g.mats.ground) {
		t.Fatalf("%d ground models, want one per tile (%d)", len(ground), len(r.g.mats.ground))
	}
	var pieces []image.Rectangle // each triangle pair's XZ box, in 1/64 units
	for _, m := range ground {
		mesh := m.Mesh()
		for _, p := range mesh.VertexPositions {
			if p.Y != 0 {
				t.Fatalf("%s: a vertex at Y = %v: the ground is not flat", m.Name(), p.Y)
			}
		}
		for _, tri := range mesh.Triangles {
			box := image.Rectangle{Min: image.Pt(math.MaxInt, math.MaxInt), Max: image.Pt(math.MinInt, math.MinInt)}
			for _, vi := range []int{tri.VertexIndexA, tri.VertexIndexB, tri.VertexIndexC} {
				p := mesh.VertexPositions[vi]
				x, z := int(math.Round(float64(p.X)*64)), int(math.Round(float64(p.Z)*64))
				box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, z)
				box.Max.X, box.Max.Y = max(box.Max.X, x), max(box.Max.Y, z)
			}
			pieces = append(pieces, box)
		}
	}
	// A quad's two triangles share one box; any other overlap is two
	// pieces covering the same ground.
	for i := range pieces {
		for j := i + 1; j < len(pieces); j++ {
			if pieces[i] != pieces[j] && pieces[i].Overlaps(pieces[j]) {
				t.Fatalf("ground pieces %v and %v overlap", pieces[i], pieces[j])
			}
		}
	}
}

// TestTeamfightDraws: the teamfight's melee (crowd) at 1536x864 takes few
// Tetra3D draws, each three render passes and about 0.085 ms on the Mac
// whatever its size (bodies.go). At M2 it took 108 (one per body), with
// the layers 49, with the ground merged per tile 38. A count, not a time,
// so it holds on every machine.
func TestTeamfightDraws(t *testing.T) {
	r := testRenderer(t)
	r.SetDetail(2)
	defer func() { r.SetDetail(1); r.cam.DebugInfo.On = false }()
	r.cam.DebugInfo.On = true
	r.render(crowd())
	n := r.cam.DebugInfo.DrawnParts()
	t.Logf("the teamfight melee: %d draws (%d body layers)", n, r.bodies.used)
	if n > maxTeamfightDraws {
		t.Errorf("the teamfight melee takes %d Tetra3D draws, over %d", n, maxTeamfightDraws)
	}
}

// maxTeamfightDraws is TestTeamfightDraws's bound: 38 measured, a few
// layers' slack.
const maxTeamfightDraws = 42

// TestSameFlush: a body joins a layer only if its material draws exactly as
// the layer's does; any difference a batch would lose (it takes these from
// its owner's material, not each body's) keeps the body drawn on its own.
func TestSameFlush(t *testing.T) {
	base := func() *tetra3d.Material {
		m := tetra3d.NewMaterial("body")
		m.TransparencyMode = tetra3d.TransparencyModeOpaque
		return m
	}
	for _, c := range []struct {
		name string
		edit func(m *tetra3d.Material)
		same bool
	}{
		{"a clone", func(*tetra3d.Material) {}, true},
		{"shadeless", func(m *tetra3d.Material) { m.Shadeless = !m.Shadeless }, false},
		{"tinted", func(m *tetra3d.Material) { m.Color = tetra3d.NewColor4(1, 0, 0, 1) }, false},
		{"culling", func(m *tetra3d.Material) { m.BackfaceCulling = !m.BackfaceCulling }, false},
		{"sorted", func(m *tetra3d.Material) { m.TriangleSortMode = tetra3d.TriangleSortModeFrontToBack }, false},
		{"billboard", func(m *tetra3d.Material) { m.BillboardEnabled = true }, false},
		{"fog", func(m *tetra3d.Material) { m.Fogless = !m.Fogless }, false},
		{"filter", func(m *tetra3d.Material) { m.TextureFilterMode = tetra3d.TextureFilterBilinear }, false},
		{"transparent", func(m *tetra3d.Material) { m.TransparencyMode = tetra3d.TransparencyModeTransparent }, false},
		{"alpha clip", func(m *tetra3d.Material) { m.TransparencyMode = tetra3d.TransparencyModeAlphaClip }, false},
		{"hidden", func(m *tetra3d.Material) { m.Visible = false }, false},
		{"depth func", func(m *tetra3d.Material) {
			m.CustomDepthFunction = func(_ *tetra3d.Model, _ *tetra3d.Camera, _ *tetra3d.MeshPart, _ int, d float32) float32 { return d }
		}, false},
	} {
		a, b := base(), base()
		c.edit(b)
		if got := sameFlush(a, b); got != c.same {
			t.Errorf("%s: sameFlush %v, want %v", c.name, got, c.same)
		}
	}
}
