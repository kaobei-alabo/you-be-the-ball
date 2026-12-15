package scene3d

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// testGame runs the package's tests inside one Ebitengine frame, so images
// can be made, drawn and read back. On Linux CI this needs a display
// (xvfb-run); where Tetra3D cannot draw there, the picture tests skip (8.4).
type testGame struct {
	m    *testing.M
	code int
}

func (g *testGame) Update() error {
	g.code = g.m.Run()
	return ebiten.Termination
}

func (*testGame) Draw(*ebiten.Image) {}

func (*testGame) Layout(int, int) (int, int) { return 64, 64 }

func TestMain(m *testing.M) {
	ebiten.SetWindowSize(64, 64)
	g := &testGame{m: m, code: 1}
	if err := ebiten.RunGame(g); err != nil {
		panic(err)
	}
	os.Exit(g.code)
}

var (
	uploadOnce sync.Once
	uploaded   *Renderer
	uploadErr  error
	uploadMax  time.Duration // the longest single Upload call
	uploadN    int           // how many calls it took
	draws      bool          // whether Tetra3D draws anything on this display
)

// testRenderer is a renderer with the whole world uploaded, shared by the
// package's tests (the upload is cached in the package, as in the game).
// Every call hands it back in its default state (follow camera, no mask,
// k = 1), so no test depends on what an earlier one left set.
func testRenderer(t *testing.T) *Renderer {
	t.Helper()
	uploadOnce.Do(upload)
	if uploadErr != nil {
		t.Fatal(uploadErr)
	}
	if os.Getenv("CI") != "" && !draws {
		t.Skip("Tetra3D draws nothing on this display (CI): the picture tests are a local check")
	}
	r := uploaded
	r.SetMask(MaskOff)
	r.SetTopDown(false, 0, 0)
	r.SetDetail(1)
	r.noSolids = false
	return r
}

// upload prepares the assets and uploads them a slice at a time, as Draw
// does, then probes the display once.
func upload() {
	a, err := Prepare().Wait(2 * time.Minute)
	if err != nil {
		uploadErr = err
		return
	}
	r := NewRenderer(a, nil, 1)
	for {
		t0 := time.Now()
		done, err := r.Upload(UploadBudget)
		uploadMax, uploadN = max(uploadMax, time.Since(t0)), uploadN+1
		if err != nil {
			uploadErr = err
			return
		}
		if done {
			break
		}
	}
	uploaded, draws = r, probe(r)
}

// probe is whether one top-down mask pass draws anything at all.
func probe(r *Renderer) bool {
	r.SetMask(MaskIDs)
	r.SetTopDown(true, 1280, 720)
	defer func() { r.SetMask(MaskOff); r.SetTopDown(false, 0, 0) }()
	r.render(nil)
	img := r.cam.ColorTexture()
	px := make([]byte, 4*MaskTilePx*MaskTilePx)
	img.ReadPixels(px)
	for i := 0; i < len(px); i += 4 {
		if px[i] != 0 || px[i+1] != 0 || px[i+2] != 0 {
			return true
		}
	}
	return false
}

// budgets is whether the wall-clock budgets are asserted (SHECHU_BUDGET=1,
// as for the sim and view benchmarks): they hold on the Mac the budgets
// are set for, not on CI's software OpenGL (architecture 8.5).
func budgets() bool { return os.Getenv("SHECHU_BUDGET") == "1" }
