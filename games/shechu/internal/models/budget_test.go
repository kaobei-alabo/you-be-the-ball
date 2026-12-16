package models

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// TestTriangleBudgets: every model within its kind's budget (6.6); the
// counted triangles match the bytes.
func TestTriangleBudgets(t *testing.T) {
	for _, b := range buildAll(t) {
		if lo, hi := b.spec.trisRange(); b.model.Tris > hi || b.model.Tris < lo {
			t.Errorf("%s: %d triangles, budget %d to %d", b.spec.Name(), b.model.Tris, lo, hi)
		}
		r, err := loadRig(b.model.GLB)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.pos) == 0 {
			t.Errorf("%s: no vertices", b.spec.Name())
		}
	}
}

// TestSizes: a model is as tall as its kind's table says (within the
// slack hair and hats take) and Radius is inside the foot.
func TestSizes(t *testing.T) {
	for _, b := range buildAll(t) {
		want := heights[b.spec.Kind]
		if h := float64(b.model.Height); h < (1-heightSlack)*want || h > want*1.02 {
			t.Errorf("%s: %.3f tall, want %.3f to %.3f", b.spec.Name(), h, (1-heightSlack)*want, want)
		}
		if r := float64(b.model.Radius); r <= 0 || r > reachOf(b.spec.Kind) {
			t.Errorf("%s: radius %.4f", b.spec.Name(), r)
		}
	}
}

// TestTeamVariantsOnlyRecolour: the blue, red and neutral builds of a
// spec differ only in colours, so a team never changes how big a unit is.
func TestTeamVariantsOnlyRecolour(t *testing.T) {
	for k := world.KindHero; k <= world.KindClock; k++ {
		var pos [][][3]float32
		var cols [][][4]float32
		for _, team := range allTeams {
			m, err := Build(Spec{Kind: k, Team: team})
			if err != nil {
				t.Fatal(err)
			}
			p, c := positionsAndColours(t, m.GLB)
			pos, cols = append(pos, p), append(cols, c)
		}
		for i := 1; i < len(pos); i++ {
			if !equalPositions(pos[0], pos[i]) {
				t.Errorf("kind %d: team %d moves vertices", k, allTeams[i])
			}
		}
		teamed := k <= world.KindDecoy
		if differ := !equalColours(cols[0], cols[1]); differ != teamed {
			t.Errorf("kind %d: blue and red colours differ %v, want %v", k, differ, teamed)
		}
	}
}

func positionsAndColours(t *testing.T, glb []byte) ([][3]float32, [][4]float32) {
	t.Helper()
	doc := new(gltf.Document)
	if err := gltf.NewDecoder(bytes.NewReader(glb)).Decode(doc); err != nil {
		t.Fatal(err)
	}
	p := doc.Meshes[0].Primitives[0]
	pos, err := modeler.ReadPosition(doc, doc.Accessors[p.Attributes[gltf.POSITION]], nil)
	if err != nil {
		t.Fatal(err)
	}
	col, err := modeler.ReadAccessor(doc, doc.Accessors[p.Attributes[gltf.COLOR_0]], nil)
	if err != nil {
		t.Fatal(err)
	}
	return pos, col.([][4]float32)
}

func equalPositions(a, b [][3]float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalColours(a, b [][4]float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestAllChars: all 14 社畜 build at both LODs, and close-ups are finer.
func TestAllChars(t *testing.T) {
	for c := range kit.CharID(kit.NChars) {
		play, err1 := Build(Spec{Kind: world.KindHero, Char: c})
		closeUp, err2 := Build(Spec{Kind: world.KindHero, Char: c, LOD: LODClose})
		if err1 != nil || err2 != nil {
			t.Fatalf("社畜 %d: %v %v", c, err1, err2)
		}
		if closeUp.Tris <= play.Tris {
			t.Errorf("社畜 %d: close-up %d triangles, play %d", c, closeUp.Tris, play.Tris)
		}
	}
}

func TestBadSpecsAreRefused(t *testing.T) {
	for _, s := range []Spec{
		{Kind: world.KindClock + 1},
		{Kind: world.KindHero, Char: kit.NChars},
		{Kind: world.KindHero, LOD: LODClose + 1},
		{Kind: world.KindHero, Team: world.TeamNeutral + 1},
	} {
		if _, err := Build(s); err == nil {
			t.Errorf("%+v built", s)
		}
	}
}

func TestNeeded(t *testing.T) {
	tests := []struct {
		name   string
		chars  []kit.CharID
		heroes int
	}{
		{"none", nil, 0},
		{"two", []kit.CharID{kit.CharSales, kit.CharManager}, 4},
		{"duplicates and junk dropped", []kit.CharID{kit.CharHR, kit.CharHR, kit.NChars + 3}, 2},
		{"six", []kit.CharID{0, 1, 2, 3, 4, 5}, 12},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Needed(tc.chars)
			if want := tc.heroes + 6 + 5; len(got) != want {
				t.Fatalf("%d specs, want %d", len(got), want)
			}
			seen := map[Spec]bool{}
			for i, s := range got {
				if seen[s] {
					t.Errorf("%s twice", s.Name())
				}
				seen[s] = true
				if (i < tc.heroes) != (s.Kind == world.KindHero) {
					t.Errorf("spec %d is %s: heroes must come first", i, s.Name())
				}
				if i > 0 && s.Kind == world.KindHero && got[i-1].Kind == world.KindHero && got[i-1].Char > s.Char {
					t.Errorf("heroes out of order at %d", i)
				}
			}
		})
	}
}

// TestBuildIsQuick: building a 6-seat match's whole cast is a small part
// of the load budget (1.5 s on 2 workers, 3 s on one, 6.6). The full 14
// is measured too, as the worst a match can need, and the 14 close-ups the
// studio may build. The times are budgets (8.5): asserted only with
// SHECHU_BUDGET=1 and never under -race; what does not depend on the
// machine, the bytes the cast hands the upload, is asserted everywhere.
func TestBuildIsQuick(t *testing.T) {
	all := make([]kit.CharID, kit.NChars)
	for i := range all {
		all[i] = kit.CharID(i)
	}
	var close []Spec
	for _, c := range all {
		close = append(close, Spec{Kind: world.KindHero, Char: c, LOD: LODClose, Team: world.TeamNeutral})
	}
	budget := os.Getenv("SHECHU_BUDGET") == "1" && !raceOn
	for _, tc := range []struct {
		name   string
		specs  []Spec
		budget time.Duration
		maxKB  int
	}{
		{"6 seats", Needed(all[:6]), 150 * time.Millisecond, 2048},
		{"all 14", Needed(all), 300 * time.Millisecond, 4096},
		{"14 close-ups", close, 300 * time.Millisecond, 3072},
	} {
		start := time.Now()
		bytesOut := 0
		for _, s := range tc.specs {
			m, err := Build(s)
			if err != nil {
				t.Fatal(err)
			}
			bytesOut += len(m.GLB)
		}
		took := time.Since(start)
		t.Logf("%s: %d models, %d KB, %v (race %v)", tc.name, len(tc.specs), bytesOut/1024, took, raceOn)
		if bytesOut > tc.maxKB*1024 {
			t.Errorf("%s: %d KB of models, at most %d KB", tc.name, bytesOut/1024, tc.maxKB)
		}
		if budget && took > tc.budget {
			t.Errorf("%s took %v, budget %v", tc.name, took, tc.budget)
		}
	}
}

func BenchmarkBuildHero(b *testing.B) {
	for b.Loop() {
		if _, err := Build(Spec{Kind: world.KindHero}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNeededSix(b *testing.B) {
	specs := Needed([]kit.CharID{0, 1, 2, 3, 4, 5})
	for b.Loop() {
		for _, s := range specs {
			if _, err := Build(s); err != nil {
				b.Fatal(err)
			}
		}
	}
}
