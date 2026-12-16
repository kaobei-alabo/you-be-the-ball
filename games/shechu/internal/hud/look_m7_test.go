package hud

import (
	"image"
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The look review of M7: what a new player saw wrong on the pick screen,
// in the Ending and in a crowd.

// pickPixel draws p at 1x and returns the colour at (x, y).
func pickPixel(p *view.PickModel, x, y int) [4]uint8 {
	h := New(nil)
	dst := plain(1)
	h.DrawPick(dst, p, 1)
	c := pixels(dst).RGBAAt(x, y)
	return [4]uint8{c.R, c.G, c.B, c.A}
}

// TestYourLockedCardStaysBright: the card you locked is drawn at full
// brightness (only cards others took are greyed), so the most important
// card on the screen does not look disabled.
func TestYourLockedCardStaysBright(t *testing.T) {
	mid := func(c int) (int, int) {
		r := faceRect(cardRect(c))
		return r.Min.X + r.Dx()/2, r.Min.Y + r.Dy()/2
	}
	free := view.SamplePick(false)
	mine := view.SamplePick(false)
	mine.Seats[0].Locked, mine.Seats[0].Char, mine.Seats[0].Cursor = true, 7, 7
	x, y := mid(7)
	if a, b := pickPixel(free, x, y), pickPixel(mine, x, y); a != b {
		t.Errorf("your locked card's face is %v, free it is %v: it was greyed", b, a)
	}
	other := view.SamplePick(false)
	other.Seats[1].Locked = false // card 5 free
	x, y = mid(5)
	if a, b := pickPixel(other, x, y), pickPixel(free, x, y); a == b {
		t.Error("a card another seat took is not greyed (the probe sees nothing)")
	}
}

// TestTheFirstPressCursorShows: before your first press a faint frame
// sits on the first free card, where that press puts the cursor.
func TestTheFirstPressCursorShows(t *testing.T) {
	r := cardRect(0).Inset(-2)
	x, y := r.Min.X+r.Dx()/2, r.Min.Y
	none := view.SamplePick(false)
	none.Seats[0].Cursor = -1
	away := view.SamplePick(false)
	away.Seats[0].Cursor = 3
	if a, b := pickPixel(none, x, y), pickPixel(away, x, y); a == b {
		t.Errorf("no frame on the first free card before the first press (%v)", a)
	}
}

// TestNoAlertLineInTheEnding: the Ending's banner says what fell, so the
// alert line saying it again is not drawn over it.
func TestNoAlertLineInTheEnding(t *testing.T) {
	const said = "大餅文化傳媒總部 倒了"
	for _, ending := range []bool{false, true} {
		f := view.SampleFrame(false)
		f.Alerts = []view.Alert{{Kind: view.AlertLine, Text: said, Alpha: 1}}
		if ending {
			f.Phase = rules.PhaseEnding
			f.End = &view.EndModel{T: 0.5, Reason: rules.EndHQ, Loser: uint8(world.TeamRed)}
		}
		var log []textRec
		h := New(nil)
		h.log = &log
		h.DrawScreen(plain(1), f, 1)
		shown := slices.ContainsFunc(log, func(r textRec) bool { return r.s == said })
		if shown == ending {
			t.Errorf("ending %v: the alert line shown %v", ending, shown)
		}
	}
}

// TestYourBarIsPlacedFirst: your own 社畜 comes first in the order the
// head bars are placed, so every other label keeps clear of yours; the
// rest keep their far-to-near order.
func TestYourBarIsPlacedFirst(t *testing.T) {
	us := []view.Unit{{Kind: world.KindHero}, {Kind: world.KindDispatch, Mine: true}, {Kind: world.KindHero}, {Kind: world.KindHero, Mine: true}}
	cases := []struct {
		in, want []int
	}{
		{[]int{0, 1, 2, 3}, []int{3, 0, 1, 2}},
		{[]int{3, 2, 0}, []int{3, 2, 0}},
		{[]int{2, 0, 1}, []int{2, 0, 1}}, // you are not drawn: as it was
	}
	for _, c := range cases {
		order := make([]drawn, len(c.in))
		for i, u := range c.in {
			order[i] = drawn{i: u}
		}
		mineFirst(order, us)
		var got []int
		for _, d := range order {
			got = append(got, d.i)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%v: order %v, want %v", c.in, got, c.want)
		}
	}
}

// TestTheLegendNamesWhatIsOnTheMap: the big map's legend shows the marks
// drawn on it (allies, enemies, camps), not lamp colours the map does not
// draw.
func TestTheLegendNamesWhatIsOnTheMap(t *testing.T) {
	var log []textRec
	h := New(nil)
	h.log = &log
	h.DrawScreen(plain(1), view.SampleBigMap(false), 1)
	for _, s := range []string{StrLegendAlly, StrLegendEnemy, StrCampUp} {
		if !slices.ContainsFunc(log, func(r textRec) bool { return r.s == s && r.box.In(image.Rect(0, bigLegendY-2, 1<<12, bigLegendY+20)) }) {
			t.Errorf("the legend row has no %q", s)
		}
	}
}
