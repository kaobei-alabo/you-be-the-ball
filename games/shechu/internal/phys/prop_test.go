package phys

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// These property tests throw random worlds, starts biased to within 32 px
// of walls, corners and diagonal kerbs, every foot of the table, and
// random moves at phys, and judge every result with the grid's
// independent oracle (bruteFree), never with phys's own Free.

// judge is what is wrong with a move of foot f from p to e on layer l, or
// "" if nothing: e must be free and so must the box spanning both feet,
// the area a straight or L-shaped move and any lerp between them covers.
func judge(g *grid, l world.Layer, f world.Foot, p, e world.Pt) string {
	if !g.footFree(l, f, e) {
		return fmt.Sprintf("ends at %v inside a closed cell", e)
	}
	h := world.Box{X0: min(p.X, e.X) - f.HW, Y0: min(p.Y, e.Y) - f.HH, X1: max(p.X, e.X) + f.HW, Y1: max(p.Y, e.Y) + f.HH}
	if !g.bruteFree(l, h) {
		return fmt.Sprintf("its path from %v to %v crosses a closed cell", p, e)
	}
	return ""
}

// iters is n, or a tenth of it under -short.
func iters(n int) int {
	if testing.Short() {
		return n / 10
	}
	return n
}

// randMove is a random move: mostly a walking step, sometimes a dash, a
// long forced move or something absurd.
func randMove(r *rand.Rand) world.Pt {
	n := []int32{3 * world.Sub, 12 * world.Sub, 100 * world.Sub, 1000 * world.Sub}[r.IntN(4)]
	if r.IntN(50) == 0 {
		return world.Pt{X: int32(r.Uint32()), Y: int32(r.Uint32())}
	}
	return world.Pt{X: r.Int32N(2*n+1) - n, Y: r.Int32N(2*n+1) - n}
}

type scene struct {
	g *grid
	s *Space
	l world.Layer
	f world.Foot
}

// scenes is one random scene per call: a world among a few symmetric ones,
// a layer and a foot.
func randScene(r *rand.Rand) scene {
	g := cachedGrid(uint64(r.IntN(6)))
	return scene{g: g, s: newSpaceOn(g), l: world.Layer(r.IntN(2)), f: feetUnderTest[r.IntN(len(feetUnderTest))]}
}

// TestSlideNeverEntersSolid walks random bodies for 40 steps each.
func TestSlideNeverEntersSolid(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range iters(3000) {
		c := randScene(r)
		p, d := c.g.freeNearWall(r, c.l, c.f), randMove(r)
		for step := range 40 {
			e := c.s.SlideFrom(c.l, c.f, p, d)
			if why := judge(c.g, c.l, c.f, p, e); why != "" {
				t.Fatalf("Slide step %d of foot %v from %v by %v: %s", step, c.f, p, d, why)
			}
			if c.g.bruteFree(c.l, hull(c.f, p, p.Add(clampMove(d)))) && e != p.Add(clampMove(d)) {
				t.Fatalf("Slide of foot %v from %v by %v: the straight move is free but it ended at %v", c.f, p, d, e)
			}
			p = e
			if r.IntN(8) == 0 {
				d = randMove(r)
			}
		}
	}
}

// TestSweepNeverTunnels: every sweep ends free with a free hull, and when
// it is cut short, one more 1/16 px step would have hit something.
func TestSweepNeverTunnels(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range iters(30000) {
		c := randScene(r)
		p, d := c.g.freeNearWall(r, c.l, c.f), randMove(r)
		e, cut := c.s.SweepFrom(c.l, c.f, p, d)
		if why := judge(c.g, c.l, c.f, p, e); why != "" {
			t.Fatalf("Sweep of foot %v from %v by %v: %s", c.f, p, d, why)
		}
		if why := sweptAll(c.g, c.l, c.f, p, d, e, cut); why != "" {
			t.Fatalf("Sweep of foot %v from %v by %v: %s", c.f, p, d, why)
		}
	}
}

// sweptAll is what is wrong with the end e of a sweep of d from p beyond
// e being free: it must lie on the line of d, and if cut short the next
// 1/16 px step along d must be blocked, or it stopped for nothing.
func sweptAll(g *grid, l world.Layer, f world.Foot, p, d, e world.Pt, cut bool) string {
	d = clampMove(d)
	n := cheb(d)
	if n == 0 {
		return ""
	}
	k := abs32(e.X - p.X)
	if abs32(d.Y) > abs32(d.X) {
		k = abs32(e.Y - p.Y)
	}
	switch {
	case along(p, d, k, n) != e:
		return fmt.Sprintf("ended at %v, off the line of the move", e)
	case cut != (k < n):
		return fmt.Sprintf("ended at %v with cut %v", e, cut)
	case cut && judge(g, l, f, p, along(p, d, k+1, n)) == "":
		return fmt.Sprintf("stopped at %v though the next step %v was free", e, along(p, d, k+1, n))
	}
	return ""
}

// TestSweepAcrossThinWalls: walls 1, 2, 3 and 4 px thick, a body at every
// sub-pixel offset in front of them, moves of 1 px to the absurd. None
// ever ends beyond the wall.
func TestSweepAcrossThinWalls(t *testing.T) {
	for _, w := range []float64{1, 2, 3, 4} {
		g := &grid{}
		g.openPx(96, 96, 2464, 1344)
		g.closePx(1001, 96, 1001+w, 1344)
		s := newSpaceOn(g)
		for off := range int32(3 * world.Sub) {
			p := world.Pt{X: (1000-12-1)*sub - off, Y: 700 * sub}
			for _, n := range []int32{1, 4, 6, 10, 16, 64, 1000, 1 << 20, 1 << 26} {
				for _, dy := range []int32{0, 1, -n / 3, n} {
					e, _ := s.SweepFrom(walk, hero, p, world.Pt{X: n * sub, Y: dy})
					if e.X+hero.HW > 1000*sub {
						t.Fatalf("wall %v px: a sweep from %v by %d px reached %v, past the wall", w, p, n, e)
					}
					if why := judge(g, walk, hero, p, e); why != "" {
						t.Fatalf("wall %v px: %s", w, why)
					}
				}
			}
		}
	}
}

// TestPlaceAlwaysFree: wherever want is (deep in a block, in the border,
// off the map), with from free the result is free; a free want is kept.
func TestPlaceAlwaysFree(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for range iters(20000) {
		c := randScene(r)
		from := c.g.freeNearWall(r, c.l, c.f)
		want := c.g.nearWall(r, c.l)
		switch r.IntN(4) {
		case 0:
			want = world.Pt{X: int32(r.Uint32()), Y: int32(r.Uint32())}
		case 1:
			want = world.Pt{X: r.Int32N(world.WorldW * world.Sub), Y: r.Int32N(world.WorldH * world.Sub)}
		}
		e := c.s.PlaceNear(c.l, c.f, want, from)
		if !c.g.footFree(c.l, c.f, e) {
			t.Fatalf("PlaceNear of foot %v at %v from %v = %v: not free", c.f, want, from, e)
		}
		if c.g.footFree(c.l, c.f, want) && e != want {
			t.Fatalf("PlaceNear of foot %v at a free %v = %v", c.f, want, e)
		}
	}
}

// TestMovesAreMirrorExact: on a point-symmetric world each move of a red
// twin is exactly the mirror of the blue one's (architecture 3.7).
func TestMovesAreMirrorExact(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for range iters(20000) {
		c := randScene(r)
		p, d := c.g.freeNearWall(r, c.l, c.f), randMove(r)
		if why := mirrorBreak(c, p, d, c.g.nearWall(r, c.l)); why != "" {
			t.Fatal(why)
		}
	}
}

// mirrorBreak is how a move from p breaks mirror symmetry, or "".
func mirrorBreak(c scene, p, d, want world.Pt) string {
	neg := world.Pt{X: -d.X, Y: -d.Y}
	if a, b := c.s.SlideFrom(c.l, c.f, p, d).Mirror(), c.s.SlideFrom(c.l, c.f, p.Mirror(), neg); a != b {
		return fmt.Sprintf("Slide of %v from %v by %v: mirror %v, twin %v", c.f, p, d, a, b)
	}
	a, ca := c.s.SweepFrom(c.l, c.f, p, d)
	b, cb := c.s.SweepFrom(c.l, c.f, p.Mirror(), neg)
	if a.Mirror() != b || ca != cb {
		return fmt.Sprintf("Sweep of %v from %v by %v: mirror %v, twin %v", c.f, p, d, a.Mirror(), b)
	}
	if a, b := c.s.PlaceNear(c.l, c.f, want, p).Mirror(), c.s.PlaceNear(c.l, c.f, want.Mirror(), p.Mirror()); a != b {
		return fmt.Sprintf("Place of %v at %v from %v: mirror %v, twin %v", c.f, want, p, a, b)
	}
	if c.s.LineClear(c.l, c.f, p, want) != c.s.LineClear(c.l, c.f, p.Mirror(), want.Mirror()) {
		return fmt.Sprintf("LineClear of %v from %v to %v differs from its twin", c.f, p, want)
	}
	return ""
}

// TestRoundingKeepsFree is the lemma of architecture 3.3: a free point or
// a free hull rounded to whole pixels (down, up or to nearest) is free.
func TestRoundingKeepsFree(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 10))
	rounds := []func(int32) int32{
		func(v int32) int32 { return floorDiv(v, sub) * sub },
		func(v int32) int32 { return -floorDiv(-v, sub) * sub },
		func(v int32) int32 { return floorDiv(v+sub/2, sub) * sub },
	}
	for range iters(50000) {
		c := randScene(r)
		p := c.g.freeNearWall(r, c.l, c.f)
		e := c.s.SlideFrom(c.l, c.f, p, randMove(r))
		for i, rd := range rounds {
			rp, re := world.Pt{X: rd(p.X), Y: rd(p.Y)}, world.Pt{X: rd(e.X), Y: rd(e.Y)}
			if why := judge(c.g, c.l, c.f, rp, re); why != "" {
				t.Fatalf("rounding %d of the free move %v -> %v to %v -> %v: %s", i, p, e, rp, re, why)
			}
		}
	}
}

// TestLineClearMeansClear: when LineClear says yes, the foot is free at
// every 1/16 px step of the straight line.
func TestLineClearMeansClear(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	yes := 0
	for range iters(3000) {
		c := randScene(r)
		a := c.g.freeNearWall(r, c.l, c.f)
		b := a.Add(world.Pt{X: r.Int32N(400*sub) - 200*sub, Y: r.Int32N(400*sub) - 200*sub})
		if !c.s.LineClear(c.l, c.f, a, b) {
			continue
		}
		yes++
		d := b.Sub(a)
		n := cheb(d)
		for k := int32(0); k <= n; k++ {
			if q := along(a, d, k, n); !c.g.footFree(c.l, c.f, q) {
				t.Fatalf("LineClear(%v, %v) for %v, but %v is blocked", a, b, c.f, q)
			}
		}
	}
	if yes == 0 {
		t.Fatal("no line was clear: the test tests nothing")
	}
}

// TestMovesDoNotAllocate: sim.Step has a budget of 32 allocations, so the
// moves it calls dozens of times a tick must make none.
func TestMovesDoNotAllocate(t *testing.T) {
	s := space()
	p := px(480, 700)
	for name, f := range map[string]func(){
		"SlideFrom": func() { s.SlideFrom(walk, hero, p, px(20, 3)) },
		"SweepFrom": func() { s.SweepFrom(walk, hero, p, px(500, 30)) },
		"PlaceNear": func() { s.PlaceNear(walk, hero, px(1100, 700), p) },
		"LineClear": func() { s.LineClear(walk, hero, p, px(300, 900)) },
	} {
		if n := testing.AllocsPerRun(100, f); n != 0 {
			t.Errorf("%s makes %.0f allocations", name, n)
		}
	}
}

func BenchmarkSlideFrom(b *testing.B) {
	s := space()
	p := px(480, 700)
	for b.Loop() {
		s.SlideFrom(walk, hero, p, pt(24, 10))
	}
}

func BenchmarkSweepFrom(b *testing.B) {
	s := space()
	p := px(300, 700)
	for b.Loop() {
		s.SweepFrom(walk, hero, p, px(1000, 13))
	}
}
