package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// moveHeroes is step 8 of 4.3 for the 社畜: in UnitID order, one Slide per
// walking body, the walk being the held direction at the 社畜's speed plus
// the soft separation from every overlapping 社畜. Separation is worked
// out from where everyone stood before anyone moved this tick, so the
// order of the walks never changes where anyone ends up, and it goes
// through the same Slide as the walk, so a push can never carry a body
// into a wall. Units never block each other (owner question 3).
func (s *State) moveHeroes() {
	var at [MaxSeats]world.Pt
	var in [MaxSeats]bool
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		in[i] = h.walks()
		at[i] = h.Body.Pos()
	}
	foot := world.FootOf(world.KindHero)
	for i := range s.NHeroes {
		if !in[i] {
			continue
		}
		h := &s.Heroes[i]
		var push world.Pt
		for j := range s.NHeroes {
			if j != i && in[j] {
				push = push.Add(phys.Push(foot, at[i], foot, at[j]))
			}
		}
		d := h.Keys.Dir()
		step := WalkStep(d, h.speed()).Add(phys.ClampPush(push))
		if d != DirNone {
			h.Facing = uint8(d)
		}
		if step == (world.Pt{}) {
			h.Act = ActIdle
			continue
		}
		before := h.Body.Pos()
		after := s.Space.Slide(&h.Body, step, s.Tick)
		h.Act = ActIdle
		if d != DirNone && after != before {
			h.Act = ActWalk
		}
	}
}

// walks is whether the 社畜 is on the map and may move this tick.
func (h *Hero) walks() bool { return h.Body.Live() && !h.Meeting && !h.Away }

// speed is the 社畜's walking speed in px/s. In M1 it is the kit's base
// speed; haste, slows and 趕打卡 multiply it from M2 on.
func (h *Hero) speed() float64 { return kit.Get(h.Char).Speed }
