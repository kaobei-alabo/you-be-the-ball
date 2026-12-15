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

// TestPortraitsDropIn: on the pick screen the portraits are baked a slice
// a Draw once the world is uploaded, at most scene3d.StudioJobs a Draw on
// every machine (this test runs before any other bakes them: the
// studio is the run's), and then reach the HUD and the pick model; the hovered
// 社畜 turns in the studio. With SHECHU_BUDGET=1 a Draw that baked stays
// within the uploading Draw's budget and the portraits are there within
// the load budget (1.5 s, architecture 6.6) of the world being ready.
func TestPortraitsDropIn(t *testing.T) {
	v, _ := New(twoSeats(), NewResources())
	defer v.Close()
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(), twoSeats().Setup)
	r.Step(nil)
	v.Update(r.State, nil)
	dst := ebiten.NewImage(ui.ScreenW, ui.ScreenH)
	var readyAt time.Time
	slowest, draws := time.Duration(0), 0
	for end := time.Now().Add(2 * time.Minute); !v.portraits; {
		if time.Now().After(end) {
			t.Fatal("no portraits in 2 minutes")
		}
		if r.State.Phase != rules.PhasePick {
			t.Fatalf("the pick ended before the portraits came (phase %d)", r.State.Phase)
		}
		before := scene3d.TheStudio().Work().Jobs
		t0 := time.Now()
		v.Draw(dst)
		if d := time.Since(t0); scene3d.TheStudio().Work().Jobs > before {
			slowest, draws = max(slowest, d), draws+1
		}
		if v.ready && readyAt.IsZero() {
			readyAt = time.Now()
		}
		if !v.ready {
			time.Sleep(2 * time.Millisecond)
		}
	}
	took := time.Since(readyAt)
	w := scene3d.TheStudio().Work()
	t.Logf("portraits %v after the world was ready, over %d Draws that did studio work (slowest %v); studio %+v", took, draws, slowest, w)
	if w.Most > scene3d.StudioJobs {
		t.Errorf("a Draw did %d studio jobs", w.Most)
	}
	if f := v.frame(v.now()); f.Pick == nil || !f.Pick.Portrait {
		t.Error("the pick model does not know the portraits are ready")
	}
	for range 3 { // hover a 社畜: the studio turns it
		r.Step(map[game.SeatID]rules.Input{0: {Right: true}})
		v.Update(r.State, nil)
	}
	f := v.frame(v.now())
	if st, sr := hud.StageOf(f); st != hud.StagePick || v.studioShot(st, sr, f, 1, v.now()) == nil {
		t.Error("the pick screen has no turntable once the models are loaded")
	}
	if !budgets() || raceOn {
		return
	}
	if slowest > 2*scene3d.UploadBudget+6*time.Millisecond {
		t.Errorf("a Draw with studio work took %v", slowest)
	}
	if took > 1500*time.Millisecond {
		t.Errorf("the portraits took %v after the world, over the 1.5 s load budget", took)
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
		cardTicks := 0
		var p *rules.Picture
		end := time.Now().Add(3 * time.Minute)
		for tick := 0; tick < 60*30; tick++ {
			if over, _ := r.Match.Over(); over {
				break
			}
			if time.Now().After(end) {
				t.Fatalf("k=%d: the match was not drawn to its end in 3 minutes (tick %d)", k, tick)
			}
			in := devdrive.Inputs(ds, p)
			if p != nil && p.Phase == rules.PhaseEnding { // everyone mashing Space: the card still holds
				in = map[game.SeatID]rules.Input{0: {Attack: true}, 1: {Attack: true}}
			}
			evs := r.Step(in)
			pic := r.State
			p = &pic
			v.Update(pic, evs)
			if pic.Phase >= rules.PhaseLineup {
				waitReady(t, v, dst, end) // from the line-up on, the 3D world must be there
			}
			name := phaseShot(&pic)
			if drawTick(tick) || (name != "" && !seen[name]) {
				v.Draw(dst)
			}
			if f := v.frame(v.now()); f.End != nil && f.End.T >= 4 && f.End.Card != nil {
				cardTicks++
			}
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
		t.Logf("k=%d: %d Draws while waiting for the 3D world; the card showed %d ticks", k, waitDraws, cardTicks)
		if cardTicks < 5*60 {
			t.Errorf("k=%d: the result card showed only %d ticks with Space held: it must hold its 6 s", k, cardTicks)
		}
		for _, name := range []string{"pick", "lineup", "countdown", "fight", "ending-glide", "ending-card"} {
			if !seen[name] {
				t.Errorf("k=%d: %s never drawn", k, name)
			}
		}
		v.Close()
	}
}

// drawTick is whether TestDrawPhases draws at tick: every tick, but under
// -short only every shortDrawEvery-th (and wherever a phase is first
// checked). Each Draw of the 3D world costs CI's software OpenGL about
// 0.1 s at 1536x864, and the match runs about 1,500 ticks a size; the
// pictures between two checked moments are the same kind of picture.
func drawTick(tick int) bool { return !testing.Short() || tick%shortDrawEvery == 0 }

const shortDrawEvery = 15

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
