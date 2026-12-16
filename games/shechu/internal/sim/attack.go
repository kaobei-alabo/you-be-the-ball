package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// heroAttacks is the normal-attack part of step 4 of 4.3: while Attack is
// held, each 社畜 in play whose attack is ready strikes the nearest valid
// enemy in reach (design.md "Keys": held, it keeps attacking). A melee
// swing lands at once; a ranged attack is a missile that homes in. With
// nothing in reach nothing happens and the attack stays ready. A stunned
// or seized 社畜 does not attack; a taunted one attacks its taunter when
// in reach, held key or not, and nothing else. Seats are taken 0..5.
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
		if !h.inPlay() || h.AtkT > 0 || h.St.stunned() || h.St.seized() {
			continue
		}
		c := kit.Get(h.Char)
		if t := h.St.taunter(); t != 0 {
			if s.live(t) && s.distTo(t, h.Body.Pos()) <= s.reach(h) {
				s.swing(h, c, t)
			}
			continue
		}
		if h.Keys&KeyAttack == 0 {
			continue
		}
		if to := s.attackTarget(h.Team, h.Body.Pos(), s.reach(h)); to != 0 {
			s.swing(h, c, to)
		}
	}
}

// reach is h's attack reach now: the kit's plus any reach buff (通宵加班).
func (s *State) reach(h *Hero) float64 {
	return kit.Get(h.Char).Atk.Reach + h.St.strongest(SKReach)
}

// interval is h's attack interval now in ticks: the kit's × every
// attack-interval factor (they multiply: 應酬's 0.8), never under
// AtkIntervalFloor (architecture 4.6).
func (h *Hero) interval(c *kit.Char) int32 {
	f := float64(c.Atk.Interval) * h.St.product(SKAtkInterval)
	return max(1, Ticks(kit.Sec(max(f, float64(AtkIntervalFloor)))))
}

// swing is one normal attack of h on to: its damage with the riders, the
// next-attack bonus (準時下班's +60%, used up) and h's damage-dealt
// modifiers.
func (s *State) swing(h *Hero, c *kit.Char, to UnitID) {
	h.AtkT = h.interval(c)
	h.Act, h.ActT = ActAttack, Ticks(AttackAnim)
	if h.Keys.Dir() == DirNone {
		if p, ok := s.pointOf(to, h.Body.Pos()); ok && p != h.Body.Pos() {
			h.Facing = uint8(dirToward(h.Body.Pos(), p))
		}
	}
	dmg, ride := s.riders(h, c, to)
	if st, ok := h.St.take(SKNextAttack, 0); ok {
		dmg *= 1 + st.Mag
	}
	dmg *= h.St.factor(SKDmgDealt, SKDmgDealt)
	s.strike(h, c, to, dmg, ride)
	if r := h.St.strongest(SKExtraTarget); r > 0 {
		// 對帳中勿擾: the same blow also goes to the nearest other enemy
		// within r of the target (a valid one, as any attack's).
		if at, ok := s.pointOf(to, h.Body.Pos()); ok {
			if more := s.nearestFoe(h.Team, at, r, to); more != 0 {
				s.strike(h, c, more, dmg, ride)
			}
		}
	}
}

// strike sends one attack's blow to to: a melee hit at once, or a shot
// that homes in.
func (s *State) strike(h *Hero, c *kit.Char, to UnitID, dmg float64, ride []kit.Effect) {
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
		if p.Every > 0 && n%int32(p.Every) != 0 || !s.riderApplies(h, p.If, p, to) && (p.Or == kit.CondAlways || !s.riderApplies(h, p.Or, p, to)) {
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

// riderApplies is whether condition cond of rider p holds for target to
// (a rider holds when its If or its Or does).
func (s *State) riderApplies(h *Hero, cond kit.Cond, p *kit.Passive, to UnitID) bool {
	switch cond {
	case kit.CondMinion:
		return s.minionAt(to) >= 0
	case kit.CondControlled:
		c := s.coreOf(to)
		return c != nil && (c.St.has(SKRoot) || c.St.has(SKSilence) || c.St.has(SKSeize))
	case kit.CondInZone:
		at, ok := s.pointOf(to, h.Body.Pos())
		return ok && s.inZone(at, h.Team, p.InZone, p.ZoneAb)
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
