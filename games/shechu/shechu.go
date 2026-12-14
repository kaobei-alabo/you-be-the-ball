// Package shechu is 社畜亂打, a 3v3 office brawl on three lanes, as the
// party app runs it: cmd/party registers Game. Everything else is the
// game's own, under internal/.
package shechu

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/screen"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
)

// Game returns the registered game. Called once from cmd/party. It starts
// nothing: no generation, no goroutine, no memory beyond the Info, so an app
// run that never plays 社畜亂打 pays nothing for it (6.1).
func Game() shell.Game { return screen.Game(screen.NewResources()) }
