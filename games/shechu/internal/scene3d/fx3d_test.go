package scene3d

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// renderFx is one 3D pass of f with every effect piece placed, decals
// included. render places them all itself (placeFrame) since M3; this
// drew the scene a second time, an identical picture that cost CI's
// software OpenGL half of every effect test.
func renderFx(r *Renderer, f *view.Frame) { r.render(f) }

// fxSizes is the picture sizes the effect pictures of case i are drawn
// at: both, but under -short one, in turn (every case is drawn, and each
// size over half of them).
func fxSizes(i int) []int {
	if testing.Short() {
		return []int{1 + i%2}
	}
	return []int{1, 2}
}

// plainCache keeps the effect tests' pictures without the effects, by the
// frame they drew and the size: an ability's stages often stand the same
// units in the same place, and a picture drawn once need not be drawn again.
type plainCache map[string]*image.RGBA

// frameKey is everything frame f holds, as text, at size k: what its
// pointers point at rather than where, so two frames alike share a key.
func frameKey(k int, f view.Frame) string {
	deref := func(p any) string {
		if v := reflect.ValueOf(p); !v.IsNil() {
			return fmt.Sprintf("%+v", v.Elem().Interface())
		}
		return "nil"
	}
	plate, pick, end := deref(f.Plate), deref(f.Pick), deref(f.End)
	f.Plate, f.Pick, f.End = nil, nil, nil
	return fmt.Sprintf("%d %+v %s %s %s", k, f, plate, pick, end)
}

// before is f drawn without its effects at size k, from the cache when the
// same picture was drawn already.
func (c plainCache) before(r *Renderer, f *view.Frame, k int) *image.RGBA {
	r.SetDetail(k)
	plain := *f
	plain.Zones, plain.Shots = nil, nil
	key := frameKey(k, plain)
	if img := c[key]; img != nil {
		return img
	}
	renderFx(r, &plain)
	img := fxGrab(r.cam.ColorTexture())
	c[key] = img
	return img
}

// TestFxPoseIsApply: a piece drawn in a pose lands where view's Apply
// says, so the effect-mesh rule tested on view's numbers holds for what
// Tetra3D draws.
func TestFxPoseIsApply(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	m := tetra3d.NewModel("probe", tetra3d.NewMesh("probe"))
	for range 200 {
		q := view.FxPose{X: rng.Float64() * 2560, Y: rng.Float64() * 1440, H: rng.Float64() * 3,
			Yaw: rng.Float32() * 7, Tilt: rng.Float32()*4 - 2, Spin: rng.Float32() * 7,
			SX: 0.2 + rng.Float32()*3, SY: 0.2 + rng.Float32(), SZ: 0.2 + rng.Float32()*3}
		pose(m, q)
		v := view.FxV{X: rng.Float32() - 0.5, Y: rng.Float32() - 0.5, Z: rng.Float32() - 0.5}
		got := m.Transform().MultVec(tetra3d.NewVector3(v.X, v.Y, v.Z))
		want := q.Apply(v)
		if math.Abs(float64(got.X-want.X))+math.Abs(float64(got.Y-want.Y))+math.Abs(float64(got.Z-want.Z)) > 5e-3 { // float32 at up to 40 units
			t.Fatalf("pose %+v takes %v to %v; Apply says %v", q, v, got, want)
		}
	}
}

// TestThrownStaysUp: every shot the sim throws as a piece (a pan or seal
// tumbling any way, 觸及率's post at its largest, each ranged attack),
// down at the lowest a shot is drawn, keeps every point above the flying
// height (the effect-mesh rule).
func TestThrownStaysUp(t *testing.T) {
	kinds := []struct {
		kind uint8
		char int8
	}{{view.ShotFromPan, -1}, {view.ShotFromAbility, int8(kit.CharAuditor)}, {view.ShotFromAbility, int8(kit.CharMarketing)}}
	for c := range int8(kit.NChars) {
		kinds = append(kinds, struct {
			kind uint8
			char int8
		}{view.ShotFromHero, c})
	}
	for _, k := range kinds {
		id := view.ShotMesh(k.kind, k.char)
		if id == view.MeshNone {
			continue
		}
		for _, st := range []float32{0, 0.2, 0.4, 0.7, 1.5} {
			s := view.Shot{Kind: k.kind, Char: k.char, X: 1000, Y: 700, H: 0, TX: 1100, TY: 640, T: st}
			q := thrownPose(&s, id)
			for _, v := range view.Meshes()[id].Pos {
				far := float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
				if low := float32(q.H) - far*max(q.SX, q.SY, q.SZ); low < view.FxFlyMinH {
					t.Fatalf("shot %d of 社畜 %d as mesh %d reaches down to %.2f units", k.kind, k.char, id, low)
				}
			}
		}
	}
}

// busyFx is one frame holding every ability's look at once.
func busyFx() *view.Frame {
	f := view.SampleCast(kit.CharManager, 0, view.CastGo, 0.3)
	for c := range kit.CharID(kit.NChars) {
		for slot := range 3 {
			stages, at := view.SampleStages(c, slot)
			for i, st := range stages {
				g := view.SampleCast(c, slot, st, at[i])
				f.Zones = append(f.Zones, g.Zones...)
				f.Shots = append(f.Shots, g.Shots...)
			}
		}
	}
	return f
}

// TestFxDrawsFew: every ability's look on screen at once adds at most two
// Tetra3D draws (the flying batch and the ground batch) at
// 1536x672, each about three render passes whatever it holds.
func TestFxDrawsFew(t *testing.T) {
	r := testRenderer(t)
	r.SetDetail(2)
	defer func() { r.SetDetail(1); r.cam.DebugInfo.On = false }()
	r.cam.DebugInfo.On = true
	f := busyFx()
	plain := *f
	plain.Zones, plain.Shots = nil, nil
	renderFx(r, &plain)
	without := r.cam.DebugInfo.DrawnParts()
	renderFx(r, f)
	with := r.cam.DebugInfo.DrawnParts()
	t.Logf("%d zones and %d flying pieces: %d draws, %d without them", len(f.Zones), len(f.Shots), with, without)
	if with-without > 2 {
		t.Errorf("the effects take %d draws, over 2", with-without)
	}
}

// TestEveryFxDraws draws each stage of each of the 42 abilities at its
// sample moment at both picture sizes: no panic, and the effects change
// the picture round the fight. With SHECHU_FX_DIR set it writes each
// picture there with the HUD over it, as the game shows it.
func TestEveryFxDraws(t *testing.T) {
	r := testRenderer(t)
	defer r.SetDetail(1)
	dir := os.Getenv("SHECHU_FX_DIR")
	h := hud.New(nil)
	plains, n := plainCache{}, 0
	for c := range kit.CharID(kit.NChars) {
		for slot := range 3 {
			stages, at := view.SampleStages(c, slot)
			for i, st := range stages {
				n++
				for _, k := range fxSizes(n) {
					name := fmt.Sprintf("%02d-%s-%d-k%d", view.AbilityID(c, slot), kit.Get(c).Key, slot+1, k)
					if st != view.CastGo {
						name += fmt.Sprintf("-stage%d", st)
					}
					f := view.SampleCast(c, slot, st, at[i])
					before := plains.before(r, f, k)
					renderFx(r, f)
					after := fxGrab(r.cam.ColorTexture())
					if n := differ(before, after); n < 40*k*k {
						t.Errorf("%s: the effects change only %d pixels", name, n)
					}
					if dir != "" {
						writeShot(t, dir, name, r, h, f, k)
					}
				}
			}
		}
	}
}

// fxGrab reads an image back.
func fxGrab(img *ebiten.Image) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	img.ReadPixels(out.Pix)
	return out
}

// differ is how many pixels two pictures do not share.
func differ(a, b *image.RGBA) int {
	n := 0
	for i := 0; i+3 < len(a.Pix) && i+3 < len(b.Pix); i += 4 {
		if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] {
			n++
		}
	}
	return n
}

// shiftedProj is the renderer's projection moved down to the world view.
type shiftedProj struct {
	r  *Renderer
	dy float64
}

func (s shiftedProj) Project(x, y, h float64) (float64, float64, bool) {
	sx, sy, ok := s.r.Project(x, y, h)
	return sx, sy + s.dy, ok
}

// writeShot writes the last 3D pass with the HUD over it, as the screen
// draws a frame (screen/draw.go), to dir/name.png.
func writeShot(t *testing.T, dir, name string, r *Renderer, h *hud.HUD, f *view.Frame, k int) {
	dst := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
	defer dst.Deallocate()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, float64(ViewTop*k))
	dst.DrawImage(r.cam.ColorTexture(), op)
	wv := dst.SubImage(image.Rect(0, ViewTop*k, ViewW*k, (ViewTop+ViewH)*k)).(*ebiten.Image)
	h.DrawWorld(wv, f, shiftedProj{r, float64(ViewTop * k)}, k)
	h.DrawScreen(dst, f, k)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	fh, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	if err := png.Encode(fh, fxGrab(dst)); err != nil {
		t.Fatal(err)
	}
}
