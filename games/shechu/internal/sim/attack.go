package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// heroAttacks is the normal-attack part of step 4 of 4.3: while Attack is
// held, each 社畜 in play whose attack is ready strikes the nearest valid
// enemy in reach (design.md "Keys": held, it keeps attacking). A melee
// swing lands at once; a ranged attack is a missile that homes in. With
// nothing in reach nothing happens and the attack stays ready. Seats are
// taken 0..5.
func (s *State) heroAttacks() {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if h.AtkT > 0 {
			h.AtkT--
		}
		if h.ActT > 0 {
			if h.ActT--; h.ActT == 0 && h.Act == ActAttack {
				h.Act = ActIdle
			}
		}
		if !h.inPlay() || h.Keys&KeyAttack == 0 || h.AtkT > 0 {
			continue
		}
		c := kit.Get(h.Char)
		if to := s.attackTarget(h.Team, h.Body.Pos(), c.Atk.Reach); to != 0 {
			s.swing(h, c, to)
		}
	}
}

// swing is one normal attack of h on to.
func (s *State) swing(h *Hero, c *kit.Char, to UnitID) {
	h.AtkT = max(1, Ticks(c.Atk.Interval))
	h.Act, h.ActT = ActAttack, Ticks(AttackAnim)
	if h.Keys.Dir() == DirNone {
		if p, ok := s.pointOf(to, h.Body.Pos()); ok && p != h.Body.Pos() {
			h.Facing = uint8(dirToward(h.Body.Pos(), p))
		}
	}
	dmg, ride := s.riders(h, c, to)
	if c.Melee {
		s.queueHit(Hit{From: h.ID, Seat: h.Seat, Team: h.Team, To: to, Dmg: dmg, Kind: HitMelee, Ride: ride})
		return
	}
	s.launch(Missile{From: h.ID, Seat: h.Seat, Team: h.Team, To: to, At: h.Body.Pos(),
		Speed: c.Atk.ShotSpeed, Dmg: dmg, Kind: ShotHero, Hit: HitShot, Ride: ride})
}

// riders counts the attack (all hits, and hits in a row on one target) and
// works out its damage with the attack's riders (kit.Passive): flat extras
// are added to the level's damage, then every bonus share multiplies it.
// The riders that land with the hit (a slow, a DoT) are returned as the
// kit's own slice, so nothing is allocated.
func (s *State) riders(h *Hero, c *kit.Char, to UnitID) (float64, []kit.Effect) {
	h.AtkN++
	if h.Combo.Target == to {
		h.Combo.N++
	} else {
		h.Combo.Target, h.Combo.N = to, 1
	}
	lvl := int(h.Level)
	add, mul := 0.0, 1.0
	var ride []kit.Effect
	for k := range c.Atk.Passive {
		p := &c.Atk.Passive[k]
		n := h.AtkN
		if p.Row {
			n = h.Combo.N
		}
		if p.Every > 0 && n%int32(p.Every) != 0 || !s.riderApplies(h, p, to) {
			continue
		}
		for _, e := range p.Effects {
			switch {
			case e.Op == kit.OpDamage && e.Scale == kit.ScaleCombo:
				mul *= 1 + min(e.Pct*float64(h.Combo.N-1), e.Max)
			case e.Op == kit.OpDamage && e.Pct != 0:
				mul *= 1 + e.Pct
			case e.Op == kit.OpDamage:
				add += e.Base + e.Lvl*float64(lvl-1)
			default:
				ride = p.Effects
			}
		}
	}
	return (c.Atk.DmgAt(lvl) + add) * mul, ride
}

// riderApplies is whether a rider's condition holds for target to.
func (s *State) riderApplies(h *Hero, p *kit.Passive, to UnitID) bool {
	switch p.If {
	case kit.CondMinion:
		return s.minionAt(to) >= 0
	case kit.CondControlled:
		c := s.coreOf(to)
		return c != nil && (c.St.has(SKRoot) || c.St.has(SKSilence) || c.St.has(SKSeize))
	case kit.CondInZone:
		return false // no zones before M3 (競業禁止 is M4)
	case kit.CondIsolated:
		return s.isolated(to, isolatedR(p))
	}
	return true
}

// isolatedR is the radius of a CondIsolated rider: its effect's R, else
// kit.IsolatedR.
func isolatedR(p *kit.Passive) float64 {
	for _, e := range p.Effects {
		if e.R > 0 {
			return e.R
		}
	}
	return kit.IsolatedR
}

// isolated is whether to is a 社畜 with none of its teammates in play
// within r px (稽核's 抽查).
func (s *State) isolated(to UnitID, r float64) bool {
	v := s.heroOf(to)
	if v == nil {
		return false
	}
	at := v.Body.Pos()
	for i := range s.NHeroes {
		o := &s.Heroes[i]
		if o.ID != to && o.Team == v.Team && o.inPlay() && world.DistPx(at, o.Body.Pos()) <= r {
			return false
		}
	}
	return true
}
