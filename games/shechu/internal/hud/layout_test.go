package hud

import (
	"fmt"
	"image"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// TestTextFits draws every element with the longest names and checks each
// piece of text: no wider than the room it was given, on the screen, and,
// on the 1x screen layers, never on top of another piece of text (which is
// how a cramped panel shows).
func TestTextFits(t *testing.T) {
	for _, e := range allViews {
		for _, k := range []int{1, 2} {
			if k == 2 && e.screen && testing.Short() {
				continue // a screen is drawn on the 1x layer: at 2x the same text in the same places
			}
			t.Run(fmt.Sprintf("%s-k%d", e.name, k), func(t *testing.T) {
				var log []textRec
				h := New(nil)
				h.log = &log
				e.draw(t, h, plain(k), k, true)
				if len(log) == 0 {
					t.Fatal("no text drawn")
				}
				screen := image.Rect(0, 0, ui.ScreenW, ui.ScreenH)
				if !e.screen {
					screen = image.Rect(0, topBarH*k, ui.ScreenW*k, bottomY*k)
				}
				for _, r := range log {
					if r.box.Dx() > r.room.Dx()+1 {
						t.Errorf("%q is %d px wide in a room of %d", r.s, r.box.Dx(), r.room.Dx())
					}
					if e.screen && !r.box.In(screen) {
						t.Errorf("%q at %v runs off the screen", r.s, r.box)
					}
				}
				if e.screen {
					overlaps(t, log)
				}
			})
		}
	}
}

// overlaps fails on any two pieces of text whose boxes cross (by more
// than a pixel, the fonts' empty line gap).
func overlaps(t *testing.T, log []textRec) {
	t.Helper()
	for i := range log {
		for j := i + 1; j < len(log); j++ {
			a, b := log[i].box.Inset(1), log[j].box.Inset(1)
			if a.Overlaps(b) && log[i].s != "" && log[j].s != "" {
				t.Errorf("%q %v and %q %v overlap", log[i].s, log[i].box, log[j].s, log[j].box)
			}
		}
	}
}

// TestFitCutsLongText: fit leaves what fits and cuts the rest with 「…」.
func TestFitCutsLongText(t *testing.T) {
	face := ui.Font()
	for _, c := range []struct {
		s    string
		w    float64
		same bool
	}{
		{"業務", 100, true},
		{view.LongName, 200, true},
		{view.LongName, 60, false},
		{"abcdefghijklmnop", 40, false},
	} {
		got := fit(face, c.s, c.w)
		if (got == c.s) != c.same || ui.Width(face, got) > c.w {
			t.Errorf("fit(%q, %v) = %q (%v px)", c.s, c.w, got, ui.Width(face, got))
		}
	}
}

// TestLayout is the structural check of the screen layout (architecture
// 6.2, map.md section 10): bars and minimap where map.md puts them, the
// bottom bar's parts apart and inside x 0-630, the pick grid 7 x 2 with
// cards apart and on the screen, the line-ups under it, the result card
// on the world view with its columns apart.
func TestLayout(t *testing.T) {
	screen := image.Rect(0, 0, ui.ScreenW, ui.ScreenH)
	if topBarH != 28 || bottomY != 364 || miniW != 128 || miniH != 72 || miniX != 638 {
		t.Error("the bars or the minimap moved from map.md's layout")
	}
	if !image.Rect(miniX-1, miniY-1, miniX+miniW+1, miniY+miniH+1).In(screen) {
		t.Error("the minimap's frame leaves the screen")
	}
	parts := []image.Rectangle{portraitR, hpBarR, xpBarR, slotsR, atkSlotR, statusR}
	bar := image.Rect(0, bottomY, 630, ui.ScreenH)
	for i, a := range parts {
		if !a.In(bar) {
			t.Errorf("bottom bar part %d %v outside %v", i, a, bar)
		}
		for _, b := range parts[i+1:] {
			if a.Overlaps(b) && !(a == hpBarR || a == xpBarR) {
				t.Errorf("bottom bar parts %v and %v overlap", a, b)
			}
		}
	}
	for i := range kit.NChars {
		a := cardRect(i)
		if !a.Inset(-2).In(screen) {
			t.Errorf("card %d %v (with the cursor) off the screen", i, a)
		}
		for j := i + 1; j < kit.NChars; j++ {
			if a.Inset(-2).Overlaps(cardRect(j).Inset(-2)) {
				t.Errorf("cards %d and %d overlap with their cursors", i, j)
			}
		}
	}
	if cardRect(view.PickCols-1).Min.Y != cardRect(0).Min.Y || cardRect(view.PickCols).Min.Y <= cardRect(0).Max.Y {
		t.Error("the pick grid is not 7 x 2")
	}
	if lineupY <= cardRect(kit.NChars-1).Max.Y || lineupY+lineupH > ui.ScreenH-24 {
		t.Error("the line-ups overlap the grid or the key hints")
	}
	if !cardR.In(image.Rect(0, topBarH, ui.ScreenW, bottomY)) {
		t.Errorf("the result card %v leaves the world view", cardR)
	}
	if !(colName+colNameW <= colChar && colChar+colCharW <= colKills-40 && colKills <= colAssist-40 && colAssist <= colDeaths-40 &&
		colDeaths <= colLevel-40 && colLevel <= colMVP && colMVP+colMVPW <= cardLeftW-6) {
		t.Error("the result card's columns overlap")
	}
}

// TestHUDScalesPixelForPixel (architecture 8.4): the screen HUD drawn at
// k = 2 is the 1x HUD with every pixel made a 2x2 block, so it is exactly
// as crisp as the app's own screens.
func TestHUDScalesPixelForPixel(t *testing.T) {
	n := 0
	for _, e := range allViews {
		if !e.screen {
			continue
		}
		if n++; testing.Short() && n%3 != 1 {
			continue // every layer goes through the same begin and end: under -short a third of the elements, the same each run
		}
		t.Run(e.name, func(t *testing.T) {
			one, two := plain(1), plain(2)
			e.draw(t, New(nil), one, 1, false)
			e.draw(t, New(nil), two, 2, false)
			a, b := pixels(one), pixels(two)
			if bad := scaledBad(a, b); bad > 0 {
				t.Errorf("%d pixels of the 2x HUD differ from the 1x one", bad)
			}
		})
	}
}

// scaledBad is how many pixels of the 2x picture b are not near the 1x
// pixel of a they come from (each 1x pixel a 2x2 block). It reads the
// pixel bytes straight: through color.Color, the 1.3 million comparisons
// a picture were most of the test's time.
func scaledBad(a, b *image.RGBA) int {
	bad := 0
	for y := range ui.ScreenH {
		for x := range ui.ScreenW {
			p := a.Pix[a.PixOffset(x, y):][:4]
			for _, q := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				if !near(p, b.Pix[b.PixOffset(2*x+q[0], 2*y+q[1]):][:4]) {
					bad++
				}
			}
		}
	}
	return bad
}

// near is whether two RGBA pixels differ by at most 3 in every channel
// (the layer's premultiplied blend rounds differently from drawing
// straight).
func near(a, b []byte) bool {
	for i := range 4 {
		if int(a[i]) > int(b[i])+3 || int(b[i]) > int(a[i])+3 {
			return false
		}
	}
	return true
}
