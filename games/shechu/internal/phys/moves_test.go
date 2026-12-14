package phys

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

func TestSlideFrom(t *testing.T) {
	s := space()
	for _, c := range []struct {
		name    string
		p, d    world.Pt
		want    world.Pt
		anyFree bool // the exact end is not pinned, only that it moved and is free
	}{
		{"open walk", px(300, 700), pt(24, -20), pt(300*sub+24, 700*sub-20), false},
		{"zero walk", px(300, 700), world.Pt{}, px(300, 700), false},
		{"head-on into the wall stops", px(480, 700), px(30, 0), px(488, 700), false},
		{"into the wall at an angle slides along it", pt(488*sub-8, 700*sub), pt(24, 24), pt(488*sub, 700*sub+24), false},
		{"into the border slides along it", px(110, 700), pt(-40, 30), pt(108*sub, 700*sub+30), false},
		{"into a corner stops", px(110, 110), pt(-40, -40), px(108, 108), false},
		{"into the building from above slides", px(1100, 587), pt(-24, 24), pt(1100*sub-24, 588*sub), false},
		{"a blocked start never moves", px(1100, 700), px(30, 30), px(1100, 700), false},
		{"down the diagonal street", px(1800, 500), pt(24, -24), pt(1800*sub+24, 500*sub-24), false},
		{"east into the diagonal kerb glides", px(1800, 500), px(40, 0), world.Pt{}, true},
	} {
		got := s.SlideFrom(walk, hero, c.p, c.d)
		switch {
		case c.anyFree && (got == c.p || !s.FreeHull(walk, hero, c.p, got)):
			t.Errorf("%s: SlideFrom(%v, %v) = %v: stuck or not free", c.name, c.p, c.d, got)
		case !c.anyFree && got != c.want:
			t.Errorf("%s: SlideFrom(%v, %v) = %v, want %v", c.name, c.p, c.d, got, c.want)
		}
	}
}

// TestSlideGlidesAlongADiagonalKerb: walking east on the 45° street, the
// kerb is hit almost at once; the ±45° turn keeps the walk going along it
// (north-east) instead of stopping dead.
func TestSlideGlidesAlongADiagonalKerb(t *testing.T) {
	s := space()
	p := px(1800, 500)
	for range 60 {
		p = s.SlideFrom(walk, hero, p, pt(24, 0))
	}
	if x, y := p.PxF(); x < 1800+30 || y > 500-20 {
		t.Errorf("after 60 steps east on the diagonal street the hero is at (%.1f, %.1f): it did not glide", x, y)
	}
}

func TestSweepFrom(t *testing.T) {
	s := space()
	for _, c := range []struct {
		name string
		p, d world.Pt
		want world.Pt
		cut  bool
	}{
		{"a free dash", px(300, 700), px(100, 0), px(400, 700), false},
		{"a 1000 px dash stops at the 4 px wall", px(300, 700), px(1000, 0), px(488, 700), true},
		{"a 1000 px dash back stops at the wall", px(700, 700), px(-1000, 0), px(516, 700), true},
		{"a huge dash stops at the wall", px(300, 700), pt(1<<30, 0), px(488, 700), true},
		{"a dash at the int32 limit stops", px(300, 700), pt(-1<<31, 0), px(108, 700), true},
		{"a knockback into the building", px(1100, 560), px(0, 100), px(1100, 588), true},
		{"a diagonal pull stops on the first box edge", px(300, 700), px(400, 400), px(488, 888), true},
		{"a blocked start never moves", px(1100, 700), px(100, 0), px(1100, 700), true},
		{"a zero move", px(300, 700), world.Pt{}, px(300, 700), false},
	} {
		got, cut := s.SweepFrom(walk, hero, c.p, c.d)
		if got != c.want || cut != c.cut {
			t.Errorf("%s: SweepFrom(%v, %v) = %v, %v; want %v, %v", c.name, c.p, c.d, got, cut, c.want, c.cut)
		}
	}
}

func TestPlaceNear(t *testing.T) {
	s := space()
	for _, c := range []struct {
		name     string
		want     world.Pt
		from     world.Pt
		wantNear world.Pt // the expected result, or the zero Pt when only freedom is pinned
	}{
		{"a free point is kept", px(300, 700), px(200, 700), px(300, 700)},
		{"on the wall: the spiral steps off toward from", px(502, 700), px(300, 700), px(486, 700)},
		{"on the wall from the east: steps off east", px(502, 700), px(700, 700), px(518, 700)},
		{"deep in the building: a sweep from from", px(1100, 700), px(900, 700), px(988, 700)},
		{"deep in the block: a sweep from from", px(1800, 350), px(1800, 500), world.Pt{}},
		{"off the map", px(-500, -500), px(300, 300), world.Pt{}},
		{"from blocked too: the wide search", px(1100, 700), px(1100, 690), world.Pt{}},
	} {
		got := s.PlaceNear(walk, hero, c.want, c.from)
		if !s.Free(walk, hero, got) {
			t.Errorf("%s: PlaceNear(%v, %v) = %v, not free", c.name, c.want, c.from, got)
		}
		if c.wantNear != (world.Pt{}) && got != c.wantNear {
			t.Errorf("%s: PlaceNear(%v, %v) = %v, want %v", c.name, c.want, c.from, got, c.wantNear)
		}
	}
}

// TestPlaceWithNoFreeGround: a world with nothing open returns from, and
// Check reports the body rather than anything pretending it is fine.
func TestPlaceWithNoFreeGround(t *testing.T) {
	s := newSpaceOn(&grid{})
	var b Body
	at := px(300, 300)
	if got := s.Spawn(&b, world.KindHero, walk, at, 0); got != at {
		t.Errorf("Spawn on a closed world = %v, want %v", got, at)
	}
	if s.Check(&b) == nil {
		t.Error("Check passes a body on closed ground")
	}
}
