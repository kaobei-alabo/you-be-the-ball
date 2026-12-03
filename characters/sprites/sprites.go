// Package sprites is the cast drawn by the shared layer (characters/avatar)
// ahead of time, for every game and the app to show [spec Q15]: each
// person standing in every direction, and their portrait. Make them again
// with `go run ./characters/cmd/sprites` after changing a look; a test
// fails while they are stale.
//
// Sheet layout, one <id>.png per cast member, transparent:
//
//	x = 0, 40, 80, 120: standing, facing down, up, left, right (40×56 each)
//	x = 160:            portrait (40×40)
//
// It does not import Ebitengine.
package sprites

import (
	"embed"
	"fmt"
	"image"
	"image/png"

	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
)

// FS holds one sheet per cast member, named <id>.png.
//
//go:embed *.png
var FS embed.FS

// Sheet size.
const (
	SheetW = 4*avatar.FrameW + avatar.PortraitW
	SheetH = avatar.FrameH
)

// Idle locates the standing frame facing d on a sheet.
func Idle(d avatar.Dir) image.Rectangle {
	x := int(d) * avatar.FrameW
	return image.Rect(x, 0, x+avatar.FrameW, avatar.FrameH)
}

// Portrait locates the portrait on a sheet.
func Portrait() image.Rectangle {
	x := 4 * avatar.FrameW
	return image.Rect(x, 0, x+avatar.PortraitW, avatar.PortraitH)
}

// File is the sheet's name in FS for character id.
func File(id string) string { return id + ".png" }

// Draw renders a's sheet.
func Draw(a avatar.Avatar) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, SheetW, SheetH))
	for _, d := range avatar.Dirs {
		r := Idle(d)
		avatar.Blit(out, a.Idle(d), r.Min.X, r.Min.Y)
	}
	r := Portrait()
	avatar.Blit(out, a.Portrait(), r.Min.X, r.Min.Y)
	return out
}

// Load reads character id's sheet.
func Load(id string) (image.Image, error) {
	f, err := FS.Open(File(id))
	if err != nil {
		return nil, fmt.Errorf("sprites: %w", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("sprites: %s: %w", id, err)
	}
	return img, nil
}
