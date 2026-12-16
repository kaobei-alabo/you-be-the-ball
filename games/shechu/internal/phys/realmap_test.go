package phys

import (
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The same properties on the real map 「爆肝特區」, through NewSpace and the
// real masks. The oracle is a grid copied cell by cell from Mask.Open, so
// these tests also hold world.Mask.FreeBox to the contract phys relies on.
// They skip while the world's masks are not built (every cell closed).

var (
	realOnce sync.Once
	realG    *grid
)

// realGrid is the real map's masks as a test grid, or nil if no cell is
// open yet.
func realGrid() *grid {
	realOnce.Do(func() {
		w := world.Get()
		g, any := &grid{}, false
		for l := range 2 {
			for j := range world.MaskH {
				for i := range world.MaskW {
					g.open[l][j][i] = w.Masks[l].Open(i, j)
					any = any || g.open[l][j][i]
				}
			}
		}
		if any {
			realG = g
		}
	})
	return realG
}

func realScene(t *testing.T) (*grid, *Space) {
	g := realGrid()
	if g == nil {
		t.Skip("the world's masks are not built yet")
	}
	return g, NewSpace(world.Get())
}

// TestRealMasksKeepTheContract: world.Mask.FreeBox says what the cells
// say, for boxes of every size, on and off the map.
func TestRealMasksKeepTheContract(t *testing.T) {
	g, _ := realScene(t)
	w := world.Get()
	r := rand.New(rand.NewPCG(21, 22))
	for range iters(50000) {
		x, y := r.Int32N((world.WorldW+40)*world.Sub)-20*world.Sub, r.Int32N((world.WorldH+40)*world.Sub)-20*world.Sub
		bw, bh := r.Int32N(40*world.Sub), r.Int32N(40*world.Sub)
		if r.IntN(10) == 0 {
			bw, bh = r.Int32N(600*world.Sub), r.Int32N(300*world.Sub)
		}
		b := world.Box{X0: x, Y0: y, X1: x + bw, Y1: y + bh}
		l := world.Layer(r.IntN(2))
		if got, want := w.Masks[l].FreeBox(b), g.bruteFree(l, b); got != want {
			t.Fatalf("layer %d box %v: Mask.FreeBox %v, the cells say %v", l, b, got, want)
		}
	}
}

// TestRealMapMovesStayFree walks, sweeps and places random bodies of
// every foot near the real map's walls, kerbs and buildings.
func TestRealMapMovesStayFree(t *testing.T) {
	g, s := realScene(t)
	r := rand.New(rand.NewPCG(23, 24))
	for range iters(5000) {
		l := world.Layer(r.IntN(2))
		f := feetUnderTest[r.IntN(len(feetUnderTest))]
		p, d := g.freeNearWall(r, l, f), randMove(r)
		c := scene{g: g, s: s, l: l, f: f}
		e := s.SlideFrom(l, f, p, d)
		if why := judge(g, l, f, p, e); why != "" {
			t.Fatalf("Slide of %v from %v by %v: %s", f, p, d, why)
		}
		e, cut := s.SweepFrom(l, f, p, d)
		if why := judge(g, l, f, p, e) + sweptAll(g, l, f, p, d, e, cut); why != "" {
			t.Fatalf("Sweep of %v from %v by %v: %s", f, p, d, why)
		}
		want := g.nearWall(r, l)
		if e := s.PlaceNear(l, f, want, p); !g.footFree(l, f, e) {
			t.Fatalf("PlaceNear of %v at %v from %v = %v: not free", f, want, p, e)
		}
		if why := mirrorBreak(c, p, d, want); why != "" {
			t.Fatal(why)
		}
	}
}

// TestRealRespawnsAreExact: a 社畜 spawned at either respawn point stands
// exactly on it.
func TestRealRespawnsAreExact(t *testing.T) {
	_, s := realScene(t)
	for i, at := range world.Get().Respawn {
		var b Body
		if got := s.Spawn(&b, world.KindHero, world.LayerWalk, at, 0); got != at || s.Check(&b) != nil {
			t.Errorf("respawn %d at %v: spawned at %v (%v)", i, at, got, s.Check(&b))
		}
	}
}
