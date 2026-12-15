package phys

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The fuzz targets of architecture 3.7, layer 2. Each input picks one of a
// few random point-symmetric worlds, a layer, a foot and a start within
// 32 px of a wall (from the pick), and a move or a target straight from the
// fuzzer's integers, so the engine can push them to any value. A failure
// is a body inside a closed cell, a path through one, a sweep that stopped
// for nothing, a Place on blocked ground, or a broken mirror. Run with
//
//	go test ./games/shechu/internal/phys -run '^$' -fuzz FuzzSlide -fuzztime 1m
//
// (and FuzzSweep, FuzzPlace). The seed corpus runs in every go test.

// fuzzScene is the world, layer, foot and free start an input picks.
func fuzzScene(w uint8, pick uint64) (scene, world.Pt) {
	r := rand.New(rand.NewPCG(pick, uint64(w)))
	g := cachedGrid(uint64(w % 6))
	c := scene{g: g, s: newSpaceOn(g), l: world.Layer(pick % 2), f: feetUnderTest[(pick/2)%uint64(len(feetUnderTest))]}
	return c, g.freeNearWall(r, c.l, c.f)
}

func addSeeds(f *testing.F) {
	for i, d := range [][2]int32{
		{24, 0}, {0, -24}, {17, 17}, {-24, 9}, {160, 0}, {-96, 96},
		{16000, 3}, {-16000, -16000}, {1, 0}, {0, 0},
		{2147483647, -2147483648}, {-2147483648, 5},
	} {
		f.Add(uint8(i), uint64(i*7919+1), d[0], d[1], uint8(i*3))
	}
}

func FuzzSlide(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, w uint8, pick uint64, dx, dy int32, steps uint8) {
		c, p := fuzzScene(w, pick)
		d := world.Pt{X: dx, Y: dy}
		for step := range int(steps%32) + 1 {
			e := c.s.SlideFrom(c.l, c.f, p, d)
			if why := judge(c.g, c.l, c.f, p, e); why != "" {
				t.Fatalf("Slide step %d of foot %v from %v by %v: %s", step, c.f, p, d, why)
			}
			if why := mirrorSlide(c, p, d, e); why != "" {
				t.Fatal(why)
			}
			p = e
		}
	})
}

// mirrorSlide is how the twin of a slide from p by d (which ended at e)
// breaks mirror symmetry, or "".
func mirrorSlide(c scene, p, d, e world.Pt) string {
	if d.X == -1<<31 || d.Y == -1<<31 {
		return "" // -d does not exist in int32
	}
	if twin := c.s.SlideFrom(c.l, c.f, p.Mirror(), world.Pt{X: -d.X, Y: -d.Y}); twin != e.Mirror() {
		return fmt.Sprintf("Slide of foot %v from %v by %v breaks the mirror: twin ended at %v, mirror is %v", c.f, p, d, twin, e.Mirror())
	}
	return ""
}

func FuzzSweep(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, w uint8, pick uint64, dx, dy int32, _ uint8) {
		c, p := fuzzScene(w, pick)
		d := world.Pt{X: dx, Y: dy}
		e, cut := c.s.SweepFrom(c.l, c.f, p, d)
		if why := judge(c.g, c.l, c.f, p, e); why != "" {
			t.Fatalf("Sweep of foot %v from %v by %v: %s", c.f, p, d, why)
		}
		if why := sweptAll(c.g, c.l, c.f, p, d, e, cut); why != "" {
			t.Fatalf("Sweep of foot %v from %v by %v: %s", c.f, p, d, why)
		}
		if d.X != -1<<31 && d.Y != -1<<31 {
			twin, tcut := c.s.SweepFrom(c.l, c.f, p.Mirror(), world.Pt{X: -d.X, Y: -d.Y})
			if twin != e.Mirror() || tcut != cut {
				t.Fatalf("Sweep of foot %v from %v by %v breaks the mirror: %v, twin %v", c.f, p, d, e, twin)
			}
		}
	})
}

// FuzzPlace: the target comes raw from the fuzzer (anywhere, off the map
// too) or, when the flag byte is odd, as an offset from a spot near a wall,
// so that blocked spots just inside blocks and buildings are hit often.
func FuzzPlace(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, w uint8, pick uint64, wx, wy int32, flag uint8) {
		c, from := fuzzScene(w, pick)
		want := world.Pt{X: wx, Y: wy}
		if flag%2 == 1 {
			r := rand.New(rand.NewPCG(pick^0x5bd1e995, uint64(flag)))
			want = c.g.nearWall(r, c.l).Add(world.Pt{X: wx % (64 * world.Sub), Y: wy % (64 * world.Sub)})
		}
		e := c.s.PlaceNear(c.l, c.f, want, from)
		if !c.g.footFree(c.l, c.f, e) {
			t.Fatalf("PlaceNear of foot %v at %v from %v = %v: not free", c.f, want, from, e)
		}
		if c.g.footFree(c.l, c.f, want) && e != want {
			t.Fatalf("PlaceNear of foot %v at the free %v moved it to %v", c.f, want, e)
		}
		if max(want.X, -want.X, want.Y, -want.Y) >= 1<<30 || min(want.X, want.Y) == -1<<31 {
			return // its mirror image does not fit in int32
		}
		if twin := c.s.PlaceNear(c.l, c.f, want.Mirror(), from.Mirror()); twin != e.Mirror() {
			t.Fatalf("PlaceNear of foot %v at %v from %v breaks the mirror: %v, twin %v", c.f, want, from, e, twin)
		}
		placeBody(t, c, want, from, e)
	})
}

// placeBody is FuzzPlace through Place itself, the call the sim makes: a
// body of the scene's foot and layer, placed from free ground, lands where
// PlaceNear said (e), passes Check, and counts a warp.
func placeBody(t *testing.T, c scene, want, from, e world.Pt) {
	t.Helper()
	k := world.KindHero
	for _, kk := range []world.BodyKind{world.KindHero, world.KindNote, world.KindBoard, world.KindCopier, world.KindClock} {
		if world.FootOf(kk) == c.f {
			k = kk
		}
	}
	var b Body
	c.s.Spawn(&b, k, c.l, from, 0)
	if b.Pos() != from {
		return // the fuzz scene's start does not fit this kind
	}
	warp := b.WarpN()
	if got := c.s.Place(&b, want, from, 1); got != e || b.Pos() != e {
		t.Fatalf("Place of foot %v at %v from %v = %v, body at %v, PlaceNear said %v", c.f, want, from, got, b.Pos(), e)
	}
	if err := c.s.Check(&b); err != nil {
		t.Fatalf("Place of foot %v at %v from %v: %v", c.f, want, from, err)
	}
	if b.WarpN() != warp+1 {
		t.Fatalf("Place of foot %v did not count a warp", c.f)
	}
}
