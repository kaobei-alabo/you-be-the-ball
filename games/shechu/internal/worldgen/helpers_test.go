package worldgen

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

var (
	sceneOnce sync.Once
	theScene  *Scene
	sceneErr  error
)

// testScene is the real map's scene, built once for the whole test binary.
func testScene(t testing.TB) (*world.World, *Scene) {
	t.Helper()
	w := world.Get()
	sceneOnce.Do(func() { theScene, sceneErr = Build(w, Options{Font12: testFont(t), Workers: 2, Level: 1}) })
	if sceneErr != nil {
		t.Fatalf("Build: %v", sceneErr)
	}
	return w, theScene
}

// testFont is the app's 12 px font (shell/ui's FontFile), read from the
// repository: worldgen may not import shell/ui.
func testFont(t testing.TB) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "shell", "ui", "fonts", "fusion-pixel-12px-proportional-zh_hant.ttf"))
	if err != nil {
		t.Fatalf("the sign font: %v", err)
	}
	return b
}

// state names the four building states, for messages.
var stateNames = [4]string{"intact", "hurt", "low", "ruin"}

// withState is the scene's meshes plus every building in state k.
func withState(s *Scene, k int) []Mesh {
	out := append([]Mesh(nil), s.Meshes...)
	for i := range s.Buildings {
		out = append(out, s.Buildings[i].states()[k]...)
	}
	return out
}

// everyMesh is the scene's meshes and all four states of every building.
func everyMesh(s *Scene) []Mesh {
	out := append([]Mesh(nil), s.Meshes...)
	for i := range s.Buildings {
		for _, st := range s.Buildings[i].states() {
			out = append(out, st...)
		}
	}
	return out
}

// triPx is triangle t of m on the map, in px, and its lowest and highest Y.
func triPx(m *Mesh, t int) (tr [3]fv, lo, hi float32) {
	lo, hi = float32(math.Inf(1)), float32(math.Inf(-1))
	for k := range 3 {
		v := m.Pos[m.Idx[t+k]]
		x, y := pxOf(v)
		tr[k] = fv{x, y}
		lo, hi = min(lo, v.Y), max(hi, v.Y)
	}
	return
}

// openCellsMet lists the open cells of mask m that triangle tr's outline
// meets (an independent cell-by-cell check, not the raster's).
func openCellsMet(m *world.Mask, tr [3]fv) [][2]int {
	x0, y0, x1, y1 := bounds(tr[:])
	var out [][2]int
	for j := int(math.Floor(y0 / 4)); j <= int(math.Floor(y1/4)); j++ {
		for i := int(math.Floor(x0 / 4)); i <= int(math.Floor(x1/4)); i++ {
			if !m.Open(i, j) {
				continue
			}
			sq := [4]float64{float64(i * 4), float64(j * 4), float64(i*4 + 4), float64(j*4 + 4)}
			if triMeetsOpenBox(tr, sq) {
				out = append(out, [2]int{i, j})
			}
		}
	}
	return out
}

// pngDir is where test pictures go: SHECHU_PNG_DIR if set, else a
// temporary directory of the test.
func pngDir(t *testing.T) string {
	if d := os.Getenv("SHECHU_PNG_DIR"); d != "" {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		return d
	}
	return t.TempDir()
}

func pngPath(t *testing.T, name string) string { return filepath.Join(pngDir(t), name) }

// gameCam is the game camera's shape (view/config.go: CamPitchDeg,
// CamDist, CamFovYDeg, CamAspect), repeated because worldgen's tests cannot
// import view without a cycle.
func gameCam(fx, fy float64) CamSpot {
	return CamSpot{FX: fx, FY: fy, Pitch: 55, Dist: 18.55, FovY: 31.6, Aspect: 16.0 / 7}
}

// camSweep is every camera focus of the clamp box (view's CamMinX … CamMaxY:
// 384-2176, 256-1269) every 2 units, plus the far edges.
func camSweep() [][2]float64 {
	var xs, ys []float64
	for x := 384.0; x < 2176; x += 64 {
		xs = append(xs, x)
	}
	for y := 256.0; y < 1269; y += 64 {
		ys = append(ys, y)
	}
	xs, ys = append(xs, 2176), append(ys, 1269)
	var out [][2]float64
	for _, y := range ys {
		for _, x := range xs {
			out = append(out, [2]float64{x, y})
		}
	}
	return out
}

// openBottoms is, per mask column, the bottom edges (px) of its open
// cells, ascending: the height rule's test reads the nearest one north of a
// point by binary search (a different method from Build's).
func openBottoms(m *world.Mask) [][]float64 {
	out := make([][]float64, world.MaskW)
	for i := range world.MaskW {
		for j := range world.MaskH {
			if m.Open(i, j) {
				out[i] = append(out[i], float64((j+1)*4))
			}
		}
	}
	return out
}

// gapNorth is how far north of (x, y) open ground ends, over the columns x
// touches.
func gapNorth(ob [][]float64, m *world.Mask, x, y float64) float64 {
	best := math.Inf(1)
	cols := []int{int(math.Floor(x / 4))}
	if math.Mod(x, 4) == 0 {
		cols = append(cols, cols[0]-1)
	}
	for _, i := range cols {
		if i < 0 || i >= world.MaskW {
			continue
		}
		if m.Open(i, int(math.Floor(y/4))) && y-math.Floor(y/4)*4 > 0 {
			return 0
		}
		bs := ob[i]
		k := sort.SearchFloat64s(bs, y+1e-9) - 1
		if k >= 0 {
			best = math.Min(best, y-bs[k])
		}
	}
	return best
}

// stateRasters is the 2 px height raster of the scene's meshes that keep
// accepts, once per building state: the shared meshes are rastered once
// and each state's buildings added to a copy.
func stateRasters(s *Scene, keep func(Class) bool) [4]HeightGrid {
	base := Raster(s.Meshes, keep, HeightCellPx)
	var out [4]HeightGrid
	for k := range 4 {
		h := base
		h.Top = append([]float32(nil), base.Top...)
		for i := range s.Buildings {
			for _, m := range s.Buildings[i].states()[k] {
				if !keep(m.Class) {
					continue
				}
				for t := 0; t+2 < len(m.Idx); t += 3 {
					h.addTri(m.Pos[m.Idx[t]], m.Pos[m.Idx[t+1]], m.Pos[m.Idx[t+2]])
				}
			}
		}
		out[k] = h
	}
	return out
}
