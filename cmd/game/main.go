// Command game runs You be the ball.
package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"you-be-the-ball-cpn/internal/game"
	"you-be-the-ball-cpn/internal/sim"
)

const windowScale = 1 // the logical screen is already 768×432

func main() {
	debug := flag.String("debug", "", "show a hand-built scene instead of the title: "+game.DebugScenes())
	flag.Parse()

	g, err := game.New(*debug)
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
