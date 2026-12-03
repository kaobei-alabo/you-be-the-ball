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
	s.Options = OptionsOf(rules)
	if got := start(t, s).State.State.Rules; got != rules {
		t.Errorf("rules = %+v, want %+v", got, rules)
	}
	s.Options = nil
	if got := start(t, s).State.State.Rules; got != sim.DefaultRules() {
		t.Errorf("no options: rules = %+v, want the defaults", got)
	}
	s.Options = game.Options{OptBallSpeed: 999}
	if got := start(t, s).State.State.Rules; got != sim.DefaultRules() {
		t.Errorf("a choice it does not have: rules = %+v, want the defaults", got)
	}
}

func TestOptionsAreValidAndDefaultToNormal(t *testing.T) {
	if err := Info.Validate(); err != nil {
		t.Fatal(err)
	}
	o := Info.Resolve(nil)
	if RulesOf(o) != sim.DefaultRules() || o[OptDifficulty] != int(sim.DiffNormal) {
		t.Errorf("defaults %v are %+v, want 普通", o, RulesOf(o))
	}
	for _, d := range []sim.Difficulty{sim.DiffEasy, sim.DiffNormal, sim.DiffHard} {
		if got := RulesOf(OptionsOf(sim.Preset(d))); got != sim.Preset(d) {
			t.Errorf("difficulty %d: %+v round-trips to %+v", d, sim.Preset(d), got)
		}
	}
}

// TestADifficultySetsItsSpeeds: picking 困難 sets its speeds; a speed set by
// hand makes it 自訂, and setting it back names the difficulty again.
func TestADifficultySetsItsSpeeds(t *testing.T) {
	g := newGame(t)
	o, err := Info.Set(nil, OptDifficulty, int(sim.DiffHard), g)
	if err != nil {
		t.Fatal(err)
	}
	if RulesOf(o) != sim.Preset(sim.DiffHard) {
		t.Errorf("困難 is %+v, want %+v", RulesOf(o), sim.Preset(sim.DiffHard))
	}
	hard := o[OptBallSpeed]
	if o, err = Info.Set(o, OptBallSpeed, hard+1, g); err != nil {
		t.Fatal(err)
	}
	if o[OptDifficulty] != int(sim.DiffCustom) {
		t.Errorf("a faster ball is difficulty %d, want 自訂", o[OptDifficulty])
	}
	if o, err = Info.Set(o, OptBallSpeed, hard, g); err != nil {
		t.Fatal(err)
	}
	if o[OptDifficulty] != int(sim.DiffHard) {
		t.Errorf("back to its speed is difficulty %d, want 困難", o[OptDifficulty])
	}
	custom, err := Info.Set(o, OptDifficulty, int(sim.DiffCustom), g)
	if err != nil {
		t.Fatal(err)
	}
	if RulesOf(custom) != RulesOf(o) {
		t.Errorf("自訂 changed the speeds: %+v, want %+v", RulesOf(custom), RulesOf(o))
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
