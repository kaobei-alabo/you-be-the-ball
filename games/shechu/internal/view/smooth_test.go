package view

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

var heroFoot = world.FootOf(world.KindHero)

func teams2() []world.Team { return []world.Team{world.TeamBlue, world.TeamRed} }

// drawn is the one unit the smoother draws at r.
func drawn(t *testing.T, s *Smoother, r float64) Unit {
	t.Helper()
	us := s.At(r, nil)
	if len(us) != 1 {
		t.Fatalf("At(%v) drew %d units, want 1", r, len(us))
	}
	return us[0]
}

// TestLerpNeverEntersSolid: random free pairs near the block's corners and
// the thin wall, as far apart as a lerp is allowed, often on opposite sides
// of a corner; every drawn point is free for the foot (architecture 6.4).
func TestLerpNeverEntersSolid(t *testing.T) {
	t.Run("fake", func(t *testing.T) { lerpNeverEntersSolid(t, fakeField(), nearFake) })
	t.Run("real map", func(t *testing.T) { lerpNeverEntersSolid(t, realWalls(t), nearReal) })
}

// nearFake is a point within 40 px of a corner of the fake block or of an
// end of the thin wall.
func nearFake(rng *rand.Rand) (x, y int16) {
	corners := [][2]int16{{400, 400}, {600, 400}, {600, 600}, {400, 600}, {802, 100}, {802, 900}, {802, 500}}
	c := corners[rng.IntN(len(corners))]
	return c[0] + int16(rng.IntN(81)-40), c[1] + int16(rng.IntN(81)-40)
}

// nearReal is a point within 48 px of a corner of a building box.
func nearReal(rng *rand.Rand) (x, y int16) {
	b := world.Get().Buildings[rng.IntN(14)].Box
	cx := []int32{b.X0, b.X1}[rng.IntN(2)] / world.Sub
	cy := []int32{b.Y0, b.Y1}[rng.IntN(2)] / world.Sub
	return int16(cx) + int16(rng.IntN(97)-48), int16(cy) + int16(rng.IntN(97)-48)
}

func lerpNeverEntersSolid(t *testing.T, ws walls, near func(*rand.Rand) (int16, int16)) {
	n := 200_000
	if testing.Short() {
		n = 20_000
	}
	rng := rand.New(rand.NewPCG(1, 2))
	free := func() (int16, int16) {
		for {
			x, y := near(rng)
			if ws.Free(world.LayerWalk, heroFoot, picPt(x, y)) {
				return x, y
			}
		}
	}
	fb0, bad0 := GuardCount()
	for i := range n {
		ax, ay := free()
		bx, by := free()
		if dx, dy := int(bx-ax), int(by-ay); dx*dx+dy*dy > SnapJumpPx*SnapJumpPx {
			continue
		}
		s := newSmoother(ws, teams2())
		tick := uint32(100 + i%7)
		s.Push(picOf(tick, hp(ax, ay, 0)), 0)
		s.Push(picOf(tick+1+uint32(rng.IntN(3)), hp(bx, by, 0)), 0)
		r := float64(tick) + rng.Float64()*3
		u := drawn(t, s, r)
		if p := world.PX(u.X, u.Y); !ws.Free(world.LayerWalk, heroFoot, p) {
			t.Fatalf("lerp (%d,%d)→(%d,%d) at r=%.3f drew (%.2f,%.2f), inside a solid", ax, ay, bx, by, r, u.X, u.Y)
		}
	}
	fb1, bad1 := GuardCount()
	if bad1 != bad0 {
		t.Errorf("%d pictured points counted as not free; every one was free", bad1-bad0)
	}
	t.Logf("%d pairs, %d lerps fell back", n, fb1-fb0)
}

// TestCornerFallsBack: one state west of the block's north-west corner,
// the next north of it; the straight lerp cuts the corner, so the guard
// draws a pictured point instead, never the lerp.
func TestCornerFallsBack(t *testing.T) {
	ws := fakeField()
	s := newSmoother(ws, teams2())
	s.Push(picOf(10, hp(380, 420, 0)), 0) // west of the block, foot touching x 392
	s.Push(picOf(11, hp(420, 380, 0)), 0) // north of it
	fb0, _ := GuardCount()
	for _, c := range []struct {
		r    float64
		x, y float64
	}{{10, 380, 420}, {10.5, 420, 380}, {11, 420, 380}} {
		u := drawn(t, s, c.r)
		if u.X != c.x || u.Y != c.y {
			t.Errorf("At(%v) = (%v,%v), want (%v,%v)", c.r, u.X, u.Y, c.x, c.y)
		}
	}
	if fb, _ := GuardCount(); fb == fb0 {
		t.Error("the guard did not count its fallback")
	}
}

// TestRepeatedAndSkippedStates: a repeated or older tick is dropped; a gap
// of skipped ticks is lerped by tick.
func TestRepeatedAndSkippedStates(t *testing.T) {
	s := newSmoother(fakeField(), teams2())
	s.Push(picOf(10, hp(100, 100, 0)), 0)
	s.Push(picOf(10, hp(300, 300, 0)), 0) // repeat: dropped
	s.Push(picOf(9, hp(300, 300, 0)), 0)  // older: dropped
	s.Push(picOf(12, hp(104, 100, 0)), 0) // tick 11 skipped
	tests := []struct {
		r    float64
		x, y float64
		clip string
	}{
		{5, 100, 100, clipIdle},  // before the oldest: the oldest
		{10, 100, 100, clipWalk}, //
		{11, 102, 100, clipWalk}, // halfway by tick
		{11.5, 103, 100, clipWalk},
		{12, 104, 100, clipWalk},
		{40, 104, 100, clipWalk}, // past the newest: hold, never guess
	}
	for _, c := range tests {
		u := drawn(t, s, c.r)
		if u.X != c.x || u.Y != c.y || u.Clip != c.clip {
			t.Errorf("At(%v) = (%v,%v) %q, want (%v,%v) %q", c.r, u.X, u.Y, u.Clip, c.x, c.y, c.clip)
		}
	}
	s.Push(picOf(13, hp(104, 100, 0)), 0)
	if u := drawn(t, s, 13); u.Clip != clipIdle {
		t.Errorf("standing still: clip %q, want %q", u.Clip, clipIdle)
	}
}

// TestSnapRules: no lerp across a warp, a jump over SnapJumpPx, or
// pictures more than SnapGap apart; the drawn point is the picture nearer
// in time.
func TestSnapRules(t *testing.T) {
	tests := []struct {
		name    string
		a, b    rules.HeroPic
		gap     uint32
		wantMid bool // lerped at the middle
	}{
		{"walk", hp(100, 100, 0), hp(102, 100, 0), 1, true},
		{"warp", hp(100, 100, 0), hp(110, 100, 1), 1, false},
		{"jump", hp(100, 100, 0), hp(165, 100, 0), 1, false},
		{"just under the jump", hp(100, 100, 0), hp(164, 100, 0), 1, true},
		{"gap of 9 ticks lerps", hp(100, 100, 0), hp(118, 100, 0), 9, true},
		{"gap of 10 ticks snaps", hp(100, 100, 0), hp(120, 100, 0), 10, false},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			s := newSmoother(fakeField(), teams2())
			s.Push(picOf(10, c.a), 0)
			s.Push(picOf(10+c.gap, c.b), 0)
			g := float64(c.gap)
			early, mid, late := drawn(t, s, 10+0.25*g), drawn(t, s, 10+0.5*g), drawn(t, s, 10+0.75*g)
			midX := float64(c.a.X) + float64(c.b.X-c.a.X)/2
			if c.wantMid {
				if mid.X != midX {
					t.Errorf("middle drawn at x %v, want the lerp %v", mid.X, midX)
				}
				return
			}
			if early.X != float64(c.a.X) || mid.X != float64(c.b.X) || late.X != float64(c.b.X) {
				t.Errorf("snap drew x %v, %v, %v; want %v then %v", early.X, mid.X, late.X, c.a.X, c.b.X)
			}
		})
	}
}

// TestFadeIn: units of the first picture are simply there; a unit that
// appears later fades in over FadeIn.
func TestFadeIn(t *testing.T) {
	s := newSmoother(fakeField(), teams2())
	s.Push(picOf(10, hp(100, 100, 0)), 0)
	s.Push(picOf(11, hp(100, 100, 0), hp(200, 200, 0)), 0)
	us := s.At(11, nil)
	if len(us) != 2 || us[0].Alpha != 1 || us[1].Alpha != 0 {
		t.Fatalf("at the newcomer's first tick: %+v", us)
	}
	if us[1].ID != heroID(1) || us[1].Team != world.TeamRed {
		t.Errorf("seat 1 drawn as id %d team %d", us[1].ID, us[1].Team)
	}
	for tk := uint32(12); tk <= 30; tk++ {
		s.Push(picOf(tk, hp(100, 100, 0), hp(200, 200, 0)), 0)
	}
	if us = s.At(30, nil); us[1].Alpha != 1 {
		t.Errorf("after FadeIn alpha %v, want 1", us[1].Alpha)
	}
}

// TestHiddenHeroes: an unpicked 社畜 and one at a meeting are not drawn;
// a dead one lies down where it fell, playing its death clip from the
// picture it was first seen dead in.
func TestHiddenHeroes(t *testing.T) {
	s := newSmoother(fakeField(), teams2())
	unpicked, away, dead := hp(100, 100, 0), hp(150, 100, 0), hp(200, 100, 0)
	unpicked.Char, away.Flags, dead.Flags = -1, heroAway, heroDead
	s.Push(picOf(10, unpicked, away, hp(200, 100, 0), hp(250, 100, 0)), 0)
	s.Push(picOf(11, unpicked, away, dead, hp(250, 100, 0)), 0)
	s.Push(picOf(12, unpicked, away, dead, hp(250, 100, 0)), 0)
	us := s.At(12+0.6*tps, nil)
	if len(us) != 2 || us[0].ID != heroID(2) || us[1].ID != heroID(3) {
		t.Fatalf("drew %+v, want seats 2 and 3", us)
	}
	if d := us[0]; !d.Down || d.Clip != clipDie || math.Abs(float64(d.ClipT)-(1+0.6*tps)/tps) > 1e-3 || d.X != 200 {
		t.Errorf("the dead one is drawn %+v, want down at x 200, %.3f s into its fall", d, (1+0.6*tps)/tps)
	}
	if us[1].Down {
		t.Errorf("the living one is drawn down")
	}
}

// TestClipsFollowTheState: a swing plays the attack clip from where it is
// first pictured, and starts over on the next swing; a minion that leaves
// the pictures lies down as a corpse, then fades and goes.
func TestClipsFollowTheState(t *testing.T) {
	s := newSmoother(fakeField(), teams2())
	swing := func(tk uint32, animT uint8) *rules.Picture {
		h := hp(100, 100, 0)
		if animT > 0 {
			h.Anim, h.AnimT = rules.AnimAttack, animT
		}
		p := picOf(tk, h)
		if tk < 40 {
			p.Minions = rules.AppendUnit(nil, rules.UnitRec{ID: 64, X: 300, Y: 300, HPFrac: 9, Kind: world.KindDispatch})
		}
		return p
	}
	for tk := uint32(1); tk <= 60; tk++ {
		at := uint8(0)
		switch {
		case tk >= 10 && tk < 28:
			at = uint8(28 - tk)
		case tk >= 50:
			at = uint8(68 - tk)
		}
		s.Push(swing(tk, at), 0)
		us := s.At(float64(tk), nil)
		h := us[0]
		switch {
		case tk >= 10 && float64(tk-10) < AttackClipSecs*tps:
			if h.Clip != clipAttack || math.Abs(float64(h.ClipT)-float64(tk-10)/tps) > 1e-6 {
				t.Fatalf("tick %d: %s at %.3f, want the attack clip %.3f s in", tk, h.Clip, h.ClipT, float64(tk-10)/tps)
			}
		case tk >= 50:
			if h.Clip != clipAttack || math.Abs(float64(h.ClipT)-float64(tk-50)/tps) > 1e-6 {
				t.Fatalf("tick %d: the second swing plays %s at %.3f", tk, h.Clip, h.ClipT)
			}
		case h.Clip != clipIdle:
			t.Fatalf("tick %d: %s, want idle", tk, h.Clip)
		}
		switch {
		case tk < 40 && (len(us) != 2 || us[1].Down):
			t.Fatalf("tick %d: the minion is not drawn standing: %+v", tk, us)
		case tk >= 40 && float64(tk-40) < CorpseSecs*tps-1 && (len(us) != 2 || !us[1].Down || us[1].Clip != clipDie):
			t.Fatalf("tick %d: the dead minion is not drawn down: %+v", tk, us)
		}
	}
	for tk := uint32(61); tk < 61+uint32(CorpseSecs*tps)+2; tk++ {
		s.Push(swing(tk, 0), 0)
	}
	if us := s.At(float64(61+uint32(CorpseSecs*tps)+1), nil); len(us) != 1 {
		t.Errorf("the corpse is still drawn after %.1f s: %+v", CorpseSecs, us)
	}
}

// TestPicturedInsideSolidIsCounted: a pictured point that is not free is a
// rules bug, counted once per picture and unit.
func TestPicturedInsideSolidIsCounted(t *testing.T) {
	_, bad0 := GuardCount()
	s := newSmoother(fakeField(), teams2())
	s.Push(picOf(10, hp(500, 500, 0)), 0)
	if _, bad := GuardCount(); bad != bad0+1 {
		t.Errorf("bad states %d, want %d", bad, bad0+1)
	}
	guardBad.Add(-1) // the counter is process-wide; other tests assert it stays put
}

// TestDrawnInsideSolidIsCounted: a point about to be drawn inside a solid
// (whatever put it there) is counted by DrawnCount, so tools can fail on
// it; free points and copiers in their own box are not.
func TestDrawnInsideSolidIsCounted(t *testing.T) {
	d0 := DrawnCount()
	s := newSmoother(fakeField(), teams2())
	s.checkDrawn([]Unit{{ID: 1, Kind: world.KindHero, X: 300, Y: 300}, {ID: 2, Kind: world.KindCopier, X: 500, Y: 500}})
	if d := DrawnCount(); d != d0 {
		t.Fatalf("free points counted: %d, want %d", d, d0)
	}
	s.checkDrawn([]Unit{{ID: 1, Kind: world.KindHero, X: 500, Y: 500}})
	if d := DrawnCount(); d != d0+1 {
		t.Errorf("a hero drawn inside the block: count %d, want %d", d, d0+1)
	}
	guardDrawn.Add(-1) // process-wide; other tests assert it stays put
}
