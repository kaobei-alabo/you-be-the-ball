package screen

import (
	"encoding/json"
	"net"
	"reflect"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// resources is Load without the sound, which tests do not need.
func resources(t *testing.T) *Resources {
	t.Helper()
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	a, err := art.Load(chars)
	if err != nil {
		t.Fatal(err)
	}
	return &Resources{Chars: chars, Art: a}
}

// setup is two players (mia, ziv) and bots computer seats.
func setup(bots int) game.MatchSetup {
	s := gametest.Setup(rules.Info.ID, []string{"a", "b"}, bots)
	s.Seats[0].Look, s.Seats[1].Look = characters.SeatLook("mia"), characters.SeatLook("ziv")
	return s
}

// firstPicture is the match's first frame, as the host sends it.
func firstPicture(t *testing.T, res *Resources, s game.MatchSetup) rules.View {
	t.Helper()
	r := gametest.NewRealtime[rules.View, rules.Input, rules.Event](t, rules.NewWith(res.Chars), s)
	r.Step(nil)
	return r.State
}

func TestGameIsDodgeball(t *testing.T) {
	if g := Game(resources(t)); !reflect.DeepEqual(g.Info, rules.Info) || g.TPS() != sim.TPS {
		t.Errorf("game %+v at %d TPS", g.Info, g.TPS())
	}
}

func TestPlayersAreLabelledBySeat(t *testing.T) {
	res := resources(t)
	s := setup(2)
	v := New(shell.Match{Setup: s, Me: 1}, res)
	v.Update(firstPicture(t, res, s), nil)
	var got []string
	for _, tag := range v.tags() {
		got = append(got, tag.Label)
		if int(tag.Actor) > 1 {
			t.Errorf("actor %d labelled %s; only the players' are", tag.Actor, tag.Label)
		}
	}
	if !slices.Equal(got, []string{"P1", "P2"}) {
		t.Errorf("labels %v, want [P1 P2]", got)
	}
	if f := v.frame(false); f.Me != 1 {
		t.Errorf("me = actor %d, want seat 1's", f.Me)
	}
}

func TestDrawsTheMatchAndTheResults(t *testing.T) {
	res := resources(t)
	s := setup(1)
	v := New(shell.Match{Setup: s, Me: 0, Host: true}, res)
	dst := ebiten.NewImage(sim.ScreenW, sim.ScreenH)
	v.Draw(dst) // before the first picture
	v.Update(firstPicture(t, res, s), nil)
	if len(v.rnd.Chars) != 4 || v.rnd.Chars[0].ID != "mia" || v.rnd.Chars[3].ID != "moataz" {
		t.Errorf("drawn cast %v, want the match's", v.rnd.Chars)
	}
	v.Draw(dst)
	v.DrawResult(dst, nil)
}

// TestAMatchInTheShell plays dodgeball the way the app does: the shell's
// scene hosts it, ESC opens the menu and, played alone, pauses it, and the
// end shows until the player moves on.
func TestAMatchInTheShell(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a whole match")
	}
	res := resources(t)
	s := gametest.Setup(rules.Info.ID, []string{"a"}, 2) // one player and the computer
	s.Seats[0].Look = characters.SeatLook("mia")
	var shown *View
	g := shell.Realtime[rules.View, rules.Input, rules.Event](rules.Info, rules.NewWith(res.Chars),
		func(m shell.Match) (shell.RealtimeView[rules.View, rules.Input, rules.Event], error) {
			shown = New(m, res)
			return shown, nil
		})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	sc, err := shell.HostMatch(g, shell.Loopback(ln), s)
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	v := func() *View { return shown }

	for range 10 {
		sc.Update(ui.Input{})
	}
	sc.Update(ui.Input{Esc: true}) // alone, the menu pauses the match
	tick := v().shown.State.Tick
	for range 30 {
		sc.Update(ui.Input{})
	}
	if got := v().shown.State.Tick; got != tick {
		t.Fatalf("the menu is open, but the match went from tick %d to %d", tick, got)
	}
	sc.Update(ui.Input{Esc: true}) // close it: everyone counts down, then play
	for range realtime.ResumeSeconds*sim.TPS - 1 {
		sc.Update(ui.Input{})
	}
	if got := v().shown.State.Tick; got != tick {
		t.Fatalf("the match went on during the countdown (tick %d to %d)", tick, got)
	}

	for i := 0; i < sim.TPS*60*5; i++ {
		sc.Update(ui.Input{})
		if v().shown.State.Phase == sim.PhaseOver {
			break
		}
	}
	sc.Update(ui.Input{}) // the shell learns the end
	if _, done := sc.Done(); done {
		t.Fatal("left before the player moved on")
	}
	sc.Update(ui.Press(ui.Confirm))
	out, done := sc.Done()
	if !done || !out.Over {
		t.Fatalf("outcome %+v, done %v; want the end", out, done)
	}
	var r rules.Result
	if err := json.Unmarshal(out.Result, &r); err != nil || r.Winner == "" {
		t.Errorf("result %s: %v", out.Result, err)
	}
}
