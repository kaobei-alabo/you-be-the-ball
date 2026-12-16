package party

import (
	"image"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// sharp is a real-time game like still whose view asks for a screen twice
// the app's (shell.Detailed), as a 3D game would; one player may play it.
var sharpInfo = game.Info{ID: "sharp", Name: "精細遊戲", Version: "1", MinPlayers: 1, MaxPlayers: 4, Mode: game.Realtime}

type sharpView struct{ stillView }

func (sharpView) Detail() int { return 2 }

func init() {
	shell.Register(shell.Realtime[int, noInput, int](sharpInfo, still{}, func(shell.Match) (shell.RealtimeView[int, noInput, int], error) {
		return sharpView{}, nil
	}))
}

// sizeOf is the screen size the app asks Ebitengine for.
func sizeOf(a *App) image.Point {
	w, h := a.Layout(0, 0)
	return image.Pt(w, h)
}

var (
	at1x = image.Pt(ui.ScreenW, ui.ScreenH)
	at2x = image.Pt(2*ui.ScreenW, 2*ui.ScreenH)
)

// playUntilBack starts info's game for every app, checks each one's screen
// size in the match, then has the host leave and checks it back in the lobby.
func playUntilBack(t *testing.T, info game.Info, want image.Point, apps ...*App) {
	t.Helper()
	host := apps[0]
	chooseGame(t, host, info)
	choose(t, host, LobbyStart)
	run(t, 5*time.Second, info.Name+" starts for everyone", func() bool {
		for _, a := range apps {
			if !a.inMatch() {
				return false
			}
		}
		return true
	}, apps...)
	for _, a := range apps {
		if got := sizeOf(a); got != want {
			t.Errorf("%s in a match of %s: screen %v, want %v", a.settings.Name, info.Name, got, want)
		}
	}
	leaveMatch(t, host) // a real-time host takes the match with them
	run(t, 3*time.Second, "everyone back in the lobby", func() bool {
		for _, a := range apps {
			if a.inMatch() || a.room.State().Match != nil {
				return false
			}
		}
		return true
	}, apps...)
	for _, a := range apps {
		if got := sizeOf(a); got != at1x {
			t.Errorf("%s back from %s: screen %v, want %v", a.settings.Name, info.Name, got, at1x)
		}
	}
}

// TestTheScreenGrowsOnlyForADetailedMatch: the app's screen is 768x432
// everywhere but in a match whose view asks for more.
func TestTheScreenGrowsOnlyForADetailedMatch(t *testing.T) {
	apps := party(t, "Host", "Bea")
	for _, a := range apps {
		if got := sizeOf(a); got != at1x {
			t.Errorf("%s in the lobby: screen %v, want %v", a.settings.Name, got, at1x)
		}
	}
	ball, ok := shell.Lookup("dodgeball")
	if !ok {
		t.Fatal("dodgeball is not registered")
	}
	playUntilBack(t, stillInfo, at1x, apps...)
	playUntilBack(t, ball.Info, at1x, apps...)
	playUntilBack(t, sharpInfo, at2x, apps...)
}

// recorder is a screen that keeps every image it is drawn on.
type recorder struct {
	screen
	drawn []*ebiten.Image
}

func (r *recorder) draw(a *App, dst *ebiten.Image) {
	r.drawn = append(r.drawn, dst)
	r.screen.draw(a, dst)
}

// drawOnce draws a frame of a on a screen of size and reports what its
// current screen (the lobby) was drawn on.
func drawOnce(t *testing.T, a *App, size image.Point) (dst *ebiten.Image, drawn []*ebiten.Image) {
	t.Helper()
	r := &recorder{screen: a.screen}
	a.screen = r
	defer func() { a.screen = r.screen }()
	dst = ebiten.NewImage(size.X, size.Y)
	a.Draw(dst)
	return dst, r.drawn
}

// TestTheFrameAfterADetailedMatchEnds: Ebitengine asks Layout before
// Update, so the frame in which a detailed match ends is still drawn on the
// larger screen. The lobby must fill it at its full size, through a 1x
// layer scaled up, never as a quarter-size copy in the top-left; the next
// frame is back to 768x432, drawn on the screen itself.
func TestTheFrameAfterADetailedMatchEnds(t *testing.T) {
	a := newApp(t, nil)
	typeName(t, a, "Solo")
	choose(t, a, HomeCreate)
	chooseGame(t, a, sharpInfo)
	choose(t, a, LobbyStart)
	run(t, 5*time.Second, "the sharp match", a.inMatch, a)
	big := ebiten.NewImage(at2x.X, at2x.Y)
	a.tab = true // the Tab cards and a notice over the match, at 2x
	a.say("通知")
	a.Draw(big)
	a.tab = false

	step(t, a, ui.Input{Esc: true})
	step(t, a, ui.Press(ui.Up)) // 離開對局
	size := sizeOf(a)           // as Ebitengine asks before Update
	if size != at2x {
		t.Fatalf("in the match: screen %v, want %v", size, at2x)
	}
	step(t, a, ui.Press(ui.Confirm)) // alone: the match ends in this Step
	if a.inMatch() {
		t.Fatal("still in the match")
	}
	dst, drawn := drawOnce(t, a, size)
	if len(drawn) != 1 {
		t.Fatalf("the lobby was drawn %d times on the 1536x864 frame, want once", len(drawn))
	}
	if drawn[0] == dst || drawn[0].Bounds() != image.Rect(0, 0, ui.ScreenW, ui.ScreenH) {
		t.Fatalf("the lobby on the 1536x864 frame was drawn on %v (the screen itself: %v), want a 768x432 layer",
			drawn[0].Bounds(), drawn[0] == dst)
	}

	if size = sizeOf(a); size != at1x {
		t.Fatalf("the next frame: screen %v, want %v", size, at1x)
	}
	dst, drawn = drawOnce(t, a, size)
	if len(drawn) != 1 || drawn[0] != dst {
		t.Fatal("at 768x432 the lobby is not drawn on the screen itself")
	}
}
