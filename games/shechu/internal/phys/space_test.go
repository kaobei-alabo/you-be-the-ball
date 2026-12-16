package phys

import (
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The plain test world, in px: open inside the 96 px border, with
//   - a 4 px wall x ∈ [500, 504), y ∈ [200, 1200)
//   - a building box [1000, 1200) x [600, 800)
//   - a solid block [1600, 2000) x [300, 700) with a 45° street through it
//     from (1600, 700) to (2000, 300), 30 px either side of its centre line
//   - MinionLane only in the corridor y ∈ [400, 520).
var (
	plainOnce sync.Once
	plainG    *grid
)

func plain() *grid {
	plainOnce.Do(func() {
		g := &grid{}
		g.openPx(96, 96, 2464, 1344)
		g.closePx(500, 200, 504, 1200)
		g.closePx(1000, 600, 1200, 800)
		g.closePx(1600, 300, 2000, 700)
		g.openBand(1600, 700, 2000, 300, 30)
		g.narrowLane([2]int{400, 520})
		plainG = g
	})
	return plainG
}

var (
	hero  = world.FootOf(world.KindHero) // 24 x 24: 12 px either side
	walk  = world.LayerWalk
	lane  = world.LayerMinionLane
	sub   = int32(world.Sub)
	px    = world.PX
	space = func() *Space { return newSpaceOn(plain()) }
)

// pt is a Pt in 1/16 px.
func pt(x, y int32) world.Pt { return world.Pt{X: x, Y: y} }

func TestFree(t *testing.T) {
	s := space()
	for _, c := range []struct {
		name string
		l    world.Layer
		p    world.Pt
		want bool
	}{
		{"open street", walk, px(300, 700), true},
		{"touching the wall from the west", walk, px(488, 700), true},
		{"one sub-unit into the wall from the west", walk, pt(488*sub+1, 700*sub), false},
		{"touching the wall from the east", walk, px(516, 700), true},
		{"one sub-unit into the wall from the east", walk, pt(516*sub-1, 700*sub), false},
		{"past the wall's end", walk, px(502, 1212), true},
		{"one sub-unit onto the wall's end", walk, pt(502*sub, 1212*sub-1), false},
		{"touching the border", walk, px(108, 108), true},
		{"one sub-unit into the border", walk, pt(108*sub-1, 108*sub), false},
		{"inside the building", walk, px(1100, 700), false},
		{"touching the building", walk, px(988, 700), true},
		{"off the map", walk, px(-50, 700), false},
		{"far off the map", walk, pt(1<<30, -1<<30), false},
		{"on the diagonal street", walk, px(1800, 500), true},
		{"in the block beside it", walk, px(1700, 400), false},
		{"in the lane corridor", lane, px(300, 460), true},
		{"walkable but off the lane", lane, px(300, 700), false},
	} {
		if got := s.Free(c.l, hero, c.p); got != c.want {
			t.Errorf("%s: Free(%v) = %v, want %v", c.name, c.p, got, c.want)
		}
	}
}

func TestFreeHull(t *testing.T) {
	s := space()
	for _, c := range []struct {
		name string
		a, b world.Pt
		want bool
	}{
		{"a step in the open", px(300, 700), px(310, 705), true},
		{"across the wall", px(480, 700), px(530, 700), false},
		{"up to the wall", px(300, 700), px(488, 700), true},
		{"round the wall's end, as one box", px(480, 1190), px(530, 1220), false},
		{"diagonal past a corner, as one box", px(960, 590), px(1210, 580), false},
	} {
		if got := s.FreeHull(walk, hero, c.a, c.b); got != c.want {
			t.Errorf("%s: FreeHull(%v, %v) = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
}

func TestLineClear(t *testing.T) {
	s := space()
	for _, c := range []struct {
		name string
		a, b world.Pt
		want bool
	}{
		{"open street", px(150, 700), px(450, 900), true},
		{"through the wall", px(300, 700), px(700, 700), false},
		{"past the wall's end, diagonally", px(400, 1300), px(600, 1240), true},
		{"through the building", px(900, 700), px(1300, 700), false},
		{"along the diagonal street", px(1620, 680), px(1980, 320), true},
		{"across the diagonal street into its block", px(1700, 600), px(1700, 400), false},
		{"the same point", px(300, 700), px(300, 700), true},
		{"a blocked point", px(1100, 700), px(1100, 700), false},
	} {
		if got := s.LineClear(walk, hero, c.a, c.b); got != c.want {
			t.Errorf("%s: LineClear(%v, %v) = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
}

// TestDynamicBoxesBlockOnlyWhileOn: a copier's box blocks every layer while
// it is on and nothing once it is off.
func TestDynamicBoxesBlockOnlyWhileOn(t *testing.T) {
	s := space()
	copier := world.FootOf(world.KindCopier)
	box := copier.Box(px(300, 460))
	near := px(300+20+12, 460) // touching the copier's east side
	for _, l := range []world.Layer{walk, lane} {
		if !s.Free(l, hero, px(300, 460)) || !s.Free(l, hero, near) {
			t.Fatalf("layer %d: test spots not free before the box", l)
		}
	}
	for i := range MaxDynamic {
		s.SetDynamic(i, box, true)
		for _, l := range []world.Layer{walk, lane} {
			if s.Free(l, hero, px(300, 460)) {
				t.Errorf("box %d on, layer %d: the copier's spot is free", i, l)
			}
			if !s.Free(l, hero, near) {
				t.Errorf("box %d on, layer %d: touching the box is not free", i, l)
			}
			if s.Free(l, hero, pt(near.X-1, near.Y)) {
				t.Errorf("box %d on, layer %d: one sub-unit into the box is free", i, l)
			}
		}
		if got := s.SlideFrom(walk, hero, px(250, 460), px(100, 0)); got != px(268, 460) {
			t.Errorf("box %d on: a walk into the copier ends at %v, want %v", i, got, px(268, 460))
		}
		s.SetDynamic(i, box, false)
		if !s.Free(walk, hero, px(300, 460)) {
			t.Errorf("box %d off: the copier's spot is still blocked", i)
		}
	}
}
