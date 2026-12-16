package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Zones (design.md "zone (stays or follows)", architecture 4.7): an area
// an ability leaves on the ground (小心地滑's puddle at 總務's feet) or
// carries with its owner (本通電話將會錄音's circle round 客服). Each tick
// of step 3 a zone runs its Tick effects on the units whose centre is
// inside it; their statuses last until the zone's next tick, so they hold
// while a unit stays and end as it leaves. When it runs out its End
// effects go to the units inside then. A following zone ends with its
// owner (death or 去開會) and its End effects never come; a zone left on
// the ground stays its time.

// zoneRow is the kit row a zone was laid by.
func zoneRow(z *Zone) *kit.Zone { return kit.Get(z.Char).Ab[z.Slot].Zone }

// addZone lays the zone of ability a of h at its release: at h (a zone
// that follows, or a self-aimed one) or at the locked point. A Unique row
// keeps one zone per caster: the new one replaces the old.
func (s *State) addZone(h *Hero, job CastJob, a *kit.Ability) {
	zr := a.Zone
	at := job.At
	if zr.Follow || a.Aim == kit.AimSelf {
		at = h.Body.Pos()
	}
	if a.Unique {
		s.dropZones(func(z *Zone) bool { return z.Owner == h.ID && z.Slot == job.Slot })
	}
	s.Zones = append(s.Zones, Zone{Owner: h.ID, Seat: h.Seat, Team: h.Team, Char: h.Char, Slot: job.Slot,
		At: at, Left: Ticks(zr.Dur), Next: 0})
}

// dropZones removes the zones gone says, keeping the others in order.
func (s *State) dropZones(gone func(*Zone) bool) {
	keep := s.Zones[:0]
	for i := range s.Zones {
		if !gone(&s.Zones[i]) {
			keep = append(keep, s.Zones[i])
		}
	}
	clear(s.Zones[len(keep):])
	s.Zones = keep
}

// zoneTicks is the zones' part of step 3: each follows its owner, ticks
// when due, counts down, and at its end runs its End effects.
func (s *State) zoneTicks() {
	if len(s.Zones) == 0 {
		return
	}
	for i := range s.Zones {
		z := &s.Zones[i]
		zr := zoneRow(z)
		h := s.heroOf(z.Owner)
		if zr.Follow {
			if !h.inPlay() {
				z.Left = 0
				continue
			}
			z.At = h.Body.Pos()
		}
		every := max(1, Ticks(zr.Every))
		if z.Next--; z.Next <= 0 {
			z.Next = every
			s.zoneEffects(z, zr, zr.Tick, every)
			z.N++
		}
		if z.Left--; z.Left == 0 {
			s.zoneEffects(z, zr, zr.End, 0)
		}
	}
	s.dropZones(func(z *Zone) bool { return z.Left <= 0 })
}

// zoneEffects runs effects of zone z (row zr) on every unit inside it;
// hold is how long the statuses they put on last (0: their own Dur). A
// zone with a Ramp gives its n-th tick the Ramp's n-th size as the base
// of its effects (改稿第 27 版: 15, 25, 35, 45, each +3 a level), on the
// zone's own clock whoever comes and goes. An OwnerOn zone (對帳中勿擾)
// does nothing while its owner stands outside it. Its damage is a tick
// (damage over time to 甩鍋).
func (s *State) zoneEffects(z *Zone, zr *kit.Zone, es []kit.Effect, hold int32) {
	if len(es) == 0 {
		return
	}
	h := s.heroOf(z.Owner)
	if zr.OwnerOn && (!h.inPlay() || world.DistPx(z.At, h.Body.Pos()) > zr.R) {
		return
	}
	ctx := castCtx{h: h, slot: z.Slot, lvl: int(h.Level), centre: z.At, hold: hold, tick: true}
	units := s.inCircle(s.area[:0], z.At, zr.R)
	s.area = units
	for _, e := range es {
		if len(zr.Ramp) > 0 {
			e.Base = zr.Ramp[min(int(z.N), len(zr.Ramp)-1)]
		}
		for _, id := range units {
			if s.who(&ctx, e.Who, id, 0) {
				s.apply(&ctx, e, id)
			}
		}
	}
}

// inZone is whether p is inside a zone of team t laid by 社畜 c's ability
// slot (法務's 存證信函 bonus inside 競業禁止, M4).
func (s *State) inZone(p world.Pt, t world.Team, c kit.CharID, slot int8) bool {
	for i := range s.Zones {
		z := &s.Zones[i]
		if z.Team == t && z.Char == c && z.Slot == slot && world.DistPx(z.At, p) <= zoneRow(z).R {
			return true
		}
	}
	return false
}
