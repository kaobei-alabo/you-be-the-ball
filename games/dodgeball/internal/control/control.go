// Package control defines who presses the keys for an actor. The keyboard
// (P1), the AI and, later, a network peer all implement Controller, so the
// simulation never knows which kind of player it is talking to [spec 13].
package control

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Controller produces one actor's input for the coming tick.
type Controller interface {
	Next(s sim.State) sim.Input
}

// Keyboard reads the arrow keys and space [spec 5.4].
type Keyboard struct{}

// Next implements Controller.
func (Keyboard) Next(sim.State) sim.Input {
	return sim.Input{
		Up:    ebiten.IsKeyPressed(ebiten.KeyArrowUp),
		Down:  ebiten.IsKeyPressed(ebiten.KeyArrowDown),
		Left:  ebiten.IsKeyPressed(ebiten.KeyArrowLeft),
		Right: ebiten.IsKeyPressed(ebiten.KeyArrowRight),
		Fire:  ebiten.IsKeyPressed(ebiten.KeySpace),
	}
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
