package render

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// pngDirEnv, when set, makes TestDrawEveryScene write each frame there.
const pngDirEnv = "RENDER_PNG_DIR"

const testSeed = 7

type fixture struct {
	r     *Renderer
	state sim.State
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	a, err := art.Load(chars)
	if err != nil {
		t.Fatal(err)
	}
	st, err := sim.New(roster.SetupFor(chars, testSeed, roster.Employees(chars)[0], sim.DefaultRules()))
	if err != nil {
		t.Fatal(err)
	}
	return fixture{r: &Renderer{Art: a, Chars: chars}, state: st}
}

// views lists one View per frame worth looking at: a match and its
// results, alone and with players.
func (fx fixture) views() map[string]View {
	tags := []Tag{{Actor: fx.state.P1, Label: "P1"}, {Actor: fx.state.P1 + 1, Label: "P2"}}
	out := map[string]View{}
	for _, results := range []bool{false, true} {
		name := "play"
		if results {
			name = "results"
		}
		out[name] = View{State: fx.state, Results: results, ResultsHint: ui.ResultsLeave}
		out[name+"-players"] = View{State: fx.state, Results: results, ResultsHint: ui.ResultsLeave, Tags: tags, Me: fx.state.P1 + 1}
	}
	return out
}

// TestDrawEveryScene is a smoke test: every frame draws without
// panicking. With RENDER_PNG_DIR set it also writes each frame as a PNG.
func TestDrawEveryScene(t *testing.T) {
	fx := newFixture(t)
	dir := os.Getenv(pngDirEnv)
	for name, v := range fx.views() {
		t.Run(name, func(t *testing.T) {
			dst := ebiten.NewImage(sim.ScreenW, sim.ScreenH)
			fx.r.Draw(dst, v)
			if dir != "" {
				writePNG(t, dst, filepath.Join(dir, name+".png"))
			}
		})
	}
}

func writePNG(t *testing.T, img *ebiten.Image, path string) {
	t.Helper()
	rgba := image.NewRGBA(img.Bounds())
	img.ReadPixels(rgba.Pix)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, rgba); err != nil {
		t.Fatal(err)
	}
}
