package room

import (
	"strconv"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// dealer starts with one card per seat, so its first state needs the seats.
type dealer struct{}

func (dealer) Initial() []byte { panic("a Starter's Initial must not be used") }
func (dealer) Start(s game.MatchSetup) ([]byte, error) {
	return []byte(strconv.Itoa(len(s.Seats)) + " hands, seed " + strconv.FormatUint(s.Seed, 10)), nil
}
func (dealer) Decide(_ []byte, _ string, cmd []byte) ([]byte, error) { return cmd, nil }
func (dealer) Apply(state, _ []byte) ([]byte, error)                 { return state, nil }

func starterSetup(match *game.MatchSetup) Setup {
	return Setup{ID: "r1", Players: 2, Created: time.Now(), Expires: time.Now().Add(time.Hour),
		Roster: []Member{{Peer: "mia"}, {Peer: "ziv"}}, Match: match}
}

func TestAStarterBeginsFromTheMatchSetup(t *testing.T) {
	m := &game.MatchSetup{Game: "cards", Seed: 7, Seats: []game.Seat{
		{ID: 0, Peer: "mia"}, {ID: 1, Bot: true}, {ID: 2, Peer: "ziv"}}}
	st, err := NewState(starterSetup(m), dealer{})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(st.View()); got != "3 hands, seed 7" {
		t.Fatal("started as", got)
	}
	snap, err := st.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	back, err := Restore(snap, dealer{})
	if err != nil {
		t.Fatal(err)
	}
	if back.Setup().Match == nil || back.Setup().Match.Seed != 7 {
		t.Fatal("the match setup did not survive a snapshot:", back.Setup().Match)
	}
}

// TestAStarterWithoutAMatchSetupSeatsTheRoster: a room started the old way
// (Ziv's lobby) still tells a Starter who plays, from the roster.
func TestAStarterWithoutAMatchSetupSeatsTheRoster(t *testing.T) {
	st, err := NewState(starterSetup(nil), dealer{})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(st.View()); got != "2 hands, seed 0" {
		t.Fatal("started as", got)
	}
}

func TestAMatchSetupMustSeatTheRoster(t *testing.T) {
	for name, m := range map[string]*game.MatchSetup{
		"another player": {Game: "cards", Seats: []game.Seat{{ID: 0, Peer: "mia"}, {ID: 1, Peer: "ban"}}},
		"one missing":    {Game: "cards", Seats: []game.Seat{{ID: 0, Peer: "mia"}}},
		"invalid":        {Game: "", Seats: []game.Seat{{ID: 0, Peer: "mia"}, {ID: 1, Peer: "ziv"}}},
	} {
		if _, err := NewState(starterSetup(m), dealer{}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
