package models

import (
	"bytes"
	"math"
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

func TestGLBShape(t *testing.T) {
	for _, b := range buildAll(t) {
		loops := map[string]bool{ClipIdle: true, ClipWalk: true}
		for _, e := range checkGLB(b.model.GLB, b.model.Clips, loops) {
			t.Errorf("%s: %s", b.spec.Name(), e)
		}
	}
}

func TestClipsAreIdleAndWalk(t *testing.T) {
	for _, b := range buildAll(t) {
		if len(b.model.Clips) != 2 || b.model.Clips[0] != ClipIdle || b.model.Clips[1] != ClipWalk {
			t.Errorf("%s: clips %v", b.spec.Name(), b.model.Clips)
		}
	}
}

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
		limit := (float64(min(f.HW, f.HH))/world.Sub - footMargin) / world.PxPerUnit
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
			if low < -groundTol || high > groundTol {
				t.Errorf("%s %s: lowest vertex between %.4f and %.4f, want within %.3f of the ground", b.spec.Name(), name, low, high, groundTol)
			}
		}
	}
}

// TestPoseMatchesGenerator skins each key on the generator's side and
// through Pose on the bytes: the writer and the reader must agree.
func TestPoseMatchesGenerator(t *testing.T) {
	for _, s := range []Spec{{Kind: world.KindHero}, {Kind: world.KindHero, LOD: LODClose, Team: world.TeamRed}, {Kind: world.KindBoard, Team: world.TeamNeutral}} {
		m, err := Build(s)
		if err != nil {
			t.Fatal(err)
		}
		z := sizeOf(s.Kind)
		sk, me := figureSkeleton(z), figureMesh(z, detailOf(s), paletteOf(s.Kind, s.Team))
		for _, c := range figureClips() {
			kc, _ := groundClip(c, sk, me)
			for k, tt := range kc.times {
				got, err := Pose(m, c.name, float32(tt))
				if err != nil {
					t.Fatal(err)
				}
				mats := sk.skinMats(kc.poses[k])
				for i, v := range me.v {
					if d := skin(v, mats).sub(v3{float64(got[i][0]), float64(got[i][1]), float64(got[i][2])}).length(); d > 1e-4 {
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
	if _, err := Pose(m, ClipDie, 0); err == nil {
		t.Error("a clip the model lacks posed without an error")
	}
	if _, err := Pose(Model{GLB: []byte("not a glb")}, ClipIdle, 0); err == nil {
		t.Error("garbage bytes posed without an error")
	}
}

// TestDeterministic: the same spec gives the same bytes, also when many
// models are built at once on other goroutines (the load runs on up to 2).
func TestDeterministic(t *testing.T) {
	specs := Needed([]kit.CharID{kit.CharManager, kit.CharAuditor})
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
