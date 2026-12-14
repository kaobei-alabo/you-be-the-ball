package devdrive

import (
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// Driver holds keys for one seat. Next is called once per frame with the
// newest picture (nil before the first) and returns what the seat holds.
// A Driver keeps its own state, so each seat needs its own.
type Driver interface {
	Next(p *rules.Picture, me game.SeatID) rules.Input
}

// Stand holds nothing.
func Stand() Driver { return stand{} }

type stand struct{}

func (stand) Next(*rules.Picture, game.SeatID) rules.Input { return rules.Input{} }

// Step is one part of a Script: hold In for Ticks frames.
type Step struct {
	Ticks int
	In    rules.Input
}

// Script holds each step's keys for its frames, then nothing.
func Script(steps ...Step) Driver { return &script{steps: steps} }

type script struct {
	steps []Step
	i, n  int // the step and frames into it
}

func (s *script) Next(*rules.Picture, game.SeatID) rules.Input {
	for s.i < len(s.steps) && s.n >= s.steps[s.i].Ticks {
		s.i, s.n = s.i+1, 0
	}
	if s.i >= len(s.steps) {
		return rules.Input{}
	}
	s.n++
	return s.steps[s.i].In
}

// Inputs asks every seat's driver for this frame, in seat order, and
// returns the inputs as the framework takes them.
func Inputs(ds map[game.SeatID]Driver, p *rules.Picture) map[game.SeatID]rules.Input {
	out := make(map[game.SeatID]rules.Input, len(ds))
	for seat := range game.SeatID(game.MaxSeats) {
		if d, ok := ds[seat]; ok {
			out[seat] = d.Next(p, seat)
		}
	}
	return out
}

// Dir is the arrow keys of direction d: 0..7 from east counter-clockwise as
// seen on screen (2 is north, up), as view.Dir8 and sim's Keys.Dir; any
// other value holds no arrow.
func Dir(d int) rules.Input {
	if d < 0 || d > 7 {
		return rules.Input{}
	}
	return dirs[d]
}

var dirs = [8]rules.Input{
	{Right: true}, {Up: true, Right: true}, {Up: true}, {Up: true, Left: true},
	{Left: true}, {Down: true, Left: true}, {Down: true}, {Down: true, Right: true},
}

// with is in with the arrows of d.
func with(in rules.Input, d int) rules.Input {
	a := Dir(d)
	in.Up, in.Down, in.Left, in.Right = a.Up, a.Down, a.Left, a.Right
	return in
}

// own is the seat's 社畜 in p, if it is in play: drawn, not away, not dead.
func own(p *rules.Picture, me game.SeatID) (rules.HeroPic, bool) {
	if p == nil || me < 0 || int(me) >= len(p.Heroes) {
		return rules.HeroPic{}, false
	}
	h := p.Heroes[me]
	if h.Char < 0 || h.Flags&(rules.HeroAway|rules.HeroDead) != 0 || p.Phase != rules.PhaseFight {
		return h, false
	}
	return h, true
}
