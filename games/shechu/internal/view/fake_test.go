package view

import (
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// fakeWalls is a small stand-in for phys.Space: a 1000 x 1000 px field
// with solid boxes, so the view's logic is tested without the whole map
// (and while phys is still being written). Its slide is x then y, one
// sixteenth of a pixel at a time, as phys's is in effect.
type fakeWalls struct {
	solid []world.Box
	dyn   [phys.MaxDynamic]world.Box
	on    [phys.MaxDynamic]bool
}

// fakeField is the field of most tests: a 200 x 200 px block at
// (400..600, 400..600) and a thin 4 px wall at x 800..804, y 100..900.
func fakeField() *fakeWalls {
	return &fakeWalls{solid: []world.Box{pxBox(400, 400, 600, 600), pxBox(800, 100, 804, 900)}}
}

func pxBox(x0, y0, x1, y1 int32) world.Box {
	return world.Box{X0: x0 * world.Sub, Y0: y0 * world.Sub, X1: x1 * world.Sub, Y1: y1 * world.Sub}
}

func overlap(a, b world.Box) bool { return a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1 }

func (w *fakeWalls) Free(l world.Layer, f world.Foot, p world.Pt) bool {
	b := f.Box(p)
	if b.X0 < 0 || b.Y0 < 0 || b.X1 > 1000*world.Sub || b.Y1 > 1000*world.Sub {
		return false
	}
	for _, s := range w.solid {
		if overlap(b, s) {
			return false
		}
	}
	for i := range w.dyn {
		if w.on[i] && overlap(b, w.dyn[i]) {
			return false
		}
	}
	return true
}

func (w *fakeWalls) SlideFrom(l world.Layer, f world.Foot, p, d world.Pt) world.Pt {
	p = w.axis(l, f, p, d.X, true)
	return w.axis(l, f, p, d.Y, false)
}

// axis moves p along one axis by n sub-pixels, stopping before a wall.
func (w *fakeWalls) axis(l world.Layer, f world.Foot, p world.Pt, n int32, x bool) world.Pt {
	s := int32(1)
	if n < 0 {
		s, n = -1, -n
	}
	for range n {
		q := p
		if x {
			q.X += s
		} else {
			q.Y += s
		}
		if !w.Free(l, f, q) {
			break
		}
		p = q
	}
	return p
}

func (w *fakeWalls) SetDynamic(i int, b world.Box, on bool) { w.dyn[i], w.on[i] = b, on }

// realWalls is phys over the real map, or a skip while phys or the world's
// masks are not built yet, so the same tests run on the real thing as soon
// as it exists.
func realWalls(t *testing.T) walls {
	t.Helper()
	w := world.Get()
	sp := phys.NewSpace(w)
	ok := func() (ok bool) {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		return sp.Free(world.LayerWalk, world.FootOf(world.KindHero), w.Respawn[0])
	}()
	if !ok {
		t.Skip("phys or the world's masks are not built yet")
	}
	return sp
}

// hp is a pictured 社畜 at whole pixels (x, y) walking at 80 px/s.
func hp(x, y int16, warp uint8) rules.HeroPic {
	return rules.HeroPic{Char: 0, X: x, Y: y, Warp: warp, Speed: 80, HP: 100, MaxHP: 100}
}

// picOf is a fight picture of tick with these 社畜, seat order.
func picOf(tick uint32, hs ...rules.HeroPic) *rules.Picture {
	return &rules.Picture{Tick: tick, Phase: rules.PhaseFight, Heroes: hs}
}

// tickAt is when the picture of tick arrives in tests with no lag.
func tickAt(tick uint32) time.Duration {
	return time.Duration(float64(tick) / tps * float64(time.Second))
}
