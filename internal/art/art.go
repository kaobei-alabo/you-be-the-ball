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

// Sizes of the art in pixels [spec 15.1]. The renderer anchors character
// sprites at bottom-centre on sim actor positions. Crown and Collar are
// PortraitW×PortraitH overlays drawn at the portrait's origin.
const (
	CharW, CharH         = 20, 28       // big-head chibi, 4 directions
	BallW, BallH         = CharH, CharW // flying pose, head pointing right
	DogW, DogH           = 24, 18       // side view, facing right
	HeroW, HeroH         = 52, 60       // front-facing dog portrait for the cinematic
	PortraitW, PortraitH = 20, 20
)

// Character is one character's sprites.
type Character struct {
	Idle     [4]*ebiten.Image   // by Facing4
	Walk     [4][]*ebiten.Image // by Facing4, 2–3 frames each
	Ball     *ebiten.Image      // flying pose, head pointing right; rotate to aim
	Carried  *ebiten.Image      // limp, held by the collar in a dog's mouth
	Portrait *ebiten.Image      // PortraitW×PortraitH head for the roster
}

// Dog is one of the two dogs. Frames face right; flip for left.
type Dog struct {
	Run   []*ebiten.Image // 4 frames
	Carry []*ebiten.Image // running while holding a character
	Hero  *ebiten.Image   // HeroW×HeroH front-facing pose for the full-screen cinematic [15.5]
}

// Art is everything the renderer needs.
type Art struct {
	Characters []Character   // index = sim.ActorID = roster index
	Dogs       [2]Dog        // [0] dog1_boss (blue tie), [1] dog2_banwan (red tie)
	Crown      *ebiten.Image // PortraitW×PortraitH overlay on the boss portrait
	Collar     *ebiten.Image // PortraitW×PortraitH overlay on outfield employees' portraits
	Court      *ebiten.Image // full 384×216 background drawn from sim.Court
	Font       text.Face     // CJK-capable pixel font, ~12 px (HUD, menus)
	FontSmall  text.Face     // CJK-capable pixel font, ~8 px (roster names, tags)
}
