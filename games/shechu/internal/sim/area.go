package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Areas (architecture 4.7): which units a row's hits may touch, before
// each effect's Who picks among them. Areas ignore walls, like shots and
// aim (map.md section 2). A circle is centre to centre, or to a building's
// box edge; a building in an area takes the damage of its hits and
// nothing else. The units are listed in id order (社畜, buildings,
// minions), so every effect meets them in the same order.

// areaUnits is the units ability a of ctx touches with target locked, in
// a scratch slice reused by the next call.
func (s *State) areaUnits(ctx *castCtx, a *kit.Ability, target UnitID) []UnitID {
	out := s.area[:0]
	switch a.Area.Kind {
	case kit.AreaOne, kit.AreaFirstTouched, kit.AreaPath:
		if target != 0 {
			out = append(out, target)
		}
	case kit.AreaCircleAtSelf, kit.AreaCircleAtTarget:
		out = s.inCircle(out, ctx.centre, a.Area.R)
	case kit.AreaAllAllies:
		for i := range s.NHeroes {
			if h := &s.Heroes[i]; h.Team == ctx.h.Team && h.inPlay() {
				out = append(out, h.ID)
			}
		}
	case kit.AreaLine:
		out = s.inLine(out, ctx, a.Area)
	case kit.AreaChain:
		out = s.chain(out, target, a.Area)
	}
	s.area = out
	return out
}

// inCircle appends every unit in play within r px of c.
func (s *State) inCircle(out []UnitID, c world.Pt, r float64) []UnitID {
	for i := range s.NHeroes {
		if h := &s.Heroes[i]; h.inPlay() && h.HP > 0 && world.DistPx(c, h.Body.Pos()) <= r {
			out = append(out, h.ID)
		}
	}
	w := world.Get()
	for i := range s.Bldg {
		if !s.Bldg[i].Fallen && boxDist(c, w.Buildings[i].Box) <= r {
			out = append(out, BldgID(i))
		}
	}
	for i := range s.Minions {
		if m := &s.Minions[i]; m.HP > 0 && m.Body.Live() && world.DistPx(c, m.Body.Pos()) <= r {
			out = append(out, m.ID)
		}
	}
	return out
}

// inLine appends every unit on the strip ar.L long and ar.W wide from
// the caster toward the locked point (工程師's 緊急上線, M4).
func (s *State) inLine(out []UnitID, ctx *castCtx, ar kit.Area) []UnitID {
	from := ctx.h.Body.Pos()
	dir := ctx.centre.Sub(from)
	n := math.Hypot(float64(dir.X), float64(dir.Y))
	if n == 0 {
		return out
	}
	ux, uy := float64(dir.X)/n, float64(dir.Y)/n
	on := func(p world.Pt) bool {
		dx, dy := float64(p.X-from.X)/world.Sub, float64(p.Y-from.Y)/world.Sub
		along := dx*ux + dy*uy
		return along >= 0 && along <= ar.L && math.Abs(dx*uy-dy*ux) <= ar.W/2
	}
	for _, id := range s.inCircle(nil, from, ar.L+ar.W) {
		if p, ok := s.pointOf(id, from); ok && on(p) {
			out = append(out, id)
		}
	}
	return out
}

// chain appends the target and then up to ar.Jumps more units, each the
// nearest enemy unit within ar.R of the last that has not been hit
// (行銷's 爆紅, M4); buildings are skipped.
func (s *State) chain(out []UnitID, target UnitID, ar kit.Area) []UnitID {
	if target == 0 {
		return out
	}
	out = append(out, target)
	team := s.teamOf(target)
	for range ar.Jumps {
		last, _ := s.pointOf(out[len(out)-1], world.Pt{})
		var p pick
		for i := range s.NHeroes {
			if h := &s.Heroes[i]; h.Team == team && h.inPlay() && !hasID(out, h.ID) {
				if d := world.DistPx(last, h.Body.Pos()); d <= ar.R {
					p.offer(cand{id: h.ID, d: d, hp: share(h.HP, h.MaxHP), index: uint32(i)})
				}
			}
		}
		for i := range s.Minions {
			if m := &s.Minions[i]; m.Team == team && m.HP > 0 && !hasID(out, m.ID) {
				if d := world.DistPx(last, m.Body.Pos()); d <= ar.R {
					p.offer(cand{id: m.ID, d: d, hp: share(m.HP, m.MaxHP), rank: 1, index: m.Spawn})
				}
			}
		}
		if !p.ok {
			break
		}
		out = append(out, p.id())
	}
	return out
}

// hasID is whether ids holds id.
func hasID(ids []UnitID, id UnitID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// who is whether unit id is one an effect naming w applies to, for ctx's
// caster and the row's target.
func (s *State) who(ctx *castCtx, w kit.Who, id, target UnitID) bool {
	team := s.teamOf(id)
	_, bldg := bldgIndex(id)
	hero := s.heroOf(id) != nil
	foe := team == enemy(ctx.h.Team)
	mine := team == ctx.h.Team
	switch w {
	case kit.WhoTarget:
		return id == target
	case kit.WhoSelf:
		return id == ctx.h.ID
	case kit.WhoEnemies:
		return foe
	case kit.WhoEnemyHeroes:
		return foe && hero
	case kit.WhoEnemyUnits:
		return foe && !hero && !bldg
	case kit.WhoOthers:
		return foe && id != target
	case kit.WhoAllies:
		return mine && !bldg
	case kit.WhoAllyHeroes:
		return mine && hero
	case kit.WhoAllyMinions:
		return mine && !hero && !bldg
	case kit.WhoAll:
		return !bldg
	}
	return false
}
