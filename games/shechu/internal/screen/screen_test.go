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
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// testGame runs the package's tests inside one Ebitengine frame. Every
// test must Close the views it makes: with TestNewIsQuick's view left open,
// under the race detector every 2D draw of the run came out blank after
// about 95 s of TestDrawPhases (even a plain Fill on a new image), which
// failed TestDrawPhases and TestLoadFailureSaysSo in CI's race step.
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
// game's (as on a guest), with the assets not ready and no renderer or
// model made; Draw then shows 載入中 until the upload is done, each Draw
// doing one slice (6.1, 8.4). That a slice is small is held by work on
// every machine: the upload is spread over several Draws and none hands
// the GPU more than scene3d.UploadWork. The times (New under 5 ms, an
// uploading Draw near scene3d.UploadBudget) are budgets, asserted only
// with SHECHU_BUDGET=1 (architecture 8.5): CI's software OpenGL is far
// slower than the Mac they are set for.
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
	if m.v.rend != nil || m.v.model != nil {
		t.Error("New made the renderer or the model: it must leave that to Update and Draw")
	}
	dst := ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(), twoSeats().Setup)
	draws, uploading, slowest := 0, 0, time.Duration(0)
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
		if m.v.rend != nil {
			uploading++
		}
		if !m.v.ready && !m.v.pending.Ready() {
			time.Sleep(2 * time.Millisecond) // the generation runs on its own
		}
	}
	defer m.v.Close()
	most := m.v.rend.UploadMostWork()
	t.Logf("New took %v; ready after %d draws, %d of them uploading; the slowest uploading Draw took %v; the most work in a Draw %d bytes",
		m.took, draws, uploading, slowest, most)
	if uploading < 2 {
		t.Errorf("the upload took %d Draw(s): it is not sliced", uploading)
	}
	if most <= 0 || most > scene3d.UploadWork {
		t.Errorf("one Draw handed the GPU %d bytes (most %d)", most, scene3d.UploadWork)
	}
	if !budgets() || raceOn { // the race detector is 5-10x slower
		return
	}
	if m.took > 5*time.Millisecond {
		t.Errorf("New took %v, want under 5 ms", m.took)
	}
	if slowest > 2*scene3d.UploadBudget+6*time.Millisecond {
		t.Errorf("an uploading Draw took %v (budget %v of upload)", slowest, scene3d.UploadBudget)
	}
}

// budgets is whether the wall-clock budgets are asserted (SHECHU_BUDGET=1,
// as for the sim and view benchmarks).
func budgets() bool { return os.Getenv("SHECHU_BUDGET") == "1" }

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

// TestDrawPhases (M2's part of TestDrawEveryPhase): a real match is drawn
// at both sizes through every phase: the pick screen while the seats pick
// (before and after the 3D world is ready), the line-up, the 3-2-1, the
// fight, and the Ending with the end glide and then the result card, with
// no panic, the world view mostly drawn and text in the top bar. The
// match starts its fight at 19:57, so 大樓熄燈 ends it three seconds in.
func TestDrawPhases(t *testing.T) {
	for _, k := range []int{1, 2} {
		v, _ := New(twoSeats(), NewResources())
		v.SetDetail(k)
		setup := twoSeats().Setup
		r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(rules.StartAt(19*time.Minute+57*time.Second)), setup)
		ds := map[game.SeatID]devdrive.Driver{0: devdrive.Picker(kit.CharSales), 1: devdrive.Picker(kit.CharEngineer)}
		dst := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
		seen := map[string]bool{}
		var p *rules.Picture
		end := time.Now().Add(3 * time.Minute)
		for tick := 0; tick < 60*30; tick++ {
			if over, _ := r.Match.Over(); over {
				break
			}
			if time.Now().After(end) {
				t.Fatalf("k=%d: the match was not drawn to its end in 3 minutes (tick %d)", k, tick)
			}
			evs := r.Step(devdrive.Inputs(ds, p))
			pic := r.State
			p = &pic
			v.Update(pic, evs)
			if pic.Phase >= rules.PhaseLineup {
				waitReady(t, v, dst, end) // from the line-up on, the 3D world must be there
			}
			v.Draw(dst)
			name := phaseShot(&pic)
			if seen[name] || name == "" {
				continue
			}
			seen[name] = true
			if pic.Phase == rules.PhasePick || pic.Phase == rules.PhaseLineup {
				checkPick(t, dst, k, name)
				continue
			}
			if !checkDrawn(t, dst, k, pic.Phase) && os.Getenv("CI") != "" {
				t.Skip("Tetra3D draws nothing on this display (CI): the picture tests are a local check")
			}
		}
		t.Logf("k=%d: %d Draws while waiting for the 3D world", k, waitDraws)
		for _, name := range []string{"pick", "lineup", "countdown", "fight", "ending-glide", "ending-card"} {
			if !seen[name] {
				t.Errorf("k=%d: %s never drawn", k, name)
			}
		}
		v.Close()
	}
}

// phaseShot names the moments of a match TestDrawPhases checks once each.
func phaseShot(p *rules.Picture) string {
	switch p.Phase {
	case rules.PhasePick:
		return "pick"
	case rules.PhaseLineup:
		return "lineup"
	case rules.PhaseCountdown:
		return "countdown"
	case rules.PhaseFight:
		return "fight"
	case rules.PhaseEnding:
		left := float64(p.PhaseLeft) / 60
		switch {
		case left < 9 && left > 7:
			return "ending-glide"
		case left < 4:
			return "ending-card"
		}
	}
	return ""
}

// waitReady draws until the 3D world is uploaded, or fails at end (a load
// error or a stall must not spin for ever). While the world is still being
// generated there is nothing to upload, so it draws only every waitDraw
// rather than spinning (every test runs inside one Ebitengine frame).
func waitReady(t *testing.T, v *View, dst *ebiten.Image, end time.Time) {
	t.Helper()
	for !v.ready {
		if v.err != nil {
			t.Fatalf("the 3D world failed: %v", v.err)
		}
		if time.Now().After(end) {
			t.Fatal("the 3D world was not ready in time")
		}
		if !v.pending.Ready() {
			time.Sleep(waitDraw) // the generation runs on its own; nothing to upload yet
		}
		v.Draw(dst)
		waitDraws++
	}
}

// waitDraw is how long waitReady sleeps between Draws while the 3D world is
// generated, and waitDraws counts its Draws (logged by TestDrawPhases).
const waitDraw = 25 * time.Millisecond

var waitDraws int

// checkPick checks a drawn pick screen: not the 「載入中」 card, many colours
// over the grid (cards, faces, tags).
func checkPick(t *testing.T, dst *ebiten.Image, k int, name string) {
	t.Helper()
	b := dst.Bounds()
	px := make([]byte, 4*b.Dx()*b.Dy())
	dst.ReadPixels(px)
	colours := map[[3]byte]bool{}
	for y := 60 * k; y < 300*k; y += 2 {
		for x := 0; x < b.Dx(); x += 2 {
			o := 4 * (y*b.Dx() + x)
			colours[[3]byte{px[o], px[o+1], px[o+2]}] = true
		}
	}
	if len(colours) < 40 {
		t.Errorf("k=%d %s: the pick grid shows only %d colours", k, name, len(colours))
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

// TestPictureIsTheViewsOwn: the view keeps a copy of the newest picture in
// its own buffers (for devplay's drivers): when the framework reuses the
// picture's memory afterwards, the view's copy does not change.
func TestPictureIsTheViewsOwn(t *testing.T) {
	v, _ := New(twoSeats(), NewResources())
	defer v.Close()
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(rules.Picks(kit.CharSales, kit.CharEngineer)), twoSeats().Setup)
	for r.State.Phase != rules.PhaseFight {
		r.Step(nil)
	}
	p := r.State
	p.Heroes = append([]rules.HeroPic(nil), p.Heroes...)
	p.Bldg = append([]byte(nil), p.Bldg...)
	v.Update(p, nil)
	x, b0 := p.Heroes[0].X, p.Bldg[0]
	p.Heroes[0].X, p.Bldg[0] = x+100, b0+1 // the framework reuses its memory
	if got := v.Picture(); got.Phase != rules.PhaseFight || got.Heroes[0].X != x || got.Bldg[0] != b0 {
		t.Errorf("the view's picture changed with the framework's memory: x %d (want %d), building byte %d (want %d)",
			got.Heroes[0].X, x, got.Bldg[0], b0)
	}
}
