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
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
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
func New(cfg Config, headCount int, seed uint64) (State, error) {
	if err := cfg.validate(); err != nil {
		return State{}, err
	}
	if headCount < MinPlayers || headCount > len(cfg.Chars) {
		return State{}, fmt.Errorf("%w: %d not in [%d, %d]", ErrHeadCount, headCount, MinPlayers, len(cfg.Chars))
	}
	cfg.Chars = append([]string(nil), cfg.Chars...)
	s := State{Cfg: cfg, Rules: Preset(DiffNormal), Next: Host + 1, RNG: sim.NewRNG(seed)}
	for range headCount {
		s = s.appendNPC()
	}
	s.Slots[0].Player = Host
	return s, nil
}

// Join seats the next guest in the first NPC seat (lowest index), keeping
// that seat's character, and returns the guest's PlayerNo. ErrFull when
// every seat is human.
func Join(s State) (State, PlayerNo, error) {
	for i, sl := range s.Slots {
		if !sl.Human() {
			p := s.Next
			out := s.withSlots()
			out.Slots[i] = Slot{Player: p, Char: sl.Char}
			out.Next++
			return out, p, nil
		}
	}
	return s, 0, ErrFull
}

// Leave turns a guest's seat back into an NPC (keeping the character).
// ErrHostLeave for the host, ErrUnknownPlayer if p is not seated.
func Leave(s State, p PlayerNo) (State, error) {
	if p == Host {
		return s, ErrHostLeave
	}
	i := s.seatOf(p)
	if i < 0 {
		return s, ErrUnknownPlayer
	}
	out := s.withSlots()
	out.Slots[i] = Slot{Char: s.Slots[i].Char}
	return out, nil
}

// Pick gives player p character c. ErrTaken if another human has c; if an
// NPC has c, that NPC switches to a random character nobody uses.
// ErrUnknownChar if c is not in Cfg.Chars.
func Pick(s State, p PlayerNo, c string) (State, error) {
	i := s.seatOf(p)
	if i < 0 {
		return s, ErrUnknownPlayer
	}
	if indexOf(s.Cfg.Chars, c) < 0 {
		return s, ErrUnknownChar
	}
	j := s.holder(c)
	if j == i {
		return s, nil
	}
	if j >= 0 && s.Slots[j].Human() {
		return s, ErrTaken
	}
	out := s.withSlots()
	out.Slots[i].Char = c
	if j >= 0 {
		// Clear the NPC first so the picker's freed character is a candidate
		// and c (now the picker's) is not.
		out.Slots[j].Char = ""
		out.Slots[j].Char = out.randomUnused(&out.RNG)
	}
	return out, nil
}

// Cycle moves player p to the next (dir > 0) or previous (dir < 0)
// character in Cfg.Chars order, wrapping, skipping characters other humans
// hold (NPC-held ones are fine: Pick moves the NPC). For ←/→ on the card.
func Cycle(s State, p PlayerNo, dir int) (State, error) {
	i := s.seatOf(p)
	if i < 0 {
		return s, ErrUnknownPlayer
	}
	if dir == 0 {
		return s, nil
	}
	step := 1
	if dir < 0 {
		step = -1
	}
	n := len(s.Cfg.Chars)
	at := indexOf(s.Cfg.Chars, s.Slots[i].Char)
	for k := 1; k < n; k++ {
		c := s.Cfg.Chars[((at+step*k)%n+n)%n]
		if h := s.holder(c); h < 0 || !s.Slots[h].Human() {
			return Pick(s, p, c)
		}
	}
	return s, nil
}

// SetReady sets a guest's readiness (a no-op for the host).
func SetReady(s State, p PlayerNo, ready bool) (State, error) {
	i := s.seatOf(p)
	if i < 0 {
		return s, ErrUnknownPlayer
	}
	if p == Host || s.Slots[i].Ready == ready {
		return s, nil
	}
	out := s.withSlots()
	out.Slots[i].Ready = ready
	return out, nil
}

// SetHeadCount changes the number of seats (host only). It never drops a
// human: n must be in [max(MinPlayers, humans), len(Cfg.Chars)], else
// ErrHeadCount. Growing appends NPC seats with random unused characters;
// shrinking removes NPC seats from the end first.
func SetHeadCount(s State, by PlayerNo, n int) (State, error) {
	if by != Host {
		return s, ErrNotHost
	}
	if lo, hi := s.headRange(); n < lo || n > hi {
		return s, fmt.Errorf("%w: %d not in [%d, %d]", ErrHeadCount, n, lo, hi)
	}
	out := s.withSlots()
	for out.HeadCount() < n {
		out = out.appendNPC()
	}
	for out.HeadCount() > n {
		out = out.dropLastNPC()
	}
	return out, nil
}

// SetRules sets the difficulty values (host only); they must pass
// sim.Rules.Validate.
func SetRules(s State, by PlayerNo, r sim.Rules) (State, error) {
	if by != Host {
		return s, ErrNotHost
	}
	if err := r.Validate(); err != nil {
		return s, fmt.Errorf("lobby: set rules: %w", err)
	}
	s.Rules = r
	return s, nil
}

// CanStart reports whether every guest is ready (the host never needs to be).
func CanStart(s State) bool {
	for _, sl := range s.Slots {
		if sl.Human() && sl.Player != Host && !sl.Ready {
			return false
		}
	}
	return true
}

// Start is the host's 「開始遊戲」: ErrNotHost / ErrNotReady, else the Match.
func Start(s State, by PlayerNo) (Match, error) {
	if by != Host {
		return Match{}, ErrNotHost
	}
	if !CanStart(s) {
		return Match{}, ErrNotReady
	}
	m := Match{
		Chars:   make([]string, 0, len(s.Slots)+1),
		Players: make([]PlayerNo, 0, len(s.Slots)+1),
		Rules:   s.Rules,
	}
	m.Chars = append(m.Chars, s.Cfg.Boss)
	m.Players = append(m.Players, 0)
	for _, sl := range s.Slots {
		m.Chars = append(m.Chars, sl.Char)
		m.Players = append(m.Players, sl.Player)
	}
	return m, nil
}

// Preset returns the Rules of a named difficulty; DiffNormal is
// sim.DefaultRules(). Easy/Hard values come from cmd/balance sweeps
// [spec 18.3]. Preset(DiffCustom) returns DefaultRules().
func Preset(d Difficulty) sim.Rules {
	switch d {
	case DiffEasy:
		return easyRules
	case DiffHard:
		return hardRules
	default:
		return sim.DefaultRules()
	}
}

// DifficultyOf names r's preset, or DiffCustom if it matches none.
func DifficultyOf(r sim.Rules) Difficulty {
	for _, d := range []Difficulty{DiffEasy, DiffNormal, DiffHard} {
		if r == Preset(d) {
			return d
		}
	}
	return DiffCustom
}

// Difficulty presets [spec 18.3], chosen with cmd/balance sweeps
// (150 games, 13 employees): easy 66% inner wins, hard 17%.
var (
	easyRules = sim.Rules{BallSpeed: 5.0, BallSlowdown: 1.5}
	hardRules = sim.Rules{BallSpeed: 8.0, BallSlowdown: 1.0}
)
