package session

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

var cast = []string{"champion", "ziv", "ted", "mia"}

var games = map[string]game.Info{
	"ball": {ID: "ball", Name: "Ball", Version: "1", MinPlayers: 3, MaxPlayers: 4, Bots: true, Mode: game.Realtime,
		Options: []game.Option{{Key: "speed", Label: "Speed", Choices: []string{"slow", "normal", "fast"}, Default: 1}}},
	"cards": {ID: "cards", Name: "Cards", Version: "1", MinPlayers: 2, MaxPlayers: 3, Mode: game.Turn},
}

func findGame(id string) (game.Info, bool) { g, ok := games[id]; return g, ok }

// table is a room's state played through its rules, as the host would:
// Decide on the host's rules, Apply everywhere.
type table struct {
	t     *testing.T
	host  *rules
	state []byte
}

func newTable(t *testing.T, host string) *table {
	r := &rules{me: host, cast: cast, games: findGame}
	st, err := r.Start(game.MatchSetup{Seats: []game.Seat{{Peer: host}}})
	if err != nil {
		t.Fatal(err)
	}
	return &table{t: t, host: r, state: st}
}

func (tb *table) do(actor string, c Command) error {
	tb.t.Helper()
	b, _ := json.Marshal(c)
	ev, err := tb.host.Decide(tb.state, actor, b)
	if err != nil {
		return err
	}
	// Any member's rules apply it the same: Apply does not use me.
	next, err := (&rules{me: "someone else", cast: cast, games: findGame}).Apply(tb.state, ev)
	if err != nil {
		tb.t.Fatal(err)
	}
	tb.state = next
	return nil
}

func (tb *table) must(actor string, c Command) {
	tb.t.Helper()
	if err := tb.do(actor, c); err != nil {
		tb.t.Fatalf("%s %s: %v", actor, c.Op, err)
	}
}

func (tb *table) s() State {
	s, err := decode(tb.state)
	if err != nil {
		tb.t.Fatal(err)
	}
	return s
}

func join(name, char string) Command { return Command{Op: OpJoin, Name: name, Char: char} }

func TestMembersAreInTheOrderTheyJoined(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", "mia"))
	tb.must("b", join("Bea", "ted"))
	tb.must("c", join("Cy", "ziv"))
	var got []string
	for _, m := range tb.s().Members {
		got = append(got, m.Peer+"/"+m.Char)
	}
	if !slices.Equal(got, []string{"h/mia", "b/ted", "c/ziv"}) {
		t.Fatal(got)
	}
	if tb.s().Host != "h" {
		t.Error("the creator hosts")
	}
}

func TestATakenCharacterIsSwappedForTheFirstFreeOne(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", "champion"))
	tb.must("b", join("Bea", "champion"))
	m, _ := tb.s().Member("b")
	if m.Char != "ziv" || m.Want != "champion" {
		t.Fatalf("got %q wanting %q; want ziv, having asked for champion", m.Char, m.Want)
	}
	// The character freed later is not given back by itself [spec Q15].
	tb.must("h", Command{Op: OpLeave})
	if m, _ := tb.s().Member("b"); m.Char != "ziv" {
		t.Error("swapped back by itself")
	}
	tb.must("b", Command{Op: OpChar, Char: "champion"})
	if m, _ := tb.s().Member("b"); m.Char != "champion" || m.Want != "" {
		t.Errorf("asked again: %+v", m)
	}
	tb.must("c", join("Cy", "nobody-by-this-name"))
	if m, _ := tb.s().Member("c"); m.Char != "ziv" {
		t.Errorf("an unknown character gives the first free one, got %q", m.Char)
	}
}

func TestTheRoomHoldsNoMoreThanTheCast(t *testing.T) {
	tb := newTable(t, "h")
	for _, p := range []string{"h", "b", "c", "d"} {
		tb.must(p, join(p, ""))
	}
	if err := tb.do("e", join("e", "")); !errors.Is(err, ErrFull) {
		t.Fatalf("a fifth: %v", err)
	}
	tb.must("b", join("Bea again", "")) // a member changing their name is not a newcomer
}

func TestAKickedPlayerCannotComeBack(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", ""))
	tb.must("b", join("Bea", ""))
	if err := tb.do("b", Command{Op: OpKick, Peer: "h"}); !errors.Is(err, ErrNotHost) {
		t.Fatalf("a guest kicking: %v", err)
	}
	tb.must("h", Command{Op: OpKick, Peer: "b"})
	if _, ok := tb.s().Member("b"); ok {
		t.Fatal("still in the room")
	}
	if err := tb.do("b", join("Bea", "")); !errors.Is(err, ErrBanned) {
		t.Fatalf("coming back: %v", err)
	}
}

func TestOnlyTheHostRunsTheRoom(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", ""))
	tb.must("b", join("Bea", ""))
	for _, c := range []Command{{Op: OpGame, Game: "ball"}, {Op: OpPick, Peers: []string{"b"}}, {Op: OpBots, Bots: 1},
		{Op: OpStart}, {Op: OpAway, Peer: "h"}, {Op: OpHost}} {
		if err := tb.do("b", c); !errors.Is(err, ErrNotHost) {
			t.Errorf("guest %s: %v", c.Op, err)
		}
	}
}

func TestAStartedMatchHasTheHostFirstAndTheComputerFillsIn(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", "ted"))
	tb.must("b", join("Bea", "champion"))
	tb.must("h", Command{Op: OpGame, Game: "ball", Options: game.Options{"speed": 2}})
	tb.must("h", Command{Op: OpStart})
	s := tb.s()
	if s.Match == nil || s.Match.Host != "h" {
		t.Fatal("no match", s.Match)
	}
	seats := s.Match.Setup.Seats
	if len(seats) != 3 || seats[0].Peer != "h" || seats[1].Peer != "b" || !seats[2].Bot {
		t.Fatalf("seats %+v: two players and a computer for the three the game needs", seats)
	}
	if string(seats[0].Look) != "ted" || string(seats[1].Look) != "champion" || string(seats[2].Look) != "ziv" {
		t.Errorf("looks %s %s %s; a computer seat gets a character nobody in the room has", seats[0].Look, seats[1].Look, seats[2].Look)
	}
	if s.Match.Setup.Options["speed"] != 2 || s.Match.Setup.Game != "ball" {
		t.Errorf("setup %+v", s.Match.Setup)
	}
	if err := tb.do("b", Command{Op: OpChar, Char: "mia"}); !errors.Is(err, ErrInMatch) {
		t.Errorf("a player changing character mid-match: %v", err)
	}
	tb.must("h", Command{Op: OpEnd, Result: []byte("won")})
	if s := tb.s(); s.Match != nil || s.Last == nil || string(s.Last.Result) != "won" {
		t.Errorf("after the end: %+v %+v", s.Match, s.Last)
	}
}

func TestAGameWithoutComputersNeedsEnoughPlayers(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", ""))
	tb.must("h", Command{Op: OpGame, Game: "cards"})
	if err := tb.do("h", Command{Op: OpStart}); !errors.Is(err, ErrPlayers) {
		t.Fatalf("alone at cards: %v", err)
	}
	for _, p := range []string{"b", "c", "d"} {
		tb.must(p, join(p, ""))
	}
	tb.must("h", Command{Op: OpStart})
	if n := len(tb.s().Match.Setup.Seats); n != 3 {
		t.Errorf("%d seats; the first three to join play", n)
	}
}

func TestTheHostPicksWhoPlays(t *testing.T) {
	tb := newTable(t, "h")
	for _, p := range []string{"h", "b", "c", "d"} {
		tb.must(p, join(p, ""))
	}
	tb.must("h", Command{Op: OpGame, Game: "cards"})
	tb.must("h", Command{Op: OpPick, Peers: []string{"d", "h"}})
	tb.must("h", Command{Op: OpStart})
	var got []string
	for _, s := range tb.s().Match.Setup.Seats {
		got = append(got, s.Peer)
	}
	if !slices.Equal(got, []string{"h", "d"}) {
		t.Errorf("seats %v", got)
	}
	tb.must("h", Command{Op: OpEnd})
	tb.must("h", Command{Op: OpPick, Peers: []string{"b", "c"}})
	if err := tb.do("h", Command{Op: OpStart}); !errors.Is(err, ErrHostPlays) {
		t.Errorf("without the host: %v", err)
	}
}

func TestAnAwayMemberIsReleasedOnlyWhileAway(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", ""))
	tb.must("b", join("Bea", "mia"))
	tb.must("h", Command{Op: OpRelease, Peer: "b"})
	if _, ok := tb.s().Member("b"); !ok {
		t.Fatal("released while here")
	}
	tb.must("h", Command{Op: OpAway, Peer: "b"})
	if order(tb.state)[0] != "h" || len(order(tb.state)) != 1 {
		t.Errorf("order %v: an away member does not take over", order(tb.state))
	}
	tb.must("h", Command{Op: OpRelease, Peer: "b"})
	if _, ok := tb.s().Member("b"); ok {
		t.Fatal("not released")
	}
	tb.must("c", join("Cy", "mia"))
	if m, _ := tb.s().Member("c"); m.Char != "mia" {
		t.Error("the released member's character is free again")
	}
}

func TestDecidingTheSameStartTwiceRollsADifferentSeed(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", ""))
	tb.must("h", Command{Op: OpGame, Game: "ball"})
	b, _ := json.Marshal(Command{Op: OpStart})
	e1, err1 := tb.host.Decide(tb.state, "h", b)
	e2, err2 := tb.host.Decide(tb.state, "h", b)
	if err1 != nil || err2 != nil || string(e1) == string(e2) {
		t.Error("the host rolls the seed in Decide and writes it in the event")
	}
}

func TestAPlayerOfTheMatchMayEndItButNotSomeoneElse(t *testing.T) {
	tb := newTable(t, "h")
	for _, p := range []string{"h", "b", "c", "d"} {
		tb.must(p, join(p, ""))
	}
	tb.must("h", Command{Op: OpGame, Game: "cards"})
	tb.must("h", Command{Op: OpPick, Peers: []string{"h", "b"}})
	tb.must("h", Command{Op: OpStart})
	if err := tb.do("c", Command{Op: OpEnd}); !errors.Is(err, ErrNotHost) {
		t.Errorf("a watcher ending it: %v", err)
	}
	tb.must("b", Command{Op: OpEnd, Result: []byte("b won")})
	if err := tb.do("h", Command{Op: OpEnd}); !errors.Is(err, ErrNoMatch) {
		t.Errorf("ending it twice: %v", err)
	}
}

func TestAMatchEveryPlayerLeftIsOver(t *testing.T) {
	tb := newTable(t, "h")
	for _, p := range []string{"h", "b", "c"} {
		tb.must(p, join(p, ""))
	}
	tb.must("h", Command{Op: OpGame, Game: "cards"})
	tb.must("h", Command{Op: OpStart})
	tb.must("h", Command{Op: OpQuit})
	if m := tb.s().Match; m == nil || m.Plays("h") || !m.Plays("b") {
		t.Fatalf("after the host quit: %+v", m)
	}
	tb.must("h", Command{Op: OpChar, Char: "mia"}) // no longer playing: may change
	if err := tb.do("h", Command{Op: OpQuit}); !errors.Is(err, ErrNoMatch) {
		t.Errorf("quitting twice: %v", err)
	}
	tb.must("b", Command{Op: OpQuit})
	tb.must("c", Command{Op: OpLeave}) // leaving the room leaves the match too
	if s := tb.s(); s.Match != nil || s.Last == nil || s.Last.Game != "cards" {
		t.Fatalf("everyone left, yet %+v, last %+v", s.Match, s.Last)
	}
}

func TestComputerSeatsDoNotKeepAMatchGoing(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("h", ""))
	tb.must("h", Command{Op: OpGame, Game: "ball"}) // the computer fills two seats
	tb.must("h", Command{Op: OpStart})
	tb.must("h", Command{Op: OpQuit})
	if tb.s().Match != nil {
		t.Fatal("only the computer is left, yet the match goes on")
	}
}

// TestTheHostSetsTheGamesOptions: only the host, not mid-match; everyone
// gets the same complete set, and who plays stays picked [spec Q17].
func TestTheHostSetsTheGamesOptions(t *testing.T) {
	tb := newTable(t, "h")
	tb.must("h", join("Host", ""))
	tb.must("b", join("Bea", ""))
	if err := tb.do("h", Command{Op: OpOptions, Options: game.Options{"speed": 2}}); !errors.Is(err, ErrNoGame) {
		t.Errorf("options before a game: %v", err)
	}
	tb.must("h", Command{Op: OpGame, Game: "ball"})
	if got := tb.s().Options; got["speed"] != 1 || len(got) != 1 {
		t.Errorf("a game chosen without options has %v, want the defaults", got)
	}
	tb.must("h", Command{Op: OpPick, Peers: []string{"h"}})
	tb.must("h", Command{Op: OpOptions, Options: game.Options{"speed": 2, "colour": 4}})
	s := tb.s()
	if s.Options["speed"] != 2 || len(s.Options) != 1 {
		t.Errorf("options %v: the speed set and nothing the game does not have", s.Options)
	}
	if !slices.Equal(s.Picked, []string{"h"}) {
		t.Errorf("picked %v after the options changed, want [h]", s.Picked)
	}
	tb.must("h", Command{Op: OpOptions, Options: game.Options{"speed": 9}})
	if got := tb.s().Options["speed"]; got != 1 {
		t.Errorf("a choice it does not have: speed %d, want the default", got)
	}
	if err := tb.do("b", Command{Op: OpOptions, Options: game.Options{"speed": 0}}); !errors.Is(err, ErrNotHost) {
		t.Errorf("a guest setting options: %v", err)
	}
	tb.must("h", Command{Op: OpBots, Bots: 2})
	tb.must("h", Command{Op: OpStart})
	if err := tb.do("h", Command{Op: OpOptions, Options: game.Options{"speed": 0}}); !errors.Is(err, ErrInMatch) {
		t.Errorf("options mid-match: %v", err)
	}
}

// teams are games of two even teams, and one like them that does not mind
// the count; the cast is big enough for a room of seven.
var teams = map[string]game.Info{
	"brawl": {ID: "brawl", Name: "Brawl", Version: "1", MinPlayers: 2, MaxPlayers: 6, PlayerStep: 2, Mode: game.Realtime},
	"crowd": {ID: "crowd", Name: "Crowd", Version: "1", MinPlayers: 2, MaxPlayers: 6, Mode: game.Realtime},
}

// teamTable is a room of n members, h hosting, with id chosen.
func teamTable(t *testing.T, n int, id string) *table {
	t.Helper()
	peers := []string{"h", "b", "c", "d", "e", "f", "g"}[:n]
	r := &rules{me: "h", cast: []string{"c0", "c1", "c2", "c3", "c4", "c5", "c6", "c7"}, games: func(id string) (game.Info, bool) {
		g, ok := teams[id]
		return g, ok
	}}
	st, err := r.Start(game.MatchSetup{Seats: []game.Seat{{Peer: "h"}}})
	if err != nil {
		t.Fatal(err)
	}
	tb := &table{t: t, host: r, state: st}
	for _, p := range peers {
		tb.must(p, join(p, ""))
	}
	tb.must("h", Command{Op: OpGame, Game: id})
	return tb
}

func TestAGameOfEvenTeamsStartsOnlyWithAnEvenCount(t *testing.T) {
	for name, c := range map[string]struct {
		game    string
		members int
		picked  []string
		want    error
		seats   []string // who plays, when it starts
	}{
		"2 present":           {game: "brawl", members: 2, seats: []string{"h", "b"}},
		"4 present":           {game: "brawl", members: 4, seats: []string{"h", "b", "c", "d"}},
		"6 present":           {game: "brawl", members: 6, seats: []string{"h", "b", "c", "d", "e", "f"}},
		"7 present, unpicked": {game: "brawl", members: 7, seats: []string{"h", "b", "c", "d", "e", "f"}},
		"7 picked":            {game: "brawl", members: 7, picked: []string{"h", "b", "c", "d", "e", "f", "g"}, want: ErrPlayers},
		"3 picked":            {game: "brawl", members: 7, picked: []string{"h", "c", "e"}, want: ErrPlayerStep},
		"5 picked":            {game: "brawl", members: 7, picked: []string{"h", "b", "d", "f", "g"}, want: ErrPlayerStep},
		"3 present":           {game: "brawl", members: 3, want: ErrPlayerStep},
		"5 present":           {game: "brawl", members: 5, want: ErrPlayerStep},
		"3 without a step":    {game: "crowd", members: 3, seats: []string{"h", "b", "c"}},
	} {
		t.Run(name, func(t *testing.T) {
			tb := teamTable(t, c.members, c.game)
			if c.picked != nil {
				tb.must("h", Command{Op: OpPick, Peers: c.picked})
			}
			err := tb.do("h", Command{Op: OpStart})
			if !errors.Is(err, c.want) {
				t.Fatalf("start: %v, want %v", err, c.want)
			}
			if c.want != nil {
				if tb.s().Match != nil {
					t.Error("started anyway")
				}
				return
			}
			var got []string
			for _, s := range tb.s().Match.Setup.Seats {
				got = append(got, s.Peer)
			}
			if !slices.Equal(got, c.seats) {
				t.Errorf("seats %v, want %v", got, c.seats)
			}
		})
	}
}
