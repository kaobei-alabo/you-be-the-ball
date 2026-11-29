package art

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"you-be-the-ball-cpn/assets"
)

func TestBothFontsEmbeddedAndParse(t *testing.T) {
	for _, f := range []fontSpec{fontLarge, fontSmall} {
		raw, err := fs.ReadFile(assets.FS, f.file)
		if err != nil {
			t.Fatalf("read %s: %v", f.file, err)
		}
		face, err := parseFace(raw, f.size)
		if err != nil {
			t.Fatalf("parse %s: %v", f.file, err)
		}
		if face.Size != float64(f.size) {
			t.Errorf("%s size %v, want %d", f.file, face.Size, f.size)
		}
	}
}

func TestLoadFontsSizes(t *testing.T) {
	big, small := loadFonts(assets.FS)
	if g, ok := big.(*text.GoTextFace); !ok || g.Size != 12 {
		t.Errorf("Font = %#v, want 12 px GoTextFace", big)
	}
	if g, ok := small.(*text.GoTextFace); !ok || g.Size != 8 {
		t.Errorf("FontSmall = %#v, want 8 px GoTextFace", small)
	}
	if w, _ := text.Measure("名單", small, 0); w <= 0 {
		t.Error("8 px font measures CJK text as empty")
	}
}

func TestLoadFontsSmallFallsBackToLarge(t *testing.T) {
	raw, err := fs.ReadFile(assets.FS, fontLarge.file)
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{fontLarge.file: {Data: raw}}
	big, small := loadFonts(fsys)
	if big != small {
		t.Error("missing 8 px font should fall back to the 12 px face")
	}
}
