package scene3d

import (
	"image/color"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// lookAheads are the camera's north-south look-aheads tried (view's
// LookFaceY and LookCapY: 96 px either way, and none). Walking south into
// a building's north wall the camera looks 96 px ahead, so the 社畜 is
// drawn high in the picture, where the view ray is shallowest.
var lookAheads = []float64{-view.LookFaceY, 0, view.LookFaceY}

// minSeen is the share of a 社畜's pixels that must stay visible from the
// game camera wherever it may stand. Below about this, a capsule pressed
// against a building's north side reads as standing inside it.
const minSeen = 0.8

// TestBuildingsDoNotSwallowUnits: from the game camera (k = 2), a 社畜 on
// any free spot touching a building's north side, where the camera sees
// the building in front of it, keeps at least minSeen of its pixels clear
// of the building. The pixels are counted in the ID-colour picture with
// the solids drawn and without them. (Before the height rule held for buildings, 66% of a
// 社畜 north of the blue 總公司 was hidden.)
func TestBuildingsDoNotSwallowUnits(t *testing.T) {
	r := testRenderer(t)
	r.SetTopDown(false, 0, 0)
	r.SetMask(MaskIDs)
	r.SetDetail(2)
	defer func() { r.SetMask(MaskOff); r.SetDetail(1); r.noSolids = false }()
	w := world.Get()
	sp := phys.NewSpace(w)
	f := world.FootOf(world.KindHero)
	step, looks := int32(8), lookAheads
	if testing.Short() {
		step, looks = 24, []float64{-view.LookFaceY, view.LookFaceY} // the two extremes: a third fewer pictures on CI
	}
	worst, n := 1.0, 0
	for i, b := range w.Buildings {
		y := b.Box.Y0 - f.HH // the foot's south edge on the box's north edge
		for x := b.Box.X0 - f.HW + world.Sub*4; x <= b.Box.X1+f.HW-world.Sub*4; x += step * world.Sub {
			p := world.Pt{X: x, Y: y}
			if !sp.Free(world.LayerWalk, f, p) {
				continue
			}
			seen := 1.0
			for _, la := range looks {
				seen = min(seen, seenShare(r, p, la))
			}
			n++
			worst = min(worst, seen)
			if seen < minSeen {
				t.Errorf("building %d %s: a 社畜 at (%d, %d) px shows %.0f%% of itself, want ≥ %.0f%%",
					i, b.Name, p.X/world.Sub, p.Y/world.Sub, 100*seen, 100*minSeen)
			}
		}
	}
	t.Logf("%d spots on buildings' north sides; the worst shows %.0f%% of the 社畜", n, 100*worst)
	if n == 0 {
		t.Fatal("no free spot touches any building's north side")
	}
}

// seenShare is the share of a 社畜's pixels at p that no game building
// hides from the game camera following it. (Thin props such as a lamp
// right in front of it may hide it too: that is a lamp in front, not a
// body inside a building, so it is not counted.)
func seenShare(r *Renderer, p world.Pt, la float64) float64 {
	x, y := p.PxF()
	const id = 7
	fr := &view.Frame{Own: -1,
		Cam:   view.CameraPose{FX: x, FY: y + world.PxPerUnit + la, Pitch: view.CamPitchDeg, Dist: view.CamDist, FovY: view.CamFovYDeg},
		Units: []view.Unit{{ID: id, Kind: world.KindHero, Char: kit.CharSales, X: x, Y: y, Clip: "idle", Alpha: 1}}}
	grab := func(noSolids bool) []byte {
		r.noSolids = noSolids
		r.render(fr)
		w, h := r.cam.Size()
		px := make([]byte, 4*w*h)
		r.cam.ColorTexture().ReadPixels(px)
		return px
	}
	alone, full := grab(true), grab(false)
	unit, hidden := 0, 0
	for o := 0; o < len(alone); o += 4 {
		if alone[o] < 0xc0 || alone[o+1] != id || alone[o+2] != 0 {
			continue
		}
		unit++
		src, ok := IsSolidColour(color.NRGBA{full[o], full[o+1], full[o+2], full[o+3]})
		if ok && src.Kind == worldgen.SrcBuilding {
			hidden++
		}
	}
	if unit == 0 {
		return 1
	}
	return 1 - float64(hidden)/float64(unit)
}
