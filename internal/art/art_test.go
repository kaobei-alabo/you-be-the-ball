package art

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"path"
	"strings"
	"testing"
	"testing/fstest"

	"you-be-the-ball-cpn/assets"
	"you-be-the-ball-cpn/internal/art/sheet"
	"you-be-the-ball-cpn/internal/roster"
)

func decode(t *testing.T, name string) image.Image {
	t.Helper()
	raw, err := fs.ReadFile(assets.FS, name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	return img
}

func alphaCount(img image.Image, r image.Rectangle) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				n++
			}
		}
	}
	return n
}

func TestSheetConstantsMatchContract(t *testing.T) {
	if sheet.CharW != CharW || sheet.CharH != CharH || sheet.DogW != DogW ||
		sheet.DogH != DogH || sheet.PortraitW != PortraitW || sheet.PortraitH != PortraitH ||
		sheet.BallW != BallW || sheet.BallH != BallH || sheet.HeroW != HeroW || sheet.HeroH != HeroH {
		t.Fatal("sheet frame sizes differ from the art size constants")
	}
	// spec 15.1: 20x28 chibi, 20x20 portrait, ball pose is the body on its side
	if CharW != 20 || CharH != 28 || PortraitW != 20 || PortraitH != 20 || BallW != CharH || BallH != CharW {
		t.Errorf("sizes = char %dx%d portrait %dx%d ball %dx%d", CharW, CharH, PortraitW, PortraitH, BallW, BallH)
	}
}

func TestEveryCharacterHasSheetWithMatchingFrames(t *testing.T) {
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chars {
		img := decode(t, "sprites/"+c.ID+".png")
		if b := img.Bounds(); b.Dx() != sheet.CharSheetW || b.Dy() != sheet.CharSheetH {
			t.Errorf("%s: sheet is %v", c.ID, b)
			continue
		}
		for name, r := range sheet.CharFrames() {
			if !r.In(img.Bounds()) {
				t.Errorf("%s/%s: frame %v outside sheet", c.ID, name, r)
			}
			w, h := CharW, CharH
			switch name {
			case "ball":
				w, h = BallW, BallH
			case "portrait":
				w, h = PortraitW, PortraitH
			}
			if r.Dx() != w || r.Dy() != h {
				t.Errorf("%s/%s: frame is %dx%d, want %dx%d", c.ID, name, r.Dx(), r.Dy(), w, h)
			}
			if alphaCount(img, r) < 20 {
				t.Errorf("%s/%s: frame is (nearly) empty", c.ID, name)
			}
		}
	}
}

func TestDogAndOverlaySheets(t *testing.T) {
	for _, id := range sheet.DogIDs {
		img := decode(t, "sprites/"+id+".png")
		if b := img.Bounds(); b.Dx() != sheet.DogSheetW || b.Dy() != sheet.DogSheetH {
			t.Errorf("%s: sheet is %v", id, b)
		}
		for i := 0; i < sheet.DogFrames; i++ {
			if alphaCount(img, sheet.DogRun(i)) < 100 || alphaCount(img, sheet.DogCarry(i)) < 100 {
				t.Errorf("%s: frame %d empty", id, i)
			}
		}
		if r := sheet.DogHero(); r.Dx() != HeroW || r.Dy() != HeroH || !r.In(img.Bounds()) || alphaCount(img, r) < 600 {
			t.Errorf("%s: hero frame %v missing or empty", id, r)
		}
	}
	ov := decode(t, "sprites/"+sheet.OverlayFile)
	if b := ov.Bounds(); b.Dx() != sheet.OverlaySheetW || b.Dy() != sheet.OverlaySheetH {
		t.Errorf("overlays: %v", b)
	}
	if alphaCount(ov, sheet.Crown()) == 0 || alphaCount(ov, sheet.Collar()) == 0 {
		t.Error("crown or collar empty")
	}
}

func TestFSHasNoRawPhotos(t *testing.T) {
	err := fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == "raw" || strings.HasPrefix(p, "raw/") {
			t.Errorf("embedded FS contains %s", p)
		}
		switch strings.ToLower(path.Ext(p)) {
		case ".jpg", ".jpeg":
			t.Errorf("embedded FS contains photo-like file %s", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReadSheetFallsBackOnlyWhenMissing(t *testing.T) {
	var good bytes.Buffer
	if err := png.Encode(&good, image.NewRGBA(image.Rect(0, 0, 4, 2))); err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{
		"sprites/good.png":  {Data: good.Bytes()},
		"sprites/bad.png":   {Data: []byte("not a png")},
		"sprites/small.png": {Data: good.Bytes()},
	}
	if _, ok, err := readSheet(fsys, "missing.png", 4, 2); ok || err != nil {
		t.Errorf("missing: ok=%v err=%v, want placeholder fallback (false, nil)", ok, err)
	}
	if _, ok, err := readSheet(fsys, "good.png", 4, 2); !ok || err != nil {
		t.Errorf("good: ok=%v err=%v", ok, err)
	}
	if _, _, err := readSheet(fsys, "bad.png", 4, 2); err == nil {
		t.Error("malformed png: want error")
	}
	if _, _, err := readSheet(fsys, "small.png", 8, 8); err == nil {
		t.Error("wrong size: want error")
	}
}

func TestFontIsEmbedded(t *testing.T) {
	for _, f := range []string{FontFile, "fonts/OFL.txt"} {
		if _, err := fs.Stat(assets.FS, f); err != nil {
			t.Error(err)
		}
	}
}
