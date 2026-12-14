package phys

import (
	"reflect"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestBodyHasNoExportedFields: only phys may move a unit (architecture 3.6).
func TestBodyHasNoExportedFields(t *testing.T) {
	ty := reflect.TypeOf(Body{})
	for i := range ty.NumField() {
		if f := ty.Field(i); f.IsExported() {
			t.Errorf("phys.Body.%s is exported", f.Name)
		}
	}
}

func TestHullSpansBothFeet(t *testing.T) {
	f := world.FootOf(world.KindHero)
	a, b := world.PX(100, 200), world.PX(90, 230)
	h := hull(f, a, b)
	for _, p := range []world.Pt{a, b} {
		fb := f.Box(p)
		if fb.X0 < h.X0 || fb.Y0 < h.Y0 || fb.X1 > h.X1 || fb.Y1 > h.Y1 {
			t.Errorf("foot at %v (%v) is not inside hull %v", p, fb, h)
		}
	}
}

// mustPanic fails unless f panics.
func mustPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	f()
}

// TestASecondMoveInATickPanics: two systems moving one unit in one tick is
// a rules bug, whichever two moves they are.
func TestASecondMoveInATickPanics(t *testing.T) {
	moves := map[string]func(s *Space, b *Body, tick uint32){
		"Slide": func(s *Space, b *Body, tick uint32) { s.Slide(b, pt(8, 0), tick) },
		"Sweep": func(s *Space, b *Body, tick uint32) { s.Sweep(b, pt(8, 0), tick) },
		"Place": func(s *Space, b *Body, tick uint32) { s.Place(b, px(320, 700), px(300, 700), tick) },
	}
	for first, m1 := range moves {
		for second, m2 := range moves {
			s := space()
			var b Body
			s.Spawn(&b, world.KindHero, walk, px(300, 700), 7)
			m1(s, &b, 7) // Spawn does not take the tick's move
			mustPanic(t, first+" then "+second+" in one tick", func() { m2(s, &b, 7) })
			m2(s, &b, 8) // the next tick is fine
		}
	}
	// Tick 0 is a tick like any other.
	s := space()
	var b Body
	s.Spawn(&b, world.KindHero, walk, px(300, 700), 0)
	s.Slide(&b, pt(8, 0), 0)
	mustPanic(t, "a second move in tick 0", func() { s.Slide(&b, pt(8, 0), 0) })
}

// TestAZeroBodyRefusesAllButSpawn: a Body nobody spawned is not in the
// world, so nothing moves it and Check has nothing to say.
func TestAZeroBodyRefusesAllButSpawn(t *testing.T) {
	s := space()
	var b Body
	if p := s.Slide(&b, px(10, 10), 1); p != (world.Pt{}) {
		t.Errorf("Slide moved a zero body to %v", p)
	}
	if p, _ := s.Sweep(&b, px(10, 10), 2); p != (world.Pt{}) {
		t.Errorf("Sweep moved a zero body to %v", p)
	}
	if p := s.Place(&b, px(300, 700), px(300, 700), 3); p != (world.Pt{}) {
		t.Errorf("Place moved a zero body to %v", p)
	}
	if b != (Body{}) {
		t.Errorf("a refused move changed the body: %+v", b)
	}
	if err := s.Check(&b); err != nil {
		t.Errorf("Check of a zero body: %v", err)
	}
	if p := s.Spawn(&b, world.KindHero, walk, px(300, 700), 4); p != px(300, 700) || !b.Live() || b.WarpN() != 1 {
		t.Errorf("Spawn of a zero body: at %v, live %v, warp %d", p, b.Live(), b.WarpN())
	}
}

func TestSpawnSetsTheKind(t *testing.T) {
	s := space()
	for _, c := range []struct {
		k     world.BodyKind
		l     world.Layer
		fixed bool
	}{
		{world.KindHero, walk, false},
		{world.KindDispatch, lane, false},
		{world.KindTemp, lane, false},
		{world.KindDecoy, walk, true},
		{world.KindCopier, walk, true},
		{world.KindMug, walk, false},
		{world.KindBoard, walk, false},
		{world.KindNote, walk, false},
		{world.KindClock, walk, true},
	} {
		var b Body
		at := s.Spawn(&b, c.k, c.l, px(300, 460), 1)
		if b.Foot() != world.FootOf(c.k) || b.Layer() != c.l || b.Pos() != at || b.Last() != at {
			t.Errorf("kind %d: foot %v layer %d pos %v last %v", c.k, b.Foot(), b.Layer(), b.Pos(), b.Last())
		}
		moved := s.Slide(&b, pt(16, 0), 2) != at
		if moved == c.fixed {
			t.Errorf("kind %d: fixed %v but Slide moved %v", c.k, c.fixed, moved)
		}
		if p, cut := s.Sweep(&b, pt(16, 0), 3); c.fixed && (p != at || !cut) {
			t.Errorf("kind %d: a fixed body swept to %v (cut %v)", c.k, p, cut)
		}
		if err := s.Check(&b); err != nil {
			t.Errorf("kind %d: %v", c.k, err)
		}
	}
}

// TestWarpsCount: Spawn and Place count as warps (a guest snaps); walking,
// sweeping and Despawn do not, and a respawn after Despawn still counts.
func TestWarpsCount(t *testing.T) {
	s := space()
	var b Body
	steps := []struct {
		name string
		do   func(tick uint32)
		warp uint8
	}{
		{"Spawn", func(k uint32) { s.Spawn(&b, world.KindHero, walk, px(300, 700), k) }, 1},
		{"Slide", func(k uint32) { s.Slide(&b, pt(20, 0), k) }, 1},
		{"Sweep", func(k uint32) { s.Sweep(&b, pt(200, 0), k) }, 1},
		{"Place", func(k uint32) { s.Place(&b, px(400, 800), b.Pos(), k) }, 2},
		{"Despawn", func(uint32) { s.Despawn(&b) }, 2},
		{"Spawn again", func(k uint32) { s.Spawn(&b, world.KindHero, walk, px(300, 700), k) }, 3},
	}
	for i, st := range steps {
		st.do(uint32(i))
		if b.WarpN() != st.warp {
			t.Errorf("after %s: warp %d, want %d", st.name, b.WarpN(), st.warp)
		}
		if err := s.Check(&b); err != nil {
			t.Errorf("after %s: %v", st.name, err)
		}
	}
}

// TestLastIsTheStartOfTheMove: Last is where the body stood before its
// move this tick, so Check can test the path a guest will lerp.
func TestLastIsTheStartOfTheMove(t *testing.T) {
	s := space()
	var b Body
	s.Spawn(&b, world.KindHero, walk, px(300, 700), 0)
	for tick := uint32(1); tick < 20; tick++ {
		before := b.Pos()
		s.Slide(&b, pt(24, 10), tick)
		if b.Last() != before {
			t.Fatalf("tick %d: Last %v, want %v", tick, b.Last(), before)
		}
	}
}

// TestCheckFindsAGhost: Check fails a body inside a dynamic box that came
// on over it, but never a copier inside its own box.
func TestCheckFindsAGhost(t *testing.T) {
	s := space()
	var hero, copier Body
	s.Spawn(&hero, world.KindHero, walk, px(300, 460), 0)
	s.Spawn(&copier, world.KindCopier, walk, px(600, 460), 0)
	s.SetDynamic(0, copier.Foot().Box(copier.Pos()), true)
	if err := s.Check(&copier); err != nil {
		t.Errorf("a copier inside its own box: %v", err)
	}
	if err := s.Check(&hero); err != nil {
		t.Errorf("a hero clear of the box: %v", err)
	}
	s.SetDynamic(1, world.FootOf(world.KindClock).Box(px(300, 460)), true)
	if s.Check(&hero) == nil {
		t.Error("Check passes a hero standing inside a clock's box")
	}
	s.SetDynamic(1, world.Box{}, false)
	s.Slide(&hero, px(1, 0), 1)
	// Over the path's first pixel only: the hull x ∈ [288, 313), the foot now [289, 313).
	s.SetDynamic(1, world.Box{X0: 270 * sub, Y0: 450 * sub, X1: 289 * sub, Y1: 470 * sub}, true)
	if !s.Free(walk, world.FootOf(world.KindHero), hero.Pos()) {
		t.Fatal("the test box covers the foot itself")
	}
	if s.Check(&hero) == nil {
		t.Error("Check passes a path through a box")
	}
}
