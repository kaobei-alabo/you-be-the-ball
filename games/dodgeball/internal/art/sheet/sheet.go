// Package sheet defines the on-disk sprite-sheet layout shared by the
// avatar tool (writer), internal/art (loader) and the tests. It has no
// ebiten dependency so plain Go code can decode sheets with image/png.
//
// Character sheet: assets/sprites/<id>.png, 260×280 px, transparent bg.
//
//	row 0 (y=0):   idle down @x=0, up @40, left @80, right @120   (40×56 each)
//	               carried @x=160 (40×56), ball @x=200 (20×20, curled up),
//	               portrait @x=256 (40×40)
//	rows 1–4:      walk frames, 3 per direction (down,up,left,right = rows
//	               1..4), frame i @x=40*i, y=56*(1+dir)   (40×56 each).
//	               Play 0,1,2,1 for a smooth cycle (frame 1 is the passing pose).
//
// Dog sheet: assets/sprites/<dog id>.png, 296×120 px: row 0 (y=0) = 4 run
// frames, row 1 (y=36) = 4 carry frames, 48×36 each, facing right; the
// 104×120 front-facing hero pose is at x=192, y=0.
//
// Overlay sheet: assets/sprites/overlays.png, 80×40 px: crown @x=0,
// collar @x=40 (40×40 each, drawn over a 40×40 portrait).
package sheet

import (
	"fmt"
	"image"

	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
)

// Frame sizes; internal/art asserts these equal art.CharW etc. A person's
// and a dog's frames are the shared layer's.
const (
	CharW, CharH         = avatar.FrameW, avatar.FrameH
	BallW, BallH         = 20, 20 // curled into a dodgeball [spec 17.1]
	DogW, DogH           = avatar.DogW, avatar.DogH
	HeroW, HeroH         = 104, 120
	PortraitW, PortraitH = avatar.PortraitW, avatar.PortraitH
	WalkFrames           = 3
	DogFrames            = 4
)

// Sheet sizes.
const (
	CharSheetW, CharSheetH = CharW*5 + BallW + PortraitW, CharH * 5
	DogSheetW, DogSheetH   = DogW*DogFrames + HeroW, HeroH
	OverlaySheetW          = PortraitW * 2
	OverlaySheetH          = PortraitH
)

// DogIDs are the dog sheet file names (without .png): boss's dog, then banwan's.
var DogIDs = [2]string{"dog1_boss", "dog2_banwan"}

// OverlayFile is the crown/collar sheet's file name under sprites/.
const OverlayFile = "overlays.png"

func rect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

// Idle returns the idle frame for direction d (0 down, 1 up, 2 left, 3 right).
func Idle(d int) image.Rectangle { return rect(CharW*d, 0, CharW, CharH) }

// Carried is the limp pose of a character held by the collar.
func Carried() image.Rectangle { return rect(CharW*4, 0, CharW, CharH) }

// Ball is the flying pose.
func Ball() image.Rectangle { return rect(CharW*5, 0, BallW, BallH) }

// Portrait is the roster head.
func Portrait() image.Rectangle { return rect(CharW*5+BallW, 0, PortraitW, PortraitH) }

// Walk returns walk frame i for direction d.
func Walk(d, i int) image.Rectangle { return rect(CharW*i, CharH*(1+d), CharW, CharH) }

// DogRun returns run frame i.
func DogRun(i int) image.Rectangle { return rect(DogW*i, 0, DogW, DogH) }

// DogCarry returns carry frame i.
func DogCarry(i int) image.Rectangle { return rect(DogW*i, DogH, DogW, DogH) }

// DogHero is the front-facing cinematic pose.
func DogHero() image.Rectangle { return rect(DogW*DogFrames, 0, HeroW, HeroH) }

// Crown locates the crown overlay in overlays.png.
func Crown() image.Rectangle { return rect(0, 0, PortraitW, PortraitH) }

// Collar locates the collar overlay in overlays.png.
func Collar() image.Rectangle { return rect(PortraitW, 0, PortraitW, PortraitH) }

// CharFrames names every frame on a character sheet, for tests and previews.
func CharFrames() map[string]image.Rectangle {
	m := map[string]image.Rectangle{
		"carried": Carried(), "ball": Ball(), "portrait": Portrait(),
	}
	for d := 0; d < 4; d++ {
		m[fmt.Sprintf("idle%d", d)] = Idle(d)
		for i := 0; i < WalkFrames; i++ {
			m[fmt.Sprintf("walk%d_%d", d, i)] = Walk(d, i)
		}
	}
	return m
}
