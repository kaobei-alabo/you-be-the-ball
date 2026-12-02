package rules

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

func newGame(t *testing.T) Game {
	t.Helper()
	g, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// setup is gametest.Setup with the players' picked characters.
func setup(looks []string, bots int) game.MatchSetup {
	names := make([]string, len(looks))
	for i := range looks {
		names[i] = string(rune('a' + i))
	}
	s := gametest.Setup(Info.ID, names, bots)
	for i, l := range looks {
		s.Seats[i].Look = characters.SeatLook(l)
	}
	return s
}

func start(t *testing.T, s game.MatchSetup) *gametest.Realtime[View, Input, sim.Event] {
	t.Helper()
	r := gametest.NewRealtime[View, Input, sim.Event](t, newGame(t), s)
	r.Step(nil)
	return r
}

func TestInfoFitsTheCast(t *testing.T) {
	if err := Info.Validate(); err != nil {
		t.Fatal(err)
	}
	cast, err := characters.Load()
	if err != nil {
		t.Fatal(err)
	}
	if Info.MaxPlayers != len(cast) {
		t.Errorf("MaxPlayers = %d, want one seat per character (%d)", Info.MaxPlayers, len(cast))
	}
}

func TestPlayersPlayTheCharacterTheyPicked(t *testing.T) {
	r := start(t, setup([]string{"mia", "ziv"}, 0))
	if got := r.State.Chars[:2]; !slices.Equal(got, []string{"mia", "ziv"}) {
		t.Errorf("seats play %v, want [mia ziv]", got)
	}
}

// TestEveryoneIsSomeoneElse: a character is never played twice; a player
// without a free pick, and every computer seat, gets one nobody plays
// [spec Q15]. The boss is always the computer's, after the seats.
func TestEveryoneIsSomeoneElse(t *testing.T) {
	r := start(t, setup([]string{"ziv", "ziv", "nobody", ""}, 3))
	v := r.State
	if len(v.Chars) != 8 || len(v.Seats) != 8 || len(v.State.Actors) != 8 {
		t.Fatalf("%d characters, %d seats, %d actors; want 7 seats and the boss", len(v.Chars), len(v.Seats), len(v.State.Actors))
	}
	if v.Chars[0] != "ziv" {
		t.Errorf("seat 0 plays %s, want its pick ziv", v.Chars[0])
	}
	seen := map[string]bool{}
	for i, c := range v.Chars {
		if seen[c] {
			t.Errorf("%s is played twice: %v", c, v.Chars)
		}
		seen[c] = true
		if i < 7 && v.Seats[i] != game.SeatID(i) {
			t.Errorf("actor %d is seat %d, want %d", i, v.Seats[i], i)
		}
	}
	if boss := len(v.Chars) - 1; v.Chars[boss] != "moataz" || v.Seats[boss] != NoSeat || v.State.Actors[boss].Role != sim.RoleBoss {
		t.Errorf("last actor = %s seat %d, want the boss moataz with no seat", v.Chars[boss], v.Seats[boss])
	}
}

func TestAComputerSeatKeepsTheCharacterTheRoomGaveIt(t *testing.T) {
	s := setup([]string{"mia"}, 2)
	s.Seats[2].Look = characters.SeatLook("ted")
	if got := start(t, s).State.Chars[2]; got != "ted" {
		t.Errorf("computer seat 2 plays %s, want ted", got)
	}
}

func TestTheComputersCharactersDependOnTheSeedOnly(t *testing.T) {
	a := start(t, setup([]string{"mia"}, 5)).State.Chars
	b := start(t, setup([]string{"mia"}, 5)).State.Chars
	if !slices.Equal(a, b) {
		t.Errorf("same setup, different casts: %v and %v", a, b)
	}
}

func TestMoreSeatsThanCharactersIsRefused(t *testing.T) {
	s := setup([]string{"mia"}, Info.MaxPlayers)
	if _, err := newGame(t).NewMatch(s); err == nil {
		t.Errorf("%d seats started; want an error", len(s.Seats))
	}
}

func TestOptionsSetTheRules(t *testing.T) {
	rules := sim.DefaultRules()
	rules.BallSpeed++
	s := setup([]string{"mia"}, 1)
	s.Options = Options{Rules: rules}.Encode()
	if got := start(t, s).State.State.Rules; got != rules {
		t.Errorf("rules = %+v, want %+v", got, rules)
	}
	s.Options = []byte("{")
	if _, err := newGame(t).NewMatch(s); err == nil {
		t.Error("bad options started; want an error")
	}
}

func TestHeldKeysMoveTheSeatsActor(t *testing.T) {
	r := start(t, setup([]string{"mia", "ziv"}, 0))
	x := r.State.State.Actors[1].Pos.X
	r.Run(30, func(int) map[game.SeatID]Input { return map[game.SeatID]Input{1: {Right: true}} })
	if got := r.State.State.Actors[1].Pos.X; got <= x {
		t.Errorf("seat 1 held → but its actor went from x %.1f to %.1f", x, got)
	}
}

// TestTheComputerPlaysAnAwaySeat: a player whose link dropped is played by
// the computer until they are back [spec D14].
func TestTheComputerPlaysAnAwaySeat(t *testing.T) {
	r := start(t, setup([]string{"mia", "ziv"}, 0))
	m := r.Match.(*match)
	if m.human(1) == nil {
		t.Fatal("seat 1 is not played by its player at the start")
	}
	r.Match.Away(1)
	if m.human(1) != nil {
		t.Error("an away seat still follows its player's keys")
	}
	r.Match.Back(1)
	if m.human(1) == nil {
		t.Error("a seat that is back does not follow its player's keys")
	}
	x := r.State.State.Actors[1].Pos.X
	r.Run(30, func(int) map[game.SeatID]Input { return map[game.SeatID]Input{1: {Right: true}} })
	if got := r.State.State.Actors[1].Pos.X; got <= x {
		t.Errorf("after coming back, → moved the actor from x %.1f to %.1f", x, got)
	}
}

func TestAMatchPlaysToTheEnd(t *testing.T) {
	r := start(t, setup([]string{"mia"}, 3))
	if done, _ := r.Match.Over(); done {
		t.Fatal("over at the start")
	}
	raw := r.RunUntilOver(sim.TPS*60*5, nil) // the player stands still
	var res Result
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("result %q: %v", raw, err)
	}
	if res.Winner != WinnerInner && res.Winner != WinnerOuter {
		t.Errorf("winner %q", res.Winner)
	}
	if got := len(res.Survivors) + len(res.Out); got != 4 {
		t.Errorf("%d survivors and %d out, want the 4 players", len(res.Survivors), len(res.Out))
	}
	if r.State.State.Phase != sim.PhaseOver {
		t.Errorf("phase %d, want over", r.State.State.Phase)
	}
}
