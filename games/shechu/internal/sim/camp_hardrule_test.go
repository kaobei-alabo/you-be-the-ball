package sim

import (
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Scenarios built to break the owner's hard rule at the camps (map.md
// section 6, architecture 3.7 layer 3): the copier, the whiteboard and the
// clock stand still and are solid, so nothing may be knocked, swapped,
// dashed or walked into them, and none of them may appear on anyone. stepT
// runs CheckSolid after every tick, and each test also checks that no foot
// ever overlaps the solid box it aims at.

// solidBox is camp c's fixed creature's box, failing t when phys has no
// dynamic box for it (architecture 2.3: MaxDynamic): a solid creature
// without one would be walk-through, which must never pass quietly.
func solidBox(t testing.TB, s *State, c int) world.Box {
	t.Helper()
	if solidSlot[c] < 0 || solidSlot[c] >= phys.MaxDynamic {
		t.Fatalf("phys.MaxDynamic is %d: camp %d's fixed creature has no solid box (slot %d)", phys.MaxDynamic, c, solidSlot[c])
	}
	cr := s.member(c, 0)
	return cr.Body.Foot().Box(cr.Body.Pos())
}

// neverIn steps s n ticks with in and fails t if any 社畜's foot overlaps
// box b on any of them.
func neverIn(t testing.TB, s *State, in [6]Keys, n int, b world.Box) []Event {
	t.Helper()
	var evs []Event
	for range n {
		evs = append(evs, stepT(t, s, in)...)
		for i := range s.NHeroes {
			if h := &s.Heroes[i]; h.Body.Live() && overlaps(heroFoot.Box(h.Body.Pos()), b) {
				t.Fatalf("tick %d: seat %d at %v stands inside the solid %v", s.Tick, i, h.Body.Pos(), b)
			}
		}
	}
	return evs
}

// TestKnockedIntoTheCopier: 送水來了 charges a 社畜 standing east of the
// copier and knocks it 90 px west, straight at the copier: the sweep stops
// with its foot touching the copier's box, never inside it.
func TestKnockedIntoTheCopier(t *testing.T) {
	h := home(campCopier)
	s := campScene(t, 60, []kit.CharID{gen, itn}, px(h, 150, 0), px(h, 50, 0))
	box := solidBox(t, s, campCopier)
	cast0(t, s, 0, 0)
	neverIn(t, s, [6]Keys{}, TPS, box)
	got := s.Heroes[1].Body.Pos()
	if want := box.X1 + heroFoot.HW; got.X != want || got.Y != h.Y {
		t.Errorf("knocked to %v, want x %d (touching the copier)", got, want)
	}
}

// TestSwapBesideTheClock: 幫您轉接 with a 社畜 touching the clock puts 客服
// on that free spot and the 社畜 on hers; with only the clock in range it
// is refused (it never swaps with the clock).
func TestSwapBesideTheClock(t *testing.T) {
	c := s0clock()
	foe := px(c, 0, 24) // its foot touches the clock's south face
	me := ringPt(t, foe, 80, 130, func(world.Pt) bool { return true })
	s := campScene(t, 60, []kit.CharID{svc, itn}, me, foe)
	box := solidBox(t, s, campClockS)
	cast0(t, s, 0, 1)
	neverIn(t, s, [6]Keys{}, TPS, box)
	if s.Heroes[0].Body.Pos() != foe || s.Heroes[1].Body.Pos() != me {
		t.Errorf("after the swap: 客服 at %v (want %v), foe at %v (want %v)", s.Heroes[0].Body.Pos(), foe, s.Heroes[1].Body.Pos(), me)
	}
	put(t, s, 1, at(0, 0))
	put(t, s, 0, px(c, 0, 30))
	s.Heroes[0].CD = [3]int32{}
	if evs := cast0(t, s, 0, 1); len(of(evs, EvNoTarget)) != 1 || len(casts(evs)) != 0 {
		t.Errorf("幫您轉接 with only the clock near: %v", evs)
	}
}

// TestDashIntoTheWhiteboard: 陌生開發 with no target, from just south of
// the whiteboard, dashes 90 px north along the way 業務 walked: it stops
// with its foot touching the whiteboard's box, never through it.
func TestDashIntoTheWhiteboard(t *testing.T) {
	b := home(campMeet)
	s := campScene(t, 60, []kit.CharID{sal, itn}, px(b, 0, 40))
	box := solidBox(t, s, campMeet)
	for m := 1; m <= 2; m++ {
		killCreature(s, s.member(campMeet, m), 1) // the notes would be its target
	}
	s.Heroes[0].Walked = 2 // north
	cast0(t, s, 0, 0)
	neverIn(t, s, [6]Keys{}, TPS, box)
	if got := s.Heroes[0].Body.Pos(); got.Y != box.Y1+heroFoot.HH || got.X != b.X {
		t.Errorf("dashed to %v, want y %d (touching the whiteboard)", got, box.Y1+heroFoot.HH)
	}
}

// TestWalkIntoTheSolids: a 社畜 walking straight at the copier, the
// whiteboard and the clock from each side for 2 s ends touching it and
// never inside.
func TestWalkIntoTheSolids(t *testing.T) {
	for _, c := range []int{campCopier, campMeet, campClockS} {
		for _, d := range []struct {
			dx, dy float64
			key    Keys
		}{{0, 60, KeyUp}, {0, -60, KeyDown}, {70, 0, KeyLeft}, {-70, 0, KeyRight}} {
			p := px(world.Get().Camps[c].Spots[0], d.dx, d.dy)
			if !world.Get().Masks[world.LayerWalk].FreeBox(heroFoot.Box(p)) {
				continue
			}
			s := campScene(t, 60, []kit.CharID{sal, itn}, p)
			box := solidBox(t, s, c)
			noRush(s, 0)
			neverIn(t, s, [6]Keys{d.key}, 2*TPS, box)
			if g := heroFoot.Box(s.Heroes[0].Body.Pos()); g.X0 != box.X1 && g.X1 != box.X0 && g.Y0 != box.Y1 && g.Y1 != box.Y0 {
				t.Errorf("camp %d from %v: stopped at %v, not touching %v", c, d, s.Heroes[0].Body.Pos(), box)
			}
		}
	}
}

// TestMugKnockedIntoAWall: 送水來了 at a mug with the clearing's north wall
// behind it: the mug is swept to the wall and stops on free ground, like a
// 社畜 (map.md: knockbacks on mugs, whiteboards and notes are swept).
func TestMugKnockedIntoAWall(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{gen, itn}, inArea(t, campMugs, 0, 60))
	before := [3]world.Pt{}
	for m := range 3 {
		before[m] = s.member(campMugs, m).Body.Pos()
	}
	cast0(t, s, 0, 0)
	hold(t, s, [6]Keys{}, TPS)
	moved := 0
	for m := range 3 {
		cr := s.member(campMugs, m)
		if !s.Space.Free(world.LayerWalk, cr.Body.Foot(), cr.Body.Pos()) {
			t.Errorf("mug %d at %v is not on free ground", m, cr.Body.Pos())
		}
		if cr.Body.Pos() != before[m] {
			moved++
		}
	}
	if moved == 0 {
		t.Error("no mug was knocked")
	}
}

// TestASolidCampNeverAppearsOnAUnit: a 社畜 standing on the copier's spot
// at 1:00 holds the camp back (it stands in its area, and on the spot);
// once it walks off the camp appears, its box on, and the 社畜 is never
// inside it.
func TestASolidCampNeverAppearsOnAUnit(t *testing.T) {
	s := fightT(t, 59, sal, itn)
	h := home(campCopier)
	put(t, s, 0, h)
	stepTo(t, s, [6]Keys{}, 2*TPS, func() bool { return s.Clock >= Ticks(CampFirst)+30 })
	if s.Camps[campCopier].Up {
		t.Fatal("the copier appeared on the 社畜 standing on its spot")
	}
	noRush(s, 0)
	stepTo(t, s, [6]Keys{KeyUp}, 10*TPS, func() bool { return s.Camps[campCopier].Up })
	box := solidBox(t, s, campCopier)
	if overlaps(heroFoot.Box(s.Heroes[0].Body.Pos()), box) || world.Get().InCampArea(campCopier, s.Heroes[0].Body.Pos()) {
		t.Fatalf("the copier appeared with the 社畜 at %v", s.Heroes[0].Body.Pos())
	}
	neverIn(t, s, [6]Keys{KeyDown}, 10*TPS, box)
}

// TestCheckSolidCoversTheCreatures: a solid box turned on over a mug is
// caught by CheckSolid, naming the mug.
func TestCheckSolidCoversTheCreatures(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn})
	mug := s.member(campMugs, 1)
	s.Space.SetDynamic(2, mug.Body.Foot().Box(mug.Body.Pos()), true)
	err := s.CheckSolid()
	if err == nil || !strings.Contains(err.Error(), "unit 37") {
		t.Fatalf("CheckSolid: %v", err)
	}
	s.setSolid(campClockS, s.member(campClockS, 0))
	if err := s.CheckSolid(); err != nil {
		t.Fatal(err)
	}
}
