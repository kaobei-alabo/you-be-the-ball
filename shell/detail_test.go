package shell

import (
	"image"
	"net"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// plainView is a dashView that keeps every screen it is drawn on.
type plainView struct {
	dashView
	drawn []*ebiten.Image
}

func (v *plainView) Draw(dst *ebiten.Image)   { v.drawn = append(v.drawn, dst) }
func (v *plainView) screens() []*ebiten.Image { return v.drawn }

// sharpView is a plainView that asks for a screen detail times as large.
type sharpView struct {
	plainView
	detail int
}

func (v *sharpView) Detail() int { return v.detail }

// soloMatch hosts a dash match of one player and a computer seat, shown by v.
func soloMatch(t *testing.T, v RealtimeView[[]int, dashKeys, string]) *Scene {
	t.Helper()
	g := Realtime(dashInfo, game.RealtimeGame[[]int, dashKeys, string](dash{}), func(Match) (RealtimeView[[]int, dashKeys, string], error) {
		return v, nil
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	sc, err := HostMatch(g, Loopback(ln), game.MatchSetup{Game: "dash", Seats: []game.Seat{{ID: 0, Peer: "mia", Name: "Mia"}, {ID: 1, Bot: true}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sc.Close() })
	return sc
}

func TestDetailIsTheViewsHeldToOneOrTwo(t *testing.T) {
	for name, c := range map[string]struct {
		v    RealtimeView[[]int, dashKeys, string]
		want int
	}{
		"not Detailed": {&plainView{}, 1},
		"asks 2":       {&sharpView{detail: 2}, 2},
		"asks 7":       {&sharpView{detail: 7}, MaxDetail},
		"asks 1":       {&sharpView{detail: 1}, 1},
		"asks 0":       {&sharpView{detail: 0}, 1},
		"asks -3":      {&sharpView{detail: -3}, 1},
	} {
		if got := soloMatch(t, c.v).Detail(); got != c.want {
			t.Errorf("%s: Detail %d, want %d", name, got, c.want)
		}
	}
}

// At the app's own size the overlay is the screen itself, so what is drawn
// on it is exactly what was drawn before there was an overlay.
func TestTheOverlayIsTheScreenItselfAt1x(t *testing.T) {
	for name, dst := range map[string]*ebiten.Image{
		"768x432": ebiten.NewImage(ui.ScreenW, ui.ScreenH),
		"smaller": ebiten.NewImage(64, 64),
		"wider":   ebiten.NewImage(2*ui.ScreenW, ui.ScreenH),
	} {
		var o Overlay
		if got := o.Begin(dst); got != dst {
			t.Errorf("%s: Begin gave another image", name)
		}
		o.End(dst)
		if o.layer != nil {
			t.Errorf("%s: a layer was made", name)
		}
	}
}

func TestTheOverlayIsA1xLayerOnALargerScreen(t *testing.T) {
	dst := ebiten.NewImage(2*ui.ScreenW, 2*ui.ScreenH)
	var o Overlay
	got := o.Begin(dst)
	if got == dst || got.Bounds() != image.Rect(0, 0, ui.ScreenW, ui.ScreenH) {
		t.Fatalf("Begin on 1536x864 gave %v (dst itself: %v), want a 768x432 layer", got.Bounds(), got == dst)
	}
	o.End(dst)
	if again := o.Begin(dst); again != got {
		t.Error("the layer is made again every frame")
	}
}

// The layer goes on the screen k x k per pixel from its corner, sharp: so the
// menu panel's top-left pixel at 2x sits at twice its 1x coordinates.
func TestTheLayerIsScaledPixelForPixel(t *testing.T) {
	for _, c := range []struct {
		k            int
		at           image.Point
		x, y         float64
		wantX, wantY float64
	}{
		{2, image.Point{}, 0, 0, 0, 0},
		{2, image.Point{}, 10, 20, 20, 40},
		{2, image.Point{}, ui.ScreenW, ui.ScreenH, 2 * ui.ScreenW, 2 * ui.ScreenH},
		{3, image.Point{}, 10, 20, 30, 60},
		{2, image.Pt(5, 7), 10, 20, 25, 47}, // a sub-image's corner
	} {
		op := scaled(c.k, c.at)
		if x, y := op.GeoM.Apply(c.x, c.y); x != c.wantX || y != c.wantY {
			t.Errorf("k %d at %v: (%v, %v) lands on (%v, %v), want (%v, %v)", c.k, c.at, c.x, c.y, x, y, c.wantX, c.wantY)
		}
		if op.Filter != ebiten.FilterNearest {
			t.Errorf("k %d: filter %v, want FilterNearest", c.k, op.Filter)
		}
	}
}

// drawnOn swaps the app's menu and hold drawing for ones that keep the
// screen they were given, until the test ends.
func drawnOn(t *testing.T) (menus, holds *[]*ebiten.Image) {
	t.Helper()
	menus, holds = new([]*ebiten.Image), new([]*ebiten.Image)
	oldMenu, oldHold := DrawMenu, DrawHold
	DrawMenu = func(dst *ebiten.Image, _ MenuState) { *menus = append(*menus, dst) }
	DrawHold = func(dst *ebiten.Image, _ HoldState) { *holds = append(*holds, dst) }
	t.Cleanup(func() { DrawMenu, DrawHold = oldMenu, oldHold })
	return menus, holds
}

// The game draws on the screen it is given; the menu and the hold screen
// are drawn on that screen at 1x, and on a 768x432 layer over a larger one.
func TestTheMenuAndTheHoldAreDrawnAt1x(t *testing.T) {
	for name, v := range map[string]interface {
		RealtimeView[[]int, dashKeys, string]
		screens() []*ebiten.Image
	}{
		"a view as dodgeball's": &plainView{},
		"a detailed view":       &sharpView{detail: 2},
	} {
		menus, holds := drawnOn(t)
		sc := soloMatch(t, v)
		k := sc.Detail()
		if _, ok := v.(Detailed); ok != (k == 2) {
			t.Fatalf("%s: Detail %d", name, k)
		}
		dst := ebiten.NewImage(k*ui.ScreenW, k*ui.ScreenH)

		_ = sc.Update(ui.Input{Esc: true}) // the menu, alone: the match pauses
		sc.Draw(dst)
		_ = sc.Update(ui.Input{Esc: true}) // closed: the countdown shows
		sc.Draw(dst)

		if len(v.screens()) != 2 || v.screens()[0] != dst || v.screens()[1] != dst {
			t.Errorf("%s: the view was not drawn on the screen itself both times", name)
		}
		if len(*menus) != 1 || len(*holds) != 1 {
			t.Fatalf("%s: %d menus, %d holds drawn, want one each", name, len(*menus), len(*holds))
		}
		for what, got := range map[string]*ebiten.Image{"menu": (*menus)[0], "hold": (*holds)[0]} {
			if k == 1 && got != dst {
				t.Errorf("%s: the %s is not drawn on the screen itself", name, what)
			}
			if k > 1 && (got == dst || got.Bounds() != image.Rect(0, 0, ui.ScreenW, ui.ScreenH)) {
				t.Errorf("%s: the %s is drawn on %v, want a 768x432 layer", name, what, got.Bounds())
			}
		}
	}
}

// The real menu and hold screens draw on a 2x screen without trouble.
func TestThePlainMenuDrawsOverADetailedMatch(t *testing.T) {
	sc := soloMatch(t, &sharpView{detail: 2})
	dst := ebiten.NewImage(2*ui.ScreenW, 2*ui.ScreenH)
	_ = sc.Update(ui.Input{Esc: true})
	sc.Draw(dst)
	_ = sc.Update(ui.Input{Esc: true})
	sc.Draw(dst)
}
