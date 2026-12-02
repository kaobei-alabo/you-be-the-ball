// Package rules is dodgeball as the framework runs it [spec P4b]: a
// game.RealtimeGame the host steps 60 times a second. Every seat plays one
// employee, in the character the player picked in the room's lobby
// [spec Q15]; the computer plays the boss, the computer seats and any
// player whose link dropped [spec D14].
//
// It does not import Ebitengine; the screen is package screen.
package rules

import (
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ai"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/control"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// castSize is how many characters players pick from; a match has a seat
// for each at most.
const castSize = 13

// Info describes dodgeball to a room. MinPlayers counts computer seats.
var Info = game.Info{
	ID:         "dodgeball",
	Name:       "躲避球",
	Version:    "1",
	MinPlayers: lobby.MinPlayers,
	MaxPlayers: castSize,
	Bots:       true,
	Mode:       game.Realtime,
}

// Options are the match's choices made before the start, carried in
// MatchSetup.Options.
type Options struct {
	Rules sim.Rules `json:"rules"`
}

// Encode is o as MatchSetup.Options.
func (o Options) Encode() []byte {
	raw, err := json.Marshal(o)
	if err != nil {
		panic(err) // plain numbers: this cannot fail
	}
	return raw
}

// decodeOptions reads MatchSetup.Options; none means the default rules.
func decodeOptions(raw []byte) (Options, error) {
	o := Options{Rules: sim.DefaultRules()}
	if len(raw) == 0 {
		return o, nil
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		return Options{}, fmt.Errorf("dodgeball: options: %w", err)
	}
	return o, nil
}

// Input is one seat's keys for one frame. Pausing is the framework's.
type Input = sim.Input

// NoSeat marks an actor no seat plays: the boss.
const NoSeat game.SeatID = -1

// View is what every player is shown each frame.
type View struct {
	State sim.State
	// Chars is the character each actor is; Seats the seat that plays it.
	// Actor i is seat i's; the boss comes after the seats.
	Chars []string
	Seats []game.SeatID
}

// Event is something that happened in a frame: a sound to play.
type Event = sim.Event

func init() {
	// Events travel as an interface (see game.RealtimeGame).
	for _, e := range []sim.Event{
		sim.EvCountdown{}, sim.EvGo{}, sim.EvWindUp{}, sim.EvLaunch{},
		sim.EvLand{}, sim.EvOutOfBounds{}, sim.EvHit{}, sim.EvCinematic{},
		sim.EvReassign{}, sim.EvGameOver{},
	} {
		gob.Register(e)
	}
}

// Game is dodgeball's rules over a roster.
type Game struct {
	chars []roster.Character
}

// New is dodgeball with the embedded roster.
func New() (Game, error) {
	chars, err := roster.Load()
	if err != nil {
		return Game{}, fmt.Errorf("dodgeball: %w", err)
	}
	return NewWith(chars), nil
}

// NewWith is dodgeball over chars, as roster.Load returns them.
func NewWith(chars []roster.Character) Game { return Game{chars: chars} }

// TPS implements game.RealtimeGame.
func (Game) TPS() int { return sim.TPS }

// NewMatch implements game.RealtimeGame.
func (g Game) NewMatch(setup game.MatchSetup) (game.RealtimeMatch[View, Input, Event], error) {
	if err := setup.Validate(); err != nil {
		return nil, err
	}
	opts, err := decodeOptions(setup.Options)
	if err != nil {
		return nil, err
	}
	chars, err := cast(g.chars, setup)
	if err != nil {
		return nil, err
	}
	st, err := sim.New(roster.SetupFor(chars, setup.Seed, 0, opts.Rules))
	if err != nil {
		return nil, fmt.Errorf("dodgeball: %w", err)
	}
	m := &match{
		state: st,
		ctrls: make([]control.Controller, len(chars)),
		chars: make([]string, len(chars)),
		seats: make([]game.SeatID, len(chars)),
		seed:  setup.Seed,
	}
	for _, s := range setup.Seats {
		m.player = append(m.player, !s.Bot)
	}
	for i, c := range chars {
		id := sim.ActorID(i)
		m.chars[i], m.seats[i] = c.ID, game.SeatID(i)
		switch {
		case c.Boss:
			m.seats[i], m.ctrls[i] = NoSeat, m.computer(id)
		case setup.Seats[i].Bot:
			m.ctrls[i] = m.computer(id)
		default:
			m.ctrls[i] = &held{}
		}
	}
	return m, nil
}

// cast picks the character of every seat, then adds the boss. A seat keeps
// the character it carries (a player's pick, or one the room chose for a
// computer seat) unless a seat before it has it; every other seat is given,
// in seed order, a character nobody plays [spec Q15].
func cast(all []roster.Character, setup game.MatchSetup) ([]roster.Character, error) {
	boss, ok := roster.Boss(all)
	if !ok {
		return nil, errors.New("dodgeball: the roster has no boss")
	}
	var free []roster.Character
	for _, c := range all {
		if !c.Boss {
			free = append(free, c)
		}
	}
	if len(setup.Seats) > len(free) {
		return nil, fmt.Errorf("dodgeball: %d seats, but only %d characters", len(setup.Seats), len(free))
	}
	out := make([]roster.Character, len(setup.Seats))
	given := make([]bool, len(setup.Seats))
	take := func(id string) (roster.Character, bool) {
		for i, c := range free {
			if c.ID == id {
				free = append(free[:i:i], free[i+1:]...)
				return c, true
			}
		}
		return roster.Character{}, false
	}
	for i, s := range setup.Seats {
		out[i], given[i] = take(characters.Of(s))
	}
	rnd := rand.New(rand.NewPCG(setup.Seed, 0x646f6467)) // "dodg"
	rnd.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
	for i := range out {
		if !given[i] {
			out[i], free = free[0], free[1:]
		}
	}
	return append(out, boss), nil
}

// held is a player's controller: the keys they hold.
type held struct{ in sim.Input }

func (h *held) Next(sim.State) sim.Input { return h.in }

// match is one running match on the host.
type match struct {
	state  sim.State
	ctrls  []control.Controller // per actor
	chars  []string
	seats  []game.SeatID
	player []bool // per seat: a player's, not the computer's
	seed   uint64
	skip   bool // the host held Fire last frame
}

// computer is the AI of actor id, seeded per actor.
func (m *match) computer(id sim.ActorID) control.Controller {
	return ai.New(id, m.seed+uint64(id)+1)
}

// human is the controller following seat's player, or nil.
func (m *match) human(seat game.SeatID) *held {
	if !m.isPlayer(seat) {
		return nil
	}
	h, _ := m.ctrls[seat].(*held)
	return h
}

// Step implements game.RealtimeMatch. The host's Fire, pressed during a
// later dog cinematic, skips it [spec 6.2].
func (m *match) Step(inputs map[game.SeatID]Input) (View, []Event) {
	host, hostSent := inputs[0]
	if m.state.Phase == sim.PhaseOver {
		return m.view(), nil
	}
	for seat, in := range inputs {
		if h := m.human(seat); h != nil {
			h.in = in
		}
	}
	skip := hostSent && host.Fire && !m.skip
	m.skip = hostSent && host.Fire
	next, evs := sim.Step(m.state, control.Frame(m.state, m.ctrls, skip))
	m.state = next
	return m.view(), evs
}

func (m *match) view() View {
	return View{State: m.state, Chars: m.chars, Seats: m.seats}
}

func (m *match) isPlayer(seat game.SeatID) bool {
	return seat >= 0 && int(seat) < len(m.player) && m.player[seat]
}

// Away implements game.RealtimeMatch: the computer plays the seat.
func (m *match) Away(seat game.SeatID) {
	if m.human(seat) != nil {
		m.ctrls[seat] = m.computer(sim.ActorID(seat))
	}
}

// Back implements game.RealtimeMatch: the player has their actor back.
func (m *match) Back(seat game.SeatID) {
	if m.isPlayer(seat) && m.human(seat) == nil {
		m.ctrls[seat] = &held{}
	}
}

// Over implements game.RealtimeMatch.
func (m *match) Over() (bool, []byte) {
	if m.state.Phase != sim.PhaseOver {
		return false, nil
	}
	raw, err := json.Marshal(resultOf(m.state, m.chars))
	if err != nil {
		panic(err) // strings and numbers: this cannot fail
	}
	return true, raw
}
