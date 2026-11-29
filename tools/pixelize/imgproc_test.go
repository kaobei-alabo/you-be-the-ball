package main

import (
	"image"
	"image/color"
	"testing"
)

var (
	red  = color.RGBA{255, 0, 0, 255}
	blue = color.RGBA{0, 0, 255, 255}
	blk  = color.RGBA{0, 0, 0, 255}
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := newImg(w, h)
	Fill(img, img.Bounds(), c)
	return img
}

func TestCropSizeAndOverhang(t *testing.T) {
	src := solid(10, 10, red)
	out := Crop(src, image.Rect(5, 5, 15, 15))
	if out.Bounds().Dx() != 10 || out.Bounds().Dy() != 10 {
		t.Fatalf("size = %v", out.Bounds())
	}
	if out.RGBAAt(0, 0) != red {
		t.Error("in-range pixel lost")
	}
	if out.RGBAAt(9, 9).A != 0 {
		t.Error("overhang should be transparent")
	}
}

func TestDownscaleAverages(t *testing.T) {
	src := newImg(4, 2)
	Fill(src, image.Rect(0, 0, 2, 2), red)
	Fill(src, image.Rect(2, 0, 4, 2), blue)
	out := Downscale(src, 2, 1)
	if out.RGBAAt(0, 0) != red || out.RGBAAt(1, 0) != blue {
		t.Errorf("got %v %v", out.RGBAAt(0, 0), out.RGBAAt(1, 0))
	}
	mix := Downscale(src, 1, 1).RGBAAt(0, 0)
	if mix.R < 120 || mix.R > 135 || mix.B < 120 || mix.B > 135 {
		t.Errorf("average = %v", mix)
	}
}

func TestQuantizeLimitsPalette(t *testing.T) {
	img := newImg(16, 1)
	for x := 0; x < 16; x++ {
		img.SetRGBA(x, 0, color.RGBA{uint8(x * 16), uint8(255 - x*16), 7, 255})
	}
	out, pal := Quantize(img, 4)
	if len(pal) > 4 || len(pal) < 2 {
		t.Fatalf("palette size %d", len(pal))
	}
	seen := map[color.RGBA]bool{}
	for x := 0; x < 16; x++ {
		seen[out.RGBAAt(x, 0)] = true
	}
	if len(seen) > 4 {
		t.Errorf("%d distinct colours", len(seen))
	}
}

func TestQuantizeKeepsTransparency(t *testing.T) {
	img := newImg(2, 1)
	img.SetRGBA(0, 0, red)
	out, _ := Quantize(img, 2)
	if out.RGBAAt(1, 0).A != 0 || out.RGBAAt(0, 0) != red {
		t.Error("transparency or colour changed")
	}
}

func TestOutlineGrowsAndSurrounds(t *testing.T) {
	out := Outline(solid(3, 3, red), blk)
	if out.Bounds().Dx() != 5 || out.Bounds().Dy() != 5 {
		t.Fatalf("size %v", out.Bounds())
	}
	if out.RGBAAt(1, 1) != red || out.RGBAAt(0, 1) != blk || out.RGBAAt(1, 0) != blk {
		t.Error("outline misplaced")
	}
	if out.RGBAAt(0, 0).A != 0 {
		t.Error("corner should stay empty (4-neighbourhood)")
	}
}

func TestCompositeClipsAndSkipsTransparent(t *testing.T) {
	dst := solid(4, 4, blue)
	src := newImg(3, 3)
	src.SetRGBA(0, 0, red)
	src.SetRGBA(2, 2, red)
	Composite(dst, src, 2, 2)
	if dst.RGBAAt(2, 2) != red {
		t.Error("pixel not drawn")
	}
	if dst.RGBAAt(3, 3) != blue {
		t.Error("transparent source pixel overwrote dst")
	}
	Composite(dst, src, -5, -5) // fully outside: must not panic
}

func TestEllipseMaskRoundsCorners(t *testing.T) {
	out := EllipseMask(solid(12, 12, red), 2)
	if out.RGBAAt(0, 0).A != 0 || out.RGBAAt(6, 6) != red {
		t.Error("corner not cleared or centre lost")
	}
}

func TestRotate90CWHeadGoesRight(t *testing.T) {
	img := newImg(2, 3)
	img.SetRGBA(0, 0, red) // top-left
	out := Rotate90CW(img)
	if out.Bounds().Dx() != 3 || out.Bounds().Dy() != 2 {
		t.Fatalf("size %v", out.Bounds())
	}
	if out.RGBAAt(2, 0) != red {
		t.Error("top-left should land top-right")
	}
}

func TestMedianColor(t *testing.T) {
	img := solid(5, 5, red)
	img.SetRGBA(0, 0, blue)
	if got := MedianColor(img, img.Bounds()); got != red {
		t.Errorf("median = %v", got)
	}
}
