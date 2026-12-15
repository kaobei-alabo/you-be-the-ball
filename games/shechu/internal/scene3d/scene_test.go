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
// a skinned body and its M2 clips (architecture 8.4).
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
		clips := []string{models.ClipIdle, models.ClipWalk, models.ClipAttack, models.ClipDie}
		switch s.Kind {
		case world.KindDecoy:
			clips = clips[:2] // the decoy only stands and walks (M4)
		case world.KindHero:
			clips = append(clips, models.ClipCast) // a 社畜 raises its hand to cast (M4)
		}
		for _, c := range clips {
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

// TestUploadIsSliced: the upload is done a slice at a time, a Draw's
// slice bounded by work (UploadWork bytes, one ground tile) as well as by
// time: no job is over UploadWork, no Draw did more, and the upload took
// several Draws. Those hold on any machine. With SHECHU_BUDGET=1 it is
// also a budget: each job is small enough for a Draw to keep to about
// UploadBudget, and all of it is within the 300 ms of architecture 6.6
// (the longest Upload call is logged; it also holds what the machine was
// doing besides).
func TestUploadIsSliced(t *testing.T) {
	r := testRenderer(t)
	p := r.Perf()
	t.Logf("upload %v over %d calls (%d jobs); the longest call %v, the longest job %v (%s); the most work in a call %d bytes",
		p.Upload, uploadN, len(r.g.jobs), uploadMax, r.g.slowest, r.g.slowJob, r.g.most)
	for _, j := range r.g.jobs {
		if j.work > UploadWork {
			t.Errorf("job %s hands the GPU %d bytes, over the %d of one Draw", j.name, j.work, UploadWork)
		}
	}
	if r.g.most > UploadWork {
		t.Errorf("one Draw handed the GPU %d bytes, over its %d", r.g.most, UploadWork)
	}
	if uploadN < 2 || p.UploadDraw != uploadN {
		t.Errorf("the upload took %d call(s) (%d counted): it is not sliced", uploadN, p.UploadDraw)
	}
	if !budgets() || raceOn { // the race detector is 5-10x slower
		return
	}
	if r.g.slowest > 2*UploadBudget {
		t.Errorf("one upload job (%s) took %v: a Draw could not keep to its %v", r.g.slowJob, r.g.slowest, UploadBudget)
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

// TestOneShotClipsHold: attack, cast and die play once and hold their last
// pose (a downed unit stays down, a raised hand comes down once); idle and
// walk wrap.
func TestOneShotClipsHold(t *testing.T) {
	r := testRenderer(t)
	tm := r.g.tmpls[models.Spec{Kind: world.KindHero, Char: kit.CharSales, Team: world.TeamBlue}]
	if tm == nil {
		t.Fatal("no 業務 model")
	}
	for _, c := range []struct {
		clip string
		t    float32
		want func(at, l float32) bool
	}{
		{models.ClipDie, 30, func(at, l float32) bool { return at < l && at > 0.99*l }},
		{models.ClipAttack, 0.1, func(at, l float32) bool { return math.Abs(float64(at-0.1)) < 1e-6 }},
		{models.ClipAttack, 9, func(at, l float32) bool { return at < l && at > 0.99*l }},
		{models.ClipCast, 0.2, func(at, l float32) bool { return math.Abs(float64(at-0.2)) < 1e-6 }},
		{models.ClipCast, 5, func(at, l float32) bool { return at < l && at > 0.99*l }},
		{models.ClipIdle, 0, func(at, l float32) bool { return at == 0 }},
		{models.ClipWalk, 0, func(at, l float32) bool { return at == 0 }},
	} {
		a := tm.clips[c.clip]
		if a == nil {
			t.Fatalf("no clip %q", c.clip)
		}
		if at := playhead(a, c.clip, c.t); !c.want(at, a.Length()) {
			t.Errorf("%s at %.2f s: playhead %.3f of %.3f", c.clip, c.t, at, a.Length())
		}
	}
	walk := tm.clips[models.ClipWalk]
	if at := playhead(walk, models.ClipWalk, 2.5*walk.Length()); math.Abs(float64(at-0.5*walk.Length())) > 1e-4 {
		t.Errorf("walk does not wrap: %.3f of %.3f", at, walk.Length())
	}
}

// TestBuildingStatesShowOne: each building shows exactly the damage state
// its frame gives it (intact, hurt, low or the ruin), tinted when locked
// or dark; the units-alone pass hides them all.
func TestBuildingStatesShowOne(t *testing.T) {
	r := testRenderer(t)
	r.SetTopDown(false, 0, 0)
	f := &view.Frame{Own: -1}
	f.Bldg[0] = view.BldShow{State: view.BldHurt}
	f.Bldg[1] = view.BldShow{State: view.BldIntact, Locked: true}
	f.Bldg[2] = view.BldShow{State: view.BldLow, Dark: true}
	f.Bldg[3] = view.BldShow{State: view.BldRuin}
	r.render(f)
	for i := range r.g.bldg {
		shown := -1
		for st, m := range r.g.bldg[i] {
			if m.IsVisible() {
				if shown >= 0 {
					t.Errorf("building %d shows states %d and %d", i, shown, st)
				}
				shown = st
			}
		}
		if shown != int(f.Bldg[i].State) {
			t.Errorf("building %d shows state %d, want %d", i, shown, f.Bldg[i].State)
		}
	}
	if c := r.g.bldg[1][0].Color; c != tintLocked {
		t.Errorf("a locked building is tinted %v", c)
	}
	if c := r.g.bldg[2][2].Color; c != tintDark {
		t.Errorf("a dark building is tinted %v", c)
	}
	r.noSolids = true
	r.render(f)
	r.noSolids = false
	for i := range r.g.bldg {
		for st, m := range r.g.bldg[i] {
			if m.IsVisible() {
				t.Errorf("units alone: building %d state %d shows", i, st)
			}
		}
	}
	r.render(&view.Frame{Own: -1})
}

// TestUnitsAreBatched: every unit's blob and ring are drawn through the
// renderer's batches, and a unit that goes is taken out of them.
func TestUnitsAreBatched(t *testing.T) {
	r := testRenderer(t)
	r.SetTopDown(false, 0, 0)
	units := []view.Unit{{ID: 1, Kind: world.KindHero, Char: kit.CharSales, X: 296, Y: 1144, Clip: "attack", Alpha: 1, Mine: true},
		{ID: 64, Kind: world.KindDispatch, Team: world.TeamRed, X: 330, Y: 1144, Clip: "die", ClipT: 5, Alpha: 1, Down: true}}
	r.render(&view.Frame{Own: 0, Units: units})
	count := func(m *tetra3d.Model) int {
		n := 0
		for _, ms := range m.DynamicBatchModels {
			n += len(ms)
		}
		return n
	}
	if b, rg := count(r.marks.blobs), count(r.marks.rings); b != 2 || rg != 2 {
		t.Errorf("%d blobs and %d rings batched, want 2 each", b, rg)
	}
	if in := r.insts[64]; in == nil || in.ring.IsVisible() {
		t.Errorf("a downed minion keeps its ring")
	}
	if in := r.insts[1]; in == nil || in.style != ringOwn {
		t.Errorf("your own ring is not the gold one")
	}
	r.render(&view.Frame{Own: -1})
	if b := count(r.marks.blobs); b != 0 {
		t.Errorf("%d blobs left in the batch after the units went", b)
	}
}
