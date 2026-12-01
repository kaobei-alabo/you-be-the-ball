package courtgen

import (
	"image"
	"testing"
)

func TestCharSpriteOutlinesAndPanicsOnUnknownKey(t *testing.T) {
	s := charSprite(pal(byte('a'), Wood.Mid), "a.", ".a")
	if s.Bounds() != image.Rect(0, 0, 4, 4) {
		t.Fatalf("bounds %v, want 4x4 with margin", s.Bounds())
	}
	if s.RGBAAt(1, 1) != Wood.Mid || s.RGBAAt(2, 1) != outlineCol || s.RGBAAt(0, 0).A != 0 {
		t.Errorf("unexpected pixels: %v %v %v", s.RGBAAt(1, 1), s.RGBAAt(2, 1), s.RGBAAt(0, 0))
	}
	defer func() {
		if recover() == nil {
			t.Error("unknown key did not panic")
		}
	}()
	charSprite(pal(byte('a'), Wood.Mid), "ab")
}

func TestFlipH(t *testing.T) {
	s := charSprite(pal(byte('a'), Wood.Mid, byte('b'), Wood.Dark), "ab")
	f := flipH(s)
	if f.RGBAAt(1, 1) != Wood.Dark || f.RGBAAt(2, 1) != Wood.Mid {
		t.Errorf("flipH did not mirror: %v %v", f.RGBAAt(1, 1), f.RGBAAt(2, 1))
	}
}

func TestEveryScreenKindIsOpaqueAndDistinct(t *testing.T) {
	seen := map[[4]uint8]bool{}
	for k := 0; k < screenKinds; k++ {
		sum := [4]uint8{}
		for y := 0; y < 8; y++ {
			for x := 0; x < 18; x++ {
				c := screenPixel(k, x, y, 18, 8)
				if c.A != 0xff {
					t.Fatalf("screen %d pixel (%d,%d) transparent", k, x, y)
				}
				sum[0] += c.R
				sum[1] += c.G
				sum[2] += c.B
			}
		}
		if seen[sum] {
			t.Errorf("screen %d looks like another", k)
		}
		seen[sum] = true
	}
}

func TestSpritesAreBuilt(t *testing.T) {
	all := append([]sprite{}, smallItems...)
	all = append(all, cornerItems...)
	all = append(all, plantTall(), bookshelf(), waterCooler(), sofa(sofaUp, true), flipChart(), copier())
	for k := 0; k < screenKinds; k++ {
		all = append(all, monitorFront(k, bezelDark), monitorSide(k, bezelWhite), laptopFront(k), laptopSide(k))
	}
	for i, s := range all {
		if s.Bounds().Dx() < 3 || s.Bounds().Dy() < 3 {
			t.Errorf("sprite %d too small: %v", i, s.Bounds())
		}
	}
	for _, seat := range []Seat{SeatN, SeatS, SeatW, SeatE} {
		if len(chairSprites[seat]) != len(chairRamps) {
			t.Errorf("seat %d has %d chairs", seat, len(chairSprites[seat]))
		}
	}
}

func TestMixAndShade(t *testing.T) {
	a, b := rgb(0x000000), rgb(0xffffff)
	if got := mix(a, b, 0.5); got != rgb(0x808080) {
		t.Errorf("mix = %v", got)
	}
	if got := shade(rgb(0x808080), 3); got != rgb(0xffffff) {
		t.Errorf("shade clamps: %v", got)
	}
}
