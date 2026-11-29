// Package lobby is the pure model of the character-select room [spec 18]:
// seats, who plays which character, readiness, head count and difficulty.
//
// It is deterministic and value-typed like sim: every command takes a State
// and returns a new one (or an error and the old one unchanged), and all
// randomness comes from the RNG stored in the State. Single-player applies
// commands locally; on a LAN the host will order the commands and every
// peer replays them, ending with identical lobbies (the friend's room core
// orders moves the same way). Nothing here knows about drawing or input.
package lobby

import (
	"errors"

	"you-be-the-ball-cpn/internal/sim"
)

// PlayerNo is a human player's number: 1 is the host (P1), guests are 2, 3,
// … in the order they joined. 0 means a computer-controlled seat (NPC).
type PlayerNo int

// Host is the player who created the room.
const Host PlayerNo = 1

// MinPlayers is the smallest head count (employees, not counting the boss).
const MinPlayers = 2

// Slot is one seat. Every seat is an employee; the boss is not a seat.
type Slot struct {
	Player PlayerNo // 0 = NPC
	Char   string   // character id from Config.Chars
	Ready  bool     // guests only; the host and NPCs never need it
}

// Human reports whether a person sits here.
func (s Slot) Human() bool { return s.Player != 0 }

// Config is fixed for the room's life.
type Config struct {
	Boss  string   // the boss's character id (always an NPC, never a seat)
	Chars []string // selectable character ids in roster order; len is the max head count
}

// State is the whole lobby. Treat it as a value: commands copy Slots.
type State struct {
	Cfg   Config
	Slots []Slot // len(Slots) is the head count
	Rules sim.Rules
	Next  PlayerNo // number the next guest to join gets
	RNG   sim.RNG
}

// HeadCount is the number of seats (employees, not counting the boss).
func (s State) HeadCount() int { return len(s.Slots) }

// Difficulty is a named Rules preset; DiffCustom is anything else.
type Difficulty int

const (
	DiffEasy Difficulty = iota
	DiffNormal
	DiffHard
	DiffCustom
)

// Errors returned by commands. Callers compare with errors.Is.
var (
	ErrFull          = errors.New("lobby: no computer seat left to take")
	ErrTaken         = errors.New("lobby: another player has that character")
	ErrNotHost       = errors.New("lobby: only the host can do that")
	ErrNotReady      = errors.New("lobby: not every guest is ready")
	ErrHeadCount     = errors.New("lobby: head count out of range")
	ErrUnknownPlayer = errors.New("lobby: no such player")
	ErrUnknownChar   = errors.New("lobby: no such character")
	ErrHostLeave     = errors.New("lobby: the host cannot leave; close the room instead")
)

// Match is what Start hands to the game: actor i plays Chars[i].
type Match struct {
	Chars   []string   // Chars[0] is the boss, then the seats in order
	Players []PlayerNo // Players[i] controls actor i; 0 = AI (always 0 for the boss)
	Rules   sim.Rules
}

// ActorOf returns the actor a human controls.
func (m Match) ActorOf(p PlayerNo) (sim.ActorID, bool) {
	for i, q := range m.Players {
		if q == p && p != 0 {
			return sim.ActorID(i), true
		}
	}
	return -1, false
}

// The functions below are the contract [spec 18.2]; see each comment.

// New opens a room with headCount seats: seat 0 is the host (P1), the rest
// NPCs; every seat gets a distinct random character. Rules start at
// Preset(DiffNormal). Errors on a bad Config (no chars, duplicates, boss
// among chars) or headCount outside [MinPlayers, len(cfg.Chars)].
func New(cfg Config, headCount int, seed uint64) (State, error) { panic("todo: lobby agent") }

// Join seats the next guest in the first NPC seat (lowest index), keeping
// that seat's character, and returns the guest's PlayerNo. ErrFull when
// every seat is human.
func Join(s State) (State, PlayerNo, error) { panic("todo: lobby agent") }

// Leave turns a guest's seat back into an NPC (keeping the character).
// ErrHostLeave for the host, ErrUnknownPlayer if p is not seated.
func Leave(s State, p PlayerNo) (State, error) { panic("todo: lobby agent") }

// Pick gives player p character c. ErrTaken if another human has c; if an
// NPC has c, that NPC switches to a random character nobody uses.
// ErrUnknownChar if c is not in Cfg.Chars.
func Pick(s State, p PlayerNo, c string) (State, error) { panic("todo: lobby agent") }

// Cycle moves player p to the next (dir > 0) or previous (dir < 0)
// character in Cfg.Chars order, wrapping, skipping characters other humans
// hold (NPC-held ones are fine: Pick moves the NPC). For ←/→ on the card.
func Cycle(s State, p PlayerNo, dir int) (State, error) { panic("todo: lobby agent") }

// SetReady sets a guest's readiness (a no-op for the host).
func SetReady(s State, p PlayerNo, ready bool) (State, error) { panic("todo: lobby agent") }

// SetHeadCount changes the number of seats (host only). It never drops a
// human: n must be in [max(MinPlayers, humans), len(Cfg.Chars)], else
// ErrHeadCount. Growing appends NPC seats with random unused characters;
// shrinking removes NPC seats from the end first.
func SetHeadCount(s State, by PlayerNo, n int) (State, error) { panic("todo: lobby agent") }

// SetRules sets the difficulty values (host only); they must pass
// sim.Rules.Validate.
func SetRules(s State, by PlayerNo, r sim.Rules) (State, error) { panic("todo: lobby agent") }

// CanStart reports whether every guest is ready (the host never needs to be).
func CanStart(s State) bool { panic("todo: lobby agent") }

// Start is the host's 「開始遊戲」: ErrNotHost / ErrNotReady, else the Match.
func Start(s State, by PlayerNo) (Match, error) { panic("todo: lobby agent") }

// Preset returns the Rules of a named difficulty; DiffNormal is
// sim.DefaultRules(). Easy/Hard values come from tools/balance sweeps
// [spec 18.3]. Preset(DiffCustom) returns DefaultRules().
func Preset(d Difficulty) sim.Rules { panic("todo: lobby agent") }

// DifficultyOf names r's preset, or DiffCustom if it matches none.
func DifficultyOf(r sim.Rules) Difficulty { panic("todo: lobby agent") }
