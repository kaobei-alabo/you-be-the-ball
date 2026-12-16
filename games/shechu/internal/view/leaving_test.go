package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestLeaveAlpha: a minion on its way out is a steady ghost, below the
// alpha a team ring needs, for as long as the bit is set however long its
// walk takes; it goes whole within LeaveSolidSecs of the picture the bit
// cleared in. An ordinary minion and a fading creature are not touched.
func TestLeaveAlpha(t *testing.T) {
	out := snap{kind: world.KindTemp, fade: true, backAt: -1}
	in := snap{kind: world.KindDispatch, backAt: 100}
	for _, tc := range []struct {
		name string
		u    snap
		secs float64 // after tick 100
		want float32
	}{
		{"out, at the door", out, 0, LeaveAlpha},
		{"out, after 3 s", out, 3, LeaveAlpha},
		{"out, held up 10 s", out, 10, LeaveAlpha},
		{"just in play", in, 0, LeaveAlpha},
		{"half way solid", in, LeaveSolidSecs / 2, (1 + LeaveAlpha) / 2},
		{"solid", in, LeaveSolidSecs, 1},
		{"never left", snap{kind: world.KindDispatch, backAt: -1}, 0, 1},
		{"a fading creature", snap{kind: world.KindMug, fade: true, backAt: -1}, 0, 1},
	} {
		if got := leaveAlpha(tc.u, 100+tc.secs*tps); got < tc.want-1e-4 || got > tc.want+1e-4 {
			t.Errorf("%s: alpha %v, want %v", tc.name, got, tc.want)
		}
	}
	if LeaveAlpha >= 0.5 || LeaveSolidSecs > 0.3 { // scene3d.RingMinAlpha is 0.5
		t.Errorf("LeaveAlpha %v shows a ring, or LeaveSolidSecs %v is slow", LeaveAlpha, LeaveSolidSecs)
	}
}

// TestLeavingThroughTheSmoother: pictures with the bit set, then cleared,
// give a ringless ghost for as long as the bit is set and a whole minion
// LeaveSolidSecs after the first picture without it, from the pictures
// alone.
func TestLeavingThroughTheSmoother(t *testing.T) {
	s := newSmoother(fakeField(), teams2())
	pic := func(tick uint32, out bool) *rules.Picture {
		p := picOf(tick)
		p.Minions = rules.AppendUnit(nil, rules.UnitRec{ID: 64, X: 300 + int16(tick), Y: 300, HPFrac: 255, Kind: world.KindTemp, Fade: out})
		return p
	}
	minion := func(r float64) Unit {
		for _, u := range s.At(r, nil) {
			if u.ID == 64 {
				return u
			}
		}
		t.Fatalf("no minion drawn at %v", r)
		return Unit{}
	}
	s.Push(pic(10, true), 0) // the first picture: everything is simply there
	for tk := uint32(11); tk <= 200; tk++ {
		s.Push(pic(tk, true), 0)
	}
	if u := minion(200); !u.Leaving || u.Alpha > LeaveAlpha+1e-4 {
		t.Errorf("3 s on its way out: leaving %v, alpha %v, want a ghost of %v", u.Leaving, u.Alpha, LeaveAlpha)
	}
	end := uint32(201 + LeaveSolidSecs*tps)
	for tk := uint32(201); tk <= end+2; tk++ {
		s.Push(pic(tk, false), 0)
	}
	if u := minion(201); u.Leaving || u.Alpha > 0.5 {
		t.Errorf("on the tick it is in play: leaving %v, alpha %v (still below a ring, going solid)", u.Leaving, u.Alpha)
	}
	if u := minion(float64(end)); u.Alpha < 1-1e-4 {
		t.Errorf("%.1f s after it is in play: alpha %v, want whole", LeaveSolidSecs, u.Alpha)
	}
}
