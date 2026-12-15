package phys

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestPush: half the overlap on the axis of least overlap, at most 0.5 px
// (sepMax, under any walking step, so units never block each other).
func TestPush(t *testing.T) {
	note := world.FootOf(world.KindNote) // 16 x 16
	for _, c := range []struct {
		name string
		f    world.Foot
		p    world.Pt
		g    world.Foot
		q    world.Pt
		want world.Pt
	}{
		{"apart", hero, px(100, 100), hero, px(130, 100), pt(0, 0)},
		{"touching", hero, px(100, 100), hero, px(124, 100), pt(0, 0)},
		{"overlap 1 px on x: push 0.5 px west", hero, px(100, 100), hero, px(123, 105), px(-0.5, 0)},
		{"overlap 2 px on y: push at most 0.5 px south", hero, px(100, 100), hero, px(103, 78), px(0, 0.5)},
		{"deep overlap: at most 0.5 px", hero, px(100, 100), hero, px(110, 101), px(-0.5, 0)},
		{"same spot: no push", hero, px(100, 100), hero, px(100, 100), pt(0, 0)},
		{"same x: push along y", hero, px(100, 100), hero, px(100, 99), px(0, 0.5)},
		{"different feet: 0.5 px overlap", note, px(100, 100), hero, px(119.5, 100), px(-0.25, 0)},
		{"a sub-pixel overlap", hero, px(100, 100), hero, world.Pt{X: 124*sub - 3, Y: 100 * sub}, pt(-1, 0)},
	} {
		got := Push(c.f, c.p, c.g, c.q)
		if got != c.want {
			t.Errorf("%s: Push = %v, want %v", c.name, got, c.want)
		}
		if twin := Push(c.f, c.p.Mirror(), c.g, c.q.Mirror()); twin != (world.Pt{X: -got.X, Y: -got.Y}) {
			t.Errorf("%s: the twin's push %v is not the mirror of %v", c.name, twin, got)
		}
	}
}

func TestClampPush(t *testing.T) {
	for _, c := range []struct{ d, want world.Pt }{
		{px(0.25, -0.5), px(0.25, -0.5)},
		{px(5, -7), px(0.5, -0.5)},
		{px(-3, 0.25), px(-0.5, 0.25)},
	} {
		if got := ClampPush(c.d); got != c.want {
			t.Errorf("ClampPush(%v) = %v, want %v", c.d, got, c.want)
		}
	}
}

// TestPushNeverEntersAWall: separation goes through Slide, so two bodies
// pushed together against a wall for many ticks stay out of it.
func TestPushNeverEntersAWall(t *testing.T) {
	s := space()
	var a, b Body
	s.Spawn(&a, world.KindHero, walk, px(480, 700), 0)
	s.Spawn(&b, world.KindHero, walk, px(470, 703), 0)
	for tick := uint32(1); tick < 300; tick++ {
		pa := ClampPush(Push(a.Foot(), a.Pos(), b.Foot(), b.Pos()))
		pb := ClampPush(Push(b.Foot(), b.Pos(), a.Foot(), a.Pos()))
		s.Slide(&a, pa.Add(px(1.5, 0)), tick)
		s.Slide(&b, pb.Add(px(1.5, 0)), tick)
		for _, x := range []*Body{&a, &b} {
			if err := s.Check(x); err != nil {
				t.Fatalf("tick %d: %v", tick, err)
			}
		}
	}
}
