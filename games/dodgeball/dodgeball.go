// Package dodgeball is the dodgeball game as the party app runs it
// [spec P6]: cmd/party registers Game. Everything else is the game's own,
// under internal/.
package dodgeball

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/screen"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
)

// Game loads dodgeball's characters, art and sounds, and is the game for
// shell.Register.
func Game() (shell.Game, error) {
	res, err := screen.Load()
	if err != nil {
		return shell.Game{}, err
	}
	return screen.Game(res), nil
}
