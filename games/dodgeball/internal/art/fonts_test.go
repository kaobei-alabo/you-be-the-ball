package art

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/assets"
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

func TestTitleFaceIsIntegerScaledCopy(t *testing.T) {
	big, _ := loadFonts(assets.FS)
	title := TitleFace(big)
	g, ok := title.(*text.GoTextFace)
	if !ok || g.Size != FontSize*FontTitleScale {
		t.Fatalf("TitleFace = %#v, want %d px GoTextFace", title, FontSize*FontTitleScale)
	}
	if big.(*text.GoTextFace).Size != FontSize {
		t.Error("TitleFace modified the original face")
	}
	w1, _ := text.Measure("名單", big, 0)
	w2, _ := text.Measure("名單", title, 0)
	if w2 != w1*FontTitleScale {
		t.Errorf("title width %v, want %v", w2, w1*FontTitleScale)
	}
}

func TestScaledFaceEdgeCases(t *testing.T) {
	big, _ := loadFonts(assets.FS)
	if g := ScaledFace(big, 0).(*text.GoTextFace); g.Size != FontSize {
		t.Errorf("k=0 size %v, want %d", g.Size, FontSize)
	}
	fallback := loadFont(fstest.MapFS{}) // bitmapfont: not resizable
	if ScaledFace(fallback, 2) != fallback {
		t.Error("non-GoTextFace should be returned unchanged")
	}
}
