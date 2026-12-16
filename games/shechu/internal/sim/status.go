package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Statuses on units (architecture 4.6): one fixed array per unit, so
// ticking allocates nothing. How each kind combines is here: modifiers
// multiply, the strongest slow and the biggest haste win, shields add up
// and are used oldest first. The control rules (one of a kind, the chain
// limit, immunity) are control.go's.

// add puts st on the unit. One of the same kind from the same source and
// ability is replaced (refreshed), never stacked: the newest shield of an
// ability replaces the older one. A full array drops the new one.
func (ss *Statuses) add(st Status) {
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == st.Kind && a.Src == st.Src && a.Abil == st.Abil {
			*a = st
			return
		}
	}
	if int(ss.N) < len(ss.A) {
		ss.A[ss.N] = st
		ss.N++
	}
}

// has is whether a status of kind k is on.
func (ss *Statuses) has(k SK) bool { return ss.find(k) >= 0 }

// find is the index of the first status of kind k, or −1.
func (ss *Statuses) find(k SK) int {
	for i := range int(ss.N) {
		if ss.A[i].Kind == k {
			return i
		}
	}
	return -1
}

// slowShare is the share of speed the strongest slow takes: a plain slow
// or 爆肝 (SKBurnout, a slow by every rule).
func (ss *Statuses) slowShare() float64 { return max(ss.strongest(SKSlow), ss.strongest(SKBurnout)) }

// strongest is the largest Mag of the statuses of kind k (0 if none): the
// strongest slow and the biggest haste win, they do not add.
func (ss *Statuses) strongest(k SK) float64 {
	m := 0.0
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == k {
			m = max(m, a.Mag)
		}
	}
	return m
}

// factor is the product of (1 + Mag) over the statuses of the kinds
// given: damage modifiers multiply (design.md "Control rules").
func (ss *Statuses) factor(k1, k2 SK) float64 {
	f := 1.0
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == k1 || a.Kind == k2 {
			f *= 1 + a.Mag
		}
	}
	return f
}

// product is the product of Mag over the statuses of kind k (1 if none):
// attack-interval factors multiply.
func (ss *Statuses) product(k SK) float64 {
	f := 1.0
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == k {
			f *= a.Mag
		}
	}
	return f
}

// Shield is the shield HP left on the unit, all of its shields together
// (HeroPic.Shield).
func (ss *Statuses) Shield() float64 { return ss.shield() }

// shield is Shield.
func (ss *Statuses) shield() float64 {
	sum := 0.0
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == SKShield {
			sum += a.Mag
		}
	}
	return sum
}

// absorb takes dmg out of the unit's shields, the oldest first, and
// returns what is left for its health.
func (ss *Statuses) absorb(dmg float64) float64 {
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == SKShield && dmg > 0 {
			got := min(a.Mag, dmg)
			a.Mag -= got
			dmg -= got
		}
	}
	return dmg
}

// take removes the first status of kind k (and from src, unless src is
// 0) and returns it.
func (ss *Statuses) take(k SK, src UnitID) (Status, bool) {
	for i := range int(ss.N) {
		if a := ss.A[i]; a.Kind == k && (src == 0 || a.Src == src) {
			ss.drop(i)
			return a, true
		}
	}
	return Status{}, false
}

// drop removes status i, keeping the others in order.
func (ss *Statuses) drop(i int) {
	copy(ss.A[i:ss.N], ss.A[i+1:ss.N])
	ss.N--
	ss.A[ss.N] = Status{}
}

// clear takes every status off (death, a meeting) and forgets the chain
// record.
func (ss *Statuses) clear() { *ss = Statuses{} }

// tick counts every status down one tick, calls dot for each damage over
// time due this tick (its source and damage), drops the ones that ran out
// (keeping the others in order) and reports whether a control was among
// them.
func (ss *Statuses) tick(dot func(src UnitID, dmg float64)) (ccEnded bool) {
	n := 0
	for i := range int(ss.N) {
		a := ss.A[i]
		if a.Kind == SKDoT {
			if a.Aux--; a.Aux <= 0 {
				dot(a.Src, a.Mag)
				a.Aux = float64(Ticks(DoTEvery))
			}
		}
		if a.Left--; a.Left > 0 {
			ss.A[n] = a
			n++
		} else if isControl(a.Kind) {
			ccEnded = true
		}
	}
	for i := n; i < int(ss.N); i++ {
		ss.A[i] = Status{}
	}
	ss.N = uint8(n)
	return ccEnded
}

// statusTicks is step 3 of a fight tick (4.3) for statuses: every 社畜 in
// play and every minion counts its statuses down and keeps its control
// record, the damage over time due is queued as hits from its source, a
// taunt whose taunter has left play ends, and last tick's frying pans
// become this tick's hits. Then the decoys, the held-back effects (爆肝),
// the areas waiting to land and the zones tick.
func (s *State) statusTicks() {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		h.tickHero(s.Clock) // cooldowns run on while dead or away, as in every MOBA
		if h.inPlay() {
			s.tickUnit(&h.Core)
		}
	}
	for i := range s.Minions {
		s.tickUnit(&s.Minions[i].Core)
	}
	s.creatureTicks()
	s.decoyTicks()
	s.Hits = append(s.Hits, s.pans...)
	clear(s.pans)
	s.pans = s.pans[:0]
	s.laterTicks()
	s.dropTicks()
	s.zoneTicks()
	s.clockRings()
}

// tickUnit ticks one unit's statuses and its chain record.
func (s *State) tickUnit(c *Core) {
	if c.St.N == 0 {
		return
	}
	to := c.ID
	if c.St.tick(func(src UnitID, dmg float64) {
		s.queueHit(Hit{From: src, Seat: s.seatOf(src), Team: s.teamOf(src), To: to, Dmg: dmg, Kind: HitDoT})
	}) {
		s.controlEnded(c)
	}
	if i := c.St.find(SKTaunt); i >= 0 && !s.live(c.St.A[i].Src) {
		c.St.drop(i)
		s.controlEnded(c)
	}
	s.chainCheck(c)
}

// tickHero counts a 社畜's own clocks down one tick: its cooldowns, its
// flag on an enemy, its 限時動態 marker, and the 帳目不符 record's slot that is starting over
// (each slot holds DealtBucket of damage dealt; the 16 together are 4 s).
func (h *Hero) tickHero(clock int32) {
	for k := range h.CD {
		if h.CD[k] > 0 {
			h.CD[k]--
		}
	}
	if h.Flag.Left > 0 {
		if h.Flag.Left--; h.Flag.Left == 0 {
			h.Flag.On = 0
		}
	}
	if h.Recast.Left > 0 {
		if h.Recast.Left--; h.Recast.Left == 0 {
			h.Recast.Marker = world.Pt{} // the 限時動態 marker has run out
		}
	}
	if b := Ticks(DealtBucket); clock%b == 0 {
		h.DealtQ[clock/b%int32(len(h.DealtQ))] = 0
	}
}

// statusOf is a status from an effect row: its kind and class, source,
// ability slot, length and size.
func statusOf(k SK, e kit.Effect, src UnitID, slot int8, mag float64) Status {
	return Status{Kind: k, Class: e.Class, Src: src, Abil: uint8(slot), Left: max(1, Ticks(e.Dur)), Mag: mag}
}
