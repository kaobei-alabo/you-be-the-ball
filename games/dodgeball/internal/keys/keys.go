// Package keys reads the keyboard for a player's actor [spec 5.4]. It is
// the only part of the controls that needs Ebitengine.
package keys

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Held reads the arrow keys and space as they are held right now.
func Held() sim.Input {
	return sim.Input{
		Up:    ebiten.IsKeyPressed(ebiten.KeyArrowUp),
		Down:  ebiten.IsKeyPressed(ebiten.KeyArrowDown),
		Left:  ebiten.IsKeyPressed(ebiten.KeyArrowLeft),
		Right: ebiten.IsKeyPressed(ebiten.KeyArrowRight),
		Fire:  ebiten.IsKeyPressed(ebiten.KeySpace),
	}
}

// Keyboard is the controller of the actor played at this keyboard.
type Keyboard struct{}

// Next implements control.Controller.
func (Keyboard) Next(sim.State) sim.Input { return Held() }
