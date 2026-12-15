package sim

import (
	"math"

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
		step := WalkStep(d, h.speed(s.Clock)).Add(phys.ClampPush(push))
		if d != DirNone {
			h.Facing = uint8(d)
		}
		if step == (world.Pt{}) {
			h.setWalking(false)
			continue
		}
		before := h.Body.Pos()
		after := s.Space.Slide(&h.Body, step, s.Tick)
		h.setWalking(d != DirNone && after != before)
	}
}

// setWalking sets the 社畜's Act from whether it walked this tick, but a
// swing being pictured (ActAttack) plays out first.
func (h *Hero) setWalking(walked bool) {
	if h.Act == ActAttack && h.ActT > 0 {
		return
	}
	h.Act = ActIdle
	if walked {
		h.Act = ActWalk
	}
}

// walks is whether the 社畜 is on the map and may move this tick.
func (h *Hero) walks() bool { return h.Body.Live() && !h.Meeting && !h.Away }

// Speed is the 社畜's walking speed now, in whole px/s: the kit's speed ×
// (1 + 趕打卡's 50% on its own half when not hurt for 3 s; it does not
// stack with other haste, the larger wins) × (1 − the strongest slow),
// rounded. Whole, because the Picture sends it as a whole number and the
// guest's predictor walks with exactly the step the host walks
// (WalkStep), so the two agree.
func (s *State) Speed(seat int) float64 { return s.Heroes[seat].speed(s.Clock) }

// speed is Speed at clock.
func (h *Hero) speed(clock int32) float64 {
	haste := 0.0
	if clock >= h.Hurt && world.Get().HalfOf(h.Body.Pos()) == h.Team {
		haste = RushPct
	}
	return math.Round(kit.Get(h.Char).Speed * (1 + haste) * (1 - h.St.strongest(SKSlow)))
}

// Rushing is whether seat's 社畜 has 趕打卡 now (the HUD's shoe).
func (s *State) Rushing(seat int) bool {
	h := &s.Heroes[seat]
	return s.Phase == PhaseFight && s.Clock >= h.Hurt && world.Get().HalfOf(h.Body.Pos()) == h.Team
}
