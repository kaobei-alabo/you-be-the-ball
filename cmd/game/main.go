// Command game runs You be the ball.
package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"you-be-the-ball-cpn/internal/game"
	"you-be-the-ball-cpn/internal/sim"
)

const windowScale = 2

func main() {
	g, err := game.New(uint64(time.Now().UnixNano()))
	if err != nil {
		log.Fatalf("You be the ball failed to start: %v", err)
	}
	ebiten.SetWindowTitle("You be the ball")
	ebiten.SetWindowSize(sim.ScreenW*windowScale, sim.ScreenH*windowScale)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(sim.TPS)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatalf("You be the ball stopped with an error: %v", err)
	}
}
