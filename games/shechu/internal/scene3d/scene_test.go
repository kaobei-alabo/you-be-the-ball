package scene3d

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestEveryModelLoads: every model a match can need loads in Tetra3D with
// a skinned body and the M1 clips (architecture 8.4).
func TestEveryModelLoads(t *testing.T) {
	r := testRenderer(t)
	if len(r.g.tmpls) != len(r.assets.Specs) || len(r.assets.Specs) == 0 {
		t.Fatalf("%d templates for %d specs", len(r.g.tmpls), len(r.assets.Specs))
	}
	for _, s := range r.assets.Specs {
		tm := r.g.tmpls[s]
		if tm == nil {
			t.Errorf("%s: not loaded", s.Name())
			continue
		}
		for _, c := range []string{models.ClipIdle, models.ClipWalk} {
			if tm.clips[c] == nil || tm.clips[c].Length() <= 0 {
				t.Errorf("%s: no clip %q", s.Name(), c)
			}
		}
		skinned := false
		tm.proto.ForEachChild(true, func(n tetra3d.INode, _ int) bool {
			if m, ok := n.(*tetra3d.Model); ok && m.SkinRoot != nil {
				skinned = true
			}
			return true
		})
		if !skinned {
			t.Errorf("%s: no skinned model", s.Name())
		}
	}
}

// TestSceneOnlyFromMeshes: everything in the scene comes from worldgen's
// meshes and buildings or from a models.Spec, nothing made up here.
func TestSceneOnlyFromMeshes(t *testing.T) {
	r := testRenderer(t)
	specs := map[string]bool{}
	for _, s := range r.assets.Specs {
		specs[s.Name()] = true
	}
	r.SetTopDown(false, 0, 0)
	f := &view.Frame{Own: -1, Units: []view.Unit{{ID: 1, Kind: world.KindHero, Char: kit.CharSales, X: 296, Y: 1144, Clip: "walk", Alpha: 1}}}
	r.render(f)
	for _, n := range r.ModelNames() {
		if !strings.HasPrefix(n, "static_c") && !strings.HasPrefix(n, "building") && !specs[n] {
			t.Errorf("model %q is from no worldgen mesh and no models.Spec", n)
		}
	}
}

// TestUploadIsSliced: the upload is done a slice at a time: each job is
// small, so a Draw does about UploadBudget of it, and all of it is within
// the 300 ms of architecture 6.6. (The longest Upload call is logged; it
// also holds what the machine was doing besides.)
func TestUploadIsSliced(t *testing.T) {
	r := testRenderer(t)
	p := r.Perf()
	t.Logf("upload %v over %d calls (%d jobs); the longest call %v, the longest job %v",
		p.Upload, uploadN, len(r.g.jobs), uploadMax, r.g.slowest)
	if raceOn {
		return // the race detector is 5-10x slower
	}
	if r.g.slowest > 2*UploadBudget {
		t.Errorf("one upload job took %v: a Draw could not keep to its %v", r.g.slowest, UploadBudget)
	}
	if uploadN < 2 {
		t.Errorf("the upload took %d call(s): it is not sliced", uploadN)
	}
	if !testing.Short() && p.Upload > 300*time.Millisecond {
		t.Errorf("the upload took %v, over 300 ms", p.Upload)
	}
}

// TestYawFacesTheWay: a model faces +Z; the view's yaw 0 is east and π/2
// north, so after the rotation +Z points that way.
func TestYawFacesTheWay(t *testing.T) {
	for _, c := range []struct {
		yaw  float32
		x, z float32
	}{{0, 1, 0}, {math.Pi / 2, 0, -1}, {math.Pi, -1, 0}, {3 * math.Pi / 2, 0, 1}} {
		v := tetra3d.NewMatrix4Rotate(0, 1, 0, yawOf(c.yaw)).MultVec(tetra3d.NewVector3(0, 0, 1))
		if math.Abs(float64(v.X-c.x)) > 1e-5 || math.Abs(float64(v.Z-c.z)) > 1e-5 {
			t.Errorf("yaw %.2f faces (%.2f, %.2f), want (%v, %v)", c.yaw, v.X, v.Z, c.x, c.z)
		}
	}
}

// TestProjectMatchesThePicture: the follow camera's Project lands a unit's
// mid-body on its own pixels, at both picture sizes.
func TestProjectMatchesThePicture(t *testing.T) {
	r := testRenderer(t)
	r.SetMask(MaskIDs)
	defer r.SetMask(MaskOff)
	r.noSolids = true
	defer func() { r.noSolids = false }()
	for _, k := range []int{1, 2} {
		r.SetDetail(k)
		x, y := 296.0, 1144.0
		f := &view.Frame{Own: -1, Cam: view.CameraPose{FX: x, FY: y - 32, Pitch: view.CamPitchDeg, Dist: view.CamDist, FovY: view.CamFovYDeg},
			Units: []view.Unit{{ID: 9, Kind: world.KindHero, X: x, Y: y, Clip: "idle", Alpha: 1}}}
		r.render(f)
		w, h := r.cam.Size()
		px := make([]byte, 4*w*h)
		r.cam.ColorTexture().ReadPixels(px)
		sx, sy, ok := r.Project(x, y, 0.9)
		if !ok {
			t.Fatalf("k=%d: the unit is not in front of the camera", k)
		}
		o := 4 * (int(sy)*w + int(sx))
		if px[o] < 0xc0 || px[o+1] != 9 {
			t.Errorf("k=%d: (%v, %v) is %v, not unit 9", k, sx, sy, px[o:o+4])
		}
	}
	r.SetDetail(1)
}

// TestGoneUnitsAreDropped: a unit that leaves the Frame (a dead minion,
// whose id is never used again) is taken out of the scene, so the scene
// graph does not grow over a match.
func TestGoneUnitsAreDropped(t *testing.T) {
	r := testRenderer(t)
	r.SetTopDown(false, 0, 0)
	before := len(r.units.Children(false))
	unit := func(id uint16, x float64) view.Unit {
		return view.Unit{ID: id, Kind: world.KindHero, Char: kit.CharSales, X: x, Y: 1144, Clip: "idle", Alpha: 1}
	}
	for wave := range 50 {
		units := []view.Unit{unit(1, 296)}
		for i := range 6 {
			units = append(units, unit(uint16(64+6*wave+i), 320+float64(8*i)))
		}
		r.render(&view.Frame{Own: -1, Units: units})
	}
	r.render(&view.Frame{Own: -1, Units: []view.Unit{unit(1, 296)}})
	if n := len(r.insts); n != 1 {
		t.Errorf("%d unit instances kept after 300 units came and went, want 1", n)
	}
	if n := len(r.units.Children(false)) - before; n > 1 {
		t.Errorf("the scene holds %d more unit trees than it started with, want at most 1", n)
	}
	r.render(&view.Frame{Own: -1})
}
