package sim

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// Auto-aim (design.md "Aim rules", architecture 4.5). One ranking for every
// search: nearer first; on equal distance the lower share of health; then
// the kind (社畜, minion, building); then the seat of a 社畜, the spawn
// pair of a minion or a building's place in its team. None of those keys
// depends on the team, so the twin of a search on one half picks the twin
// of its target, and the halves stay mirrors.

// cand is one candidate of a search.
type cand struct {
	id    UnitID
	d     float64 // px
	hp    float64 // HP share
	rank  uint8   // 0 社畜, 1 minion, 2 building
	index uint32
}

// better is whether a ranks ahead of b.
func (a cand) better(b cand) bool {
	switch {
	case a.d != b.d:
		return a.d < b.d
	case a.hp != b.hp:
		return a.hp < b.hp
	case a.rank != b.rank:
		return a.rank < b.rank
	}
	return a.index < b.index
}

// pick keeps the better of the best so far and c, never the unit skip.
type pick struct {
	best cand
	ok   bool
	skip UnitID
}

func (p *pick) offer(c cand) {
	if c.id == p.skip && c.id != 0 {
		return
	}
	if !p.ok || c.better(p.best) {
		p.best, p.ok = c, true
	}
}

// id is the winner, or 0 when nothing was offered.
func (p pick) id() UnitID {
	if !p.ok {
		return 0
	}
	return p.best.id
}

// share is hp over max, 0 when max is 0.
func share(hp, maxHP float64) float64 {
	if maxHP <= 0 {
		return 0
	}
	return hp / maxHP
}

// attackTarget is the target of a normal attack by team t from from with
// this reach: the nearest enemy 社畜 (the decoy counting as one), minion or
// building in reach, never a fallen building nor one that cannot be
// damaged yet (map.md section 4). Neutral creatures, ranked after all of
// them, come with M5. 0 if none.
func (s *State) attackTarget(t world.Team, from world.Pt, reach float64) UnitID {
	return s.nearestFoe(t, from, reach, 0)
}

// nearestFoe is attackTarget leaving out unit skip (對帳中勿擾's second
// target is the nearest other enemy round the first).
func (s *State) nearestFoe(t world.Team, from world.Pt, reach float64, skip UnitID) UnitID {
	p := pick{skip: skip}
	s.offerHeroes(&p, enemy(t), from, reach)
	s.offerMinions(&p, enemy(t), from, reach)
	w := world.Get()
	for i := range s.Bldg {
		b := &s.Bldg[i]
		if w.Buildings[i].Team != enemy(t) || b.Fallen || b.Locked {
			continue
		}
		if d := boxDist(from, w.Buildings[i].Box); d <= reach {
			p.offer(cand{id: BldgID(i), d: d, hp: share(b.HP, b.MaxHP), rank: 2, index: uint32(i % world.NBuildings)})
		}
	}
	return p.id()
}

// offerHeroes offers every 社畜 of team t in play within r of from, and
// team t's decoy as one of them (it counts as a 社畜 for every search of
// its enemies).
func (s *State) offerHeroes(p *pick, t world.Team, from world.Pt, r float64) {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if h.Team != t || !h.inPlay() {
			continue
		}
		if d := world.DistPx(from, h.Body.Pos()); d <= r {
			p.offer(cand{id: h.ID, d: d, hp: share(h.HP, h.MaxHP), index: uint32(i)})
		}
	}
	s.offerDecoy(p, t, from, r)
}

// offerMinions offers every live minion of team t within r of from.
func (s *State) offerMinions(p *pick, t world.Team, from world.Pt, r float64) {
	for i := range s.Minions {
		m := &s.Minions[i]
		if m.Team != t || m.HP <= 0 || !m.Body.Live() {
			continue
		}
		if d := world.DistPx(from, m.Body.Pos()); d <= r {
			p.offer(cand{id: m.ID, d: d, hp: share(m.HP, m.MaxHP), rank: 1, index: m.Spawn})
		}
	}
}
