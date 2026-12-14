package scene3d

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// wallSpots are the extreme spots beside closed ground: from every
// stride-th open cell with closed ground two cells away in one of 8
// directions, a 社畜 a little back from it is pushed toward it with
// phys.SlideFrom until blocked, and faces the wall.
func wallSpots(stride int) []spot {
	w := world.Get()
	m, sp, f := &w.Masks[world.LayerWalk], phys.NewSpace(w), world.FootOf(world.KindHero)
	closed := func(i, j int) bool { return i < 0 || j < 0 || i >= world.MaskW || j >= world.MaskH || !m.Open(i, j) }
	seen := map[[2]int32]bool{}
	var out []spot
	n := 0
	for j := 0; j < world.MaskH; j += stride {
		for i := 0; i < world.MaskW; i += stride {
			if closed(i, j) {
				continue
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if (dx == 0 && dy == 0) || !closed(i+2*dx, j+2*dy) {
						continue
					}
					cx, cy := float64(i*world.MaskCell+2-dx*14), float64(j*world.MaskCell+2-dy*14)
					p := world.Pt{X: int32(cx * world.Sub), Y: int32(cy * world.Sub)}
					if !sp.Free(world.LayerWalk, f, p) {
						continue
					}
					q := sp.SlideFrom(world.LayerWalk, f, p, world.Pt{X: int32(dx * 48 * world.Sub), Y: int32(dy * 48 * world.Sub)})
					if seen[[2]int32{q.X / 8, q.Y / 8}] {
						continue
					}
					seen[[2]int32{q.X / 8, q.Y / 8}] = true
					x, y := q.PxF()
					n++
					out = append(out, spot{x: x, y: y, yaw: float32(math.Atan2(float64(-dy), float64(dx))),
						clip: []float32{0.2, 0.6}[n%2], what: fmt.Sprintf("wall push (%d,%d)", dx, dy)})
				}
			}
		}
	}
	return out
}

// recordedSpots are where 6 wall-hugging 社畜 are drawn through the real
// Smoother over secs seconds of a match, sampled between pictures (where a
// guest lerps) every few ticks.
func recordedSpots(t *testing.T, secs int) []spot {
	t.Helper()
	names := []string{"a", "b", "c", "d", "e", "f"}
	setup := gametest.Setup(rules.Info.ID, names, 0)
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(), setup)
	ds := map[game.SeatID]devdrive.Driver{}
	for i := range names {
		ds[game.SeatID(i)] = devdrive.WallHug(uint64(i + 1))
	}
	sm := view.NewSmoother(world.Get(), rules.TeamsOf(setup))
	var p *rules.Picture
	var buf []view.Unit
	var out []spot
	for tick := range secs * 60 {
		r.Step(devdrive.Inputs(ds, p))
		pic := r.State
		p = &pic
		sm.Push(p, time.Duration(tick)*time.Second/60)
		if tick%7 != 0 {
			continue
		}
		buf = sm.At(float64(pic.Tick)-0.5, buf[:0])
		for _, u := range buf {
			if u.Kind == world.KindHero && u.Alpha > 0 {
				out = append(out, spot{x: u.X, y: u.Y, yaw: u.Yaw, clip: float32(tick%48) / 60,
					what: fmt.Sprintf("recorded tick %d", tick)})
			}
		}
	}
	return out
}
