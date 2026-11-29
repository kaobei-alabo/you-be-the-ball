// Package art loads every image and font the renderer draws [spec 10].
// The public types here are the contract between the asset pipeline and the
// renderer. Load (load.go) reads processed sprites from assets/sprites and
// falls back to placeholder.go for anything missing.
package art

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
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
	Hero  *ebiten.Image   // ~48×48 front-facing pose for the full-screen cinematic [15.5]
}

// Art is everything the renderer needs.
type Art struct {
	Characters []Character   // index = sim.ActorID = roster index
	Dogs       [2]Dog        // [0] dog1_boss (blue tie), [1] dog2_banwan (red tie)
	Crown      *ebiten.Image // 16×16 overlay on the boss portrait
	Collar     *ebiten.Image // 16×16 overlay on outfield employees' portraits
	Court      *ebiten.Image // full 480×270 background drawn from sim.Court
	Font       text.Face     // CJK-capable pixel font, ~12 px (HUD, menus)
	FontSmall  text.Face     // CJK-capable pixel font, ~8 px (roster names, tags)
}
