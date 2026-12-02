package game

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ai"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/control"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/keys"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// stepFunc advances the simulation one tick. sim.Step in normal play; the
// debug scenes substitute their own so frozen states can animate.
type stepFunc func(sim.State, sim.Frame) (sim.State, []sim.Event)

// match is one running game: the sim state, who controls whom, and the
// presentation-only Fx fed by events.
type match struct {
	state sim.State
	ctrls []control.Controller
	fx    view.Fx
	step  stepFunc
	// cast is who plays whom: Chars and Players per ActorID (lobby.Match).
	cast lobby.Match
}

// matchChars resolves the lobby's character ids against the roster, in
// Match.Chars order (actor i plays the i-th id).
func matchChars(all []roster.Character, ids []string) ([]roster.Character, error) {
	byID := make(map[string]roster.Character, len(all))
	for _, c := range all {
		byID[c.ID] = c
	}
	out := make([]roster.Character, len(ids))
	for i, id := range ids {
		c, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("match: unknown character %q", id)
		}
		out[i] = c
	}
	return out, nil
}

// newMatch starts the game the lobby decided on: the local host's actor is
// the keyboard player, every LAN guest's actor follows that guest's keys
// (see remote), everyone else is an AI.
func newMatch(all []roster.Character, seed uint64, lm lobby.Match) (match, error) {
	chars, err := matchChars(all, lm.Chars)
	if err != nil {
		return match{}, fmt.Errorf("new match: %w", err)
	}
	p1, ok := lm.ActorOf(lobby.Host)
	if !ok {
		return match{}, fmt.Errorf("new match: the host has no seat")
	}
	st, err := sim.New(roster.SetupFor(chars, seed, p1, lm.Rules))
	if err != nil {
		return match{}, fmt.Errorf("new match: %w", err)
	}
	ctrls := make([]control.Controller, len(chars))
	for i := range ctrls {
		switch {
		case sim.ActorID(i) == st.P1:
			ctrls[i] = keys.Keyboard{}
		case lm.Players[i] != 0:
			ctrls[i] = &remote{}
		default:
			ctrls[i] = aiFor(sim.ActorID(i), seed)
		}
	}
	return match{state: st, ctrls: ctrls, step: sim.Step, cast: lm}, nil
}

// aiFor is the computer player of actor id, seeded per actor.
func aiFor(id sim.ActorID, seed uint64) control.Controller {
	return ai.New(id, seed+uint64(id)+1)
}

// advance runs one tick and returns the new match plus the events it
// produced. The receiver is not modified.
func (m match) advance(skip bool) (match, []sim.Event) {
	frame := control.Frame(m.state, m.ctrls, skip)
	next, evs := m.step(m.state, frame)
	m.fx = m.fx.Observe(m.state, evs).Tick()
	m.state = next
	return m, evs
}

// over reports whether the game has ended and results should show.
func (m match) over() bool { return m.state.Phase == sim.PhaseOver }
