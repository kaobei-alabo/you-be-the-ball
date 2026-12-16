package worldgen

import (
	"encoding/hex"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

var update = flag.Bool("update", false, "rewrite testdata/worldgen.<GOARCH>.sha256")

func TestInViewBudget(t *testing.T) {
	_, s := testScene(t)
	worst, worstA, at := 0, 0, [2]float64{}
	for _, f := range camSweep() {
		st, al := TrianglesInView(s, gameCam(f[0], f[1]))
		if st > worst {
			worst, at = st, f
		}
		worstA = max(worstA, al)
	}
	t.Logf("static triangles in view: worst %d at focus (%.0f, %.0f) px; alpha worst %d; whole scene %d triangles in %d meshes; stats %+v",
		worst, at[0], at[1], worstA, s.Stats.Tris, s.Stats.Meshes, s.Stats)
	if worst > MaxViewTris {
		t.Errorf("worst view has %d static triangles, budget %d", worst, MaxViewTris)
	}
}

func TestFrustumCulls(t *testing.T) {
	f := newFrustum(gameCam(1280, 720))
	cases := []struct {
		name   string
		lo, hi V3
		want   bool
	}{
		{"box at the focus", V3{-1, 0, -1}, V3{1, 1, 1}, true},
		{"box 7 units north", V3{-1, 0, -8}, V3{1, 1, -6}, true},
		{"box 12 units north, on the ground", V3{-1, 0, -13}, V3{1, 0.1, -11}, false},
		{"box 20 units east", V3{19, 0, -1}, V3{21, 1, 1}, false},
		{"box behind the camera", V3{-1, 0, 20}, V3{1, 1, 22}, false},
	}
	for _, c := range cases {
		if got := f.touches(c.lo, c.hi); got != c.want {
			t.Errorf("%s: touches = %v, want %v", c.name, got, c.want)
		}
	}
	// The near edge of the view is 5.35 units south of the focus and the far
	// edge 8.0 north (architecture 6.3).
	g := groundCorners(gameCam(1280, 720))
	if n, s := 720-g[0][1], g[2][1]-720; n < 254 || n > 258 || s < 169 || s > 173 {
		t.Errorf("ground in view: %.1f px north, %.1f south; want 256 and 171", n, s)
	}
}

func TestFrustumNeverShowsVoid(t *testing.T) {
	_, s := testScene(t)
	under := func(x, y float64) bool {
		if x >= 0 && x <= world.WorldW && y >= 0 && y <= world.WorldH {
			return true
		}
		for _, m := range s.Meshes {
			if m.Class != ClassSkirt {
				continue
			}
			lo, hi := meshBounds(&m)
			x0, y0 := pxOf(lo)
			x1, y1 := pxOf(hi)
			if x >= x0 && x <= x1 && y >= y0 && y <= y1 {
				return true
			}
		}
		return false
	}
	for _, f := range camSweep() {
		for _, c := range groundCorners(gameCam(f[0], f[1])) {
			if !under(c[0], c[1]) {
				t.Fatalf("focus (%.0f, %.0f): the view's corner (%.0f, %.0f) px shows the void", f[0], f[1], c[0], c[1])
			}
		}
	}
}

// TestBatchCap: what scene3d merges into one batch (one chunk, one layer,
// one texture) stays under MaxBatchTris; every mesh fits uint16 indexes.
func TestBatchCap(t *testing.T) {
	_, s := testScene(t)
	type key struct{ chunk, layer, tex int }
	sum := map[key]int{}
	for _, m := range withState(s, 0) {
		tex := -1
		if m.Class == ClassGround {
			tex = int(m.Src.Index)
		}
		if m.Chunk < 0 || m.Chunk >= NChunks {
			t.Errorf("%s: chunk %d", m.Name, m.Chunk)
		}
		sum[key{m.Chunk, int(m.Layer), tex}] += m.tris()
		if len(m.Pos) > 65536 {
			t.Errorf("%s: %d vertices", m.Name, len(m.Pos))
		}
	}
	for k, n := range sum {
		if n > MaxBatchTris {
			t.Errorf("batch %+v has %d triangles", k, n)
		}
	}
}

func TestDeterministic(t *testing.T) {
	w, s := testScene(t)
	one, err := Build(w, Options{Font12: testFont(t), Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	if one.Hash() != s.Hash() {
		t.Fatal("Workers 1 and 2 build different scenes")
	}
	if s.Hash() != s.Hash() {
		t.Fatal("Hash is not stable")
	}
	golden := filepath.Join("testdata", "worldgen."+runtime.GOARCH+".sha256")
	got := hex.EncodeToString(func() []byte { h := s.Hash(); return h[:] }())
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Skipf("no golden hash for %s (run with -update to write one): %v", runtime.GOARCH, err)
	}
	if strings.TrimSpace(string(want)) != got {
		t.Errorf("scene hash %s, golden %s: if the change is meant, run go test -run TestDeterministic -update", got, strings.TrimSpace(string(want)))
	}
}

// TestBuildIsQuick: Build's work stays within its bound on every machine;
// its time (750 ms, half the load budget) is asserted only under
// SHECHU_BUDGET=1 without -race, as a loaded machine is slow, not wrong.
func TestBuildIsQuick(t *testing.T) {
	w := world.Get()
	ns := []int{1, 2}
	if testing.Short() {
		ns = ns[1:]
	}
	budget := os.Getenv("SHECHU_BUDGET") == "1" && !raceOn && !testing.Short()
	for _, n := range ns {
		start := time.Now()
		s, err := Build(w, Options{Font12: testFont(t), Workers: n})
		if err != nil {
			t.Fatal(err)
		}
		d := time.Since(start)
		t.Logf("Build with %d workers: %v (GOMAXPROCS %d), %d triangles in %d meshes", n, d, runtime.GOMAXPROCS(0), s.Stats.Tris, s.Stats.Meshes)
		if s.Stats.Tris > MaxBuildTris || s.Stats.Meshes > MaxBuildMeshes {
			t.Errorf("Build made %d triangles in %d meshes, over its work bound of %d in %d", s.Stats.Tris, s.Stats.Meshes, MaxBuildTris, MaxBuildMeshes)
		}
		if budget && d > 750*time.Millisecond {
			t.Errorf("Build with %d workers took %v; the whole load budget is 1.5 s", n, d)
		}
	}
}

// BenchmarkWorldgenBuild is the load row of section 6.6; run it with
// -cpu 1,2 for the one-core figure.
func BenchmarkWorldgenBuild(b *testing.B) {
	w := world.Get()
	font := testFont(b)
	workers := min(runtime.GOMAXPROCS(0), 2)
	for b.Loop() {
		if _, err := Build(w, Options{Font12: font, Workers: workers}); err != nil {
			b.Fatal(err)
		}
	}
}

// TestStaticDrawsInView: the static world's Tetra3D draws from every game
// camera over the map stay within MaxStaticDraws, so with the bodies'
// layers the teamfight stays inside scene3d's TestTeamfightDraws.
func TestStaticDrawsInView(t *testing.T) {
	_, s := testScene(t)
	worst, at := 0, [2]float64{}
	for _, f := range camSweep() {
		if n := staticDraws(s, gameCam(f[0], f[1])); n > worst {
			worst, at = n, f
		}
	}
	centre := staticDraws(s, CamSpot{FX: 1280, FY: 720, Pitch: 55, Dist: 18.55, FovY: 31.6, Aspect: 16.0 / 7})
	t.Logf("static draws: worst %d at focus (%.0f, %.0f); the teamfight's camera %d", worst, at[0], at[1], centre)
	if worst > MaxStaticDraws {
		t.Errorf("a view takes %d static draws, budget %d", worst, MaxStaticDraws)
	}
}
