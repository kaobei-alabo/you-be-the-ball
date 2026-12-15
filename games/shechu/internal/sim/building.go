package sim

import (
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 14 buildings (map.md section 4, architecture 4.10): health by team
// size, the unlock order, the target rule and their shots. Their boxes are
// solid for the whole match, ruins included, through the world masks; the
// state here is health and flags only.

// initBuildings gives every building its health for the format (x0.6 in
// 1v1, x0.8 in 2v2, x1.0 in 3v3) and its first lock state.
func (s *State) initBuildings() {
	w := world.Get()
	f := formatHP[s.NHeroes/2]
	for i := range s.Bldg {
		b := &s.Bldg[i]
		*b = Building{ID: uint8(i)}
		b.MaxHP = bldgHP[w.Buildings[i].Tier] * f
		b.HP = b.MaxHP
		b.Locked = s.lockedNow(i)
	}
}

// lockedNow is whether building i cannot be damaged yet: a 營業所 never is;
// a 分公司 until its lane's 營業所 has fallen; a 總公司 until any one of its
// team's 分公司 has fallen, or 15:00 (world.Prereq has the order).
func (s *State) lockedNow(i int) bool {
	w := world.Get()
	pre := prereqs()[i]
	if len(pre) == 0 || w.Buildings[i].Tier == world.TierHQ && s.late() {
		return false
	}
	for _, j := range pre {
		if s.Bldg[j].Fallen {
			return false
		}
	}
	return true
}

// unlocks opens every building whose lock has just come off (a fall that
// opened it, or 15:00), with an EvUnlock each.
func (s *State) unlocks() {
	w := world.Get()
	for i := range s.Bldg {
		if b := &s.Bldg[i]; b.Locked && !b.Fallen && !s.lockedNow(i) {
			b.Locked = false
			s.emit(Event{K: EvUnlock, A: BldgID(i), T: uint8(w.Buildings[i].Team)})
		}
	}
}

// buildings is step 7 of 4.3: the locks are updated (15:00 opens both
// 總公司), then each standing building counts its shot down, picks its
// target and fires when ready. A locked building still shoots; a dark one
// (全棟停電, M3) does not.
func (s *State) buildings() {
	s.unlocks()
	for i := range s.Bldg {
		b := &s.Bldg[i]
		if b.Fallen {
			continue
		}
		if b.ShotT > 0 {
			b.ShotT--
		}
		if b.Dark > 0 {
			b.Dark--
			b.Target = 0
			continue
		}
		b.Target = s.bldgTarget(i)
		if b.Target != 0 && b.ShotT <= 0 {
			s.bldgFire(i)
		}
	}
}

// bldgTarget is building i's target (map.md section 4): at once an enemy
// 社畜 in range that hurt an allied 社畜 inside range in the last 2 s;
// else its current target while that stays in range; else the nearest
// enemy minion in range, then the enemy decoy, then the nearest enemy
// 社畜 (map.md section 4: buildings rank the decoy after minions, and drop
// it when a minion enters range); creatures are never its business.
func (s *State) bldgTarget(i int) UnitID {
	wb := &world.Get().Buildings[i]
	b := &s.Bldg[i]
	foe := enemy(wb.Team)
	inRange := func(id UnitID) bool {
		return s.live(id) && s.teamOf(id) == foe && s.bldgDist(i, id) <= wb.Range
	}
	var p pick
	for seat := range s.NHeroes {
		h := &s.Heroes[seat]
		if b.Aggro[seat] > s.Clock && inRange(h.ID) {
			if b.Target == h.ID {
				return h.ID
			}
			p.offer(cand{id: h.ID, d: s.bldgDist(i, h.ID), hp: share(h.HP, h.MaxHP), index: uint32(seat)})
		}
	}
	if p.ok {
		return p.id()
	}
	minion := s.nearestInRange(i, foe, true)
	if b.Target != 0 && inRange(b.Target) && (s.decoyOf(b.Target) == nil || !minion.ok) {
		return b.Target // but a decoy is dropped as soon as a minion is in range
	}
	if minion.ok {
		return minion.id()
	}
	if d := &s.Decoy[foe]; d.Body.Live() && d.HP > 0 && boxDist(d.Body.Pos(), wb.Box) <= wb.Range {
		return d.ID
	}
	return s.nearestInRange(i, foe, false).id()
}

// nearestInRange is the nearest minion (minions true) or 社畜 of team t
// within building i's range, measured from its box edge.
func (s *State) nearestInRange(i int, t world.Team, minions bool) pick {
	wb := &world.Get().Buildings[i]
	var p pick
	if minions {
		for j := range s.Minions {
			m := &s.Minions[j]
			if m.Team != t || m.HP <= 0 || !m.Body.Live() {
				continue
			}
			if d := boxDist(m.Body.Pos(), wb.Box); d <= wb.Range {
				p.offer(cand{id: m.ID, d: d, hp: share(m.HP, m.MaxHP), rank: 1, index: m.Spawn})
			}
		}
		return p
	}
	for seat := range s.NHeroes {
		h := &s.Heroes[seat]
		if h.Team != t || !h.inPlay() {
			continue
		}
		if d := boxDist(h.Body.Pos(), wb.Box); d <= wb.Range {
			p.offer(cand{id: h.ID, d: d, hp: share(h.HP, h.MaxHP), index: uint32(seat)})
		}
	}
	return p
}

// bldgDist is how far unit id stands from building i's box edge, in px.
func (s *State) bldgDist(i int, id UnitID) float64 {
	c := s.coreOf(id)
	if c == nil {
		return 1e18
	}
	return boxDist(c.Body.Pos(), world.Get().Buildings[i].Box)
}

// bldgFire is one shot of building i at its target: a missile from the
// middle of its box that always arrives (EvShot with ShotBldg).
func (s *State) bldgFire(i int) {
	wb := &world.Get().Buildings[i]
	b := &s.Bldg[i]
	b.ShotT = Ticks(BldgInterval)
	s.launch(Missile{From: BldgID(i), Seat: -1, Team: wb.Team, To: b.Target, At: boxCentre(wb.Box),
		Speed: BldgShotSpeed, Dmg: bldgDmg[wb.Tier], Kind: ShotBldg, Hit: HitBldg})
}

// bldgShare is a team's building health left over its total (map.md
// section 8, 大樓熄燈): the team-size factor cancels.
func (s *State) bldgShare(t world.Team) float64 {
	w := world.Get()
	hp, total := 0.0, 0.0
	for i := range s.Bldg {
		if w.Buildings[i].Team == t {
			hp += s.Bldg[i].HP
			total += s.Bldg[i].MaxHP
		}
	}
	return share(hp, total)
}

// prereqs is world.Prereq for every building, worked out once: the order
// never changes, and asking the world allocates.
var prereqs = sync.OnceValue(func() (out [14][]int) {
	w := world.Get()
	for i := range out {
		out[i] = w.Prereq(i)
	}
	return out
})
