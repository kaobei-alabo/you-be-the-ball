package screen

import (
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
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
	v.atk = out.Attack
	v.inputSeen = true
	return out
}

// Draw draws the match on dst, taking its scale from dst.Bounds(): the
// pick screen during Pick and Lineup (the 3D world is generated and
// uploaded behind it, a slice a frame, never blocking, then the studio's
// close-up models and portraits), else the 「載入中」 card until the 3D
// world is ready, then the 3D world view with the names and bars over it
// and the HUD (the 3-2-1, the fight, the Ending with its result card).
// Only one 3D scene renders a frame: while the result card shows the
// 本月最佳員工 close-up, the world keeps its last picture.
func (v *View) Draw(dst *ebiten.Image) {
	k := scaleOf(dst)
	t0 := time.Now()
	v.watchQuality(k)
	if v.drawPick(dst, k) {
		v.drawNotice(dst, k)
		return
	}
	if !v.prepare(dst, k) {
		return
	}
	v.prepareStudio()
	now := v.now()
	f := v.frame(now)
	st, sr := hud.StageOf(f)
	v.rend.SetDetail(k)
	if st != hud.StageMVP {
		v.rend.Render(f, now)
	}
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
	v.hud.SetStudio(v.studioShot(st, sr, f, k, now))
	v.hud.DrawScreen(dst, f, k)
	v.drawNotice(dst, k)
	v.measure(t0)
}

// drawPick draws the pick screen while the picture says Pick or Lineup,
// and keeps the upload going behind it (then the studio's work); false
// in every other phase.
func (v *View) drawPick(dst *ebiten.Image, k int) bool {
	if v.model == nil || v.err != nil {
		return false
	}
	if ph := v.lastPhase; ph != rules.PhasePick && ph != rules.PhaseLineup {
		return false
	}
	now := v.now()
	f := v.frame(now)
	if f.Pick == nil {
		return false
	}
	if !v.ready {
		v.upload(k)
	} else {
		v.prepareStudio()
	}
	st, sr := hud.StageOf(f)
	dst.Fill(color.Black)
	v.hud.SetStudio(v.studioShot(st, sr, f, k, now))
	v.hud.DrawPick(dst, f.Pick, k)
	return true
}

// upload makes the renderer once the assets are ready and does one slice
// of the upload; it reports whether all is done.
func (v *View) upload(k int) bool {
	if v.rend == nil {
		if !v.pending.Ready() {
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
	v.ready = done && v.model != nil
	return v.ready
}

// prepare makes the renderer once the assets are ready and uploads a slice
// a frame; until all is done it draws the loading card and says no.
func (v *View) prepare(dst *ebiten.Image, k int) bool {
	if v.ready {
		return true
	}
	if v.upload(k) {
		return true
	}
	switch {
	case v.err != nil:
		v.hud.DrawLoadFailed(dst, k)
	case v.rend == nil:
		v.hud.DrawLoading(dst, 0, 0, k)
	default:
		v.hud.DrawLoading(dst, 1, v.rend.Progress(), k)
	}
	return false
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
