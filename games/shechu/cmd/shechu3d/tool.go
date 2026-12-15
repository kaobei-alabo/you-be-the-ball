package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// tool is the window: it uploads, then flies, shoots or shows the mask.
type tool struct {
	a      *scene3d.Assets
	o      opts
	k      int
	rend   *scene3d.Renderer
	hud    *hud.HUD
	frame  view.Frame
	screen *ebiten.Image
	shots  []spot
	next   int
	start  time.Time
	speed  float64
	err    error
}

// spot is one fixed frame: where the camera looks and who stands there
// (two 社畜 walking, or with cast set all 14 and both 董事長立牌 in clip
// at clipT seconds, facing yaw).
type spot struct {
	name  string
	x, y  float64
	cast  bool
	clip  string
	clipT float32
	yaw   float32
}

// spots are the fixed frames of -shot: the middle, both bases, a lane, a
// ramp of 中路 and the night market; shotSpots adds each lane part way
// along and an alley, from the world itself.
var spots = []spot{
	{name: "centre", x: 1280, y: 720}, {name: "blue-base", x: 296, y: 1144}, {name: "top-lane", x: 176, y: 640},
	{name: "mid-ramp", x: 380, y: 1060}, {name: "market", x: 1100, y: 860}, {name: "red-base", x: 2264, y: 296},
}

// shotSpots is spots and, from the world, every lane a third of the way
// from blue's end and the middle of the first alley.
func shotSpots() []spot {
	out := append([]spot(nil), spots...)
	w := world.Get()
	for i := range w.Lanes {
		l := &w.Lanes[i]
		p, _ := l.At(l.Len / 3)
		x, y := p.PxF()
		out = append(out, spot{name: fmt.Sprintf("lane%d", i), x: x, y: y})
	}
	for i := range w.Shapes {
		if s := &w.Shapes[i]; s.Kind == world.ShapeAlley {
			x, y := world.Pt{X: (s.Rect.X0 + s.Rect.X1) / 2, Y: (s.Rect.Y0 + s.Rect.Y1) / 2}.PxF()
			return append(out, spot{name: "alley", x: x, y: y})
		}
	}
	return out
}

func newTool(a *scene3d.Assets, o opts) *tool {
	k := max(1, min(o.detail, 2))
	t := &tool{a: a, o: o, k: k, rend: scene3d.NewRenderer(a, nil, k), hud: hud.New(nil), start: time.Now(), speed: 480}
	t.hud.SetMinimap(a.World.Minimap)
	w, h := t.Layout(0, 0)
	t.screen = ebiten.NewImage(w, h)
	switch {
	case o.cast != "":
		t.shots = castSpots()
	case o.shot != "":
		t.shots = shotSpots()
	}
	x, y := 1280.0, 720.0
	if o.at != "" {
		fmt.Sscanf(o.at, "%f,%f", &x, &y)
	}
	t.look(spot{x: x, y: y})
	if o.mask {
		t.rend.SetMask(scene3d.MaskIDs)
	}
	return t
}

// look puts the camera over s's point with two 社畜 walking near it, or
// the whole cast (lineUp).
func (t *tool) look(s spot) {
	x, y := s.x, s.y
	t.frame.Cam = view.CameraPose{FX: x, FY: y - world.PxPerUnit*view.CamSouthBias, Pitch: view.CamPitchDeg,
		Dist: view.CamDist, FovY: view.CamFovYDeg}
	t.frame.Units = t.frame.Units[:0]
	if s.cast {
		t.lineUp(s)
	} else {
		for i, d := range [][2]float64{{-40, 0}, {40, 24}} {
			px, py := freeNear(x+d[0], y+d[1])
			team := world.Team(i % 2)
			t.frame.Units = append(t.frame.Units, view.Unit{ID: uint16(i + 1), Kind: world.KindHero,
				Char: kit.CharID(i * 3), Team: team, X: px, Y: py, Yaw: float32(i) * math.Pi, Clip: "walk",
				ClipSpeed: 1, HP: 600, MaxHP: 600, Alpha: 1, Mine: i == 0, Ally: i == 0})
		}
	}
	t.frame.Own = 0
	t.rend.SetTopDown(t.o.mask, x, y)
	t.frame.Mini.Frust = t.frame.Cam.Ground(view.CamAspect)
}

// freeNear is the nearest point to (x, y) where a 社畜's foot is free on
// the Walk mask, searched in rings.
func freeNear(x, y float64) (float64, float64) {
	m, f := &world.Get().Masks[world.LayerWalk], world.FootOf(world.KindHero)
	for r := 0.0; r < 400; r += 4 {
		for a := 0.0; a < 2*math.Pi; a += math.Pi / 16 {
			px, py := x+r*math.Cos(a), y+r*math.Sin(a)
			p := world.Pt{X: int32(px * world.Sub), Y: int32(py * world.Sub)}
			if m.FreeBox(f.Box(p)) {
				return float64(p.X) / world.Sub, float64(p.Y) / world.Sub
			}
		}
	}
	return x, y
}

func (t *tool) Update() error {
	if done, err := t.rend.Upload(50 * time.Millisecond); err != nil {
		t.err = err
		return ebiten.Termination
	} else if !done {
		return nil
	}
	el := time.Since(t.start)
	if t.shots == nil || !t.shots[min(t.next, len(t.shots)-1)].cast {
		for i := range t.frame.Units {
			t.frame.Units[i].ClipT = float32(el.Seconds())
		}
	}
	switch {
	case t.shots != nil:
		return t.shoot()
	case t.o.view:
		t.fly()
		if t.o.seconds > 0 && el > t.o.seconds {
			return ebiten.Termination
		}
	}
	return nil
}

// fly moves the camera with the keys.
func (t *tool) fly() {
	in := ui.Read()
	dt := 1.0 / 60
	x, y := t.frame.Cam.FX, t.frame.Cam.FY+world.PxPerUnit*view.CamSouthBias
	if in.Holds(ui.Left) {
		x -= t.speed * dt
	}
	if in.Holds(ui.Right) {
		x += t.speed * dt
	}
	if in.Holds(ui.Up) {
		y -= t.speed * dt
	}
	if in.Holds(ui.Down) {
		y += t.speed * dt
	}
	t.look(spot{x: x, y: y})
}

// shoot renders the next fixed frame into the screen image and saves it.
func (t *tool) shoot() error {
	if t.next >= len(t.shots) {
		return ebiten.Termination
	}
	s := t.shots[t.next]
	t.next++
	name := s.name
	t.look(s)
	if t.o.mask {
		name += "-mask"
	}
	if t.o.walls {
		name += "-walls"
	}
	t.compose(time.Duration(t.next) * time.Second)
	dir := t.o.shot
	if s.cast {
		dir = t.o.cast
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%dx.png", name, t.k))
	if err := save(t.screen, path); err != nil {
		t.err = err
		return ebiten.Termination
	}
	fmt.Println("wrote", path)
	return nil
}

// compose draws one full picture into t.screen, as the game lays it out.
func (t *tool) compose(now time.Duration) {
	t.rend.Render(&t.frame, now)
	t.screen.Fill(color.Black)
	img := t.rend.Image()
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	if !t.o.mask {
		op.GeoM.Translate(0, float64(scene3d.ViewTop*t.k))
	}
	t.screen.DrawImage(img, op)
	if t.o.mask {
		return
	}
	r := image.Rect(0, scene3d.ViewTop*t.k, scene3d.ViewW*t.k, (scene3d.ViewTop+scene3d.ViewH)*t.k)
	wv := t.screen.SubImage(r).(*ebiten.Image)
	p := shifted{t.rend, float64(scene3d.ViewTop * t.k)}
	if t.o.walls {
		t.hud.DrawWalls(wv, t.frame.Cam, p, t.k)
	}
	t.hud.DrawWorld(wv, &t.frame, p, t.k)
	t.hud.DrawScreen(t.screen, &t.frame, t.k)
}

func (t *tool) Draw(dst *ebiten.Image) {
	if t.shots == nil {
		t.compose(time.Since(t.start))
	}
	dst.DrawImage(t.screen, nil)
}

func (t *tool) Layout(int, int) (int, int) {
	if t.o.mask {
		return scene3d.MaskTilePx, scene3d.MaskTilePx
	}
	return ui.ScreenW * t.k, ui.ScreenH * t.k
}

// shifted moves the renderer's projection down to the world view.
type shifted struct {
	r  *scene3d.Renderer
	dy float64
}

func (s shifted) Project(x, y, h float64) (float64, float64, bool) {
	sx, sy, ok := s.r.Project(x, y, h)
	return sx, sy + s.dy, ok
}

// save writes img as a PNG.
func save(img *ebiten.Image, path string) error {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	img.ReadPixels(out.Pix)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}
