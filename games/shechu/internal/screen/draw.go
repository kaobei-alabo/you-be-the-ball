package screen

import (
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Input turns the keys into the held keys sent to the host: arrows or WASD,
// Space or Enter to attack, J/Q K/E L/R for the abilities (architecture
// 5.1). X (the kit card) is never sent; it and the arrows are kept for the
// view model's prediction.
func (v *View) Input(in ui.Input) rules.Input {
	out := rules.Input{
		Up: in.Holds(ui.Up), Down: in.Holds(ui.Down), Left: in.Holds(ui.Left), Right: in.Holds(ui.Right),
		Attack: in.Holds(ui.Confirm),
		Ab1:    in.HoldsLetter('J') || in.HoldsLetter('Q'),
		Ab2:    in.HoldsLetter('K') || in.HoldsLetter('E'),
		Ab3:    in.HoldsLetter('L') || in.HoldsLetter('R'),
	}
	v.held = view.DirOf(out.Up, out.Down, out.Left, out.Right)
	v.card = in.Holds(ui.Cancel)
	v.inputSeen = true
	return out
}

// Draw draws the match on dst, taking its scale from dst.Bounds(): the
// 「載入中」 card until the 3D world is generated and uploaded (a slice of
// upload a frame, never blocking), then the 3D world view with the names
// over it and the HUD.
func (v *View) Draw(dst *ebiten.Image) {
	k := scaleOf(dst)
	t0 := time.Now()
	if !v.prepare(dst, k) {
		return
	}
	now := v.now()
	f := v.frame(now)
	v.rend.SetDetail(k)
	v.rend.Render(f, now)
	dst.Fill(color.Black)
	if img := v.rend.Image(); img != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(0, float64(scene3d.ViewTop*k))
		dst.DrawImage(img, op)
	}
	wv := dst.SubImage(worldRect(k)).(*ebiten.Image)
	p := shifted{v.rend, float64(scene3d.ViewTop * k)}
	if v.debug.Walls {
		v.hud.DrawWalls(wv, f.Cam, p, k)
	}
	if v.debug.Feet {
		v.hud.DrawFeet(wv, f, p, k)
	}
	v.hud.DrawWorld(wv, f, p, k)
	v.hud.DrawScreen(dst, f, k)
	v.measure(t0)
}

// prepare makes the renderer once the assets are ready and uploads a slice
// a frame; until all is done it draws the loading card and says no.
func (v *View) prepare(dst *ebiten.Image, k int) bool {
	if v.ready {
		return true
	}
	if v.err != nil {
		v.hud.DrawLoadFailed(dst, k)
		return false
	}
	if v.rend == nil {
		if !v.pending.Ready() {
			v.hud.DrawLoading(dst, 0, 0, k)
			return false
		}
		a, err := v.pending.Get()
		if err != nil {
			v.err = err
			return false
		}
		v.rend = scene3d.NewRenderer(a, nil, k)
		v.hud.SetMinimap(a.World.Minimap)
	}
	done, err := v.rend.Upload(scene3d.UploadBudget)
	if err != nil {
		v.err = err
		return false
	}
	if !done || v.model == nil {
		v.hud.DrawLoading(dst, 1, v.rend.Progress(), k)
		return false
	}
	v.ready = true
	return true
}

// frame is the view model's frame at now.
func (v *View) frame(now time.Duration) *view.Frame { return v.model.Frame(now) }

// shifted is the renderer's projection moved down to where the world view
// sits on dst.
type shifted struct {
	r  *scene3d.Renderer
	dy float64
}

func (s shifted) Project(x, y, h float64) (float64, float64, bool) {
	sx, sy, ok := s.r.Project(x, y, h)
	return sx, sy + s.dy, ok
}
