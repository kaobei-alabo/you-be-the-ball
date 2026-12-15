package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The cast pipeline (design.md "Keys" and "Aim rules", architecture 4.7):
// a press of J/K/L (or Q/E/R) is an edge found in step 0; the ability is
// locked on the tick it is pressed, with its target and point, and its
// cooldown is spent then; its wind-up runs; on release one interpreter
// runs the row (deliver.go). Step 4 does it in passes over the seats
// 0..5, so no seat's cast this tick can change what another seat may do
// this tick (mirror twins pressing together get the same answers):
//  0. a wind-up whose caster is now stunned, silenced or out of play is
//     cancelled (the cooldown stays spent);
//  1. every press is refused or locked, by the state as the tick began;
//  2. every wind-up counts down, and the ones done (and the instant casts
//     of pass 1) are taken out, before any goes off;
//  3. they go off, their displacements only asked for, and then settled
//     by rules that do not look at the seat (displace.go): a same-tick
//     pull beats a same-tick dash whichever seat each caster sits in.

// abKeys is each ability slot's key.
var abKeys = [3]Keys{KeyAb1, KeyAb2, KeyAb3}

// heroCasts is the cast part of step 4 of 4.3.
func (s *State) heroCasts() {
	for i := range s.NHeroes {
		s.cancelCast(&s.Heroes[i])
	}
	var started [MaxSeats]bool
	for i := range s.NHeroes {
		for k := range abKeys {
			if s.press[i]&abKeys[k] != 0 && s.tryCast(&s.Heroes[i], int8(k)) {
				started[i] = true
				break // one cast a tick: the lowest slot pressed that may go
			}
		}
	}
	var done [MaxSeats]CastJob
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if !h.Cast.On {
			continue
		}
		if !started[i] {
			h.Cast.Left--
		}
		if h.Cast.Left <= 0 {
			done[i], h.Cast = h.Cast, CastJob{}
		}
	}
	for i := range s.NHeroes {
		if done[i].On {
			s.release(&s.Heroes[i], done[i])
		}
	}
	s.settleDisplacements()
}

// cancelCast ends h's wind-up if a stun or silence has landed on it since
// it began, or it has left play (design.md: "A stun or silence on the
// caster during a wind-up cancels it; the cooldown stays spent").
func (s *State) cancelCast(h *Hero) {
	if !h.Cast.On || h.inPlay() && !h.St.stunned() && !h.St.silenced() {
		return
	}
	s.emit(Event{K: EvCancel, A: h.ID, N: int16(abilityKind(h.Char, h.Cast.Slot))})
	h.Cast = CastJob{}
}

// abilityKind is the number of a 社畜's ability in Event.N and
// ZonePic.Kind: char*3+slot.
func abilityKind(c kit.CharID, slot int8) int { return int(c)*3 + int(slot) }

// mayCast is whether h may start ability slot k at all, before its target
// is looked for (architecture 4.7 step 2): in play, not already winding
// up or on its own move, the row written, ability 3 unlocked (level 3),
// ready, not stunned, silenced or taunted, not rooted or being knocked,
// pulled or swapped if the ability moves it, and its centre outside every
// enemy no-cast zone.
func (s *State) mayCast(h *Hero, k int8, a *kit.Ability) bool {
	switch {
	case !h.inPlay() || h.HP <= 0 || h.Cast.On || h.ownMove() || !a.Written():
		return false
	case k == 2 && h.Level < 3, h.CD[k] > 0:
		return false
	case h.St.stunned() || h.St.silenced() || h.St.taunter() != 0:
		return false
	case h.St.rooted() && (a.Move != nil || swaps(a)):
		return false
	case h.Forced.Left > 0 && (a.Move != nil || swaps(a)):
		return false // a knockback, pull or swap under way is not escaped by moving oneself
	}
	return !s.inNoCast(h)
}

// tryCast is a press of slot k: refused at no cost, or locked and begun.
// With no valid target a row that refuses (MissRefuse) does not fire and
// costs nothing, and the screen is told (EvNoTarget); a movement row with
// none goes along the facing (MissFacing), a buff on the caster itself
// (MissSelf).
func (s *State) tryCast(h *Hero, k int8) bool {
	a := &kit.Get(h.Char).Ab[k]
	if !s.mayCast(h, k, a) {
		return false
	}
	at := h.Body.Pos()
	job := CastJob{On: true, Slot: k, Left: Ticks(a.WindUp), Target: s.abilityTarget(h, a), From: at}
	switch {
	case job.Target != 0:
		job.At, _ = s.pointOf(job.Target, at)
	case a.Miss == kit.MissFacing:
		job.At = walkPoint(h, FacingReach)
	case a.Miss == kit.MissSelf:
		job.Target, job.At = h.ID, at
	default:
		s.emit(Event{K: EvNoTarget, A: h.ID, N: int16(abilityKind(h.Char, k))})
		return false
	}
	s.spend(h, k, a)
	h.Cast = job
	x, y := pxOf(at)
	s.emit(Event{K: EvCast, A: h.ID, B: job.Target, X: x, Y: y, N: int16(abilityKind(h.Char, k)), T: uint8(min(job.Left, 255))})
	return true
}

// spend starts slot k's cooldown: the row's, or a live cd override's on
// this slot (年底衝業績 on 陌生開發), unless a free cast is waiting and may
// be used on this ability (never ability 3, never 幫您排開行程 itself),
// which is then used up instead.
func (s *State) spend(h *Hero, k int8, a *kit.Ability) {
	if k != 2 && !hasOp(a.Hits, kit.OpFreeCast) {
		if _, ok := h.St.take(SKFreeCast, 0); ok {
			return
		}
	}
	cd := a.CD
	for i := range int(h.St.N) {
		if st := &h.St.A[i]; st.Kind == SKCDOverride && int8(st.Aux) == k {
			cd = kit.Sec(st.Mag)
		}
	}
	h.CD[k] = Ticks(cd)
}

// hasOp is whether an effect list holds op.
func hasOp(es []kit.Effect, op kit.Op) bool {
	for _, e := range es {
		if e.Op == op {
			return true
		}
	}
	return false
}

// ownMove is whether h is on a move of its own ability (a dash, charge,
// run-through or warp still under way).
func (h *Hero) ownMove() bool { return h.Forced.Left > 0 && h.Forced.Slot >= 0 }

// facingPoint is the point r px along h's facing.
func facingPoint(h *Hero, r float64) world.Pt { return pointAlong(h, h.Facing, r) }

// walkPoint is the point r px along the way h last walked or dashed: where
// a move with no target goes (map.md 12.21, 12.22: "his facing direction,
// the last move direction"), even if h has swung at something since.
func walkPoint(h *Hero, r float64) world.Pt { return pointAlong(h, h.Walked, r) }

// pointAlong is the point r px from h along 8-way direction d.
func pointAlong(h *Hero, d uint8, r float64) world.Pt {
	u := unit8[d%8]
	return h.Body.Pos().Add(world.PX(u[0]*r, u[1]*r))
}

// inNoCast is whether h's centre stands inside an enemy no-cast zone
// (法務's 競業禁止, M4): checked at the press only.
func (s *State) inNoCast(h *Hero) bool {
	for i := range s.Zones {
		z := &s.Zones[i]
		if zr := zoneRow(z); z.Team != h.Team && zr.NoCast && world.DistPx(z.At, h.Body.Pos()) <= zr.R {
			return true
		}
	}
	return false
}
