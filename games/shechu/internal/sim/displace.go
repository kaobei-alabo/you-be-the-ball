package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Displacements (knockback, pull, swap) are not written into a unit's
// Forced as they land: they are asked for, and settled together at the
// end of each part of the tick that can ask (the casts of step 4, the
// arrivals of step 8, and the rest of the tick). Writing them at once let
// the seat that released later overwrite the earlier one, so the seat
// order decided whether 業務 was pulled by 臨時開會 or got his dash away,
// and that order differs between the teams. Settling uses rules that do
// not look at the seat number, so mirror twins get mirror answers:
//   - every displacement beats an own move begun the same tick (as a stun
//     does), and cuts short an own move already under way, whose After
//     effects then run as if a wall had stopped it;
//   - on one unit, an enemy's displacement beats an ally's (the caster's
//     own half of a swap is an ally's), then the caster earlier among its
//     own team's seats wins;
//   - a swap moves both units or neither: if either half loses, both go.

// dispReq is one displacement asked for this part of the tick.
type dispReq struct {
	to    UnitID
	f     Forced
	enemy bool  // the caster is the moved unit's enemy
	rank  uint8 // the caster's place among its own team's seats
	pair  int16 // the other half of a swap, or −1
	out   bool  // dropped while settling
}

// displace asks for a knockback, a pull or a swap on c from ctx (design.md:
// every one is swept or placed by phys and stops at the first solid). The
// copier, the clock and the decoy are never moved, nor a unit that is not
// on the map. A knockback goes along ctx.push (a charge's way), else
// straight away from the caster, Base px — twice as far for an enemy of
// 總務 standing in his puddle; a pull goes Base px toward the caster but
// stops beside it; a swap places each of the two on the other's point.
func (s *State) displace(ctx *castCtx, e kit.Effect, c *Core) bool {
	h := ctx.h
	if !movable(c) || !c.Body.Live() || c.ID == h.ID {
		return false
	}
	at, me := c.Body.Pos(), h.Body.Pos()
	switch e.Op {
	case kit.OpKnockback:
		dir := ctx.push
		if dir == (world.Pt{}) {
			dir = at.Sub(me)
		}
		if dir == (world.Pt{}) {
			dir = facingPoint(h, 1).Sub(me)
		}
		dist := e.Base * s.knockMul(c)
		s.ask(h, c, Forced{Kind: forcedKnock, Slot: -1, From: h.ID, Move: scaleTo(dir, dist), N: ticksFor(dist, KnockSpeed)}, -1)
	case kit.OpPull:
		dist := min(e.Base, world.DistPx(at, me)-StopBeside)
		if dist <= 0 {
			return true // already beside the caster: pulled as far as it goes
		}
		s.ask(h, c, Forced{Kind: forcedPull, Slot: -1, From: h.ID, Move: scaleTo(me.Sub(at), dist), N: ticksFor(dist, PullSpeed)}, -1)
	case kit.OpSwap:
		n := int16(len(s.disp))
		s.ask(h, c, Forced{Kind: forcedWarp, Slot: -1, From: h.ID, Dest: me, Via: at, N: 1}, n+1)
		s.ask(h, &h.Core, Forced{Kind: forcedWarp, Slot: -1, From: c.ID, Dest: at, Via: me, N: 1}, n)
	}
	return true
}

// ask queues displacement f of c by h (pair: the other half of a swap).
func (s *State) ask(h *Hero, c *Core, f Forced, pair int16) {
	f.Left = f.N
	s.disp = append(s.disp, dispReq{to: c.ID, f: f, enemy: c.Team != h.Team, rank: s.teamRank(h), pair: pair})
}

// teamRank is h's place among the seats of its own team (0 first).
func (s *State) teamRank(h *Hero) uint8 {
	var n uint8
	for i := range int(h.Seat) {
		if s.Heroes[i].Team == h.Team {
			n++
		}
	}
	return n
}

// settleDisplacements writes the winning displacements asked for since
// the last settle into their units' Forced, by the rules at the top of
// this file, and empties the queue.
func (s *State) settleDisplacements() {
	if len(s.disp) == 0 {
		return
	}
	for changed := true; changed; {
		changed = false
		for i := range s.disp {
			r := &s.disp[i]
			if !r.out && r.pair >= 0 && (!s.bestAt(i) || !s.bestAt(int(r.pair))) {
				r.out, s.disp[r.pair].out, changed = true, true, true
			}
		}
	}
	for i := range s.disp {
		if r := &s.disp[i]; !r.out && s.bestAt(i) {
			s.force(r)
		}
	}
	s.disp = s.disp[:0]
}

// bestAt is whether request i beats every other live request on its unit.
func (s *State) bestAt(i int) bool {
	r := &s.disp[i]
	for j := range s.disp {
		if o := &s.disp[j]; j != i && !o.out && o.to == r.to && o.beats(r, j < i) {
			return false
		}
	}
	return true
}

// beats is whether a wins over b on the same unit; first is whether a was
// asked first, which only parts two asks of one caster (the same seat in
// every mirror).
func (a *dispReq) beats(b *dispReq, first bool) bool {
	if a.enemy != b.enemy {
		return a.enemy
	}
	if a.rank != b.rank {
		return a.rank < b.rank
	}
	return first
}

// force writes r into its unit, cutting short the unit's own move.
func (s *State) force(r *dispReq) {
	c := s.coreOf(r.to)
	if c == nil || !c.Body.Live() {
		return
	}
	if h := s.heroOf(r.to); h != nil && h.Forced.Left > 0 && h.Forced.Slot >= 0 {
		s.cutShort(h)
	}
	c.Forced = r.f
}

// cutShort ends h's own move where it is, before it arrives (a stun, or a
// displacement): its hits never come, but its After effects run as when a
// wall stops it, so 跑腿 cut short with no 社畜 hit still halves its
// cooldown.
func (s *State) cutShort(h *Hero) {
	f := h.Forced
	h.Forced = Forced{}
	a := &kit.Get(h.Char).Ab[f.Slot]
	if len(a.After) == 0 {
		return
	}
	ctx := s.ctxOf(h, f.Slot, f.Target)
	ctx.hitHero = f.HitHero
	for _, e := range a.After {
		s.apply(&ctx, e, h.ID)
	}
}
