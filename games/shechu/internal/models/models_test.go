package models

import (
	"bytes"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

var allTeams = []world.Team{world.TeamBlue, world.TeamRed, world.TeamNeutral}

// allSpecs is every model the package can build: each 社畜 at both LODs
// in all three colours, and every other kind in all three colours.
func allSpecs() []Spec {
	var out []Spec
	for c := range kit.CharID(kit.NChars) {
		for _, lod := range []LOD{LODPlay, LODClose} {
			for _, t := range allTeams {
				out = append(out, Spec{Kind: world.KindHero, Char: c, LOD: lod, Team: t})
			}
		}
	}
	for k := world.KindDispatch; k <= world.KindClock; k++ {
		for _, t := range allTeams {
			out = append(out, Spec{Kind: k, Team: t})
		}
	}
	return out
}

type built struct {
	spec  Spec
	model Model
}

var (
	builtOnce sync.Once
	builtAll  []built
	builtErr  error
)

// buildAll builds allSpecs once for every test that needs them.
func buildAll(t *testing.T) []built {
	t.Helper()
	builtOnce.Do(func() {
		for _, s := range allSpecs() {
			m, err := Build(s)
			if err != nil {
				builtErr = err
				return
			}
			builtAll = append(builtAll, built{s, m})
		}
	})
	if builtErr != nil {
		t.Fatal(builtErr)
	}
	return builtAll
}

// loopsOf is which of a model's clips loop: idle and walk.
func loopsOf(clips []string) map[string]bool {
	out := map[string]bool{}
	for _, c := range clips {
		out[c] = c == ClipIdle || c == ClipWalk
	}
	return out
}

func TestGLBShape(t *testing.T) {
	for _, b := range buildAll(t) {
		for _, e := range checkGLB(b.model.GLB, b.model.Clips, loopsOf(b.model.Clips)) {
			t.Errorf("%s: %s", b.spec.Name(), e)
		}
	}
}

// TestClips: every kind has its clips (2.9): 社畜 idle, walk, attack,
// cast an ability and go down; minions and creatures the same but cast;
// the decoy only idles and walks. Idle and walk are what the renderer
// falls back on.
func TestClips(t *testing.T) {
	want := func(k world.BodyKind) []string {
		switch k {
		case world.KindDecoy:
			return []string{ClipIdle, ClipWalk}
		case world.KindHero:
			return []string{ClipIdle, ClipWalk, ClipAttack, ClipCast, ClipDie}
		}
		return []string{ClipIdle, ClipWalk, ClipAttack, ClipDie}
	}
	for _, b := range buildAll(t) {
		if w := want(b.spec.Kind); !slices.Equal(b.model.Clips, w) {
			t.Errorf("%s: clips %v, want %v", b.spec.Name(), b.model.Clips, w)
		}
	}
}

// TestClipsKeepTheirMotion: a clip damped to fit the foot keeps most of
// its gesture; one damped hard would read as a twitch and wants its keys
// redrawn. The damping of every clip is logged for tuning.
func TestClipsKeepTheirMotion(t *testing.T) {
	for _, s := range allSpecs() {
		if s.Team != world.TeamBlue {
			continue
		}
		_, info, err := buildModel(s)
		if err != nil {
			t.Error(err)
			continue
		}
		if info.propKept < minPropKept {
			t.Errorf("%s: a prop was shrunk to %.2f of its size to fit the foot, below %.2f", s.Name(), info.propKept, minPropKept)
		}
		if info.propKept < 1 {
			t.Logf("%s: prop shrunk to %.2f", s.Name(), info.propKept)
		}
		for name, k := range info.damp {
			if k < 1 {
				t.Logf("%s %s: damped to %.2f", s.Name(), name, k)
			}
			if k < minDamp {
				t.Errorf("%s %s: damped to %.2f of its motion to fit the foot, below %.2f", s.Name(), name, k, minDamp)
			}
		}
	}
}

// minDamp is the least share of its motion a clip may keep, and
// minPropKept the least share of its size a prop may keep.
const (
	minDamp     = 0.6
	minPropKept = 0.6
)

// sampleTimes is t at 60 a second over a clip and one past its end, twice
// the rate architecture 3.7 asks for, so poses between keys are checked too.
func sampleTimes(length float64) []float64 {
	var ts []float64
	for t := 0.0; t <= length+1.0/60; t += 1.0 / 60 {
		ts = append(ts, t)
	}
	return ts
}

// TestPoseFitsFoot is architecture 3.7 layer 4: every clip, CPU-skinned
// from the .glb bytes, keeps every vertex within half the foot's short
// side less 0.5 px of the centre (a swing poking into a wall is itself a
// ghost), and Model.Radius is honest. TestFeetOnGround is in the same
// loop: the lowest vertex stands on the ground, and nothing is below it.
func TestPoseFitsFoot(t *testing.T) {
	for _, b := range buildAll(t) {
		r, err := loadRig(b.model.GLB)
		if err != nil {
			t.Fatal(err)
		}
		f := world.FootOf(b.spec.Kind)
		limit := (float64(min(f.HW, f.HH))/world.Sub - footMargin) / world.PxPerUnit // 3.7, independent of reachOf
		for _, name := range b.model.Clips {
			worst, low, high := 0.0, math.Inf(1), math.Inf(-1)
			for _, tt := range sampleTimes(r.clips[name].length) {
				vs, err := r.pose(name, tt)
				if err != nil {
					t.Fatal(err)
				}
				fl := math.Inf(1)
				for _, v := range vs {
					worst = max(worst, math.Hypot(float64(v[0]), float64(v[2])))
					fl = min(fl, float64(v[1]))
				}
				low, high = min(low, fl), max(high, fl)
			}
			if worst > limit {
				t.Errorf("%s %s: reaches %.4f units, foot allows %.4f", b.spec.Name(), name, worst, limit)
			}
			if worst > float64(b.model.Radius)+1e-4 {
				t.Errorf("%s %s: reaches %.4f, Model.Radius says %.4f", b.spec.Name(), name, worst, b.model.Radius)
			}
			if low < -groundTol || high > floatTol {
				t.Errorf("%s %s: lowest vertex between %.4f and %.4f, want %.3f to %.3f", b.spec.Name(), name, low, high, -groundTol, floatTol)
			}
		}
	}
}

// TestPoseMatchesGenerator skins each key on the generator's side and
// through Pose on the bytes: the writer and the reader must agree.
func TestPoseMatchesGenerator(t *testing.T) {
	for _, s := range []Spec{{Kind: world.KindHero}, {Kind: world.KindHero, Char: kit.CharEngineer, LOD: LODClose, Team: world.TeamRed},
		{Kind: world.KindTemp}, {Kind: world.KindBoard, Team: world.TeamNeutral}} {
		m, err := Build(s)
		if err != nil {
			t.Fatal(err)
		}
		r, err := rigFor(s)
		if err != nil {
			t.Fatal(err)
		}
		r.m.smoothNormals()
		keyed, _, _, _, err := r.fitAll(reachOf(s.Kind))
		if err != nil {
			t.Fatal(err)
		}
		vs, _, err := r.m.split()
		if err != nil {
			t.Fatal(err)
		}
		for _, kc := range keyed {
			c := kc
			for k, tt := range kc.times {
				got, err := Pose(m, c.name, float32(tt))
				if err != nil {
					t.Fatal(err)
				}
				mats := r.sk.skinMats(kc.poses[k])
				for i, v := range vs {
					if d := skin(v.vert, mats).sub(v3{float64(got[i][0]), float64(got[i][1]), float64(got[i][2])}).length(); d > 1e-4 {
						t.Fatalf("%s %s t=%.3f vertex %d: generator and Pose differ by %.6f", s.Name(), c.name, tt, i, d)
					}
				}
			}
		}
	}
}

func TestPoseErrors(t *testing.T) {
	m, err := Build(Spec{Kind: world.KindHero})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Pose(m, ClipWin, 0); err == nil {
		t.Error("a clip the model lacks posed without an error")
	}
	if _, err := Pose(Model{GLB: []byte("not a glb")}, ClipIdle, 0); err == nil {
		t.Error("garbage bytes posed without an error")
	}
}

// TestDeterministic: the same spec gives the same bytes, also when many
// models are built at once on other goroutines (the load runs on up to 2).
func TestDeterministic(t *testing.T) {
	specs := Needed([]kit.CharID{kit.CharManager, kit.CharGeneral, kit.CharDesigner, kit.CharSecretary, kit.CharAuditor})
	first := make([][]byte, len(specs))
	for i, s := range specs {
		m, err := Build(s)
		if err != nil {
			t.Fatal(err)
		}
		first[i] = m.GLB
	}
	var wg sync.WaitGroup
	for i, s := range specs {
		wg.Go(func() {
			m, err := Build(s)
			if err != nil {
				t.Error(err)
				return
			}
			if !bytes.Equal(m.GLB, first[i]) {
				t.Errorf("%s: different bytes on the second build", s.Name())
			}
		})
	}
	wg.Wait()
}
