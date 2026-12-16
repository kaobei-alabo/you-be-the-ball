package scene3d

import (
	"fmt"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// How a building's state shows in the blockout (architecture 2.8: the four
// damage states are worldgen's meshes; locked and dark are a tint). A
// locked building is greyed and a little dim, the look of a site behind a
// fence, so the 「施工中」 plate over it is not the only sign; a dark one
// (大樓熄燈) is much dimmer.
var (
	tintWhole  = tetra3d.NewColor4(1, 1, 1, 1)
	tintLocked = tetra3d.NewColor4(0.72, 0.72, 0.78, 1)
	tintDark   = tetra3d.NewColor4(0.42, 0.42, 0.52, 1)
)

// setBuildings shows each building in the state the frame gives it and
// hides its other states; with no frame every building stands intact.
// noSolids (the picture test's units-alone pass) hides them all.
func (g *gpuWorld) setBuildings(f *view.Frame, mask, noSolids bool) {
	for i := range g.bldg {
		var b view.BldShow
		if f != nil {
			b = f.Bldg[i]
		}
		st := int(min(b.State, view.BldRuin))
		tint := tintWhole
		switch {
		case mask:
		case b.Dark:
			tint = tintDark
		case b.Locked:
			tint = tintLocked
		}
		for k, m := range g.bldg[i] {
			m.SetVisible(k == st && !noSolids, false)
			m.Color = tint
		}
	}
	for t := range g.fall {
		var fall float32
		if f != nil {
			fall = f.Bldg[world.HQ(world.Team(t))].Fall
		}
		g.sink(t, fall, noSolids)
	}
}

// The Ending of a 總公司's fall (architecture 6.7): its intact tower sinks
// into the ruin it leaves, worldgen's Collapse rewriting the vertices of
// a copy of the intact model every pass, while the ruin itself stands
// (its rubble comes up through the sinking floors). Collapse keeps every
// vertex below ClearHeight inside the building box, so the tower never
// leans over the plaza.

// addFall uploads the collapsing copy of team t's 總公司 (building i),
// hidden until an Ending by its fall.
func (g *gpuWorld) addFall(t, i int) {
	m := buildModel(buildingBatch(g.assets.World, i, 0), g.mats.solid)
	m.SetName(fmt.Sprintf("building%02d_fall", i))
	m.SetVisible(false, false)
	g.scene.Root.AddChildren(m)
	g.fall[t] = m
	g.names = append(g.names, m.Name())
}

// sink shows team t's collapsing tower at fall seconds (0: hidden), and
// hides it once it is wholly under the ground.
func (g *gpuWorld) sink(t int, fall float32, noSolids bool) {
	m := g.fall[t]
	if m == nil {
		return
	}
	c := &g.assets.World.Collapse[t]
	on := fall > 0 && fall < c.Dur && !noSolids
	m.SetVisible(on, false)
	if !on || fall == g.fallAt[t] {
		return
	}
	g.fallAt[t] = fall
	g.fallPos[t] = c.Sample(fall, g.fallPos[t])
	mesh := m.Mesh()
	if len(g.fallPos[t]) != len(mesh.VertexPositions) {
		// The copy is not the model Collapse samples: drawing part of it
		// moved and part not could put rubble over the plaza, so it is
		// not drawn at all (the ruin under it still is), and counted.
		m.SetVisible(false, false)
		g.fallBad++
		return
	}
	for k, v := range g.fallPos[t] {
		mesh.VertexPositions[k] = tetra3d.Vector3{X: v.X, Y: v.Y, Z: v.Z}
	}
	mesh.UpdateBounds()
}

// fallState is the collapsing towers' copies and their last sample.
type fallState struct {
	fall    [2]*tetra3d.Model
	fallAt  [2]float32
	fallPos [2][]worldgen.V3
	fallBad int // passes whose sample did not match the copy's vertices (never, by TestCollapseSinks)
}
