package scene3d

import (
	"testing"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The M3 drawing of the game state: the 總公司 collapse of an Ending by its
// fall, and the sign atlas on every static material but the ground.

// topOf is the highest vertex of m's mesh, units.
func topOf(m *tetra3d.Model) float32 {
	top := float32(-1e9)
	for _, v := range m.Mesh().VertexPositions {
		top = max(top, v.Y)
	}
	return top
}

// drawnInBox fails t unless model m, as Tetra3D will draw it, has the n
// vertices Collapse samples and every one of them below ClearHeight lies
// inside box b (where units cannot stand), at fall seconds.
func drawnInBox(t *testing.T, m *tetra3d.Model, b world.Box, n int, fall float32) {
	t.Helper()
	vs := m.Mesh().VertexPositions
	if len(vs) != n {
		t.Fatalf("at %.2f s: the drawn tower has %d vertices, Collapse samples %d", fall, len(vs), n)
	}
	tf := m.Transform()
	x0, y0 := float64(b.X0)/world.Sub, float64(b.Y0)/world.Sub
	x1, y1 := float64(b.X1)/world.Sub, float64(b.Y1)/world.Sub
	const eps = 0.5 // px
	for _, v := range vs {
		w := tf.MultVec(v)
		if w.Y >= world.ClearHeight {
			continue
		}
		x := (float64(w.X) + float64(world.WorldW)/2/world.PxPerUnit) * world.PxPerUnit
		y := (float64(w.Z) + float64(world.WorldH)/2/world.PxPerUnit) * world.PxPerUnit
		if x < x0-eps || x > x1+eps || y < y0-eps || y > y1+eps {
			t.Fatalf("at %.2f s: a vertex is drawn at (%.1f, %.1f) px, %.2f up, outside the box (%.0f,%.0f)-(%.0f,%.0f)",
				fall, x, y, w.Y, x0, y0, x1, y1)
		}
	}
}

// TestCollapseSinks: a frame whose fallen 總公司 has Fall > 0 shows its
// tower sinking into the ruin, lower as Fall grows, gone once the
// collapse is over; the winner's never moves, and the units-alone pass
// hides it.
func TestCollapseSinks(t *testing.T) {
	r := testRenderer(t)
	r.SetTopDown(false, 0, 0)
	defer r.render(&view.Frame{Own: -1})
	red, blue := int(world.TeamRed), int(world.TeamBlue)
	hq := world.HQ(world.TeamRed)
	if r.g.fall[red] == nil || r.g.fall[blue] == nil {
		t.Fatal("no collapsing copies were uploaded")
	}
	dur := r.g.assets.World.Collapse[red].Dur
	f := &view.Frame{Own: -1}
	f.Bldg[hq] = view.BldShow{State: view.BldRuin}
	r.render(f)
	if r.g.fall[red].IsVisible() {
		t.Error("the tower shows with Fall 0")
	}
	last := float32(1e9)
	for _, at := range []float32{0.001, dur * 0.3, dur * 0.6, dur * 0.9} {
		f.Bldg[hq].Fall = at
		r.render(f)
		if !r.g.fall[red].IsVisible() || r.g.fall[blue].IsVisible() {
			t.Fatalf("at %.2f s: red tower shown %v, blue %v", at, r.g.fall[red].IsVisible(), r.g.fall[blue].IsVisible())
		}
		if !r.g.bldg[hq][view.BldRuin].IsVisible() {
			t.Errorf("at %.2f s the ruin is not shown under the sinking tower", at)
		}
		drawnInBox(t, r.g.fall[red], world.Get().Buildings[hq].Box, len(r.g.assets.World.Collapse[red].Sample(at, nil)), at)
		top := topOf(r.g.fall[red])
		if top >= last {
			t.Errorf("at %.2f s the tower's top is %.2f units, not below %.2f", at, top, last)
		}
		last = top
	}
	f.Bldg[hq].Fall = dur + 0.1
	r.render(f)
	if r.g.fall[red].IsVisible() {
		t.Error("the tower still shows after the collapse")
	}
	f.Bldg[hq].Fall = dur / 2
	r.noSolids = true
	r.render(f)
	r.noSolids = false
	if r.g.fall[red].IsVisible() {
		t.Error("units alone: the sinking tower shows")
	}
}

// TestSignsAreTextured: the solid, overhead and decal materials show the
// sign atlas (nearest filtered: one texel a font pixel), and mask mode
// turns it off so the ID colours stay plain.
func TestSignsAreTextured(t *testing.T) {
	r := testRenderer(t)
	ms := []*tetra3d.Material{r.g.mats.solid, r.g.mats.top, r.g.mats.decal}
	for _, m := range ms {
		if m.Texture == nil || !m.UseTexture || m.TextureFilterMode != tetra3d.TextureFilterNearest {
			t.Errorf("material %s: texture %v, on %v, filter %v", m.Name(), m.Texture != nil, m.UseTexture, m.TextureFilterMode)
		}
	}
	r.SetMask(MaskIDs)
	r.render(&view.Frame{Own: -1})
	for _, m := range ms {
		if m.UseTexture {
			t.Errorf("mask mode: material %s still textured", m.Name())
		}
	}
	r.SetMask(MaskOff)
	r.render(&view.Frame{Own: -1})
	for _, m := range ms {
		if !m.UseTexture {
			t.Errorf("material %s not textured again after mask mode", m.Name())
		}
	}
}
