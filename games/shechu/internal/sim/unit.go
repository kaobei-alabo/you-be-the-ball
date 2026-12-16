package sim

import (
	"math"
	"sort"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The lookups from a UnitID to the unit, and what every system asks of a
// unit: is it in play, where is it, whose is it. Buildings have no Core:
// their box and team are map data (world.Buildings).

// BldgID is the id of building i (world.Buildings order).
func BldgID(i int) UnitID { return IDBuilding + UnitID(i) }

// bldgIndex is the building an id names, if it names one.
func bldgIndex(id UnitID) (int, bool) {
	if id >= IDBuilding && id < IDBuilding+UnitID(len(world.Get().Buildings)) {
		return int(id - IDBuilding), true
	}
	return 0, false
}

// heroOf is the 社畜 an id names, or nil.
func (s *State) heroOf(id UnitID) *Hero {
	if id >= IDHero && id < IDHero+UnitID(s.NHeroes) {
		return &s.Heroes[id-IDHero]
	}
	return nil
}

// minionAt is the index in s.Minions of the minion an id names, or -1.
// Minions are kept in id order (ids are handed out rising and the dead are
// removed in place), so this is a binary search.
func (s *State) minionAt(id UnitID) int {
	if id < IDMinion {
		return -1
	}
	i := sort.Search(len(s.Minions), func(i int) bool { return s.Minions[i].ID >= id })
	if i < len(s.Minions) && s.Minions[i].ID == id {
		return i
	}
	return -1
}

// decoyOf is the 董事長立牌 an id names while it stands, or nil.
func (s *State) decoyOf(id UnitID) *Decoy {
	if id == DecoyID(world.TeamBlue) || id == DecoyID(world.TeamRed) {
		if d := &s.Decoy[id-IDDecoy]; d.Body.Live() {
			return d
		}
	}
	return nil
}

// coreOf is the Core of the 社畜, decoy, creature (on the map, fading
// included) or minion an id names, or nil.
func (s *State) coreOf(id UnitID) *Core {
	if h := s.heroOf(id); h != nil {
		return &h.Core
	}
	if d := s.decoyOf(id); d != nil {
		return &d.Core
	}
	if c := s.creatureOf(id); c != nil {
		return &c.Core
	}
	if i := s.minionAt(id); i >= 0 {
		return &s.Minions[i].Core
	}
	return nil
}

// inPlay is whether the 社畜 is on the map and can act and be acted on:
// alive, not 去開會.
func (h *Hero) inPlay() bool { return h.Body.Live() && !h.Dead && !h.Away && !h.Meeting }

// live is whether the unit an id names can be targeted and hit now: a
// 社畜 in play, a decoy, creature or minion with health (a creature not
// fading, a minion not on its way out), a building still standing. Every
// hit, effect, heal and forced move checks it before it lands.
func (s *State) live(id UnitID) bool {
	if h := s.heroOf(id); h != nil {
		return h.inPlay() && h.HP > 0
	}
	if i, ok := bldgIndex(id); ok {
		return !s.Bldg[i].Fallen
	}
	if d := s.decoyOf(id); d != nil {
		return d.HP > 0
	}
	if c := s.creatureOf(id); c != nil {
		return c.HP > 0 && c.Fade == 0 // a reset's fade is out of play
	}
	if i := s.minionAt(id); i >= 0 {
		return s.Minions[i].inPlay() // one on its way out cannot be hit
	}
	return false
}

// teamOf is the team of the unit an id names (TeamNeutral if none).
func (s *State) teamOf(id UnitID) world.Team {
	if i, ok := bldgIndex(id); ok {
		return world.Get().Buildings[i].Team
	}
	if c := s.coreOf(id); c != nil {
		return c.Team
	}
	return world.TeamNeutral
}

// pointOf is where the unit an id names stands, as seen from a point
// coming from from: a unit's ground point, or for a building the point of
// its box nearest to from (reach and range are to the box edge).
func (s *State) pointOf(id UnitID, from world.Pt) (world.Pt, bool) {
	if i, ok := bldgIndex(id); ok {
		b := world.Get().Buildings[i].Box
		return world.Pt{X: max(b.X0, min(from.X, b.X1)), Y: max(b.Y0, min(from.Y, b.Y1))}, true
	}
	if c := s.coreOf(id); c != nil {
		return c.Body.Pos(), true
	}
	return world.Pt{}, false
}

// distTo is how far the unit an id names is from p, in px: centre to
// centre, or to the box edge (0 inside) of a building or of a creature that
// stands still and is solid (creatureDist).
func (s *State) distTo(id UnitID, p world.Pt) float64 {
	if i, ok := bldgIndex(id); ok {
		return boxDist(p, world.Get().Buildings[i].Box)
	}
	if c := s.creatureOf(id); c != nil {
		return creatureDist(c, p)
	}
	if c := s.coreOf(id); c != nil {
		return world.DistPx(p, c.Body.Pos())
	}
	return 1e18
}

// boxCentre is the middle of a box, where a building's shots leave from.
func boxCentre(b world.Box) world.Pt { return world.Pt{X: (b.X0 + b.X1) / 2, Y: (b.Y0 + b.Y1) / 2} }

// enemy is the other team.
func enemy(t world.Team) world.Team { return 1 - t }

// boxDist is how far p is from box b's edge in px, 0 inside: the box as
// the closed rectangle from (X0, Y0) to (X1, Y1), the edge where it is
// drawn. Unlike world.DistToBoxPx, which measures to the last 1/16 px
// inside the half-open box, it is exact under the half-turn: a point and
// a box turned together keep their distance, so twin minions and twin
// buildings see their twins at the same range (TestNobodyMoves).
func boxDist(p world.Pt, b world.Box) float64 {
	dx := max(b.X0-p.X, 0, p.X-b.X1)
	dy := max(b.Y0-p.Y, 0, p.Y-b.Y1)
	return math.Hypot(float64(dx)/world.Sub, float64(dy)/world.Sub)
}

// creatureDist is how far creature cr is from p, in px. The copier, the
// whiteboard and the clock are solid boxes, so reach to them is to their
// box edge as it is to a building's: measured to the centre, a melee 社畜
// pressed against a copier's corner (42 px from its centre) could never
// hit it. Every other creature is measured centre to centre.
func creatureDist(cr *Creature, p world.Pt) float64 {
	if world.FixedKind(cr.BK) {
		return boxDist(p, cr.Body.Foot().Box(cr.Body.Pos()))
	}
	return world.DistPx(p, cr.Body.Pos())
}
