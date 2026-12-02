// Package control defines who presses the keys for an actor. The keyboard
// (package keys), the AI and a network peer all implement Controller, so
// the simulation never knows which kind of player it is talking to
// [spec 13]. It does not need Ebitengine.
package control

import "github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

// Controller produces one actor's input for the coming tick.
type Controller interface {
	Next(s sim.State) sim.Input
}

// Frame asks every controller for its input. controllers[i] drives ActorID i.
func Frame(s sim.State, controllers []Controller, skip bool) sim.Frame {
	inputs := make([]sim.Input, len(controllers))
	for i, c := range controllers {
		if c != nil {
			inputs[i] = c.Next(s)
		}
	}
	return sim.Frame{Inputs: inputs, Skip: skip}
}
