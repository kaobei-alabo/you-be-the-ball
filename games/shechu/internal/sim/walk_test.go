package sim

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

func TestKeysDir(t *testing.T) {
	for _, tc := range []struct {
		k    Keys
		want int8
	}{
		{0, DirNone}, {KeyAttack | KeyAb1, DirNone},
		{KeyRight, 0}, {KeyUp | KeyRight, 1}, {KeyUp, 2}, {KeyUp | KeyLeft, 3},
		{KeyLeft, 4}, {KeyDown | KeyLeft, 5}, {KeyDown, 6}, {KeyDown | KeyRight, 7},
		{KeyLeft | KeyRight, DirNone}, {KeyUp | KeyDown, DirNone},
		{KeyUp | KeyDown | KeyRight, 0}, {KeyUp | KeyLeft | KeyRight | KeyAttack, 2},
		{KeyUp | KeyDown | KeyLeft | KeyRight, DirNone},
	} {
		if got := tc.k.Dir(); got != tc.want {
			t.Errorf("Keys %08b: Dir %d, want %d", tc.k, got, tc.want)
		}
	}
}

// viewDirOf and viewWalkStep are view's DirOf and walkStep written out
// again (sim may not import view): the guest predicts with them, so the
// host must give exactly the same answers.
func viewDirOf(up, down, left, right bool) int8 {
	dx, dy := 0, 0
	if right {
		dx++
	}
	if left {
		dx--
	}
	if down {
		dy++
	}
	if up {
		dy--
	}
	if dx == 0 && dy == 0 {
		return -1
	}
	a := math.Atan2(float64(-dy), float64(dx))
	return int8((int(math.Round(a/(math.Pi/4))) + 8) % 8)
}

func viewWalkStep(d int8, speed float64) world.Pt {
	a := float64(d) * math.Pi / 4
	x, y := math.Cos(a), -math.Sin(a)
	k := speed * world.Sub / TPS
	return world.Pt{X: int32(math.Round(x * k)), Y: int32(math.Round(y * k))}
}

func TestWalkMatchesThePrediction(t *testing.T) {
	for k := range Keys(16) {
		want := viewDirOf(k&KeyUp != 0, k&KeyDown != 0, k&KeyLeft != 0, k&KeyRight != 0)
		if got := k.Dir(); got != want {
			t.Errorf("Keys %04b: host Dir %d, view %d", k, got, want)
		}
	}
	for speed := 1; speed <= 255; speed++ {
		for d := range int8(8) {
			got, want := WalkStep(d, float64(speed)), viewWalkStep(d, float64(speed))
			if got != want {
				t.Errorf("speed %d dir %d: host step %v, view %v", speed, d, got, want)
			}
			if m := WalkStep((d+4)%8, float64(speed)); m != (world.Pt{X: -got.X, Y: -got.Y}) {
				t.Errorf("speed %d dir %d: step %v, the opposite %v is not its negative", speed, d, got, m)
			}
		}
	}
	if WalkStep(DirNone, 90) != (world.Pt{}) {
		t.Error("no direction still steps")
	}
}

// TestWalkingSpeed: holding one way on open ground moves the 社畜 its kit
// speed in px/s, in every direction (the diagonal rounds each axis, so it
// may be up to 2 px a second off), once it has been hurt so 趕打卡 is off.
func TestWalkingSpeed(t *testing.T) {
	w := world.Get()
	f := world.FootOf(world.KindHero)
	for d := range int8(8) {
		s := New(Config{Seats: 2, Team: alternate(2), Seed: 1, Picks: []kit.CharID{kit.CharSales, kit.CharIntern}})
		toFight(t, s)
		h := &s.Heroes[0]
		h.Hurt = 1 << 30
		want := kit.Get(h.Char).Speed
		far := WalkStep(d, want*1.1*TPS) // a little more than a second's walk
		from, ok := world.Pt{}, false
		for _, c := range append([]world.Pt{w.Respawn[0]}, laneSamples(w)...) {
			if s.Space.FreeHull(world.LayerWalk, f, c, c.Add(far)) {
				from, ok = c, true
				break
			}
		}
		if !ok {
			t.Fatalf("dir %d: no open stretch found", d)
		}
		if got := teleport(s, 0, from); got != from {
			t.Fatalf("dir %d: placed at %v, want %v", d, got, from)
		}
		for range TPS {
			stepT(t, s, [6]Keys{keysOf(d)})
		}
		if got := world.DistPx(from, h.Body.Pos()); math.Abs(got-want) > 2 {
			t.Errorf("dir %d: walked %.2f px in 1 s, want %.0f", d, got, want)
		}
		if h.Facing != uint8(d) || h.Act != ActWalk {
			t.Errorf("dir %d: facing %d act %d", d, h.Facing, h.Act)
		}
	}
}

// laneSamples are points along the three lane lines, every 40 px.
func laneSamples(w *world.World) []world.Pt {
	var out []world.Pt
	for i := range w.Lanes {
		l := &w.Lanes[i]
		for d := 0.0; d < l.Len; d += 40 {
			p, _ := l.At(d)
			out = append(out, p)
		}
	}
	return out
}

// TestHalvesAreMirrors: a blue and a red 社畜 holding mirrored keys stay
// exact mirrors of each other at every tick, walls, slides and
// separation included.
func TestHalvesAreMirrors(t *testing.T) {
	for seed := range uint64(4) {
		// twins walk alike
		s := New(Config{Seats: 4, Team: alternate(4), Seed: seed, Picks: []kit.CharID{kit.CharSales, kit.CharSales, kit.CharIntern, kit.CharIntern}})
		k := newRandomKeys(seed)
		toFight(t, s)
		for range 60 * TPS {
			in := k.next(4)
			in[1], in[3] = mirrorKeys(in[0]), mirrorKeys(in[2])
			stepT(t, s, in)
			for _, p := range [][2]int{{0, 1}, {2, 3}} {
				a, b := s.Heroes[p[0]].Body.Pos(), s.Heroes[p[1]].Body.Pos()
				if a.Mirror() != b {
					t.Fatalf("seed %d tick %d: seat %d at %v, seat %d at %v, not mirrors", seed, s.Tick, p[0], a, p[1], b)
				}
			}
		}
	}
}

// TestSeparation: two 社畜 on one spot part as soon as one moves, and then
// drift apart without either walking.
func TestSeparation(t *testing.T) {
	s := newT(4, 1)
	toFight(t, s)
	a, b := &s.Heroes[0].Body, &s.Heroes[2].Body
	// Teammates start apart (homeSpread); put them on one spot.
	s.Space.Spawn(b, world.KindHero, world.LayerWalk, a.Pos(), s.Tick)
	if a.Pos() != b.Pos() {
		t.Fatalf("could not stack the teammates: %v %v", a.Pos(), b.Pos())
	}
	stepT(t, s, [6]Keys{0: KeyRight})
	for range 30 {
		stepT(t, s, [6]Keys{})
	}
	f := world.FootOf(world.KindHero)
	if d := a.Pos().X - b.Pos().X; d < 2*f.HW-2 {
		t.Errorf("after 0.5 s the feet still overlap: %v and %v", a.Pos(), b.Pos())
	}
	if b.Pos().Y != a.Pos().Y {
		t.Errorf("separation moved them off their row: %v vs %v", a.Pos(), b.Pos())
	}
}
