// Package room holds the rules of a player-hosted room: who may sit down before
// the game starts, and what each event does once the players agree on its order.
// It does no network IO and reads no clock while applying events, so every
// player's copy reaches the same state. Package lan keeps the copies in step.
package room

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

const (
	MinPlayers = 2
	MaxPlayers = 32
	MaxTTL     = 72 * time.Hour
	MaxPayload = 4096
	Receipts   = 1024 // a player's most recent commands whose retries are recognised
	maxID      = 128
	maxPeer    = 256
)

var (
	ErrExpired = errors.New("room expired")
	ErrOver    = errors.New("game is over")
	ErrFull    = errors.New("room full")
	ErrInvite  = errors.New("invalid room invite")
	ErrWaiting = errors.New("waiting for players")
	ErrStarted = errors.New("already started")
)

// Phase of a started game. Before the start a room is a Lobby.
type Phase string

const (
	Playing  Phase = "playing"
	Finished Phase = "finished"
	Expired  Phase = "expired"
)

// Entry kinds.
const (
	KindGame   = "game"
	KindFinish = "finish"
	KindExpire = "expire"
)

// Member is one seat. Peer must be the identity authenticated by the transport,
// never one taken from a message.
type Member struct {
	Peer  string
	Addrs []string `json:",omitempty"` // where the other members can reach it
	Node  string   `json:",omitempty"` // replication address of this run of the member's program
	Voter bool     `json:",omitempty"` // may take part in choosing a host
}

// Setup is everything a member needs to begin a game. It is fixed at the start
// and identical on every member. Roster[0] created the room.
type Setup struct {
	ID               string
	Players          int
	Created, Expires time.Time
	Roster           []Member
	// Match is what the game is told at the start: seats (computer ones
	// too), seed and options. Its players are the Roster, in order. A room
	// started without one tells a game.Starter the roster as seats.
	Match *game.MatchSetup `json:",omitempty"`
	// Open: anyone may send commands, not just the Roster, and the game
	// itself decides who is in (framework/session's room, which people join
	// and leave). Players is then the most there may be, and the Roster
	// those there at the start. An open room has no Match.
	Open bool `json:",omitempty"`
}

// MatchSetup is s.Match, or the roster as seats when there is none.
func (s Setup) MatchSetup() game.MatchSetup {
	if s.Match != nil {
		m := *s.Match
		m.Seats = slices.Clone(m.Seats)
		return m
	}
	m := game.MatchSetup{Game: "room"}
	for i, r := range s.Roster {
		m.Seats = append(m.Seats, game.Seat{ID: game.SeatID(i), Peer: r.Peer, Name: r.Peer})
	}
	return m
}

// Token returns a random room ID or invite secret.
func Token() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// validID keeps IDs usable as file names on every member's machine.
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
