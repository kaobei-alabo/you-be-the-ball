package sprites

import (
	"image"
	"image/color"
	"io/fs"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/characters"
	"github.com/kaobei-alabo/you-be-the-ball/characters/avatar"
)

func cast(t *testing.T) []characters.Character {
	t.Helper()
	cs, err := characters.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

// TestCommittedSheetsAreUpToDate fails when a look or a part changed but
// `go run ./characters/cmd/sprites` was not run again.
func TestCommittedSheetsAreUpToDate(t *testing.T) {
	for _, c := range cast(t) {
		a, err := avatar.For(c)
		if err != nil {
			t.Fatal(err)
		}
		disk, err := Load(c.ID)
		if err != nil {
			t.Errorf("%s: %v (run go run ./characters/cmd/sprites)", c.ID, err)
			continue
		}
		if !samePixels(disk, Draw(a)) {
			t.Errorf("%s is stale; run go run ./characters/cmd/sprites", c.ID)
		}
	}
}

// TestEverySheetIsSomeonesInTheCast: an extra or a removed character
// leaves no sheet behind.
func TestEverySheetIsSomeonesInTheCast(t *testing.T) {
	files, err := fs.Glob(FS, "*.png")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, c := range cast(t) {
		want[File(c.ID)] = true
	}
	for _, f := range files {
		if !want[f] {
			t.Errorf("%s belongs to no one in the cast", f)
		}
	}
	if len(files) != len(want) {
		t.Errorf("%d sheets for a cast of %d", len(files), len(want))
	}
}

func TestLayout(t *testing.T) {
	img, err := Load(cast(t)[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Size(); got != image.Pt(SheetW, SheetH) {
		t.Errorf("sheet is %v, want %dx%d", got, SheetW, SheetH)
	}
	cells := []image.Rectangle{Portrait()}
	for _, d := range avatar.Dirs {
		cells = append(cells, Idle(d))
	}
	for i, a := range cells {
		if !a.In(image.Rect(0, 0, SheetW, SheetH)) {
			t.Errorf("cell %v is off the sheet", a)
		}
		for _, b := range cells[i+1:] {
			if a.Overlaps(b) {
				t.Errorf("cells %v and %v overlap", a, b)
			}
		}
	}
}

func samePixels(a, b image.Image) bool {
	if a.Bounds().Size() != b.Bounds().Size() {
		return false
	}
	ab, bb := a.Bounds(), b.Bounds()
	for y := 0; y < ab.Dy(); y++ {
		for x := 0; x < ab.Dx(); x++ {
			if color.RGBAModel.Convert(a.At(ab.Min.X+x, ab.Min.Y+y)) != color.RGBAModel.Convert(b.At(bb.Min.X+x, bb.Min.Y+y)) {
				return false
			}
		}
	}
	return true
}
