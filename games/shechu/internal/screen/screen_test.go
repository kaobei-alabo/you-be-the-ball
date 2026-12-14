package screen

import (
	"bytes"
	"errors"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/hud"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// testGame runs the package's tests inside one Ebitengine frame.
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

func twoSeats() shell.Match {
	return shell.Match{Setup: gametest.Setup(rules.Info.ID, []string{"mia", "ziv"}, 0), Me: 0, Host: true}
}

// TestNewIsQuick: New returns at once from a goroutine that is not the
// game's (as on a guest), with the assets not ready; Draw then shows
// 載入中 until the upload is done, each Draw doing one slice (6.1, 8.4).
func TestNewIsQuick(t *testing.T) {
	res := NewResources()
	type made struct {
		v    *View
		took time.Duration
	}
	ch := make(chan made, 1)
	go func() {
		t0 := time.Now()
		v, err := New(twoSeats(), res)
		if err != nil {
			t.Error(err)
		}
		ch <- made{v, time.Since(t0)}
	}()
	m := <-ch
	if m.took > 5*time.Millisecond && !raceOn {
		t.Errorf("New took %v, want under 5 ms", m.took)
	}
	if m.v.rend != nil || m.v.model != nil {
		t.Error("New made the renderer or the model: it must leave that to Update and Draw")
	}
	dst := ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(), twoSeats().Setup)
	draws, slowest := 0, time.Duration(0)
	for end := time.Now().Add(2 * time.Minute); !m.v.ready; draws++ {
		if time.Now().After(end) {
			t.Fatal("the 3D world was not ready in 2 minutes")
		}
		r.Step(nil)
		m.v.Update(r.State, nil)
		t0 := time.Now()
		m.v.Draw(dst)
		if m.v.rend != nil && !m.v.ready {
			slowest = max(slowest, time.Since(t0))
		}
		if !m.v.ready && !m.v.pending.Ready() {
			time.Sleep(2 * time.Millisecond) // the generation runs on its own
		}
	}
	t.Logf("ready after %d draws; the slowest uploading Draw took %v", draws, slowest)
	if slowest > 2*scene3d.UploadBudget+6*time.Millisecond && !raceOn { // the race detector is 5-10x slower
		t.Errorf("an uploading Draw took %v (budget %v of upload)", slowest, scene3d.UploadBudget)
	}
}

// TestInputKeys: arrows or WASD, Space or Enter, J/Q K/E L/R are sent; X
// never is (5.1).
func TestInputKeys(t *testing.T) {
	v, _ := New(twoSeats(), NewResources())
	held := func(as ...ui.Action) ui.Input {
		var in ui.Input
		for _, a := range as {
			in.Held[a] = true
		}
		return in
	}
	letter := func(c rune) ui.Input {
		in := ui.PressLetter(c)
		in.Letters = [26]bool{}
		return in
	}
	for _, c := range []struct {
		name string
		in   ui.Input
		want rules.Input
	}{
		{"up and left", held(ui.Up, ui.Left), rules.Input{Up: true, Left: true}},
		{"down and right", held(ui.Down, ui.Right), rules.Input{Down: true, Right: true}},
		{"confirm attacks", held(ui.Confirm), rules.Input{Attack: true}},
		{"X is never sent", held(ui.Cancel), rules.Input{}},
		{"J", letter('J'), rules.Input{Ab1: true}},
		{"Q", letter('Q'), rules.Input{Ab1: true}},
		{"K", letter('K'), rules.Input{Ab2: true}},
		{"E", letter('E'), rules.Input{Ab2: true}},
		{"L", letter('L'), rules.Input{Ab3: true}},
		{"R", letter('R'), rules.Input{Ab3: true}},
		{"X letter", letter('X'), rules.Input{}},
		{"nothing", ui.Input{}, rules.Input{}},
	} {
		if got := v.Input(c.in); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// TestDrawPhases (M1's part of TestDrawEveryPhase): a real match's 3-2-1
// and Fight are drawn at both sizes with no panic, the world view
// mostly not the clear colour and something in the top bar.
func TestDrawPhases(t *testing.T) {
	for _, k := range []int{1, 2} {
		v, _ := New(twoSeats(), NewResources())
		v.SetDetail(k)
		setup := twoSeats().Setup
		r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(), setup)
		ds := map[game.SeatID]devdrive.Driver{0: devdrive.Lane(1), 1: devdrive.Lane(1)}
		dst := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
		seen := map[rules.Phase]bool{}
		var p *rules.Picture
		for tick := 0; tick < 60*8; tick++ {
			evs := r.Step(devdrive.Inputs(ds, p))
			pic := r.State
			p = &pic
			v.Update(pic, evs)
			for !v.ready {
				v.Draw(dst)
				if !v.ready {
					time.Sleep(time.Millisecond)
				}
			}
			v.Draw(dst)
			if !seen[pic.Phase] {
				seen[pic.Phase] = true
				if !checkDrawn(t, dst, k, pic.Phase) && os.Getenv("CI") != "" && len(seen) == 1 {
					t.Skip("Tetra3D draws nothing on this display (CI): the picture tests are a local check")
				}
			}
		}
		// Gather ends on the first Step when every seat is there, as here.
		for _, ph := range []rules.Phase{rules.PhaseCountdown, rules.PhaseFight} {
			if !seen[ph] {
				t.Errorf("k=%d: phase %d never drawn", k, ph)
			}
		}
		v.Close()
	}
}

// checkDrawn checks one drawn frame; false when the world view is empty.
func checkDrawn(t *testing.T, dst *ebiten.Image, k int, ph rules.Phase) bool {
	t.Helper()
	b := dst.Bounds()
	px := make([]byte, 4*b.Dx()*b.Dy())
	dst.ReadPixels(px)
	at := func(x, y int) color.RGBA {
		o := 4 * (y*b.Dx() + x)
		return color.RGBA{px[o], px[o+1], px[o+2], px[o+3]}
	}
	wv := worldRect(k)
	clear := color.RGBA{scene3d.ClearColour.R, scene3d.ClearColour.G, scene3d.ClearColour.B, 0xff}
	n, not := 0, 0
	for y := wv.Min.Y; y < wv.Max.Y; y += 3 {
		for x := wv.Min.X; x < wv.Max.X; x += 3 {
			n++
			if c := at(x, y); c != clear && c != (color.RGBA{A: 0xff}) {
				not++
			}
		}
	}
	if not == 0 && os.Getenv("CI") != "" {
		return false
	}
	if not*10 < n*3 {
		t.Errorf("k=%d phase %d: only %d of %d world view pixels are drawn", k, ph, not, n)
	}
	colours := map[color.RGBA]bool{}
	for x := 0; x < b.Dx(); x++ {
		colours[at(x, 14*k)] = true
	}
	if len(colours) < 3 {
		t.Errorf("k=%d phase %d: the top bar has no text", k, ph)
	}
	return true
}

// TestDetail: SHECHU_DETAIL forces the size, the menu item switches it.
func TestDetail(t *testing.T) {
	t.Setenv("SHECHU_DETAIL", "2")
	v, _ := New(twoSeats(), NewResources())
	if v.Detail() != 2 {
		t.Fatalf("SHECHU_DETAIL=2 gives %d", v.Detail())
	}
	items := v.MenuItems()
	if len(items) != 1 || items[0].Label != "畫質：精細" {
		t.Fatalf("menu %+v", items)
	}
	items[0].Do()
	if v.Detail() != 1 || v.MenuItems()[0].Label != "畫質：省電" {
		t.Fatalf("after the menu: detail %d, %q", v.Detail(), v.MenuItems()[0].Label)
	}
	t.Setenv("SHECHU_DETAIL", "1")
	if v, _ := New(twoSeats(), NewResources()); v.Detail() != 1 {
		t.Fatalf("SHECHU_DETAIL=1 gives %d", v.Detail())
	}
}

// TestLoadFailureSaysSo: when the 3D world cannot be made, the screen
// shows the 「畫面載入失敗」 card, not the result card (a match is being
// played, there is no result).
func TestLoadFailureSaysSo(t *testing.T) {
	for _, k := range []int{1, 2} {
		v, _ := New(twoSeats(), NewResources())
		v.SetDetail(k)
		v.err = errors.New("made-up generation failure")
		got := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
		v.Draw(got)
		want := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
		hud.New(nil).DrawLoadFailed(want, k)
		wrong := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
		hud.New(nil).DrawNoResult(wrong, k)
		if !samePixels(got, want) {
			t.Errorf("k=%d: a failed load is not drawn as the load-failed card", k)
		}
		if samePixels(got, wrong) {
			t.Errorf("k=%d: a failed load is drawn as the result card", k)
		}
		v.Close()
	}
}

// samePixels is whether two images hold the same pixels.
func samePixels(a, b *ebiten.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	pa := make([]byte, 4*a.Bounds().Dx()*a.Bounds().Dy())
	pb := make([]byte, len(pa))
	a.ReadPixels(pa)
	b.ReadPixels(pb)
	return bytes.Equal(pa, pb)
}
