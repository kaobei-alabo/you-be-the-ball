package game

import (
	"fmt"

	"you-be-the-ball-cpn/internal/ai"
	"you-be-the-ball-cpn/internal/control"
	"you-be-the-ball-cpn/internal/roster"
	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/view"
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
}

// newMatch starts a game with the given seed: P1 is a keyboard, everyone
// else is an AI.
func newMatch(chars []roster.Character, seed uint64) (match, error) {
	emps := roster.Employees(chars)
	if len(emps) == 0 {
		return match{}, fmt.Errorf("new match: no employees")
	}
	p1 := emps[seed%uint64(len(emps))] // until the lobby picks P1 [spec 18]
	st, err := sim.New(roster.SetupFor(chars, seed, p1, sim.DefaultRules()))
	if err != nil {
		return match{}, fmt.Errorf("new match: %w", err)
	}
	ctrls := make([]control.Controller, len(chars))
	for i := range ctrls {
		if sim.ActorID(i) == st.P1 {
			ctrls[i] = control.Keyboard{}
		} else {
			ctrls[i] = ai.New(sim.ActorID(i), seed+uint64(i)+1)
		}
	}
	return match{state: st, ctrls: ctrls, step: sim.Step}, nil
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
