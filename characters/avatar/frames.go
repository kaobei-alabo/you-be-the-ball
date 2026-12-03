// Package avatar is the shared drawing layer [spec Q15]: it draws the cast
// and the extras (characters.Load, characters.Extras, Dogs) as pixel art
// from their look traits, so every game shows the same people. It has the
// poses more than one game shows (standing, the portrait) and the tools to
// draw more: a game's own poses (dodgeball's walk, curl and cinematic) stay
// in the game and move here once a second game needs them.
//
// A game draws its sheets ahead of time with a command of its own (see
// games/dodgeball/cmd/avatar), and keeps them up to date with a test; the
// shared sheets are in characters/sprites. It does not import Ebitengine.
package avatar

// Frame sizes. A game lays these out on its own sheets.
const (
	FrameW, FrameH       = 40, 56 // one person pose
	PortraitW, PortraitH = 40, 40 // head and shoulders (the top of the idle front pose)
	DogW, DogH           = 48, 36 // one dog side-view frame, facing right
)

// Dir is the way a person faces, in the order games lay out their sheets.
type Dir int

const (
	Down Dir = iota
	Up
	Left
	Right
)

// Dirs lists every direction in sheet order.
var Dirs = [4]Dir{Down, Up, Left, Right}

// View is the view d is drawn from, and whether it is mirrored: facing left
// is the side view facing right, flipped.
func (d Dir) View() (View, bool) {
	switch d {
	case Up:
		return ViewBack, false
	case Left:
		return ViewSide, true
	case Right:
		return ViewSide, false
	default:
		return ViewFront, false
	}
}
