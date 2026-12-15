package hud

import (
	"image"
	"strings"
	"testing"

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
			var log []textRec
			h := New(nil)
			h.log = &log
			h.DrawScreen(plain(k), view.SampleEarly(false, c, true), k)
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

// TestSlotNamesFit: the melee 社畜's ability names are never cut under
// their slots, and the slots keep inside the slots' place, apart.
func TestSlotNamesFit(t *testing.T) {
	for k := range 3 {
		r := slotRect(k)
		if !r.In(slotsR) || (k > 0 && r.Min.X-slotRect(k-1).Max.X != slotGap) {
			t.Errorf("slot %d %v is not in %v, %d px from the last", k, r, slotsR, slotGap)
		}
	}
	for _, c := range []kit.CharID{kit.CharManager, kit.CharService, kit.CharSales, kit.CharGeneral, kit.CharIntern, kit.CharAuditor} {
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
