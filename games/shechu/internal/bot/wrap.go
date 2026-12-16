package bot

import (
	"fmt"
	"strconv"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Rules is the game's rules as the framework runs them.
type Rules = game.RealtimeGame[rules.Picture, rules.Input, rules.Event]

// Match is one running match as the framework runs it.
type Match = game.RealtimeMatch[rules.Picture, rules.Input, rules.Event]

// Option changes how Wrap's computer players play.
type Option func(*config)

type config struct {
	strength int // OptStrength's index, or -1: read it from the setup
}

// WithStrength makes every computer player play at strength i
// (StrengthEasy or StrengthNormal) whatever the room chose: devplay's
// flag uses it.
func WithStrength(i int) Option { return func(c *config) { c.strength = i } }

// Wrap is g that also plays every seat marked Bot in a MatchSetup, and
// every person's seat while that person is away (a stand-in, standin.go
// and away.go). Each Step works out the computer-played seats' keys from
// the last Picture and passes them to g's match beside the people's. Over
// passes straight through; Away and Back reach g's match only during the
// Gather, where the room waits for everyone to arrive. A match nobody
// leaves plays exactly as g's own match would (with no computer seats, step
// for step the same).
func Wrap(g Rules, opts ...Option) Rules {
	w := wrapped{inner: g, cfg: config{strength: -1}}
	for _, o := range opts {
		o(&w.cfg)
	}
	return w
}

type wrapped struct {
	inner Rules
	cfg   config
}

func (w wrapped) TPS() int { return w.inner.TPS() }

// Adjust passes the lobby's option linking (game.Adjuster, which the shell
// finds by asking the rules for it) on to the inner rules, so wrapping
// them never turns it off; rules without one get o back unchanged.
func (w wrapped) Adjust(o game.Options, changed string) game.Options {
	if a, ok := w.inner.(game.Adjuster); ok {
		return a.Adjust(o, changed)
	}
	return o
}

// NewMatch starts g's match, with the computer seats handed to g as
// seats of its own that the wrapper feeds (the rules refuse computer
// seats, which they cannot play themselves). Every match is wrapped, even
// one of people only, so any of them can be stood in for.
func (w wrapped) NewMatch(setup game.MatchSetup) (Match, error) {
	if err := setup.Validate(); err != nil {
		return nil, fmt.Errorf("shechu: %w", err)
	}
	m, err := w.inner.NewMatch(asPlayers(setup))
	if err != nil {
		return nil, err
	}
	str := w.cfg.strength
	if str < 0 {
		str = setup.Options[OptStrength]
	}
	c := NewCrew(setup, StrengthOf(str))
	return &match{inner: m, crew: c, in: make(map[game.SeatID]rules.Input, len(setup.Seats)), n: len(setup.Seats)}, nil
}

// asPlayers is setup with every computer seat given a peer of its own,
// so the inner rules take it as a player's seat.
func asPlayers(setup game.MatchSetup) game.MatchSetup {
	out := setup
	out.Seats = append([]game.Seat(nil), setup.Seats...)
	used := map[string]bool{}
	for _, s := range setup.Seats {
		used[s.Peer] = true
	}
	for i := range out.Seats {
		s := &out.Seats[i]
		if !s.Bot {
			continue
		}
		peer := "computer-" + strconv.Itoa(i)
		for used[peer] {
			peer += "+"
		}
		used[peer] = true
		s.Bot, s.Peer = false, peer
	}
	return out
}

// match is a running match with its computer players.
type match struct {
	inner Match
	crew  *Crew
	in    map[game.SeatID]rules.Input // this Step's inputs, reused
	last  rules.Picture               // the newest picture, what every guest was sent
	have  bool
	n     int               // seats
	steps int               // Steps so far: the stand-ins' clock (never the wall's)
	abs   [maxSeats]absence // each person's seat: away, stood in for, back
}

// Step adds the computer-played seats' keys to the people's and steps the
// match. A computer seat's keys from a caller are ignored: only the crew
// plays it.
func (m *match) Step(inputs map[game.SeatID]rules.Input) (rules.Picture, []rules.Event) {
	m.settle()
	p, evs := m.inner.Step(m.inputs(inputs))
	m.mark(&p)
	m.last, m.have = p, true
	m.steps++
	return p, evs
}

// inputs is the people's inputs and the computer-played seats' keys for
// the next step, in a map the match reuses.
func (m *match) inputs(people map[game.SeatID]rules.Input) map[game.SeatID]rules.Input {
	clear(m.in)
	for seat, in := range people {
		if !m.crew.Plays(seat) && !m.absent(seat) {
			m.in[seat] = m.own(seat, in)
		}
	}
	m.fillAbsent()
	if m.have {
		m.crew.Fill(&m.last, m.in)
	} else {
		m.crew.Fill(nil, m.in)
	}
	return m.in
}

func (m *match) Over() (bool, []byte) { return m.inner.Over() }
func (m *match) Unwrap() Match        { return m.inner }

// Unwrap is the rules' own match behind m: m itself when it is not a
// wrapped one. rules.StateOf(Unwrap(m)) is the host state for the
// tests and devplay.
func Unwrap(m Match) Match {
	if w, ok := m.(*match); ok {
		return w.inner
	}
	return m
}

// CrewOf is the computer players of m, or nil.
func CrewOf(m Match) *Crew {
	if w, ok := m.(*match); ok {
		return w.crew
	}
	return nil
}

// Names is every seat's name for the screens: a person's own, and a
// computer seat 「電腦 1」, 「電腦 2」 … in seat order.
func Names(setup game.MatchSetup) []string {
	out := make([]string, len(setup.Seats))
	n := 0
	for i, s := range setup.Seats {
		out[i] = s.Name
		if s.Bot {
			n++
			out[i] = "電腦 " + strconv.Itoa(n)
		}
	}
	return out
}

// Strengths is how hard setup's computer seats play, for the screens to
// say: foes is the room's 電腦強度 (an OptStrength index), mates the one
// the computer seats beside the people play at (the preset's Mates when
// only one side has people, else foes too); has is whether there are
// computer seats at all.
func Strengths(setup game.MatchSetup) (foes, mates int, has bool) {
	foes = setup.Options[OptStrength]
	if foes < 0 || foes >= len(strengths) {
		foes = StrengthEasy
	}
	mates = foes
	for _, s := range setup.Seats {
		has = has || s.Bot
	}
	c := Crew{teams: rules.TeamsOf(setup), human: make([]bool, len(setup.Seats))}
	for i, s := range setup.Seats {
		c.human[i] = !s.Bot
	}
	if c.peopleSide() <= world.TeamRed {
		mates = strengths[foes].Mates
	}
	return foes, mates, has
}
