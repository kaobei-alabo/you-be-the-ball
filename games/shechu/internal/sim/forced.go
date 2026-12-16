package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Forced moves in step 8 (architecture 4.4): the owner's hard rule says no
// unit may cross or stand in a solid, and abilities that move units are
// where that is most at risk. So every forced move is one phys call a
// tick, like walking: a swept move (dash, charge, run-through, knockback,
// pull) is a Sweep of this tick's part, which stops at the first solid and
// ends the move there; a placed one (blink, warp, swap) is one Place,
// which lands on free ground by phys's search. Nothing else ever changes a
// position. A unit on a forced move does not walk; a stun ends the unit's
// own dash where it is (a knockback or pull it suffers carries on).

// forcedStep is this tick's part of c's swept move: the whole move's
// share at tick k of n, less the share before it, so the parts add up
// exactly to the whole and twins' parts are exact opposites.
func forcedStep(f *Forced) world.Pt {
	k := f.N - f.Left
	return along(f.Move, k+1, f.N).Sub(along(f.Move, k, f.N))
}

// along is d × k / n, each axis rounded half away from zero.
func along(d world.Pt, k, n int32) world.Pt {
	return world.Pt{X: roundDiv64(int64(d.X)*int64(k), int64(n)), Y: roundDiv64(int64(d.Y)*int64(k), int64(n))}
}

// roundDiv64 is a/b rounded half away from zero (b > 0).
func roundDiv64(a, b int64) int32 {
	if a < 0 {
		return -int32((-a + b/2) / b)
	}
	return int32((a + b/2) / b)
}

// forcedMove is c's forced move this tick, through phys only. It reports
// whether c had one (and so must not walk).
func (s *State) forcedMove(c *Core) bool {
	f := &c.Forced
	if f.Left <= 0 {
		return false
	}
	if f.Slot >= 0 && c.St.stunned() {
		s.cutShort(s.heroOf(c.ID)) // a stun stops a dash where it is; its hits never come
		return true
	}
	if f.Kind == forcedWarp {
		s.Space.Place(&c.Body, f.Dest, f.Via, s.Tick)
		f.Left = 0
		s.returned(c, f)
	} else {
		_, cut := s.Space.Sweep(&c.Body, forcedStep(f), s.Tick)
		if f.Left--; cut {
			f.Left = 0
		}
	}
	if f.Left == 0 && f.Slot < 0 {
		*f = Forced{} // a displacement leaves nothing to deliver
	}
	return true
}

// arrival is what one 社畜's own move delivers this tick: the row, its
// context, the units its hits go to, and whether the move has ended (its
// After effects run).
type arrival struct {
	a     *kit.Ability
	ctx   castCtx
	to    [len(Forced{}.Hit) + 1]UnitID
	n     int
	ended bool
}

// arrivals is the end of step 8 for the 社畜's own moves, once every unit
// has moved, in two passes so that no seat's delivery changes what
// another seat's move found (two 總務 charging each other both land):
// first every move reads what it touched and is ended or carried on; then
// every hit is delivered. A charge that touches an enemy stops on it and
// delivers to it; a run-through hits each enemy its path met this tick,
// once; a dash or warp that has ended delivers to its target; an ended
// move runs its After effects.
func (s *State) arrivals() {
	var arr [MaxSeats]arrival
	any := false
	for i := range s.NHeroes {
		any = s.arrive(&s.Heroes[i], &arr[i]) || any
	}
	if !any {
		return
	}
	defer s.settleDisplacements() // a charge's knockback, settled with the others of this pass
	for i := range s.NHeroes {
		v := &arr[i]
		for _, id := range v.to[:v.n] {
			s.deliver(&v.ctx, v.a, id)
		}
		if v.ended {
			for _, e := range v.a.After {
				s.apply(&v.ctx, e, v.ctx.h.ID)
			}
		}
	}
}

// arrive is the first pass of arrivals for h: it fills v and reports
// whether there is anything to deliver.
func (s *State) arrive(h *Hero, v *arrival) bool {
	f := &h.Forced
	if f.Slot < 0 || f.Kind == forcedNone {
		return false
	}
	if !h.inPlay() {
		*f = Forced{}
		return false
	}
	v.a = &kit.Get(h.Char).Ab[f.Slot]
	v.ctx = s.ctxOf(h, f.Slot, f.Target)
	v.ctx.push = f.Move
	switch f.Kind {
	case forcedCharge:
		if id := s.touching(h, 0); id != 0 {
			v.to[0], v.n = id, 1
			*f = Forced{}
			return true
		}
	case forcedRun:
		for int(f.NHit) < len(f.Hit) {
			id := s.touching(h, f.NHit)
			if id == 0 {
				break
			}
			f.Hit[f.NHit] = id
			f.NHit++
			f.HitHero = f.HitHero || s.heroOf(id) != nil
			v.to[v.n] = id
			v.n++
		}
	}
	if f.Left > 0 {
		return v.n > 0
	}
	v.ended, v.ctx.hitHero = true, f.HitHero
	if (f.Kind == forcedDash || f.Kind == forcedWarp) && f.Target != 0 && f.Target != h.ID && s.live(f.Target) {
		v.to[v.n] = f.Target
		v.n++
	}
	*f = Forced{}
	return true
}

// touching is the nearest enemy unit (to where h's move this tick began)
// whose foot meets the hull of h's move this tick, grown by TouchPx, and
// that is not among the first n of h.Forced.Hit; 0 if none.
func (s *State) touching(h *Hero, n uint8) UnitID {
	f := world.FootOf(world.KindHero)
	g := int32(TouchPx * world.Sub)
	a, b := h.Body.Last(), h.Body.Pos()
	hull := world.Box{X0: min(a.X, b.X) - f.HW - g, Y0: min(a.Y, b.Y) - f.HH - g, X1: max(a.X, b.X) + f.HW + g, Y1: max(a.Y, b.Y) + f.HH + g}
	var p pick
	skip := h.Forced.Hit[:n]
	try := func(c *Core, rank uint8, index uint32) {
		if c.Team != enemy(h.Team) && c.Kind != UnitCreature || !c.Body.Live() || c.HP <= 0 || hasID(skip, c.ID) {
			return
		}
		if fb := c.Body.Foot().Box(c.Body.Pos()); overlaps(hull, fb) {
			p.offer(cand{id: c.ID, d: world.DistPx(a, c.Body.Pos()), hp: share(c.HP, c.MaxHP), rank: rank, index: index})
		}
	}
	for i := range s.NHeroes {
		if o := &s.Heroes[i]; o.inPlay() {
			try(&o.Core, 0, uint32(i))
		}
	}
	if d := &s.Decoy[enemy(h.Team)]; d.Body.Live() && d.HP > 0 {
		try(&d.Core, 0, MaxSeats) // a charge at the decoy stops on it, as on a 社畜
	}
	for i := range s.Minions {
		if s.Minions[i].inPlay() { // a charge passes a minion on its way out
			try(&s.Minions[i].Core, 1, s.Minions[i].Spawn)
		}
	}
	for i := range s.Creatures {
		if cr := &s.Creatures[i]; cr.Fade == 0 {
			try(&cr.Core, 3, cr.Spawn) // a charge or run meets a creature as any enemy (and wakes its camp)
		}
	}
	return p.id()
}

// overlaps is whether two half-open boxes share area.
func overlaps(a, b world.Box) bool { return a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1 }

// immobile is whether c may not walk this tick: stunned or rooted.
func immobile(c *Core) bool { return c.St.stunned() || c.St.rooted() }
