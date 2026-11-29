// Package art loads every image and font the renderer draws [spec 10].
// The public types here are the contract between the asset pipeline and the
// renderer; the placeholder loader keeps the game runnable until the real
// pixel art exists.
package art

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"you-be-the-ball-cpn/internal/roster"
)

// Facing4 indexes 4-direction sprite sets. Diagonal movement uses the
// horizontal sprite.
type Facing4 int

const (
	FaceDown Facing4 = iota
	FaceUp
	FaceLeft
	FaceRight
)

// Sizes of the art in pixels [spec 10]. The renderer anchors character
// sprites at bottom-centre on sim actor positions.
const (
	CharW, CharH         = 24, 32
	DogW, DogH           = 32, 24
	PortraitW, PortraitH = 16, 16
)

// Character is one character's sprites.
type Character struct {
	Idle     [4]*ebiten.Image   // by Facing4
	Walk     [4][]*ebiten.Image // by Facing4, 2–3 frames each
	Ball     *ebiten.Image      // flying pose, head pointing right; rotate to aim
	Carried  *ebiten.Image      // held in a dog's mouth
	Portrait *ebiten.Image      // 16×16 head for the roster
}

// Dog is one of the two dogs. Frames face right; flip for left.
type Dog struct {
	Run   []*ebiten.Image // 4 frames
	Carry []*ebiten.Image // running while holding a character
}

// Art is everything the renderer needs.
type Art struct {
	Characters []Character   // index = sim.ActorID = roster index
	Dogs       [2]Dog        // [0] dog1_boss (blue tie), [1] dog2_banwan (red tie)
	Crown      *ebiten.Image // 16×16 overlay on the boss portrait
	Collar     *ebiten.Image // 16×16 overlay on outfield employees' portraits
	Court      *ebiten.Image // full 480×270 background drawn from sim.Court
	Font       text.Face     // CJK-capable pixel font
}

// Load builds the art for chars.
//
// TODO(agent-assets): load processed sprites from assets/sprites and a
// pixel font; replace the placeholders below. Keep the signature.
func Load(chars []roster.Character) (*Art, error) {
	return placeholder(chars)
}
