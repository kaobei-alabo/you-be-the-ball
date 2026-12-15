package bot

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// When to press an ability. A seat looks at its abilities every React
// ticks (plus a seeded jitter), as a person glances at the bar; each look
// that finds an ability whose use (traits.go) fits the moment presses it
// with the strength's UseChance. The game aims it (design.md "Aim
// rules"): the seat only decides that now is the time.

// castMinions is how many enemy minions make a crowd worth an area or
// damage ability, when the strength farms.
const castMinions = 3

// castOrder is the order the slots are looked at in: the big one first,
// so a fight opens with it.
var castOrder = [3]int{2, 0, 1}

// cast is the ability slot to press this tick, or -1.
func (b *seat) cast(s *sight, me *heroSeen, sit *situation) int {
	if b.look > 0 {
		b.look--
		return -1
	}
	if me.status&(rules.StatusStun|rules.StatusSilence) != 0 || me.flags&rules.HeroCasting != 0 {
		return -1
	}
	for _, k := range castOrder {
		if !b.ready(me, k) || !b.wants(s, me, sit, k) {
			continue
		}
		b.look = b.str.React + b.rng.IntN(b.str.Jitter+1)
		if b.rng.Float64() >= b.str.UseChance {
			return -1
		}
		return k
	}
	return -1
}

// ready is whether slot k can be pressed: off cooldown, unlocked, its key
// let go last tick (every press must be an edge), and not a marker's
// return waiting (the seat never walks back into what it left).
func (b *seat) ready(me *heroSeen, k int) bool {
	held := [3]bool{b.prev.Ab1, b.prev.Ab2, b.prev.Ab3}
	if me.cd[k] != 0 || held[k] {
		return false
	}
	return !b.tr[k].recast || me.flags&rules.HeroRecast == 0
}

// wants is whether slot k's use fits the moment.
func (b *seat) wants(s *sight, me *heroSeen, sit *situation, k int) bool {
	t := &b.tr[k]
	switch t.use {
	case useFoe:
		return b.wantsFoe(s, me, sit, k)
	case useFoeArea:
		return b.wantsArea(s, me, sit, k)
	case useHeal:
		return b.wantsHeal(s, me, sit, k)
	case useShield:
		return sit.fight && sit.low >= 0 && sit.lowShare < shieldBelow
	case useCleanse:
		return sit.held >= 0 && sit.heldD <= t.r ||
			sit.fight && sit.low >= 0 && sit.lowShare < cleanseLow && sit.lowD <= t.r
	case useEscape:
		return sit.danger && sit.foeD <= escapeR
	case useBuff:
		return sit.foe >= 0 && (sit.foeD <= b.reach+buffSlack || (sit.chase || sit.fight) && sit.foeD <= buffR)
	case useAllyBuff, useSummon, useGlobal:
		return sit.fight && sit.foeD <= escapeR || t.use == useSummon && sit.danger
	case useFlagged:
		return sit.flagged >= 0 && sit.flaggedD <= t.r-rangeSlack && !sit.danger &&
			!b.underFoeTower(s, s.heroes[sit.flagged].at) && (!t.moves || b.safeLanding(s, me, s.heroes[sit.flagged].at))
	}
	return false
}

// wantsArea is whether an ability round the caster goes now: a foe well
// inside its radius (further inside for one with a wind-up, which a foe
// may walk out of), or just outside a lasting zone's (which a foe walks
// into, or is slowed in while a melee seat chases it); else a crowd of
// minions, when the strength farms.
func (b *seat) wantsArea(s *sight, me *heroSeen, sit *situation, k int) bool {
	t := &b.tr[k]
	r := t.r * areaShare
	switch {
	case t.windUp:
		r = t.r * windShare
	case t.zone:
		r = t.r + zoneSlack
		if sit.chase && b.melee {
			r = max(r, min(b.reach+zoneSlack, t.r+zoneChase))
		}
	}
	return sit.foe >= 0 && sit.foeD <= r || b.crowd(s, me, k, t.r*crowdShare)
}

// wantsHeal is whether a heal goes now: an ally in its reach (or the
// seat) is below the strength's HealAt, or below fightHealAt in a fight
// (it is about to be hurt more); or, for one aimed at an ally, one
// is missing the strength's HealMiss of what it heals (so no heal goes on
// a scratch, and none is saved until it is too late); or, for one round
// the caster, areaHurtN allies in it are missing areaHurt of that (or,
// alone, the seat is missing all of it).
func (b *seat) wantsHeal(s *sight, me *heroSeen, sit *situation, k int) bool {
	t := &b.tr[k]
	need := 1e9 // a heal with no amount (a full heal): only the share counts
	if t.heal > 0 {
		need = (t.heal + t.healLvl*float64(max(me.lvl-1, 0))) * b.str.HealMiss
	}
	hurt, others := 0, 0
	for j := range s.nHeroes {
		h := &s.heroes[j]
		if !h.in || h.team != b.team || world.DistPx(me.at, h.at) > t.r {
			continue
		}
		if h.share < b.str.HealAt || sit.fight && h.share < fightHealAt {
			return true
		}
		if j != int(b.id) {
			others++
		}
		switch miss := h.maxHP - h.hp; {
		case !t.self && miss >= need:
			return true
		case t.self && miss >= need*areaHurt:
			hurt++
		}
	}
	// alone, a heal round the caster is the seat's own: it goes as an aimed
	// one would, or it would wait all match for teammates who never come.
	return hurt >= areaHurtN || others == 0 && me.maxHP-me.hp >= need
}

// wantsFoe is whether an ability aimed at an enemy goes now: an enemy
// 社畜 in its range (one that carries the seat there only when it lands
// somewhere safe, the seat is not losing and the way is clear), else,
// when the strength farms, a crowd of minions.
func (b *seat) wantsFoe(s *sight, me *heroSeen, sit *situation, k int) bool {
	t := &b.tr[k]
	if sit.foe >= 0 && sit.foeD <= t.r-rangeSlack {
		if !t.moves {
			return true
		}
		return sit.foeSafe && !sit.danger && me.share > moveShare && (!t.line || lineClear(me.at, sit.foeAt)) &&
			b.safeLanding(s, me, b.landing(me, sit, t))
	}
	return !t.heroOnly && !t.moves && b.crowd(s, me, k, t.r-crowdSlack)
}

// landing is where an ability that carries the seat to its target leaves
// it: past the target for a run through it, by the target otherwise.
func (b *seat) landing(me *heroSeen, sit *situation, t *trait) world.Pt {
	if !t.runs || sit.foeD <= 0 {
		return sit.foeAt
	}
	n := max(t.runDist, sit.foeD+t.runPast) / sit.foeD
	v := sit.foeAt.Sub(me.at)
	return world.Pt{X: me.at.X + int32(float64(v.X)*n), Y: me.at.Y + int32(float64(v.Y)*n)}
}

// safeLanding is whether at is a place to be carried to: not in the range
// of an enemy building with nothing of the seat's to shoot first, and not
// among more enemy 社畜 than allies.
func (b *seat) safeLanding(s *sight, me *heroSeen, at world.Pt) bool {
	if by, _ := b.exposedAt(s, at, me.share); by >= 0 {
		return false
	}
	foes, allies := 0, 0
	for j := range s.nHeroes {
		h := &s.heroes[j]
		if !h.in || world.DistPx(h.at, at) > landR {
			continue
		}
		if h.team == b.team {
			allies++
		} else {
			foes++
		}
	}
	return foes < landFoes || foes <= allies
}

// crowd is whether slot k may be spent on minions: the strength farms,
// it is not the big ability, and castMinions enemy minions are within r.
func (b *seat) crowd(s *sight, me *heroSeen, k int, r float64) bool {
	return b.str.Farm && k != 2 && s.minionsNear(enemyOf(b.team), me.at, r) >= castMinions
}

// enemyOf is the other team.
func enemyOf(t world.Team) world.Team { return 1 - t }
