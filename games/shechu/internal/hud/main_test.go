package hud

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// testGame runs the package's tests inside one Ebitengine frame, so images
// can be made, drawn and read back.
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

// colPlain is the plain background the tests draw the HUD over: a dull
// mid-grey, unlike every colour the HUD uses, so what the HUD drew shows.
var colPlain = color.RGBA{0x58, 0x66, 0x5c, 0xff}

// plain is a screen of k x 768x432 filled with colPlain.
func plain(k int) *ebiten.Image {
	img := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
	img.Fill(colPlain)
	plains = append(plains, img)
	if len(plains) > keepPlains {
		plains[0].Deallocate()
		plains = plains[1:]
	}
	return img
}

// plains are the latest screens plain made. Every test runs inside one
// Ebitengine frame, and an image dropped there is freed only at the end
// of a frame, so the package's hundreds of screens piled up in the GPU
// atlases, and on CI's software OpenGL every later draw got slower (the
// scale test took 9 s after the text test instead of 3 s). So all but the
// keepPlains newest are freed at once; no test holds more than a few.
var plains []*ebiten.Image

const keepPlains = 8

// pixels reads img back.
func pixels(img *ebiten.Image) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	img.ReadPixels(out.Pix)
	return out
}

// dump writes img as name.png under SHECHU_PNG_DIR, when it is set
// (architecture 6.9), so the drawings can be looked at.
func dump(t *testing.T, name string, img *ebiten.Image) {
	dir := os.Getenv("SHECHU_PNG_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, pixels(img)); err != nil {
		t.Fatal(err)
	}
}

// testProj is the game camera's projection (view.CameraPose's pitch,
// field of view and distance) onto the world view of a k-times screen,
// moved down to where the world view sits.
type testProj struct {
	cam view.CameraPose
	k   int
}

func (p testProj) Project(x, y, h float64) (float64, float64, bool) {
	pitch, half := p.cam.Pitch*math.Pi/180, p.cam.FovY*math.Pi/360
	ch, back := p.cam.Dist*math.Sin(pitch), p.cam.Dist*math.Cos(pitch)
	dx, dz, dy := (x-p.cam.FX)/world.PxPerUnit, (y-p.cam.FY)/world.PxPerUnit-back, h-ch
	depth := -dy*math.Sin(pitch) - dz*math.Cos(pitch)
	if depth <= 0.1 {
		return 0, 0, false
	}
	up := dy*math.Cos(pitch) - dz*math.Sin(pitch)
	w, hh := float64(ui.ScreenW*p.k), float64((bottomY-topBarH)*p.k)
	f := hh / 2 / math.Tan(half)
	return w/2 + dx/depth*f, float64(topBarH*p.k) + hh/2 - up/depth*f, true
}

// worldView is the world view of a k-times screen, as the screen gives it
// to DrawWorld.
func worldView(dst *ebiten.Image, k int) *ebiten.Image {
	return dst.SubImage(image.Rect(0, topBarH*k, ui.ScreenW*k, bottomY*k)).(*ebiten.Image)
}

// changed is the share of pixels in r (1x px, scaled by k) that are not
// the plain background.
func changed(img *image.RGBA, r image.Rectangle, k int) float64 {
	r = image.Rect(r.Min.X*k, r.Min.Y*k, r.Max.X*k, r.Max.Y*k).Intersect(img.Bounds())
	n, all := 0, 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := img.Pix[img.PixOffset(r.Min.X, y):img.PixOffset(r.Max.X, y)] // the bytes straight: RGBAAt was most of the time
		for o := 0; o < len(row); o += 4 {
			all++
			if row[o] != colPlain.R || row[o+1] != colPlain.G || row[o+2] != colPlain.B || row[o+3] != colPlain.A {
				n++
			}
		}
	}
	if all == 0 {
		return 0
	}
	return float64(n) / float64(all)
}

// testMinimap is a stand-in for worldgen's minimap picture, made from the
// Walk mask (open ground grey, closed cells black), so the PNGs look like
// the game's.
func testMinimap() image.Image {
	m := &world.Get().Masks[world.LayerWalk]
	img := image.NewRGBA(image.Rect(0, 0, miniW*2, miniH*2))
	for y := range miniH * 2 {
		for x := range miniW * 2 {
			i, j := x*world.MaskW/(miniW*2), y*world.MaskH/(miniH*2)
			c := color.RGBA{0x0c, 0x0d, 0x12, 0xff}
			if m.Open(i, j) {
				c = color.RGBA{0x50, 0x54, 0x5c, 0xff}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}
