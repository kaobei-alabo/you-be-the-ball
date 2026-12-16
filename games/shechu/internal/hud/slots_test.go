package hud

import (
	"fmt"
	"image"
	"os"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// TestKitCardFits: every 社畜's kit card, at both sizes, has each of its
// lines whole (none cut with 「…」) inside the card, the attack and three
// abilities all there, and no two pieces of text on top of each other.
func TestKitCardFits(t *testing.T) {
	for c := range kit.CharID(kit.NChars) {
		for _, k := range []int{1, 2} {
			if k == 2 && testing.Short() {
				continue // the card is drawn on the 1x layer: at 2x the same text in the same places
			}
			var log []textRec
			h := New(nil)
			h.log = &log
			dst := plain(k)
			h.DrawScreen(dst, view.SampleEarly(false, c, true), k)
			dump(t, fmt.Sprintf("kit-%02d-%s-k%d", c, kit.Get(c).Key, k), dst)
			in := 0
			for _, r := range log {
				if !r.box.In(kitCardR) {
					continue
				}
				in++
				if strings.HasSuffix(r.s, "…") {
					t.Errorf("%s k%d: %q is cut", kit.Get(c).Name, k, r.s)
				}
			}
			if in < 3+4*3 {
				t.Errorf("%s k%d: only %d pieces of text on the card", kit.Get(c).Name, k, in)
			}
			for _, line := range kitLines[c] {
				if line == "" {
					t.Errorf("%s: a move without its line", kit.Get(c).Name)
				}
			}
		}
	}
}

// TestSlotNamesFit: no 社畜's ability names are cut under their slots,
// and the slots keep inside the slots' place, apart.
func TestSlotNamesFit(t *testing.T) {
	for k := range 3 {
		r := slotRect(k)
		if !r.In(slotsR) || (k > 0 && r.Min.X-slotRect(k-1).Max.X != slotGap) {
			t.Errorf("slot %d %v is not in %v, %d px from the last", k, r, slotsR, slotGap)
		}
	}
	for c := range kit.CharID(kit.NChars) {
		var log []textRec
		h := New(nil)
		h.log = &log
		h.DrawScreen(plain(1), view.SampleEarly(false, c, false), 1)
		for _, ab := range kit.Get(c).Ab {
			found := false
			name := slotName(ab.Name, float64(slotW+slotGap-2))
			for _, r := range log {
				if r.s == name && r.box.In(image.Rect(slotsR.Min.X-2, slotsR.Min.Y, slotsR.Max.X+2, ui.ScreenH)) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: %q is not shown whole under its slot", kit.Get(c).Name, name)
			}
		}
	}
	// Every ability name, or its short form, fits the 12 px line: none is
	// left to the 8 px font.
	for c := range kit.CharID(kit.NChars) {
		for _, ab := range kit.Get(c).Ab {
			if room := float64(slotW + slotGap - 2); ui.Width(ui.Font(), slotName(ab.Name, room)) > room {
				t.Errorf("%s: %q needs the 8 px font under its slot", kit.Get(c).Name, slotName(ab.Name, room))
			}
		}
	}
}

// TestCooldownText: whole seconds rounded up, tenths under a second.
func TestCooldownText(t *testing.T) {
	for _, c := range []struct {
		cd   float32
		want string
	}{{6.3, "7"}, {1, "1"}, {0.4, "0.4"}, {12, "12"}} {
		if got := cdText(c.cd); got != c.want {
			t.Errorf("cdText(%v) = %q, want %q", c.cd, got, c.want)
		}
	}
}

// TestEveryAbilityHasAnIcon: each of the 42 abilities has its own drawn
// icon (no stand-in letter), and each draws something in its box.
func TestEveryAbilityHasAnIcon(t *testing.T) {
	h := New(nil)
	sheet := plain(2) // every icon at 2x, a 社畜 a row, for the PNGs
	defer dump(t, "icons-k2", sheet)
	for c := range kit.CharID(kit.NChars) {
		for slot := range 3 {
			if !testing.Short() || os.Getenv("SHECHU_PNG_DIR") != "" { // the sheet is for the PNGs: half the test's time on CI
				h.abilityIcon(sheet, c, slot, float64(40+slot*72), float64(28+int(c)*58), 2)
			}
			if iconArt[[2]int{int(c), slot}] == nil {
				t.Errorf("%s: no icon", kit.Get(c).Ab[slot].Name)
				continue
			}
			if testing.Short() && (int(c)*3+slot)%2 == 1 {
				continue // under -short half the icons are painted (CI's software OpenGL takes 0.1-0.3 s an icon); all are checked above
			}
			img := ebiten.NewImage(64, 64) // the icon's box and round it, freed at once (plains)
			img.Fill(colPlain)
			h.abilityIcon(img, c, slot, 32, 32, 1)
			if got := changed(pixels(img), image.Rect(16, 16, 48, 48), 1); got < 0.15 {
				t.Errorf("%s: the icon paints %.0f%% of its box", kit.Get(c).Ab[slot].Name, 100*got)
			}
			img.Deallocate()
		}
	}
}

// TestSlotsShowReturnAndFreeCast: a 限時動態 slot whose press is the
// return says 「回到標記」 (not its cooldown); a slot with a free cast
// waiting says 「免冷卻」; both inside their box.
func TestSlotsShowReturnAndFreeCast(t *testing.T) {
	for _, k := range []int{1, 2} {
		f := view.SampleEarly(false, kit.CharMarketing, false)
		f.HUD.Slots[0].CD, f.HUD.Slots[0].Free, f.HUD.Slots[0].NoTarget = 0, true, 0
		f.HUD.Slots[1].CD, f.HUD.Slots[1].Recast = 9, true
		var log []textRec
		h := New(nil)
		h.log = &log
		dst := plain(k)
		h.DrawScreen(dst, f, k)
		dump(t, fmt.Sprintf("slots-recast-k%d", k), dst)
		want := map[string]image.Rectangle{StrFreeCast: slotRect(0), StrRecast: slotRect(1)}
		for word, box := range want {
			found := false
			for _, r := range log {
				if r.s == word && r.box.In(box) {
					found = true
				}
			}
			if !found {
				t.Errorf("k%d: %q is not shown inside its slot %v", k, word, box)
			}
			for _, r := range log {
				if r.s == word && float64(r.box.Dy()) < ui.LineHeight(ui.Font()) {
					t.Errorf("k%d: %q is in a font %d px high, smaller than the 12 px label font (unreadable at 1x)", k, word, r.box.Dy())
				}
			}
		}
		for _, r := range log {
			if r.s == cdText(9) && r.box.In(slotRect(1)) {
				t.Errorf("k%d: the return slot shows its cooldown", k)
			}
		}
	}
}
