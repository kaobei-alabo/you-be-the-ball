package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Ability aim (design.md "Aim rules", map.md 12.4-12.5, architecture 4.5):
// the target an ability locks at its press. Enemy-aimed abilities take the
// nearest enemy 社畜 in range, only with none the nearest minion, and only
// with neither the nearest neutral creature (by the idle-camp rule); those
// whose text says "enemy 社畜" never fall back. The four that move their caster to the target (陌生開發, 送水來了,
// 跑腿, 轉正機會: Ability.Line) take the nearest with a clear straight line
// on the walk mask; 幫您轉接 (OpSwap) only units that can be moved. Ties go
// as every search (aim.go): distance, the share of health, then the seat
// or the spawn pair, never the team.

// abilityTarget is the unit ability a of h locks at its press, or 0 when
// none qualifies (the row's Miss then says what happens).
func (s *State) abilityTarget(h *Hero, a *kit.Ability) UnitID {
	switch a.Aim {
	case kit.AimSelf:
		return h.ID
	case kit.AimEnemy, kit.AimEnemyHero:
		return s.foeTarget(h, a)
	case kit.AimAllyBuff:
		return s.allyTarget(h, a.Range, func(o *Hero) bool { return o != h })
	case kit.AimAllyHeal:
		return s.allyTarget(h, a.Range, func(o *Hero) bool { return o.HP < o.MaxHP })
	case kit.AimAllyCleanse:
		// A held teammate first, then herself if she is held, then the
		// nearest teammate (design.md 秘書 1 puts herself last; a held
		// secretary is not passed over for a teammate who is not).
		if id := s.allyTarget(h, a.Range, func(o *Hero) bool { return o != h && needsCleanse(&o.St) }); id != 0 {
			return id
		}
		if needsCleanse(&h.St) {
			return h.ID
		}
		return s.allyTarget(h, a.Range, func(o *Hero) bool { return o != h })
	case kit.AimFlagged:
		if on := h.Flag.On; on != 0 && s.live(on) && s.distTo(on, h.Body.Pos()) <= a.Range {
			return on
		}
	}
	return 0
}

// needsCleanse is whether a 社畜 is under something 老闆的咖啡 frees it of.
func needsCleanse(ss *Statuses) bool {
	return ss.controlled() || ss.has(SKSlow) || ss.has(SKBurnout)
}

// foeTarget is the nearest enemy for an enemy-aimed ability: a 社畜 (or
// the decoy, which counts as one) first; a minion only if the row may
// fall back. Line and Movable filter both.
func (s *State) foeTarget(h *Hero, a *kit.Ability) UnitID {
	at := h.Body.Pos()
	ok := func(c *Core) bool {
		if a.Line && !s.Space.LineClearSkip(world.LayerWalk, world.FootOf(world.KindHero), at, c.Body.Pos(), s.ownBox(c)) {
			return false
		}
		return !swaps(a) || movable(c)
	}
	var p pick
	foe := enemy(h.Team)
	for i := range s.NHeroes {
		o := &s.Heroes[i]
		if o.Team != foe || !o.inPlay() || o.HP <= 0 {
			continue
		}
		if d := world.DistPx(at, o.Body.Pos()); d <= a.Range && ok(&o.Core) {
			p.offer(cand{id: o.ID, d: d, hp: share(o.HP, o.MaxHP), index: uint32(i)})
		}
	}
	if d := &s.Decoy[foe]; d.Body.Live() && d.HP > 0 && ok(&d.Core) {
		s.offerDecoy(&p, foe, at, a.Range) // it counts as an enemy 社畜, for "enemy 社畜" rows too
	}
	if p.ok || a.Aim == kit.AimEnemyHero {
		return p.id()
	}
	for i := range s.Minions {
		m := &s.Minions[i]
		if m.Team != foe || m.HP <= 0 || !m.Body.Live() {
			continue
		}
		if d := world.DistPx(at, m.Body.Pos()); d <= a.Range && ok(&m.Core) {
			p.offer(cand{id: m.ID, d: d, hp: share(m.HP, m.MaxHP), rank: 1, index: m.Spawn})
		}
	}
	if p.ok {
		return p.id()
	}
	// Last, a neutral creature (map.md 12.5), by the idle-camp rule: from a
	// lane, 觸及率 never opens a camp.
	return s.creatureFor(at, a, ok)
}

// creatureFor is the nearest creature for an enemy-aimed row that the
// row's own filter (a clear line, a unit that can be moved) accepts, by
// the idle-camp rule, or 0.
func (s *State) creatureFor(at world.Pt, a *kit.Ability, ok func(*Core) bool) UnitID {
	var p pick
	for i := range s.Creatures {
		cr := &s.Creatures[i]
		if !cr.Body.Live() || cr.HP <= 0 || cr.Fade > 0 || !s.Camps[cr.Camp].Awake && !campArea(cr.Camp, at) {
			continue
		}
		if d := creatureDist(cr, at); d <= a.Range && ok(&cr.Core) {
			p.offer(cand{id: cr.ID, d: d, hp: share(cr.HP, cr.MaxHP), rank: 3, index: cr.Spawn})
		}
	}
	return p.id()
}

// allyTarget is the nearest allied 社畜 in play within r of h (h itself
// included, at 0 px) that want accepts, or 0.
func (s *State) allyTarget(h *Hero, r float64, want func(*Hero) bool) UnitID {
	var p pick
	at := h.Body.Pos()
	for i := range s.NHeroes {
		o := &s.Heroes[i]
		if o.Team != h.Team || !o.inPlay() || o.HP <= 0 || !want(o) {
			continue
		}
		if d := world.DistPx(at, o.Body.Pos()); d <= r {
			p.offer(cand{id: o.ID, d: d, hp: share(o.HP, o.MaxHP), index: uint32(i)})
		}
	}
	return p.id()
}

// swaps is whether the row swaps places with its target (幫您轉接), so it
// may only pick units that can be moved.
func swaps(a *kit.Ability) bool {
	for _, e := range a.Hits {
		if e.Op == kit.OpSwap {
			return true
		}
	}
	return false
}

// movable is whether knockbacks, pulls and swaps move the unit: never the
// copier, the whiteboard, the clock (world.FixedKind: they stand still and
// are solid) or the decoy (map.md 12.18, 12.25).
func movable(c *Core) bool { return !world.FixedKind(c.BK) && c.BK != world.KindDecoy }

// ownBox is the phys dynamic box a unit is itself (a standing copier,
// whiteboard or clock), or -1. A line to such a creature's centre always
// ends inside its own box, so the clear-line check leaves that one box out
// (map.md 12.5: the line is clear on the walk grid); the move itself is
// still swept against it by phys and stops at its face.
func (s *State) ownBox(c *Core) int {
	if !world.FixedKind(c.BK) {
		return -1
	}
	if cr := s.creatureOf(c.ID); cr != nil {
		return solidSlot[cr.Camp]
	}
	return -1
}
