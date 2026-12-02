// Package gametest runs a game's rules in a Go test: no screen, no network,
// any number of players [spec P4]. A real-time match is stepped frame by
// frame with chosen inputs; a turn-based game is played move by move the
// way its host plays it, and can check that its moves replay to the same
// state, which the framework relies on [spec D10].
package gametest

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// Setup makes a MatchSetup for game id: the named players in seats 0, 1, …
// then bots computer seats.
func Setup(id string, players []string, bots int) game.MatchSetup {
	s := game.MatchSetup{Game: id, Seed: 1}
	for i, p := range players {
		s.Seats = append(s.Seats, game.Seat{ID: game.SeatID(i), Peer: p, Name: p})
	}
	for range bots {
		s.Seats = append(s.Seats, game.Seat{ID: game.SeatID(len(s.Seats)), Bot: true})
	}
	return s
}

// ---- real-time -------------------------------------------------------------

// Realtime is a real-time match run by a test.
type Realtime[S any, I comparable, E any] struct {
	t     testing.TB
	Match game.RealtimeMatch[S, I, E]
	Setup game.MatchSetup
	State S   // after the last Step
	Seen  []E // every event so far
	Frame int // Steps so far
}

// NewRealtime starts a match of g, failing the test if it cannot.
func NewRealtime[S any, I comparable, E any](t testing.TB, g game.RealtimeGame[S, I, E], setup game.MatchSetup) *Realtime[S, I, E] {
	t.Helper()
	if err := setup.Validate(); err != nil {
		t.Fatal(err)
	}
	m, err := g.NewMatch(setup)
	if err != nil {
		t.Fatal("NewMatch:", err)
	}
	return &Realtime[S, I, E]{t: t, Match: m, Setup: setup}
}

// Step runs one frame with these inputs (seats left out have none).
func (r *Realtime[S, I, E]) Step(inputs map[game.SeatID]I) []E {
	s, evs := r.Match.Step(inputs)
	r.State, r.Frame = s, r.Frame+1
	r.Seen = append(r.Seen, evs...)
	return evs
}

// Run steps n frames; input gives each frame's inputs (nil: none).
func (r *Realtime[S, I, E]) Run(n int, input func(frame int) map[game.SeatID]I) {
	for range n {
		var in map[game.SeatID]I
		if input != nil {
			in = input(r.Frame)
		}
		r.Step(in)
	}
}

// RunUntilOver steps until the match ends, failing the test after max frames.
func (r *Realtime[S, I, E]) RunUntilOver(max int, input func(frame int) map[game.SeatID]I) []byte {
	r.t.Helper()
	for range max {
		if done, result := r.Match.Over(); done {
			return result
		}
		var in map[game.SeatID]I
		if input != nil {
			in = input(r.Frame)
		}
		r.Step(in)
	}
	if done, result := r.Match.Over(); done {
		return result
	}
	r.t.Fatalf("the match did not end in %d frames", max)
	return nil
}

// ---- turn-based ----------------------------------------------------------

// Turn is a turn-based game played by a test as its host would play it:
// every move is checked by the game's Decide and applied with its Apply.
type Turn struct {
	t       testing.TB
	g       game.TurnGame
	setup   room.Setup
	State   *room.State
	entries []room.Entry // every move applied, for Replay
	moves   int
}

// NewTurn starts g for setup, which needs two players or more.
func NewTurn(t testing.TB, g game.TurnGame, setup game.MatchSetup) *Turn {
	t.Helper()
	s := roomSetup(setup)
	st, err := room.NewState(s, g)
	if err != nil {
		t.Fatal("start:", err)
	}
	return &Turn{t: t, g: g, setup: s, State: st}
}

func roomSetup(m game.MatchSetup) room.Setup {
	now := time.Now()
	s := room.Setup{ID: "gametest", Created: now, Expires: now.Add(time.Hour), Match: &m}
	for _, h := range m.Humans() {
		s.Roster = append(s.Roster, room.Member{Peer: h.Peer})
	}
	s.Players = len(s.Roster)
	return s
}

// Play makes seat's move: the step it was played at, or the game's error.
func (tt *Turn) Play(seat game.SeatID, cmd []byte) (int, error) {
	tt.t.Helper()
	m := tt.setup.Match
	if int(seat) >= len(m.Seats) || m.Seats[seat].Bot {
		tt.t.Fatalf("seat %d is not a player's", seat)
	}
	tt.moves++
	e, repeat, err := tt.State.Decide(m.Seats[seat].Peer, fmt.Sprint("move-", tt.moves), cmd)
	if err != nil {
		return 0, err
	}
	if repeat != nil {
		return repeat.Seq, nil
	}
	r := tt.State.Apply(e)
	if r.Err != "" {
		return 0, fmt.Errorf("%s", r.Err)
	}
	tt.entries = append(tt.entries, e)
	return r.Seq, nil
}

// Over reports whether the game has ended, and its record's result.
func (tt *Turn) Over() (bool, []byte) {
	p := tt.State.Info().Phase
	if p != room.Finished && p != room.Expired {
		return false, nil
	}
	return true, tt.State.Record().Result
}

// Replay applies every move played so far to a fresh start, twice, and fails
// the test unless both end where this game is, byte for byte. A game whose
// Apply uses floats, map order or the clock fails it sooner or later, on
// some machine [spec D10].
func (tt *Turn) Replay() {
	tt.t.Helper()
	want := tt.State.View()
	for i := range 2 {
		st, err := room.NewState(tt.setup, tt.g)
		if err != nil {
			tt.t.Fatal("replay start:", err)
		}
		for j, e := range tt.entries {
			if r := st.Apply(e); r.Err != "" {
				tt.t.Fatalf("replay %d: move %d refused: %s", i+1, j+1, r.Err)
			}
		}
		if got := st.View(); !bytes.Equal(got, want) {
			tt.t.Fatalf("replay %d ended elsewhere: state %x, want %x", i+1, sha256.Sum256(got), sha256.Sum256(want))
		}
	}
}
