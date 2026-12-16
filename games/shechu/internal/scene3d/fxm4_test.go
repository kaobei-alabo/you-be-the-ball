package scene3d

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
)

// The M4 effect pictures: every status look on a 社畜 and every ranged
// 社畜's normal attack in flight, at both picture sizes.

// shotsFrame is the sample fight with each ranged 社畜's attack in the air
// between you and the enemy, t seconds after it left.
func shotsFrame(t float32) *view.Frame {
	f := view.SampleCast(kit.CharSecretary, 0, view.CastGo, 3)
	from, to := f.Units[0], f.Units[1]
	for i, c := range []kit.CharID{kit.CharEngineer, kit.CharAccount, kit.CharDesigner, kit.CharHR,
		kit.CharPM, kit.CharLegal, kit.CharMarketing, kit.CharSecretary} {
		u := float64(i+1) / 9
		x, y := from.X+(to.X-from.X)*u, from.Y+(to.Y-from.Y)*u-30
		f.Shots = append(f.Shots, view.Shot{Kind: view.ShotFromHero, Team: from.Team, Char: int8(c),
			X: x, Y: y, H: 1.1, TX: to.X, TY: to.Y, T: t})
	}
	f.Shots = append(f.Shots, view.Shot{Kind: view.ShotFromAbility, Team: from.Team, Char: int8(kit.CharMarketing),
		X: from.X + 20, Y: from.Y + 40, H: 1.4, TX: to.X, TY: to.Y, T: t})
	return f
}

// sortedNames is the keys of fs in order, so the sizes fxSizes gives each
// frame are the same every run.
func sortedNames(fs map[string]*view.Frame) []string {
	return slices.Sorted(maps.Keys(fs))
}

// TestStatusLooksDraw: each status look and icon, and the ranged shots,
// draw at both picture sizes and change the picture. With SHECHU_FX_DIR
// set each is written there.
func TestStatusLooksDraw(t *testing.T) {
	r := testRenderer(t)
	defer r.SetDetail(1)
	dir := os.Getenv("SHECHU_FX_DIR")
	h := hud.New(nil)
	frames := map[string]*view.Frame{"shots": shotsFrame(0.3)}
	for _, sf := range view.StatusFxs() {
		frames[fmt.Sprintf("status-%08x", sf.Bit)] = view.SampleStatus(sf.Bit)
	}
	plains := plainCache{}
	for i, name := range sortedNames(frames) {
		f := frames[name]
		for _, k := range fxSizes(i) {
			before := plains.before(r, f, k)
			renderFx(r, f)
			after := fxGrab(r.cam.ColorTexture())
			if n := differ(before, after); n < 40*k*k {
				t.Errorf("%s k%d: the effects change only %d pixels", name, k, n)
			}
			if dir != "" {
				writeShot(t, dir, fmt.Sprintf("%s-k%d", name, k), r, h, f, k)
			}
		}
	}
}
