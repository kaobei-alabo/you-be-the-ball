package hud

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The M5 elements: the cues that keep you oriented, the big map and the
// creatures in a fight, added to every drawing test (TestDrawEveryElement,
// TestTextFits, TestHUDScalesPixelForPixel).
func init() {
	allViews = append(allViews,
		element{"orient", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleOrient(long), k)
		}, []image.Rectangle{topR, bottomR, miniR, plateR, alertR}},
		element{"big-map", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SampleBigMap(long), k)
		}, []image.Rectangle{bigMapR, kitSideR}},
		element{"plate-alley", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SamplePlate(long, view.Plate{Name: "通宵影印室", Sub: "卡紙影印機", Alpha: 1}), k)
		}, []image.Rectangle{plateR}},
		element{"plate-market", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SamplePlate(long, view.Plate{Name: "宵夜街 南口", Kind: view.PlateMarket, Alpha: 1}), k)
		}, []image.Rectangle{plateR}},
		element{"plate-lane", true, func(t *testing.T, h *HUD, d *ebiten.Image, k int, long bool) {
			h.DrawScreen(d, view.SamplePlate(long, view.Plate{Name: "共體時艱路 二段", Kind: view.PlateLane, Alpha: 1}), k)
		}, []image.Rectangle{plateR}},
	)
	for _, c := range []struct {
		name string
		k    world.CampKind
	}{{"copier", world.CampCopier}, {"mugs", world.CampMugs}, {"meeting", world.CampMeeting}, {"clock", world.CampClock}} {
		for _, awake := range []bool{false, true} {
			name := "camp-" + c.name
			if awake {
				name += "-fight"
			}
			k := c.k
			f := view.SampleCamp(k, awake, 0.15)
			h := 1.6 // over the creature: its marker (view: idle markers sit low) …
			if k == world.CampClock {
				h = 1.1*view.ClockRise + 0.3 // … over the risen clock
			}
			x, y, _ := testProj{f.Cam, 1}.Project(f.Units[1].X, f.Units[1].Y, h)
			allViews = append(allViews, element{name, false, func(t *testing.T, h *HUD, d *ebiten.Image, kk int, long bool) {
				f := view.SampleCamp(k, awake, 0.15)
				h.DrawWorld(worldView(d, kk), f, testProj{f.Cam, kk}, kk)
			}, []image.Rectangle{image.Rect(int(x)-30, int(y)-14, int(x)+30, int(y)+14)}})
		}
	}
}

// The 1x regions the M5 elements paint.
var (
	plateR = image.Rect(plateX, plateY, plateX+120, plateY+28)
	alertR = image.Rect(ui.ScreenW/2-60, alertY, ui.ScreenW/2+60, alertY+14)
)

// TestArrowsKeepOffTheBars draws the edge arrows alone, toward an ally,
// a flagged enemy and your building in each of 32 ways at three
// distances, at both picture sizes: something is drawn, and not one
// pixel of it lands on the top bar, the bottom bar or the minimap.
func TestArrowsKeepOffTheBars(t *testing.T) {
	keep := []image.Rectangle{image.Rect(0, 0, ui.ScreenW, topBarH), image.Rect(0, bottomY, ui.ScreenW, ui.ScreenH),
		image.Rect(miniX-1, miniY-1, miniX+miniW+1, miniY+miniH+1)}
	for _, k := range []int{1, 2} {
		for w := range 32 {
			if testing.Short() && w%(4*k) != 0 {
				continue // under -short every 45° at 1x and every 90° at 2x (the 1x layer scaled: TestHUDScalesPixelForPixel)
			}
			for _, d := range []float64{450, 900, 1600} {
				f := view.SampleAround(2*math.Pi*float64(w)/32, d)
				if len(f.HUD.Arrows) == 0 {
					continue
				}
				h := New(nil)
				dst := ebiten.NewImage(ui.ScreenW*k, ui.ScreenH*k)
				l := h.begin(dst, k)
				h.arrows(l, f)
				h.end(dst, l, k)
				px := pixels(dst)
				drawn := 0
				for _, r := range keep {
					if n := painted(px, r, k); n > 0 {
						t.Errorf("k%d way %d at %v px: %d arrow pixels on %v", k, w, d, n, r)
					}
				}
				drawn = painted(px, image.Rect(0, 0, ui.ScreenW, ui.ScreenH), k)
				if drawn < 100*k*k {
					t.Errorf("k%d way %d: only %d pixels of arrows", k, w, drawn)
				}
				dst.Deallocate()
				if h.layer != nil {
					h.layer.Deallocate() // freed now, not at the end of the one frame every test runs in (plains)
				}
			}
		}
	}
}

// painted is how many pixels in r (1x px, scaled by k) are not clear.
func painted(img *image.RGBA, r image.Rectangle, k int) int {
	r = image.Rect(r.Min.X*k, r.Min.Y*k, r.Max.X*k, r.Max.Y*k).Intersect(img.Bounds())
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := img.Pix[img.PixOffset(r.Min.X, y):img.PixOffset(r.Max.X, y)] // the bytes straight: RGBAAt was most of the time
		for o := 3; o < len(row); o += 4 {
			if row[o] != 0 {
				n++
			}
		}
	}
	return n
}

// TestTheArrowsShowWhoTheyAre: an enemy's arrow is in its team colour
// and carries its distance; a flagged one its 「查」 seal, and only in its
// light half; an ally's has no distance.
func TestTheArrowsShowWhoTheyAre(t *testing.T) {
	f := view.SampleOrient(false)
	var log []textRec
	h := New(nil)
	h.log = &log
	h.arrows(plain(1), f)
	words := []string{}
	for _, r := range log {
		words = append(words, r.s)
	}
	all := strings.Join(words, " ")
	if !strings.Contains(all, "m") || !strings.Contains(all, StrFlag) {
		t.Errorf("the arrows say %q", all)
	}
	for _, a := range f.HUD.Arrows {
		if a.Kind == view.ArrowBldg || a.Char >= kit.NChars {
			continue
		}
		if first := string([]rune(kit.Get(a.Char).Name)[:1]); !slices.Contains(words, first) {
			t.Errorf("the arrow to %s does not say 「%s」: %q", kit.Get(a.Char).Name, first, all)
		}
	}
	for i := range f.HUD.Arrows {
		f.HUD.Arrows[i].Blink = true
	}
	log = log[:0]
	h.arrows(plain(1), f)
	for _, r := range log {
		if r.s == StrFlag {
			t.Error("the 查 seal shows in its dark half")
		}
	}
	px := pixels(func() *ebiten.Image { d := plain(1); h.arrows(d, f); return d }())
	for _, a := range f.HUD.Arrows {
		if a.Kind != view.ArrowEnemy {
			continue
		}
		n := 0
		for y := int(a.Y - a.R - view.ArrowTip); y <= int(a.Y+a.R+view.ArrowTip); y++ {
			for x := int(a.X - a.R - view.ArrowTip); x <= int(a.X+a.R+view.ArrowTip); x++ {
				if px.RGBAAt(x, y) == colTeam[teamOf(a.Team)] {
					n++
				}
			}
		}
		if n < 20 {
			t.Errorf("enemy arrow at %.0f,%.0f has %d pixels of its team colour", a.X, a.Y, n)
		}
	}
}

// TestKitCardFitsBesideTheMap: beside the big map every 社畜's card still
// has every line whole (over two rows where needed), inside the card, and
// the card and the map do not overlap.
func TestKitCardFitsBesideTheMap(t *testing.T) {
	if kitSideR.Overlaps(bigPanelR) || !bigPanelR.In(image.Rect(0, topBarH, ui.ScreenW, bottomY)) ||
		!kitSideR.In(image.Rect(0, topBarH, ui.ScreenW, bottomY)) || bigMapR.Dx() != 384 || bigMapR.Dy() != 216 {
		t.Fatalf("the card %v and the map %v (%v) do not sit side by side in the world view", kitSideR, bigPanelR, bigMapR)
	}
	for c := range kit.CharID(kit.NChars) {
		var log []textRec
		h := New(nil)
		h.log = &log
		f := view.SampleEarly(false, c, true)
		f.HUD.Map = true
		h.DrawScreen(plain(1), f, 1)
		got := ""
		for _, r := range log {
			if !r.box.In(kitSideR) {
				continue
			}
			if strings.HasSuffix(r.s, "…") {
				t.Errorf("%s: %q is cut", kit.Get(c).Name, r.s)
			}
			got += r.s
		}
		for _, line := range kitLines[c] {
			if !strings.Contains(got, line[:len(line)/2]) {
				t.Errorf("%s: %q is not on the card", kit.Get(c).Name, line)
			}
		}
	}
}

// TestCreatureBars: a creature of an awake camp has its green bar even at
// full health; an idle one at full health none; a minion's stays hidden
// until it is hurt.
func TestCreatureBars(t *testing.T) {
	for _, awake := range []bool{false, true} {
		f := view.SampleCamp(world.CampCopier, awake, 0.15)
		for i := range f.Units {
			if f.Units[i].Kind == world.KindCopier {
				f.Units[i].HP = f.Units[i].MaxHP
			}
		}
		f.Stamps = nil
		dst := plain(1)
		New(nil).DrawWorld(worldView(dst, 1), f, testProj{f.Cam, 1}, 1)
		n := count(pixels(dst), colCamp)
		if awake != (n > 0) {
			t.Errorf("awake %v: %d pixels of the creature's bar", awake, n)
		}
	}
}

// count is how many pixels of img are c.
func count(img *image.RGBA, c color.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) == c {
				n++
			}
		}
	}
	return n
}

// TestTheAlertLineIsOneLine: of several alerts only the newest is drawn,
// with its marker.
func TestTheAlertLineIsOneLine(t *testing.T) {
	f := view.SampleFrame(false)
	f.Alerts = []view.Alert{{Text: "升到 3 級", Kind: view.AlertLevel, Alpha: 1},
		{Text: "下路 營業所 遭攻擊", Kind: view.AlertBldgHit, Bldg: 4, Alpha: 1}}
	var log []textRec
	h := New(nil)
	h.log = &log
	h.notices(plain(1), f, false)
	var said []string
	for _, r := range log {
		said = append(said, r.s)
	}
	if fmt.Sprint(said) != "[下路 營業所 遭攻擊]" {
		t.Errorf("the alert line says %v", said)
	}
}

// TestCreatureBarsKeepOffNames: in a mug fight with the 社畜 standing in
// among the mugs, no creature bar crosses another or a 社畜's head bar and
// name, at both sizes.
func TestCreatureBarsKeepOffNames(t *testing.T) {
	for _, k := range []int{1, 2} {
		f := view.SampleCamp(world.CampMugs, true, 0.15)
		var mx, my float64
		n := 0.0
		for _, u := range f.Units {
			if u.Kind == world.KindMug {
				mx, my, n = mx+u.X, my+u.Y, n+1
			}
		}
		f.Units[0].X, f.Units[0].Y = mx/n, my/n+6 // right among them
		f.Stamps, f.Numbers = nil, nil
		dst := plain(k)
		h := New(nil)
		h.DrawWorld(worldView(dst, k), f, testProj{f.Cam, k}, k)
		if len(h.campBars) < 3 {
			t.Fatalf("k%d: %d creature bars drawn, want the three mugs'", k, len(h.campBars))
		}
		over := func(a, b nameBox) bool { return a.x0 < b.x1 && b.x0 < a.x1 && a.y0 < b.y1 && b.y0 < a.y1 }
		for i, a := range h.campBars {
			for _, b := range h.campBars[i+1:] {
				if over(a, b) {
					t.Errorf("k%d: creature bars %v and %v cross", k, a, b)
				}
			}
			for _, b := range h.nameBoxes {
				if over(a, b) {
					t.Errorf("k%d: creature bar %v crosses a 社畜's name %v", k, a, b)
				}
			}
		}
	}
}

// TestEveryPlateFitsItsCorner: the plate of every named area, at 1x,
// stays inside the top-left corner the edge arrows keep off while a plate
// shows (view.PlateKeepW by view.PlateKeepY).
func TestEveryPlateFitsItsCorner(t *testing.T) {
	h := New(nil)
	for i, a := range world.Get().Areas {
		if a.Name == "" {
			continue
		}
		p := view.PlateOf(i)
		dst := plain(1)
		h.plate(dst, &p)
		px := pixels(dst)
		b := px.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if px.RGBAAt(x, y) != colPlain && (x >= view.PlateKeepW || y >= view.PlateKeepY) {
					t.Fatalf("the plate of %s (%s) reaches (%d, %d), past the corner", a.Name, p.Sub, x, y)
				}
			}
		}
	}
}
