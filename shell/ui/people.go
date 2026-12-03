package ui

import (
	"image"
	"log"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
	"github.com/kaobei-alabo/you-be-the-ball/characters/sprites"
)

// The cast as the shared layer draws them (characters/sprites), for any
// screen to show who someone is: standing, or the portrait [spec Q18].

var (
	sheetsMu sync.Mutex
	sheets   = map[string]*ebiten.Image{} // nil: no sheet for that id
)

// sheet is character id's sheet, loaded once; nil if there is none.
func sheet(id string) *ebiten.Image {
	sheetsMu.Lock()
	defer sheetsMu.Unlock()
	img, ok := sheets[id]
	if !ok {
		src, err := sprites.Load(id)
		if err != nil {
			log.Printf("ui: %v", err) // an id from an older or newer app: draw no one
		} else {
			img = ebiten.NewImageFromImage(src)
		}
		sheets[id] = img
	}
	return img
}

// Person is how to draw someone.
type Person struct {
	Scale int  // whole pixels per sprite pixel; 0 is 1
	Faded bool // see-through, for someone away
	// Shadow draws a dark see-through shape in place of the person: a
	// seat the computer will fill, its character not yet known.
	Shadow bool
}

func (p Person) scale() int { return max(p.Scale, 1) }

func (p Person) options(x, y int) *ebiten.DrawImageOptions {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(p.scale()), float64(p.scale()))
	op.GeoM.Translate(float64(x), float64(y))
	switch {
	case p.Shadow:
		op.ColorScale.Scale(0, 0, 0, 0.3)
	case p.Faded:
		op.ColorScale.ScaleAlpha(0.35)
	}
	return op
}

// StandingSize is how big a standing person is drawn at scale.
func StandingSize(scale int) image.Point {
	return image.Pt(avatar.FrameW*max(scale, 1), avatar.FrameH*max(scale, 1))
}

// DrawStanding draws character id standing, facing the viewer, with their
// feet at (x, y): x is the middle, y the ground.
func DrawStanding(dst *ebiten.Image, id string, x, y int, p Person) {
	img := sheet(id)
	if img == nil {
		return
	}
	size := StandingSize(p.scale())
	sub := img.SubImage(sprites.Idle(avatar.Down)).(*ebiten.Image)
	dst.DrawImage(sub, p.options(x-size.X/2, y-size.Y))
}

// PortraitSize is how big a portrait is drawn at scale.
func PortraitSize(scale int) image.Point {
	return image.Pt(avatar.PortraitW*max(scale, 1), avatar.PortraitH*max(scale, 1))
}

// DrawPortrait draws character id's head and shoulders with the top-left
// at (x, y).
func DrawPortrait(dst *ebiten.Image, id string, x, y int, p Person) {
	img := sheet(id)
	if img == nil {
		return
	}
	sub := img.SubImage(sprites.Portrait()).(*ebiten.Image)
	dst.DrawImage(sub, p.options(x, y))
}
