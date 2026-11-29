package main

import (
	"image"
	"image/color"
	"testing"

	"you-be-the-ball-cpn/internal/art/sheet"
)

// syntheticPhoto is a white background with a skin-coloured face and dark hair.
func syntheticPhoto() *image.RGBA {
	img := solid(256, 256, color.RGBA{250, 250, 250, 255})
	FillEllipse(img, 128, 120, 60, 75, color.RGBA{230, 180, 150, 255})
	Fill(img, image.Rect(68, 40, 188, 80), color.RGBA{30, 25, 25, 255})
	return img
}

func opaque(img *image.RGBA, r image.Rectangle) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y).A > 0 {
				n++
			}
		}
	}
	return n
}

func TestBuildHeadViewsAreSameSize(t *testing.T) {
	h := BuildHead(syntheticPhoto(), Look{Crop: image.Rect(30, 10, 226, 206), Glasses: true, Beard: 2})
	for name, v := range map[string]*image.RGBA{"front": h.Front, "back": h.Back, "right": h.Right, "closed": h.Closed} {
		if v.Bounds().Dx() != HeadPx+2 || v.Bounds().Dy() != HeadPx+2 {
			t.Errorf("%s head is %v", name, v.Bounds())
		}
		if opaque(v, v.Bounds()) < 60 {
			t.Errorf("%s head nearly empty", name)
		}
	}
	if Luma(h.Hair) > Luma(h.Skin) {
		t.Errorf("hair %v should be darker than skin %v", h.Hair, h.Skin)
	}
}

func TestBuildCharacterSheetLayout(t *testing.T) {
	h := BuildHead(syntheticPhoto(), defaultLook)
	for _, boss := range []bool{false, true} {
		sh := BuildCharacter(h, Outfit{Shirt: color.RGBA{200, 50, 50, 255}, Boss: boss})
		if b := sh.Bounds(); b.Dx() != sheet.CharSheetW || b.Dy() != sheet.CharSheetH {
			t.Fatalf("sheet %v", b)
		}
		for name, r := range sheet.CharFrames() {
			if opaque(sh, r) < 20 {
				t.Errorf("boss=%v frame %s empty", boss, name)
			}
		}
	}
}

func TestIdleFeetOnBottomRow(t *testing.T) {
	h := BuildHead(syntheticPhoto(), defaultLook)
	sh := BuildCharacter(h, Outfit{Shirt: color.RGBA{50, 50, 200, 255}})
	for d := 0; d < 4; d++ {
		r := sheet.Idle(d)
		bottom := image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y)
		if opaque(sh, bottom) == 0 {
			t.Errorf("dir %d: feet not on bottom row", d)
		}
	}
}

func TestBuildDogAndOverlays(t *testing.T) {
	d := BuildDog(DogLook{Fur: color.RGBA{240, 235, 225, 255}, Tie: color.RGBA{60, 140, 230, 255}})
	if b := d.Bounds(); b.Dx() != sheet.DogSheetW || b.Dy() != sheet.DogSheetH {
		t.Fatalf("dog sheet %v", b)
	}
	for i := 0; i < sheet.DogFrames; i++ {
		if opaque(d, sheet.DogRun(i)) < 100 || opaque(d, sheet.DogCarry(i)) < 100 {
			t.Errorf("dog frame %d empty", i)
		}
	}
	ov := BuildOverlays()
	if opaque(ov, sheet.Crown()) == 0 || opaque(ov, sheet.Collar()) == 0 {
		t.Error("overlay empty")
	}
}

func TestSampleDogFurFallsBackWhenDark(t *testing.T) {
	if got := SampleDogFur(solid(40, 40, color.RGBA{20, 20, 20, 255})); got != dogFurFall {
		t.Errorf("got %v", got)
	}
}

func TestClearBackgroundOnlyRemovesConnectedBackground(t *testing.T) {
	img := solid(10, 10, color.RGBA{255, 255, 255, 255})
	Fill(img, image.Rect(3, 3, 7, 7), color.RGBA{200, 100, 80, 255})
	Put(img, 5, 5, color.RGBA{255, 255, 255, 255}) // white inside the face must survive
	clearBackground(img, color.RGBA{255, 255, 255, 255})
	if img.RGBAAt(0, 0).A != 0 {
		t.Error("border background not cleared")
	}
	if img.RGBAAt(5, 5).A == 0 || img.RGBAAt(4, 4).A == 0 {
		t.Error("face pixels were cleared")
	}
}

func TestLookForFallsBack(t *testing.T) {
	if lookFor("nobody-new") != defaultLook {
		t.Error("unknown id should use defaultLook")
	}
	if lookFor("salim").Glasses != true {
		t.Error("known id lost its traits")
	}
}

func TestParseHex(t *testing.T) {
	if c, err := parseHex("#102030"); err != nil || c != (color.RGBA{0x10, 0x20, 0x30, 255}) {
		t.Errorf("got %v %v", c, err)
	}
	if _, err := parseHex("red"); err == nil {
		t.Error("want error")
	}
}
