package bot

import (
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Crew is every computer seat of one match. Once a tick it reads the
// newest Picture (the one every guest is sent) and works out each
// computer seat's held keys; the seats share the reading and the team's
// lane plan, as teammates who can see each other on the minimap would.
type Crew struct {
	teams []world.Team // every seat's team (rules.TeamsOf)
	human []bool       // every seat: a person's
	seats []*seat      // the computer seats, in seat order
	rng   *rand.Rand
	sight sight
	picks picks
	plan  plan
	out   [maxSeats]rules.Input
	tick  uint32 // the picture last read, so a tick is worked out once
	read  bool
	seed  uint64   // the match seed, for a stand-in's generator (TakeOver)
	str   Strength // the room's strength, whose Mates a stand-in plays at
	// Work counts the records and seats looked at, for the budget tests:
	// it grows with what is on the map, never with time.
	Work int
}

// crewSalt seeds the crew's generator apart from the match's.
const crewSalt = 0x626f7473 // "bots"

// NewCrew is the computer players of setup, playing at strength str:
// every seat marked Bot, or the seats listed in only when given (the
// tests drive seats the setup calls people).
func NewCrew(setup game.MatchSetup, str Strength, only ...game.SeatID) *Crew {
	Warm()
	c := &Crew{teams: rules.TeamsOf(setup), rng: rand.New(rand.NewPCG(setup.Seed, crewSalt)), seed: setup.Seed, str: str}
	c.human = make([]bool, len(setup.Seats))
	for i, s := range setup.Seats {
		c.human[i] = !s.Bot
	}
	for _, id := range only {
		if int(id) < len(c.human) {
			c.human[id] = false
		}
	}
	mates := c.peopleSide()
	for i := range setup.Seats {
		if !c.human[i] && i < maxSeats {
			s := str
			if c.teams[i] == mates {
				s = StrengthOf(str.Mates)
			}
			c.seats = append(c.seats, newSeat(game.SeatID(i), c.teams[i], s, setup.Seed))
		}
	}
	c.plan.init(c)
	return c
}

// peopleSide is the one team with people on it, or TeamNeutral when both
// or neither have any.
func (c *Crew) peopleSide() world.Team {
	var has [2]bool
	for i, h := range c.human {
		if h && i < len(c.teams) && c.teams[i] <= world.TeamRed {
			has[c.teams[i]] = true
		}
	}
	switch {
	case has[world.TeamBlue] && !has[world.TeamRed]:
		return world.TeamBlue
	case has[world.TeamRed] && !has[world.TeamBlue]:
		return world.TeamRed
	}
	return world.TeamNeutral
}

// Seats are the seats the crew plays, in order.
func (c *Crew) Seats() []game.SeatID {
	out := make([]game.SeatID, len(c.seats))
	for i, b := range c.seats {
		out[i] = b.id
	}
	return out
}

// Plays is whether the crew plays seat id.
func (c *Crew) Plays(id game.SeatID) bool {
	return id >= 0 && int(id) < len(c.human) && !c.human[id] && int(id) < maxSeats
}

// Fill sets every computer seat's keys for the next Step in dst, from p,
// the last Picture (nil before the first). A computer seat always sends
// keys, so the rules never take it for away.
func (c *Crew) Fill(p *rules.Picture, dst map[game.SeatID]rules.Input) {
	c.update(p)
	for _, b := range c.seats {
		dst[b.id] = c.out[b.id]
	}
}

// Input is seat id's keys from p (the crew works the tick out once, for
// every seat, on the first call with a new picture).
func (c *Crew) Input(p *rules.Picture, id game.SeatID) rules.Input {
	c.update(p)
	if int(id) < len(c.out) {
		return c.out[id]
	}
	return rules.Input{}
}

// update works out every computer seat's keys from p, once per picture.
func (c *Crew) update(p *rules.Picture) {
	if p == nil {
		return
	}
	if c.read && p.Tick == c.tick {
		return
	}
	c.read, c.tick = true, p.Tick
	c.Work += c.sight.read(p, c.teams)
	if c.sight.phase == rules.PhasePick {
		c.pickWatch()
	}
	if c.sight.phase == rules.PhaseFight {
		c.plan.update(c)
	}
	if traceHook != nil {
		traceHook(c)
	}
	for k, b := range c.seats {
		var in rules.Input
		switch c.sight.phase {
		case rules.PhasePick:
			in = c.pickInput(k)
		case rules.PhaseFight:
			in = b.next(c)
			c.Work += c.sight.nMinions + c.sight.nHeroes
		default:
			b.reset()
		}
		b.prev, c.out[b.id] = in, in
	}
}

// traceHook, if set, sees the crew every tick before it plays (tests only).
var traceHook func(c *Crew)

// Driver is seat id as a scripted driver (the proof harness's
// devdrive.Driver: Next(p, me)), for the tests and devplay.
func (c *Crew) Driver(id game.SeatID) Driver { return Driver{c: c, id: id} }

// Driver is one computer seat answering Next as devdrive's drivers do.
type Driver struct {
	c  *Crew
	id game.SeatID
}

// Next is the seat's keys from p.
func (d Driver) Next(p *rules.Picture, me game.SeatID) rules.Input { return d.c.Input(p, d.id) }
