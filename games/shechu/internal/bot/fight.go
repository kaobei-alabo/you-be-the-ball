package bot

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// situation is what a seat makes of the fight round it this tick.
type situation struct {
	foe             int // the nearest enemy 社畜 in play, -1 none
	foeD, foeShare  float64
	foeAt           world.Pt
	anchor          float64 // where on its lane it means to be (progress)
	foeSafe         bool    // the foe is not under an enemy building that would shoot the seat
	foesNear        int
	foePow, allyPow float64
	fight, chase    bool // a foe near enough to fight; and to go after
	danger          bool // losing the fight
	winning         bool // its side is at least as strong and its foe is no healthier than it
	exposed         int  // the enemy building that would shoot the seat where it stands, -1 none
	low             int  // the ally (or itself) with the least health share, -1 none
	lowD, lowShare  float64
	held            int // an ally (or itself) held or slowed, -1 none
	heldD           float64
	flagged         int // the enemy 社畜 its 列管 flag is on, -1 none
	flaggedD        float64
	towerAt         bool // the seat is within an enemy building's range
	siege           int  // the enemy building it walks up to, -1 none
}

// heldBits are the statuses 老闆的咖啡 frees an ally of.
const heldBits = rules.StatusStun | rules.StatusRoot | rules.StatusSilence | rules.StatusTaunt |
	rules.StatusSeize | rules.StatusSlow | rules.StatusBurnout

// see sizes up the fight round the seat.
func (b *seat) see(s *sight, me *heroSeen) situation {
	sit := situation{foe: -1, low: -1, held: -1, flagged: -1, exposed: -1, siege: -1, foeD: 1e9}
	for j := range s.nHeroes {
		h := &s.heroes[j]
		if !h.in {
			continue
		}
		d := world.DistPx(me.at, h.at)
		pow := h.share * (1 + lvlWeight*float64(h.lvl))
		if h.team != b.team {
			if b.better(&sit, d, h.share) {
				sit.foe, sit.foeD, sit.foeShare, sit.foeAt = j, d, h.share, h.at
			}
			if d <= sightR {
				sit.foesNear++
				sit.foePow += pow
			}
			continue
		}
		if d <= sightR {
			sit.allyPow += pow
		}
		if d <= lowR && (sit.low < 0 || h.share < sit.lowShare) {
			sit.low, sit.lowD, sit.lowShare = j, d, h.share
		}
		if d <= heldR && h.status&heldBits != 0 && (sit.held < 0 || d < sit.heldD) {
			sit.held, sit.heldD = j, d
		}
	}
	if f := s.flagOn[b.id]; f >= 0 && int(f) < s.nHeroes && s.heroes[f].in && s.heroes[f].team != b.team {
		sit.flagged, sit.flaggedD = int(f), world.DistPx(me.at, s.heroes[f].at)
	}
	sit.anchor = b.anchor(s, me)
	b.judge(s, me, &sit)
	return sit
}

// better is whether an enemy 社畜 d px away with share of its health is
// a better foe than the one sit has: the nearest, except that among those
// in the seat's striking distance the weakest is gone after, so teammates
// close on the same wounded foe instead of each on whoever is nearest.
func (b *seat) better(sit *situation, d, share float64) bool {
	if sit.foe < 0 {
		return true
	}
	strike := b.reach + b.str.Engage
	switch in, cur := d <= strike, sit.foeD <= strike; {
	case in && cur:
		return share < sit.foeShare || share == sit.foeShare && d < sit.foeD
	case in != cur:
		return in
	}
	return d < sit.foeD
}

// judge decides from the counts whether the seat fights, chases, backs
// off or is exposed. A seat that is winning (its side at least as strong
// and its foe no healthier than it) does not back off for being low: if
// both sides of an even fight walked away at a third of their health,
// nobody would ever fall. It backs off when low only in a fight it is not
// winning, and early when the fight is plainly lost.
func (b *seat) judge(s *sight, me *heroSeen, sit *situation) {
	str := &b.str
	lost := sit.foePow > sit.allyPow*dangerMul
	sit.winning = sit.foe >= 0 && sit.foeD <= sightR && sit.foePow <= sit.allyPow && sit.foeShare <= me.share
	sit.danger = sit.foesNear > 0 && (me.share < str.RetreatAt && !sit.winning ||
		lost && me.share < str.RetreatAt+losingPad)
	sit.exposed, sit.towerAt = b.exposedAt(s, me.at, me.share)
	sit.siege = b.siegeOf(s, me, sit)
	if sit.foe < 0 {
		return
	}
	foe := &s.heroes[sit.foe]
	sit.foeSafe = !b.underFoeTower(s, foe.at)
	sit.fight = sit.foeD <= b.reach+str.Engage
	if !sit.fight || !sit.foeSafe || sit.danger || me.share < str.RetreatAt+chasePad && !sit.winning {
		return
	}
	leash := str.Leash
	if sit.foeShare < finishShare {
		leash *= finishLeash // a foe this low is worth following further
	}
	d, dist := lineDist(&world.Get().Lanes[b.lane], foe.at)
	away := progOf(b.team, b.lane, d) - sit.anchor
	sit.chase = away < leash && away > -2*leash && dist < laneBand
}

// underFoeTower is whether p is inside the range of an enemy building
// that can shoot, by the seat's margin.
func (b *seat) underFoeTower(s *sight, p world.Pt) bool {
	w := world.Get()
	for i := range w.Buildings {
		wb := &w.Buildings[i]
		if wb.Team != b.team && s.shoots(i) && world.DistToBoxPx(p, wb.Box) < wb.Range+b.str.TowerPad {
			return true
		}
	}
	return false
}

// exposedAt is the enemy building (-1 none) whose range at is inside
// (with the seat's margin) where the building has nothing else to shoot
// first, or the seat is too hurt to stay; and whether at is in any enemy
// building's range at all. A locked building shoots too (minions first).
func (b *seat) exposedAt(s *sight, at world.Pt, share float64) (by int, in bool) {
	w := world.Get()
	by = -1
	for i := range w.Buildings {
		wb := &w.Buildings[i]
		if wb.Team == b.team || !s.shoots(i) || world.DistToBoxPx(at, wb.Box) >= wb.Range+b.str.TowerPad {
			continue
		}
		in = true
		if share < b.str.HomeAt+coverPad || s.covered(b.team, i) < coverMin {
			by = i
		}
	}
	return by, in
}

// outOfRange is the progress to walk to when building i has the seat in
// its range with nothing to shoot first: on to the anchor when that lies
// past the building's stretch of the lane (it walks through), else back
// before the stretch.
func (b *seat) outOfRange(i int, anchor, prog float64) float64 {
	z := theGeo().zone[b.team][b.lane][i]
	if anchor >= z.exit+b.str.TowerPad {
		return anchor
	}
	return min(anchor, z.enter-b.str.TowerPad-outPad, prog-outStep) // its point may be nearer the building than the line
}

// anchor is where on its lane the seat means to be (progress): with its
// wave (a ranged 社畜 behind the front, a melee one at it); with none, by
// its outermost building when enemy minions come, else on the way to meet
// the next wave; nearer home when an own building there is attacked; and
// never in an enemy building's range unless its minions are there first.
func (b *seat) anchor(s *sight, me *heroSeen) float64 {
	l := b.lane
	wait := s.waitProg(b.team, l)
	ef, foes := s.foeFront(b.team, l)
	coming := foes && ef < wait+towerHold
	var a float64
	switch f, ok := s.front(b.team, l); {
	case ok:
		a = f - rangedBack
		if b.melee {
			a = f - meleeBack
		}
		if coming {
			a = max(a, wait) // its wave is behind: hold by the building, the wave will come
		}
	case coming:
		a = wait
	default:
		a = b.meetWave(s, me, wait)
	}
	if b.nearOK {
		a = b.near // come to help a person: by them, not with the wave
	}
	a = b.defend(s, a)
	a = b.safeLimit(s, a, b.progress(me), me.share)
	return max(anchorMin, min(a, laneLen(l)))
}

// meetWave is where the seat meets its next wave if it walks back to it
// now: the wave appears at slotProg in waveIn seconds and walks at
// minionPace; never behind the gate nor past where it would wait.
func (b *seat) meetWave(s *sight, me *heroSeen, wait float64) float64 {
	p, v := b.progress(me), max(b.speed, 1)
	m := (p/v - s.waveIn + slotProg/minionPace) / (1/v + 1/minionPace)
	return max(gateProg, min(m, wait))
}

// defend keeps the seat by an own building of its lane (or its 總公司)
// that is being hit with an enemy near it.
func (b *seat) defend(s *sight, a float64) float64 {
	w, g := world.Get(), theGeo()
	for i := range w.Buildings {
		wb := &w.Buildings[i]
		if wb.Team != b.team || s.bldg[i].Fallen || !s.bldg[i].HitRecent || wb.Lane >= 0 && int(wb.Lane) != b.lane {
			continue
		}
		if !s.foeNearBox(b.team, wb.Box, defendR) {
			continue
		}
		if wb.Lane < 0 {
			a = min(a, anchorMin)
		} else {
			a = min(a, g.own[i]+defendAhead)
		}
	}
	return a
}

// safeLimit is a, kept out of the range of every enemy building that
// would shoot the seat there (one with no minion of its own to shoot
// first): before the building's stretch of the lane, or past it when the
// seat already is.
func (b *seat) safeLimit(s *sight, a, prog, share float64) float64 {
	w, g := world.Get(), theGeo()
	pad := b.str.TowerPad
	for i := range w.Buildings {
		z := g.zone[b.team][b.lane][i]
		if w.Buildings[i].Team == b.team || !s.shoots(i) || a <= z.enter-pad || a >= z.exit+pad {
			continue
		}
		if share >= b.str.HomeAt+coverPad && s.covered(b.team, i) >= coverMin {
			continue
		}
		if prog > z.exit && prog-z.exit < z.enter-prog+2*pad {
			a = z.exit + pad
		} else {
			a = z.enter - pad
		}
	}
	return a
}

// foeNearBox is whether an enemy of team t (a 社畜 or a minion) is within
// r px of box.
func (s *sight) foeNearBox(t world.Team, box world.Box, r float64) bool {
	for i := range s.nHeroes {
		if h := &s.heroes[i]; h.in && h.team != t && world.DistToBoxPx(h.at, box) <= r {
			return true
		}
	}
	for i := range s.nMinions {
		if m := &s.minions[i]; m.team != t && m.team <= world.TeamRed && !m.out && world.DistToBoxPx(m.at, box) <= r {
			return true
		}
	}
	return false
}

// fightMove is the way to the foe: a melee 社畜 into its reach, a ranged
// one to just inside its reach, stepping back when the foe is too close.
func (b *seat) fightMove(me *heroSeen, sit *situation) int {
	foe := sit.foeAt
	switch {
	case b.melee && sit.foeD > b.reach-meleeIn, !b.melee && sit.foeD > b.reach-rangedIn:
		return steer(me.at, foe)
	case !b.melee && sit.foeD < b.reach*kiteShare:
		return steer(me.at, me.at.Add(me.at.Sub(foe)))
	}
	return -1
}

// attack is whether the seat holds Attack: always, unless the nearest
// thing in its reach (what the game's aim would hit) is an enemy 社畜
// standing under its own building with the seat in that building's range
// too, where hitting it turns the building on the seat.
func (b *seat) attack(s *sight, me *heroSeen, sit *situation) bool {
	if sit.foe < 0 || sit.foeD > b.reach || sit.foeSafe || !sit.towerAt {
		return true
	}
	for i := range s.nMinions {
		if m := &s.minions[i]; m.team != b.team && !m.out && world.DistPx(m.at, me.at) < sit.foeD {
			return true // a minion is nearer: that is what gets hit
		}
	}
	return false
}

// siegeOf is the enemy building of the seat's lane it walks up to, or -1:
// the strength sieges, the building can be hurt and stands within the
// seat's reach of where it means to be, siegeCover of its minions are in
// the building's range, it has siegeHP of its health, and the enemy 社畜
// in sight (a defender by its building) are no stronger than its side: a
// lone defender must not hold off a whole wave and its 社畜 for ever.
func (b *seat) siegeOf(s *sight, me *heroSeen, sit *situation) int {
	if !b.str.Siege || me.share < siegeHP || sit.danger || sit.foesNear > 0 && sit.foePow > sit.allyPow {
		return -1
	}
	w, g := world.Get(), theGeo()
	for i := range w.Buildings {
		wb := &w.Buildings[i]
		if wb.Team == b.team || s.bldg[i].Fallen || s.bldg[i].Locked || int(wb.Lane) != b.lane && wb.Lane >= 0 {
			continue
		}
		z := g.zone[b.team][b.lane][i]
		if sit.anchor < z.enter-b.str.TowerPad-b.reach || s.covered(b.team, i) < siegeCover {
			continue
		}
		return i
	}
	return -1
}

// siegeMove is the way to the wall of building i, at the point of its
// box nearest the seat.
func (b *seat) siegeMove(me *heroSeen, i int) int {
	box := world.Get().Buildings[i].Box
	foot := world.FootOf(world.KindHero)
	gap := foot.HW + int32(siegeGap*world.Sub)
	p := world.Pt{X: max(box.X0-gap, min(me.at.X, box.X1-1+gap)), Y: max(box.Y0-gap, min(me.at.Y, box.Y1-1+gap))}
	if world.DistPx(me.at, p) <= laneNear/2 {
		return -1
	}
	return steer(me.at, p)
}
