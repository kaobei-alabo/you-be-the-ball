package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// PickArrowW and PickArrowH are the size of the ◀ ▶ marks on a human's
// seat card that show the character can be changed with ←→ [spec 18.4].
const (
	PickArrowW   = 6.0
	PickArrowH   = 10.0
	pickArrowPad = 3.0 // gap between the card frame and an arrow
)

// LobbyPickArrows returns the centres of the left and right pick arrows of
// a card: at its sides, level with the character name.
func LobbyPickArrows(c LobbyCard) (left, right sim.Vec) {
	y := c.Name.Y + c.Name.H/2
	dx := pickArrowPad + PickArrowW/2 + 2 // clear of the 2 px focus frame
	return sim.Vec{X: c.Rect.X + dx, Y: y}, sim.Vec{X: c.Rect.Right() - dx, Y: y}
}

// LobbyHintFor is the bottom hint line for the focused lobby item.
func LobbyHintFor(focus int) string {
	switch {
	case focus == scene.LobbyCard:
		return ui.HintCard
	case focus >= scene.LobbyStart:
		return ui.HintButton
	default:
		return ui.HintRow
	}
}
