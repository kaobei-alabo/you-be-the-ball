package session

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// The room's rules are a game.TurnGame [spec P5, option A]: every change is
// a command the host decides and every member applies, so the room is kept
// in step, and handed to the next host, exactly as a turn-based match is.
// Apply reads no clock and rolls no dice: the host's Decide does, and
// writes what it chose into the event [spec D10].

// Errors the host refuses commands with.
var (
	ErrFull       = errors.New("session: the room is full")
	ErrBanned     = errors.New("session: kicked from this room")
	ErrNotHost    = errors.New("session: only the host may do that")
	ErrNotMember  = errors.New("session: not in the room")
	ErrInMatch    = errors.New("session: not during a match")
	ErrNoGame     = errors.New("session: no such game")
	ErrPlayers    = errors.New("session: the number of players does not fit the game")
	ErrPlayerStep = errors.New("session: the number of players cannot be split as the game needs")
	ErrHostPlays  = errors.New("session: the host must play")
	ErrNoMatch    = errors.New("session: no match is running")
)

// maxName bounds a nickname, in characters.
const maxName = 24

// Member is one person in the room.
type Member struct {
	Peer  string
	Name  string
	Char  string   // their character in this room; nobody else's [spec Q15]
	Want  string   `json:",omitempty"` // the character they asked for, when someone else has it
	Addrs []string `json:",omitempty"` // where the others reach them when the host changes
	Away  bool     `json:",omitempty"` // their link dropped; their place is kept a while [spec D14]
}

// Running is the match being played.
type Running struct {
	Setup game.MatchSetup
	Host  string   // who runs it
	Quit  []string `json:",omitempty"` // players who left it; when every player has, it ends
}

// Plays is whether peer is still playing it: seated, and not gone.
func (r Running) Plays(peer string) bool {
	_, seated := r.Setup.SeatOf(peer)
	return seated && !slices.Contains(r.Quit, peer)
}

// Ended is how the last match ended.
type Ended struct {
	Game   string
	Result []byte `json:",omitempty"`
}

// State is the room as every member has it.
type State struct {
	Host    string
	Members []Member     // in the order they joined
	Banned  []string     `json:",omitempty"`
	Game    string       `json:",omitempty"` // the game the host chose
	Options game.Options `json:",omitempty"` // its options, complete [spec Q17]
	Picked  []string     `json:",omitempty"` // who plays the next match; empty: the first to join [spec Q13]
	Bots    int          `json:",omitempty"` // computer seats the host asked for
	Match   *Running     `json:",omitempty"`
	Last    *Ended       `json:",omitempty"`
}

// Member finds peer.
func (s State) Member(peer string) (Member, bool) {
	i := s.index(peer)
	if i < 0 {
		return Member{}, false
	}
	return s.Members[i], true
}

func (s State) index(peer string) int {
	return slices.IndexFunc(s.Members, func(m Member) bool { return m.Peer == peer })
}

// Op names a command.
type Op string

const (
	OpJoin    Op = "join"    // Name, Char, Addrs: come in, or change them
	OpLeave   Op = "leave"   // go
	OpChar    Op = "char"    // Char: pick another character
	OpName    Op = "name"    // Name
	OpKick    Op = "kick"    // Peer (host)
	OpGame    Op = "game"    // Game, Options (host): those not given take their defaults
	OpOptions Op = "options" // Options (host): the chosen game's, all of them
	OpPick    Op = "pick"    // Peers (host): who plays
	OpBots    Op = "bots"    // Bots (host)
	OpStart   Op = "start"   // (host): start the match
	OpEnd     Op = "end"     // Result (host, or a player of the match): the match ended
	OpQuit    Op = "quit"    // a player left the match; it goes on without them
	OpHost    Op = "host"    // (host): it took over [spec Q4]
	OpAway    Op = "away"    // Peer (host): their link dropped
	OpBack    Op = "back"    // Peer (host): they are back
	OpRelease Op = "release" // Peer (host): away too long; they leave [spec D14]
)

// Command is what a member asks the room to do. Fields beyond Op are read
// as its Op says.
type Command struct {
	Op      Op
	Name    string       `json:",omitempty"`
	Char    string       `json:",omitempty"`
	Addrs   []string     `json:",omitempty"`
	Peer    string       `json:",omitempty"`
	Peers   []string     `json:",omitempty"`
	Game    string       `json:",omitempty"`
	Options game.Options `json:",omitempty"`
	Bots    int          `json:",omitempty"`
	Result  []byte       `json:",omitempty"`
}

// event is a decided command: who sent it and what the host chose.
type event struct {
	Command
	Actor  string
	Wanted string           `json:",omitempty"` // OpJoin, OpChar: the character asked for, when another was given
	Setup  *game.MatchSetup `json:",omitempty"` // OpStart: the match, with its seed
}

// rules is the room's game.TurnGame on one member. me is that member: only
// the host runs Decide, so a command from me is the host's own.
type rules struct {
	me    string
	cast  []string // characters in the order a free one is given [spec Q15]
	games func(id string) (game.Info, bool)
}

func (r *rules) Initial() []byte { return []byte("{}") }

// Start puts the room's creator in it as its host.
func (r *rules) Start(setup game.MatchSetup) ([]byte, error) {
	creator := setup.Seats[0].Peer
	return json.Marshal(State{Host: creator, Members: []Member{{Peer: creator}}})
}

func decode(b []byte) (State, error) {
	var s State
	err := json.Unmarshal(b, &s)
	return s, err
}

// Decide checks a command on the host.
func (r *rules) Decide(state []byte, actor string, cmd []byte) ([]byte, error) {
	s, err := decode(state)
	if err != nil {
		return nil, err
	}
	var c Command
	if err := json.Unmarshal(cmd, &c); err != nil {
		return nil, fmt.Errorf("session: unreadable command: %w", err)
	}
	e := event{Command: c, Actor: actor}
	_, member := s.Member(actor)
	host := actor == r.me
	switch c.Op {
	case OpJoin:
		if slices.Contains(s.Banned, actor) {
			return nil, ErrBanned
		}
		if !member && len(s.Members) >= len(r.cast) {
			return nil, ErrFull
		}
		if !validName(c.Name) {
			return nil, fmt.Errorf("session: a name of 1 to %d characters", maxName)
		}
		e.give(r.free(s, actor, c.Char))
	case OpChar:
		if !member {
			return nil, ErrNotMember
		}
		if s.playing(actor) {
			return nil, ErrInMatch
		}
		e.give(r.free(s, actor, c.Char))
	case OpName:
		if !member {
			return nil, ErrNotMember
		}
		if !validName(c.Name) {
			return nil, fmt.Errorf("session: a name of 1 to %d characters", maxName)
		}
	case OpLeave:
		if !member {
			return nil, ErrNotMember
		}
	case OpKick, OpAway, OpBack, OpRelease:
		if !host {
			return nil, ErrNotHost
		}
		if _, ok := s.Member(c.Peer); !ok || c.Peer == actor {
			return nil, ErrNotMember
		}
	case OpGame:
		if !host {
			return nil, ErrNotHost
		}
		if s.Match != nil {
			return nil, ErrInMatch
		}
		info, ok := r.games(c.Game)
		if !ok {
			return nil, ErrNoGame
		}
		e.Options = info.Resolve(c.Options)
	case OpOptions:
		if !host {
			return nil, ErrNotHost
		}
		if s.Match != nil {
			return nil, ErrInMatch
		}
		info, ok := r.games(s.Game)
		if !ok {
			return nil, ErrNoGame
		}
		e.Options = info.Resolve(c.Options)
	case OpPick:
		if !host {
			return nil, ErrNotHost
		}
		if s.Match != nil {
			return nil, ErrInMatch
		}
		for _, p := range c.Peers {
			if _, ok := s.Member(p); !ok {
				return nil, ErrNotMember
			}
		}
	case OpBots:
		if !host {
			return nil, ErrNotHost
		}
		if c.Bots < 0 || c.Bots > game.MaxSeats {
			return nil, ErrPlayers
		}
	case OpStart:
		if !host {
			return nil, ErrNotHost
		}
		setup, err := r.matchSetup(s, actor)
		if err != nil {
			return nil, err
		}
		e.Setup = &setup
	case OpEnd:
		// Every player of a match sees it end, and the host may not be one
		// of them; one who runs on after the host left may be the first to
		// know, so any of them may say so. Later ones find no match.
		if s.Match == nil {
			return nil, ErrNoMatch
		}
		if _, plays := s.Match.Setup.SeatOf(actor); !host && !plays {
			return nil, ErrNotHost
		}
	case OpQuit:
		if s.Match == nil || !s.Match.Plays(actor) {
			return nil, ErrNoMatch
		}
	case OpHost:
		if !host || !member {
			return nil, ErrNotHost
		}
	default:
		return nil, fmt.Errorf("session: unknown command %q", c.Op)
	}
	return json.Marshal(e)
}

// give records the character given for the one asked for.
func (e *event) give(char string) {
	if e.Char != "" && e.Char != char {
		e.Wanted = e.Char
	}
	e.Char = char
}

// Apply changes the room as a decided command says. Like every TurnGame's,
// it is the same on every member.
func (r *rules) Apply(state, ev []byte) ([]byte, error) {
	s, err := decode(state)
	if err != nil {
		return nil, err
	}
	var e event
	if err := json.Unmarshal(ev, &e); err != nil {
		return nil, err
	}
	switch e.Op {
	case OpJoin:
		m := Member{Peer: e.Actor, Name: e.Name, Char: e.Char, Want: e.Wanted, Addrs: e.Addrs}
		if i := s.index(e.Actor); i >= 0 {
			s.Members[i] = m
		} else {
			s.Members = append(s.Members, m)
		}
	case OpChar:
		i := s.index(e.Actor)
		s.Members[i].Char, s.Members[i].Want = e.Char, e.Wanted
	case OpName:
		s.Members[s.index(e.Actor)].Name = e.Name
	case OpLeave:
		s.remove(e.Actor)
	case OpRelease:
		if i := s.index(e.Peer); i >= 0 && s.Members[i].Away {
			s.remove(e.Peer)
		}
	case OpKick:
		s.remove(e.Peer)
		if !slices.Contains(s.Banned, e.Peer) {
			s.Banned = append(s.Banned, e.Peer)
		}
	case OpAway, OpBack:
		if i := s.index(e.Peer); i >= 0 {
			s.Members[i].Away = e.Op == OpAway
		}
	case OpGame:
		s.Game, s.Options, s.Picked = e.Game, e.Options, nil
	case OpOptions:
		s.Options = e.Options
	case OpPick:
		s.Picked = e.Peers
	case OpBots:
		s.Bots = e.Bots
	case OpStart:
		s.Match = &Running{Setup: *e.Setup, Host: e.Actor}
	case OpEnd:
		s.Last = &Ended{Game: s.Match.Setup.Game, Result: e.Result}
		s.Match = nil
	case OpQuit:
		s.quit(e.Actor)
	case OpHost:
		s.Host = e.Actor
	}
	return json.Marshal(s)
}

// remove takes peer out of the room; their character is free again, and
// they have left its match.
func (s *State) remove(peer string) {
	s.Members = slices.DeleteFunc(s.Members, func(m Member) bool { return m.Peer == peer })
	s.Picked = slices.DeleteFunc(s.Picked, func(p string) bool { return p == peer })
	s.quit(peer)
}

// quit has peer leave the match; once every player has (computer seats do
// not count), it is over.
func (s *State) quit(peer string) {
	m := s.Match
	if m == nil || !m.Plays(peer) {
		return
	}
	m.Quit = append(m.Quit, peer)
	for _, h := range m.Setup.Humans() {
		if !slices.Contains(m.Quit, h.Peer) {
			return
		}
	}
	s.Last, s.Match = &Ended{Game: m.Setup.Game}, nil
}

// playing is whether peer is in the running match.
func (s State) playing(peer string) bool { return s.Match != nil && s.Match.Plays(peer) }

// free is the character peer gets for want: want, if it is one of the
// cast and nobody else has it, else the first nobody has [spec Q15].
func (r *rules) free(s State, peer, want string) string {
	taken := make(map[string]bool, len(s.Members))
	for _, m := range s.Members {
		if m.Peer != peer {
			taken[m.Char] = true
		}
	}
	if slices.Contains(r.cast, want) && !taken[want] {
		return want
	}
	for _, c := range r.cast {
		if !taken[c] {
			return c
		}
	}
	return "" // cannot happen: the room holds no more members than characters
}

// matchSetup is the next match: who plays, in seats, the host first, then
// computer seats with characters nobody in the room has.
func (r *rules) matchSetup(s State, host string) (game.MatchSetup, error) {
	if s.Match != nil {
		return game.MatchSetup{}, ErrInMatch
	}
	info, ok := r.games(s.Game)
	if !ok {
		return game.MatchSetup{}, ErrNoGame
	}
	players := s.players(info.MaxPlayers)
	if !slices.Contains(players, host) {
		return game.MatchSetup{}, ErrHostPlays
	}
	bots := s.Bots
	if !info.Bots {
		bots = 0
	} else if n := len(players) + bots; n < info.MinPlayers {
		bots += info.MinPlayers - n // too few: the computer fills in [spec Q13]
	}
	if n := len(players) + bots; n < info.MinPlayers || n > info.MaxPlayers {
		return game.MatchSetup{}, ErrPlayers
	}
	// Counted after the computer fills in, as the game will count its seats.
	if n := len(players) + bots; info.PlayerStep > 1 && n%info.PlayerStep != 0 {
		return game.MatchSetup{}, ErrPlayerStep
	}
	setup := game.MatchSetup{Game: info.ID, Seed: seed(), Options: info.Resolve(s.Options)}
	order := append([]string{host}, slices.DeleteFunc(slices.Clone(players), func(p string) bool { return p == host })...)
	used := map[string]bool{}
	for _, m := range s.Members {
		used[m.Char] = true
	}
	for _, p := range order {
		m, _ := s.Member(p)
		setup.Seats = append(setup.Seats, game.Seat{ID: game.SeatID(len(setup.Seats)), Peer: p, Name: m.Name, Look: []byte(m.Char)})
	}
	for range bots {
		seat := game.Seat{ID: game.SeatID(len(setup.Seats)), Bot: true}
		for _, c := range r.cast {
			if !used[c] {
				used[c], seat.Look = true, []byte(c)
				break
			}
		}
		setup.Seats = append(setup.Seats, seat)
	}
	return setup, setup.Validate()
}

// players is who plays next: those the host picked, else the first max
// to join who are not away.
func (s State) players(max int) []string {
	if len(s.Picked) > 0 {
		return s.Picked
	}
	var out []string
	for _, m := range s.Members {
		if !m.Away && len(out) < max {
			out = append(out, m.Peer)
		}
	}
	return out
}

func validName(n string) bool {
	return n != "" && utf8.ValidString(n) && utf8.RuneCountInString(n) <= maxName
}

func seed() uint64 {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return binary.LittleEndian.Uint64(b[:])
}
