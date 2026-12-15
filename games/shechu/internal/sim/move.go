package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// moveHeroes is step 8 of 4.3 for the 社畜: in UnitID order, one phys
// call per body. A forced move (an own dash, a knockback, a pull, a warp)
// is forced.go's and replaces walking; a stunned or rooted 社畜 does not
// walk; a taunted one walks at its taunter, whatever it holds, until in
// reach. Otherwise it is one Slide of the held direction at the 社畜's
// speed plus the soft separation from every overlapping walking 社畜.
// Separation and the taunts' ways are worked out from where everyone
// stood before anyone moved this tick, so the order of the walks never
// changes where anyone ends up,
// and it goes through the same Slide as the walk, so a push can never
// carry a body into a wall. Units never block each other (owner question 3).
func (s *State) moveHeroes() {
	var at [MaxSeats]world.Pt
	var in [MaxSeats]bool
	var dir [MaxSeats]int8
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		in[i] = h.walks() && h.Forced.Left == 0 && !immobile(&h.Core)
		at[i] = h.Body.Pos()
		dir[i] = s.walkDir(h) // before anyone moves: a taunt's way must not depend on who walked first
	}
	foot := world.FootOf(world.KindHero)
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if h.walks() && s.forcedMove(&h.Core) {
			h.setWalking(false)
			continue
		}
		if !in[i] {
			if h.walks() {
				h.setWalking(false)
			}
			continue
		}
		var push world.Pt
		for j := range s.NHeroes {
			if j != i && in[j] {
				push = push.Add(phys.Push(foot, at[i], foot, at[j]))
			}
		}
		d := dir[i]
		step := WalkStep(d, h.speed(s.Clock)).Add(phys.ClampPush(push))
		if d != DirNone {
			h.Facing, h.Walked = uint8(d), uint8(d)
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

// walkDir is the way h walks this tick: the held direction, or for a
// taunted 社畜 straight at its taunter until within reach of it.
func (s *State) walkDir(h *Hero) int8 {
	t := h.St.taunter()
	if t == 0 {
		return h.Keys.Dir()
	}
	p, ok := s.pointOf(t, h.Body.Pos())
	if !ok || s.distTo(t, h.Body.Pos()) <= s.reach(h) || p == h.Body.Pos() {
		return DirNone
	}
	return dirToward(h.Body.Pos(), p)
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
// (1 + the biggest haste: 趕打卡's 50% on its own half when not hurt for
// 3 s or an ability's; they do not stack, the larger wins) × (1 − the
// strongest slow), rounded; 0 while stunned or rooted. Whole, because the Picture sends it as a whole number and the
// guest's predictor walks with exactly the step the host walks
// (WalkStep), so the two agree.
func (s *State) Speed(seat int) float64 { return s.Heroes[seat].speed(s.Clock) }

// speed is Speed at clock: 0 while it cannot walk (stunned or rooted),
// else the kit's speed × (1 + the biggest haste, 趕打卡 counting as 0.5)
// × (1 − the strongest slow), rounded.
func (h *Hero) speed(clock int32) float64 {
	if immobile(&h.Core) {
		return 0
	}
	haste := h.St.strongest(SKHaste)
	if clock >= h.Hurt && world.Get().HalfOf(h.Body.Pos()) == h.Team {
		haste = max(haste, RushPct)
	}
	return math.Round(kit.Get(h.Char).Speed * (1 + haste) * (1 - h.St.strongest(SKSlow)))
}

// Rushing is whether seat's 社畜 has 趕打卡 now (the HUD's shoe).
func (s *State) Rushing(seat int) bool {
	h := &s.Heroes[seat]
	return s.Phase == PhaseFight && s.Clock >= h.Hurt && world.Get().HalfOf(h.Body.Pos()) == h.Team
}
