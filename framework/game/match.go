package game

import (
	"errors"
	"fmt"
)

// This file is what a game developer works with [spec P4]. A game has rules
// (a TurnGame, or a RealtimeGame that only the host runs) and a screen (in
// package shell, since it draws). The framework finds the room, seats the
// players, keeps the match in step and hands players over when they drop
// out; the game never sees a network.
//
// Interfaces here only grow through optional interfaces, as Finisher and
// Starter do: a method added to a required interface would break every game
// already written.

// MaxSeats is the most seats a match can have.
const MaxSeats = 32

// Mode is how a game is kept in step.
type Mode int

const (
	// Turn: the game is a TurnGame; every step is a command the host checks
	// and every player applies (framework/turn, or framework/consensus/lan).
	Turn Mode = iota + 1
	// Realtime: the game is a RealtimeGame; only the host runs it, frame by
	// frame, and sends everyone what to show (framework/realtime).
	Realtime
)

// Info describes a game to a room: what to call it and how many may play.
type Info struct {
	ID      string // stable, e.g. "dodgeball"; kept in rooms and records
	Name    string // shown to players, e.g. 「躲避球」
	Version string // the game's own version: players with different ones cannot play together
	// MinPlayers and MaxPlayers count every seat, computer ones included.
	MinPlayers, MaxPlayers int
	// PlayerStep: when above 1, the seat count must be a multiple of it, as
	// a game of two even teams needs 2; 0 or 1: any count between the two.
	PlayerStep int
	// Bots: the game can fill empty seats with computer players [spec Q13].
	Bots bool
	Mode Mode
	// Options are the choices the room offers before a match [spec Q17].
	Options []Option
}

// Validate reports what is wrong with i, if anything.
func (i Info) Validate() error {
	switch {
	case !validID(i.ID):
		return fmt.Errorf("game: invalid id %q (letters, digits, - and _ only)", i.ID)
	case i.Name == "":
		return errors.New("game: no name")
	case i.Version == "":
		return errors.New("game: no version")
	case i.MinPlayers < 1 || i.MaxPlayers < i.MinPlayers || i.MaxPlayers > MaxSeats:
		return fmt.Errorf("game: players %d to %d (want 1 to %d)", i.MinPlayers, i.MaxPlayers, MaxSeats)
	case i.PlayerStep < 0 || i.PlayerStep > 1 && (i.MinPlayers%i.PlayerStep != 0 || i.MaxPlayers%i.PlayerStep != 0):
		return fmt.Errorf("game: players %d to %d do not go in steps of %d", i.MinPlayers, i.MaxPlayers, i.PlayerStep)
	case i.Mode != Turn && i.Mode != Realtime:
		return fmt.Errorf("game: unknown mode %d", i.Mode)
	}
	return validateOptions(i.Options)
}

// Fits is whether a match of n seats, computer ones included, can be
// played: between MinPlayers and MaxPlayers, and a multiple of PlayerStep.
func (i Info) Fits(n int) bool {
	return n >= i.MinPlayers && n <= i.MaxPlayers && (i.PlayerStep <= 1 || n%i.PlayerStep == 0)
}

func validID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// SeatID numbers the seats of a match from 0.
type SeatID int

// Seat is one place in a match: a player, or the computer.
type Seat struct {
	ID   SeatID
	Peer string // the player's lasting identity; "" for a computer seat
	Name string // the player's nickname
	Bot  bool   // the game plays this seat
	// Look is kept for a player's look shared across games, decided with
	// the room's lobby; games may ignore it.
	Look []byte `json:",omitempty"`
}

// MatchSetup is everything a game is told when a match starts. Every player
// is given the same one.
type MatchSetup struct {
	Game  string // Info.ID
	Seats []Seat // Seats[i].ID == i; seat 0 is the host's when the match starts
	Seed  uint64 // for the game's randomness; turn games must record what they roll
	// Options are the choices made in the room before the start, such as a
	// difficulty: one value for every option in Info.Options.
	Options Options `json:",omitempty"`
}

// Validate reports what is wrong with s, if anything.
func (s MatchSetup) Validate() error {
	if !validID(s.Game) {
		return fmt.Errorf("game: setup for invalid game %q", s.Game)
	}
	if len(s.Seats) == 0 || len(s.Seats) > MaxSeats {
		return fmt.Errorf("game: %d seats (want 1 to %d)", len(s.Seats), MaxSeats)
	}
	peers := make(map[string]bool, len(s.Seats))
	for i, seat := range s.Seats {
		switch {
		case seat.ID != SeatID(i):
			return fmt.Errorf("game: seat %d has id %d", i, seat.ID)
		case seat.Bot != (seat.Peer == ""):
			return fmt.Errorf("game: seat %d: a computer seat has no peer and a player's has one", i)
		case i == 0 && seat.Bot:
			return errors.New("game: seat 0 is the host's, not the computer's")
		case !seat.Bot && peers[seat.Peer]:
			return fmt.Errorf("game: peer %q has two seats", seat.Peer)
		}
		peers[seat.Peer] = true
	}
	return nil
}

// Humans are the seats players sit in, in seat order.
func (s MatchSetup) Humans() []Seat {
	var out []Seat
	for _, seat := range s.Seats {
		if !seat.Bot {
			out = append(out, seat)
		}
	}
	return out
}

// SeatOf finds a player's seat.
func (s MatchSetup) SeatOf(peer string) (SeatID, bool) {
	for _, seat := range s.Seats {
		if !seat.Bot && seat.Peer == peer {
			return seat.ID, true
		}
	}
	return 0, false
}

// TurnGame is a turn-based game's rules; it is Game, under the name the
// framework's documents use.
type TurnGame = Game

// Starter is optional for a TurnGame. A game whose first state depends on
// the seats (dealing cards, say) implements it; Initial is then not used.
// Like Apply it must be deterministic: every player may call it.
type Starter interface {
	Start(setup MatchSetup) ([]byte, error)
}

// RealtimeGame is a real-time game's rules: S is everything players are
// shown, I one seat's input for one frame (such as the keys held) and E a
// passing event (such as a sound to play). Only the host runs them, so they
// may use floats and the clock. S, I and E travel with encoding/gob: register
// the concrete types of any interface fields with gob.Register.
type RealtimeGame[S any, I comparable, E any] interface {
	// TPS is how many frames a second Step is called.
	TPS() int
	// NewMatch starts a match. The match keeps its own computer players.
	NewMatch(setup MatchSetup) (RealtimeMatch[S, I, E], error)
}

// RealtimeMatch is one running match on the host.
type RealtimeMatch[S any, I comparable, E any] interface {
	// Step advances one frame. inputs holds every player's input for this
	// frame, in the order they were made, so a press is never lost; a seat
	// that is away or a computer's has none.
	Step(inputs map[SeatID]I) (S, []E)
	// Away: a player's link dropped. Their seat is kept for them for a while
	// [spec D14]; the game may let the computer play it meanwhile.
	Away(seat SeatID)
	// Back: the player is back in their seat.
	Back(seat SeatID)
	// Over reports whether the match has ended, and what its record keeps
	// (such as the score) [spec D11].
	Over() (done bool, result []byte)
}
