package scene3d

import (
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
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
}
