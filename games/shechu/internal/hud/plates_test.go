package hud

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// TestNoEmptyBarsBeforeTheFight: a building shows its padlock while
// locked, and a bar only in the fight (or its Ending) once really
// damaged; a frame of the waiting room, whose records are still zero,
// shows none.
func TestNoEmptyBarsBeforeTheFight(t *testing.T) {
	for _, c := range []struct {
		name  string
		phase rules.Phase
		b     view.BldShow
		want  bool
	}{
		{"gather, zero record", rules.PhaseGather, view.BldShow{}, false},
		{"pick, zero record", rules.PhasePick, view.BldShow{}, false},
		{"countdown, locked", rules.PhaseCountdown, view.BldShow{Locked: true, HP: 1}, true},
		{"countdown, zero record", rules.PhaseCountdown, view.BldShow{}, false},
		{"fight, whole", rules.PhaseFight, view.BldShow{HP: 1}, false},
		{"fight, locked", rules.PhaseFight, view.BldShow{Locked: true, HP: 1}, true},
		{"fight, hurt", rules.PhaseFight, view.BldShow{HP: 0.4, State: view.BldHurt}, true},
		{"fight, ruin", rules.PhaseFight, view.BldShow{State: view.BldRuin}, false},
		{"ending, hurt", rules.PhaseEnding, view.BldShow{HP: 0.4}, true},
	} {
		f := &view.Frame{Phase: c.phase}
		if got := bldPlate(f, &c.b); got != c.want {
			t.Errorf("%s: plate %v, want %v", c.name, got, c.want)
		}
	}
}

// TestShoutsKeepClearOfNames: a shout that would cover a 社畜's name or
// bar moves up above it (and above a second one stacked over it); one
// clear of every name stays where it is.
func TestShoutsKeepClearOfNames(t *testing.T) {
	h := &HUD{nameBoxes: []nameBox{{100, 200, 160, 215}, {110, 180, 150, 195}}}
	for _, c := range []struct {
		name    string
		x, y, w float64
		want    float64
	}{
		{"clear", 300, 205, 40, 205},
		{"on the name", 130, 205, 40, 180 - 12 - 1},
		{"above both already", 130, 150, 40, 150},
	} {
		if got := h.clearOfNames(c.x, c.y, c.w, 12); got != c.want {
			t.Errorf("%s: y %.0f, want %.0f", c.name, got, c.want)
		}
	}
}

// TestCloseLabelsStepApart: a 社畜's bar and name drawn where another's
// already are step up above it, so two names in a crowd never merge; a
// third on the same spot slides sideways instead of piling higher; one
// clear of every label stays where it is.
func TestCloseLabelsStepApart(t *testing.T) {
	h := New(nil)
	fs := h.facesAt(2)
	tall := heroBarH*2 + 2 + ui.LineHeight(fs.name)
	w := heroBarW*2 + 48.0
	h.nameBoxes = []nameBox{{450 - w/2, 300 - tall, 450 + w/2, 300}}
	if x, y := h.clearOfLabels(900, 300, 2, fs); x != 900 || y != 300 {
		t.Errorf("a label clear of others moved to (%.0f, %.0f)", x, y)
	}
	x, y := h.clearOfLabels(450, 300, 2, fs)
	if x != 450 || y > 300-tall {
		t.Errorf("a label on another's is at (%.0f, %.0f), want one step up, at or above %.0f", x, y, 300-tall)
	}
	h.nameBoxes = append(h.nameBoxes, nameBox{450 - w/2, y - tall, 450 + w/2, y})
	x3, y3 := h.clearOfLabels(460, 300, 2, fs)
	if y3 < y-tall || x3 == 460 || math.Abs(x3-460) > w/2+1 {
		t.Errorf("a third label is at (%.0f, %.0f): want slid at most half a label sideways, not piled above (%.0f)", x3, y3, y-tall)
	}
}

// TestNumbersKeepApart: two numbers landing on one spot are drawn one
// above the other, not on top of each other.
func TestNumbersKeepApart(t *testing.T) {
	h := New(nil)
	var log []textRec
	h.log = &log
	f := &view.Frame{Numbers: []view.Number{{N: 100, X: 400, Y: 300, H: 1, Alpha: 1}, {N: 100, X: 400, Y: 300, H: 1, Alpha: 1}}}
	h.numbers(ebiten.NewImage(768, 432), f, flatProj{}, 1, h.facesAt(1))
	keepApartCheck(t, log)
}

// flatProj puts map point (x, y) at screen (x, y), whatever the height.
type flatProj struct{}

func (flatProj) Project(x, y, _ float64) (float64, float64, bool) { return x, y, true }

// keepApartCheck fails t unless the two logged numbers do not overlap.
func keepApartCheck(t *testing.T, log []textRec) {
	t.Helper()
	if len(log) != 2 {
		t.Fatalf("%d numbers drawn", len(log))
	}
	if log[0].box.Overlaps(log[1].box) {
		t.Errorf("two numbers overlap: %v and %v", log[0].box, log[1].box)
	}
}

// TestStandInOnTheHead: while the screen marks a seat as played by a
// computer for its dropped person (SetSeats with StrStandInMark), that
// 社畜's head plate reads 「（代打）」 and its whole job name, for every one
// of the 14, so teammates still know after the notice fades; the other
// seats' plates show the job name alone.
func TestStandInOnTheHead(t *testing.T) {
	h := New(nil)
	h.SetSeats([]string{"小明", StrStandInMark + "小華"}, 0)
	if h.standIn(&view.Unit{ID: 1}) || !h.standIn(&view.Unit{ID: 2}) || h.standIn(&view.Unit{ID: 3}) {
		t.Fatal("the stand-in mark is on the wrong seats")
	}
	dst := ebiten.NewImage(400, 200)
	for _, k := range []int{1, 2} {
		fs := h.facesAt(k)
		for c := range kit.CharID(kit.NChars) {
			for id, want := range map[uint16]string{1: charName(c), 2: StrStandInMark + charName(c)} {
				var log []textRec
				h.log, h.nameBoxes = &log, h.nameBoxes[:0]
				h.heroBar(dst, &view.Unit{ID: id, Char: c, HP: 10, MaxHP: 10}, 0, 200, 150, k, fs)
				if len(log) == 0 || log[len(log)-1].s != want {
					t.Errorf("detail %d, seat %d, %s: the plate reads %v, want %q", k, id, charName(c), log, want)
				}
			}
		}
	}
	h.log = nil
}
