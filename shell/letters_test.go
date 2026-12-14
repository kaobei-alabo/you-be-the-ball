package shell

import (
	"net"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// letterView counts the J presses and held frames it is handed.
type letterView struct{ presses, holds int }

func (v *letterView) Update(in ui.Input) error {
	if in.Letter('j') {
		v.presses++
	}
	if in.HoldsLetter('j') {
		v.holds++
	}
	return nil
}
func (v *letterView) Draw(*ebiten.Image) {}

// A J held while choosing 繼續 is the menu's, as an Enter is: the game sees
// it only once it is let go and pressed again.
func TestALetterTheMenuWasOpenWithNeverReachesTheGame(t *testing.T) {
	v := &letterView{}
	g := Turn(game.Info{ID: "letter", Name: "Letter", Version: "1", MinPlayers: 1, MaxPlayers: 2, Mode: game.Turn}, tally{},
		func(Match, TurnPlay) (TurnView, error) { return v, nil })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	sc, err := HostMatch(g, Loopback(ln), game.MatchSetup{Game: "letter", Seats: []game.Seat{{ID: 0, Peer: "mia", Name: "Mia"}}})
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	held := ui.Input{}
	held.LettersHeld[9] = true // J
	choose := ui.Press(ui.Confirm)
	choose.LettersHeld[9] = true
	_ = sc.Update(ui.Input{Esc: true})
	_ = sc.Update(held)
	_ = sc.Update(choose) // 繼續, J still down
	_ = sc.Update(held)
	_ = sc.Update(held)
	if sc.MenuOpen() || v.presses != 0 || v.holds != 0 {
		t.Fatalf("menu open %v; the game saw %d J presses, %d frames held", sc.MenuOpen(), v.presses, v.holds)
	}
	_ = sc.Update(ui.Input{}) // let go
	_ = sc.Update(ui.PressLetter('J'))
	_ = sc.Update(ui.Input{})
	if v.presses != 1 || v.holds != 1 {
		t.Fatalf("after letting go, the game saw %d J presses and %d frames held, want 1 and 1", v.presses, v.holds)
	}
}

// seen is what a dodgeball-style view read in one frame: the keys held.
type seen struct{ up, fire, q bool }

// holdView reads held keys as dodgeball does and keeps every frame's.
type holdView struct{ frames []seen }

func (v *holdView) Input(in ui.Input) dashKeys {
	v.frames = append(v.frames, seen{in.Holds(ui.Up), in.Holds(ui.Confirm), in.HoldsLetter('q')})
	return dashKeys{}
}
func (v *holdView) Update([]int, []string) {}
func (v *holdView) Draw(*ebiten.Image)     {}

// keysHeld is an Input with the actions held (not pressed this frame) and,
// if q, the letter Q held too.
func keysHeld(q bool, as ...ui.Action) ui.Input {
	var in ui.Input
	for _, a := range as {
		in.Held[a] = true
	}
	in.LettersHeld[16] = q
	return in
}

// wHeld is in with W also held, as a real keyboard gives it: Read marks the
// Up Action and the letter W both, since it fills the letters for every key
// A..Z.
func wHeld(in ui.Input) ui.Input {
	in.Held[ui.Up] = true
	in.LettersHeld['w'-'a'] = true
	return in
}

// After 繼續, held Up and Confirm are withheld until every key is let go,
// exactly as before letters were read; only a held letter that is not an
// Action (Q) now keeps them withheld a little longer.
func TestActionKeysAfterTheMenuAreAsBefore(t *testing.T) {
	choose := ui.Press(ui.Confirm)
	choose.Held[ui.Up] = true
	none, up := seen{}, seen{up: true}
	for _, c := range []struct {
		name  string
		after []ui.Input // the frames after 繼續
		want  []seen     // what the game read in each
	}{
		{"held Up and Confirm, let go, then Up",
			[]ui.Input{keysHeld(false, ui.Up, ui.Confirm), keysHeld(false, ui.Up), {}, keysHeld(false, ui.Up), keysHeld(false, ui.Up, ui.Confirm)},
			[]seen{none, none, none, up, {up: true, fire: true}}},
		{"W held as Up, let go, then W",
			[]ui.Input{wHeld(ui.Input{}), {}, wHeld(ui.Input{})},
			[]seen{none, none, up}},
		{"Q held too: still withheld until Q is let go",
			[]ui.Input{keysHeld(true, ui.Up), keysHeld(true), keysHeld(true, ui.Up), keysHeld(false, ui.Up), {}, keysHeld(true, ui.Up)},
			[]seen{none, none, none, none, none, {up: true, q: true}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := &holdView{}
			g := Realtime(dashInfo, game.RealtimeGame[[]int, dashKeys, string](dash{}), func(Match) (RealtimeView[[]int, dashKeys, string], error) {
				return v, nil
			})
			alone := game.MatchSetup{Game: "dash", Seats: []game.Seat{{ID: 0, Peer: "mia", Name: "Mia"}, {ID: 1, Bot: true}}}
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			sc, err := HostMatch(g, Loopback(ln), alone)
			if err != nil {
				t.Fatal(err)
			}
			defer sc.Close()
			_ = sc.Update(ui.Input{Esc: true})
			_ = sc.Update(choose) // 繼續, Up still down
			if sc.MenuOpen() {
				t.Fatal("繼續 left the menu open")
			}
			if !slices.Equal(v.frames, []seen{none}) {
				t.Fatalf("the frame that closed the menu read %+v, want nothing", v.frames)
			}
			v.frames = nil
			for _, in := range c.after {
				_ = sc.Update(in)
			}
			if !slices.Equal(v.frames, c.want) {
				t.Fatalf("the game read %+v, want %+v", v.frames, c.want)
			}
		})
	}
}
