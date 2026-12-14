// Command party is the party app [spec P6, Q16]: find or open a room, pick
// characters, choose a game and play it together on the LAN.
//
//	party                  # the "party" profile
//	party -profile second  # another identity, to play two on one computer
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/framework/home"
	counter "github.com/kaobei-alabo/you-be-the-ball/games/counter/screen"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/party"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Version is the app's: only players with the same one play together. A
// release build sets it with -ldflags "-X main.Version=…".
var Version = "dev"

// windowScale is how many window pixels a screen pixel takes at the start.
const windowScale = 2

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "party:", err)
		os.Exit(1)
	}
}

func run() error {
	profile := flag.String("profile", "party", "the profile to play as: its identity and settings")
	listen := flag.String("listen", "", "where to listen, as a multiaddr (default: every interface)")
	flag.Parse()

	root, err := home.Root()
	if err != nil {
		return err
	}
	dir, err := home.ProfileDir(root, *profile)
	if err != nil {
		return err
	}
	cast, err := characters.Load()
	if err != nil {
		return err
	}
	shell.Register(counter.Game())
	ball, err := dodgeball.Game()
	if err != nil {
		return err
	}
	shell.Register(ball)
	shell.Register(shechu.Game())

	app, err := party.New(party.Config{Dir: dir, App: Version, Listen: *listen, Cast: cast})
	if err != nil {
		return err
	}
	defer func() {
		if err := app.Close(); err != nil {
			log.Print(err)
		}
	}()
	ebiten.SetWindowSize(ui.ScreenW*windowScale, ui.ScreenH*windowScale)
	ebiten.SetWindowTitle(party.AppTitle)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(app); err != nil && !errors.Is(err, ebiten.Termination) {
		return err
	}
	return nil
}
