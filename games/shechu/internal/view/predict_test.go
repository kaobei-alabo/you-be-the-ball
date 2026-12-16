package view

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// host walks one 社畜 the way the rules do: one SlideFrom of walkStep a
// tick, from an exact fixed-point position; its picture rounds to whole px.
type host struct {
	ws    walls
	pos   world.Pt
	speed uint8
	warp  uint8
}

func (h *host) step(d Dir8) {
	h.pos = h.ws.SlideFrom(world.LayerWalk, heroFoot, h.pos, walkStep(d, float64(h.speed)))
}

func (h *host) pic() rules.HeroPic {
	x, y := h.pos.PxF()
	p := hp(int16(math.Round(x)), int16(math.Round(y)), h.warp)
	p.Speed = h.speed
	return p
}

// TestPredictionMatchesPhys: with no lag, what the predictor draws just as
// picture T arrives is where the host has the 社畜 at T+1, and a tick later
// where it has it at T+2, within what the picture's rounding to whole px allows;
// for straight walks, diagonals and slides along walls and round corners.
func TestPredictionMatchesPhys(t *testing.T) {
	cases := []struct {
		name  string
		start [2]float64
		dir   Dir8
	}{
		{"east in the open", [2]float64{100, 100}, 0},
		{"north-east in the open", [2]float64{100, 300}, 1},
		{"into the block, sliding north", [2]float64{360, 500}, 7}, // south-east into its west face
		{"along the block's north face", [2]float64{380, 385}, 0},  // touching y 400 from above
		{"into the thin wall", [2]float64{760, 500}, 1},            // north-east into x 800
		{"round the block's corner", [2]float64{370, 560}, 1},      // north-east, past (400,400)
		{"west into the field edge", [2]float64{40, 700}, 3},       // north-west into x 0
	}
	walls := map[string]func(*testing.T) walls{
		"fake": func(*testing.T) walls { return fakeField() },
	}
	for wn, mk := range walls {
		for _, c := range cases {
			t.Run(wn+"/"+c.name, func(t *testing.T) { predictionMatches(t, mk(t), c.start, c.dir) })
		}
	}
}

// TestPredictionMatchesPhysOnTheMap runs the same walk on the real map
// from both respawn points, once phys and the world are built.
func TestPredictionMatchesPhysOnTheMap(t *testing.T) {
	ws := realWalls(t)
	for team, r := range world.Get().Respawn {
		for d := Dir8(0); d < 8; d++ {
			x, y := r.PxF()
			t.Run(fmt.Sprintf("team %d dir %d", team, d), func(t *testing.T) {
				predictionMatches(t, ws, [2]float64{x, y}, d)
			})
		}
	}
}

func predictionMatches(t *testing.T, ws walls, start [2]float64, dir Dir8) {
	t.Helper()
	h := &host{ws: ws, pos: world.PX(start[0], start[1]), speed: 80}
	if !ws.Free(world.LayerWalk, heroFoot, h.pos) {
		t.Fatalf("start %v is not free", start)
	}
	const ticks = 240
	hist := make([]rules.HeroPic, 0, ticks+2) // the host's pictures, tick by tick
	exact := make([]world.Pt, 0, ticks+2)
	for range ticks + 2 {
		hist, exact = append(hist, h.pic()), append(exact, h.pos)
		h.step(dir)
	}
	pr := newPredictor(ws)
	worst := 0.0
	for tick := range ticks {
		now := tickAt(uint32(tick))
		pr.Push(hist[tick], uint32(tick), nil, now)
		for ahead, at := range []time.Duration{now, now + tickAt(1) - time.Microsecond} {
			gx, gy := pr.At(dir, at)
			wx, wy := exact[tick+1+ahead].PxF()
			worst = max(worst, math.Hypot(gx-wx, gy-wy))
			if !ws.Free(world.LayerWalk, heroFoot, world.PX(gx, gy)) {
				t.Fatalf("tick %d: predicted (%.2f,%.2f) is not free", tick, gx, gy)
			}
		}
	}
	// The picture rounds to whole px (up to 0.71 px off the host's exact
	// point), and that rounding can move the tick a wall is met by one.
	if worst > 1.5 {
		t.Errorf("prediction off the host's walk by up to %.2f px, want ≤ 1.5", worst)
	}
}

// frames steps a predictor through d at 120 frames a second holding held,
// pushing pics[i] at the start of tick i, and returns the largest move
// between two frames and the last drawn point.
func frames(pr *Predictor, held Dir8, pics []rules.HeroPic, from uint32) (maxStep float64, x, y float64) {
	px, py := math.NaN(), math.NaN()
	for i, p := range pics {
		tk := from + uint32(i)
		pr.Push(p, tk, nil, tickAt(tk))
		for _, at := range []time.Duration{tickAt(tk), tickAt(tk) + tickAt(1)/2} {
			x, y = pr.At(held, at)
			if !math.IsNaN(px) {
				maxStep = max(maxStep, math.Hypot(x-px, y-py))
			}
			px, py = x, y
		}
	}
	return maxStep, x, y
}

func still(n int, x, y int16, warp uint8) []rules.HeroPic {
	ps := make([]rules.HeroPic, n)
	for i := range ps {
		ps[i] = hp(x, y, warp)
	}
	return ps
}

// TestCorrectionHasNoJump: the host disagrees with the drawn point (here
// it puts the 社畜 30 px away without a warp, as a knockback would); the
// drawn point eases there over EaseOwn instead of jumping, and every eased
// point is free.
func TestCorrectionHasNoJump(t *testing.T) {
	pr := newPredictor(fakeField())
	frames(pr, DirNone, still(5, 100, 300, 0), 0)
	step, x, y := frames(pr, DirNone, still(20, 130, 300, 0), 5)
	if step > 30.0/6+0.5 {
		t.Errorf("correction moved %.2f px in one frame, want about 30 px over 0.1 s", step)
	}
	if x != 130 || y != 300 {
		t.Errorf("after the ease drawn at (%v,%v), want (130,300)", x, y)
	}
}

// TestSmallCorrectionSnaps: a difference within EaseOwnPx is simply taken.
func TestSmallCorrectionSnaps(t *testing.T) {
	pr := newPredictor(fakeField())
	frames(pr, DirNone, still(5, 100, 300, 0), 0)
	pr.Push(hp(103, 300, 0), 5, nil, tickAt(5))
	if x, _ := pr.At(DirNone, tickAt(5)); x != 103 {
		t.Errorf("drawn x %v, want 103", x)
	}
}

// TestWarpSnaps: a changed warp counter is drawn at once, however far.
func TestWarpSnaps(t *testing.T) {
	pr := newPredictor(fakeField())
	frames(pr, DirNone, still(5, 100, 300, 0), 0)
	pr.Push(hp(300, 300, 1), 5, nil, tickAt(5))
	if x, y := pr.At(DirNone, tickAt(5)); x != 300 || y != 300 {
		t.Errorf("after a warp drawn at (%v,%v), want (300,300)", x, y)
	}
}

// TestEaseStaysFree: an ease whose straight line cuts the block's corner
// draws only free points.
func TestEaseStaysFree(t *testing.T) {
	ws := fakeField()
	pr := newPredictor(ws)
	frames(pr, DirNone, still(5, 380, 420, 0), 0)
	pr.Push(hp(420, 380, 0), 5, nil, tickAt(5))
	for ms := 0; ms <= 120; ms++ {
		x, y := pr.At(DirNone, tickAt(5)+time.Duration(ms)*time.Millisecond)
		if !ws.Free(world.LayerWalk, heroFoot, world.PX(x, y)) {
			t.Fatalf("eased point (%.2f,%.2f) at %d ms is inside the block", x, y, ms)
		}
	}
}

// TestReleaseDoesNotTwitch: letting go of the key takes back the predicted
// ticks smoothly while the host's last steps arrive.
func TestReleaseDoesNotTwitch(t *testing.T) {
	ws := fakeField()
	h := &host{ws: ws, pos: world.PX(100, 300), speed: 80}
	var walk []rules.HeroPic
	for range 30 {
		walk = append(walk, h.pic())
		h.step(0)
	}
	pr := newPredictor(ws)
	_, lx, _ := frames(pr, 0, walk, 0)
	var stop []rules.HeroPic
	for range 3 { // the host still walks while the release is on the wire
		stop = append(stop, h.pic())
		h.step(0)
	}
	stop = append(stop, still(20, stop[2].X+1, 300, 0)...)
	px := lx
	for i, p := range stop {
		tk := uint32(30 + i)
		pr.Push(p, tk, nil, tickAt(tk))
		for _, at := range []time.Duration{tickAt(tk), tickAt(tk) + tickAt(1)/2} {
			x, _ := pr.At(DirNone, at)
			if x < px-0.75 {
				t.Fatalf("tick %d: drawn x went back from %.2f to %.2f", tk, px, x)
			}
			px = x
		}
	}
}

// TestNoNudgeWhenAwayOrDead: no prediction for a 社畜 that cannot walk.
func TestNoNudgeWhenAwayOrDead(t *testing.T) {
	for _, fl := range []uint8{heroAway, heroDead} {
		pr := newPredictor(fakeField())
		p := hp(100, 300, 0)
		p.Flags = fl
		pr.Push(p, 1, nil, tickAt(1))
		if x, y := pr.At(0, tickAt(2)); x != 100 || y != 300 {
			t.Errorf("flags %b: drawn (%v,%v), want the pictured (100,300)", fl, x, y)
		}
	}
}

// TestDynamicBoxesBlockPrediction: a live copier box stops the walk.
func TestDynamicBoxesBlockPrediction(t *testing.T) {
	pr := newPredictor(fakeField())
	copier := pxBox(113, 280, 153, 320) // the foot at (100,300) ends at x 112
	pr.Push(hp(100, 300, 0), 1, []world.Box{copier}, tickAt(1))
	if x, _ := pr.At(0, tickAt(2)); x != 101 {
		t.Errorf("walking into the copier drew x %v, want 101 (stopped at its box)", x)
	}
}

func TestDirOf(t *testing.T) {
	tests := []struct {
		u, d, l, r bool
		want       Dir8
	}{
		{false, false, false, false, DirNone},
		{false, false, false, true, 0},
		{true, false, false, true, 1},
		{true, false, false, false, 2},
		{true, false, true, false, 3},
		{false, false, true, false, 4},
		{false, true, true, false, 5},
		{false, true, false, false, 6},
		{false, true, false, true, 7},
		{true, true, false, false, DirNone},
		{true, true, true, true, DirNone},
		{true, true, false, true, 0},
	}
	for _, c := range tests {
		if got := DirOf(c.u, c.d, c.l, c.r); got != c.want {
			t.Errorf("DirOf(%v,%v,%v,%v) = %d, want %d", c.u, c.d, c.l, c.r, got, c.want)
		}
	}
}

// TestWalkStepIsSymmetric: a step and its opposite are exact mirrors, and
// diagonals are as fast as straight walks, within the rounding.
func TestWalkStepIsSymmetric(t *testing.T) {
	for d := Dir8(0); d < 8; d++ {
		a, b := walkStep(d, 87), walkStep((d+4)%8, 87)
		if a.X != -b.X || a.Y != -b.Y {
			t.Errorf("step %d = %v, opposite %v", d, a, b)
		}
		// each axis rounds to 1/16 px a tick: at most 60/16 px/s on a diagonal
		if l := math.Hypot(float64(a.X), float64(a.Y)) / world.Sub * tps; math.Abs(l-87) > tps/world.Sub {
			t.Errorf("step %d walks %.2f px/s, want 87", d, l)
		}
	}
}
