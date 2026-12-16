package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 董事長立牌 (design.md 秘書 3 and "Control rules"): a cardboard
// chairman the enemy aims at as if it were a 社畜. It is a unit of its own
// kind (UnitDecoy) so that every rule can tell it apart:
//   - every target search of the other team offers it with the 社畜
//     (attacks, enemy-aimed abilities, minions, 甩鍋's pans, 爆紅's
//     jumps); buildings rank it after minions and drop it when a minion
//     enters their range;
//   - only damage lands on it (decoyTakes): control, slows, displacement,
//     marks, flags, seize, strip, cooldown changes and payback do nothing,
//     and it gives no XP, assist or refund when it falls;
//   - it is never a teammate (heals, buffs, the "teammates within" test
//     of 抽查 and every ally search skip it) and never blocks;
//   - it is a fixed body placed through phys on free ground (Spawn at
//     standeeSpot), so CheckSolid covers it; it is set out along a clear
//     line from her, never on the far side of a block;
//   - there is one per team at most: a new one replaces the old.

// summon sets the decoy of ability a of h: Summon.Dist px from h toward
// the locked point, moved to the nearest free ground (searched from h's
// own point, which is free), with its health for h's level and its life.
func (s *State) summon(h *Hero, job CastJob, a *kit.Ability) {
	m := a.Summon
	from := h.Body.Pos()
	dir := job.At.Sub(from)
	if dir == (world.Pt{}) {
		dir = walkPoint(h, 1).Sub(from)
	}
	k := world.BodyKind(m.Kind)
	want := from.Add(scaleTo(dir, m.Dist))
	d := &s.Decoy[h.Team]
	if d.Body.Live() {
		s.Space.Despawn(&d.Body)
	}
	body := d.Body // keeps the warp count, so no screen slides an old decoy to the new one
	*d = Decoy{Owner: h.ID, Left: Ticks(m.Life)}
	d.Body = body
	d.ID, d.Kind, d.BK, d.Team = DecoyID(h.Team), UnitDecoy, k, h.Team
	d.MaxHP = m.HP + m.HPLvl*float64(h.Level-1)
	d.HP = d.MaxHP
	d.Facing = uint8(dirToward(from, from.Add(dir)))
	s.Space.Spawn(&d.Body, k, world.LayerWalk, s.standeeSpot(k, from, want), s.Tick)
}

// standeeSpot is where a decoy of kind k set from from toward want stands:
// want if the straight line from her to it is clear, else as far as a
// sweep from her toward it gets (it stops at the first solid). A plain
// PlaceNear at want would push a point inside a thin block out to the
// nearest free ground, which can be the block's far side: a standee 60 px
// away in the air but 300 px away on foot, drawing fire from beyond the
// wall. from is free (she stands there), so the sweep always lands free.
func (s *State) standeeSpot(k world.BodyKind, from, want world.Pt) world.Pt {
	f := world.FootOf(k)
	if s.Space.LineClear(world.LayerWalk, f, from, want) {
		return want
	}
	if p, _ := s.Space.SweepFrom(world.LayerWalk, f, from, want.Sub(from)); s.Space.Free(world.LayerWalk, f, p) {
		return p
	}
	return s.Space.PlaceNear(world.LayerWalk, f, want, from)
}

// decoyTicks is the decoys' part of step 3: damage over time on them
// ticks, and one whose life is over is taken off the map.
func (s *State) decoyTicks() {
	for t := range s.Decoy {
		d := &s.Decoy[t]
		if !d.Body.Live() {
			continue
		}
		s.tickUnit(&d.Core)
		if d.Left--; d.Left <= 0 {
			s.dropDecoy(d)
		}
	}
}

// dropDecoy takes a decoy off the map (its life ran out, or it fell).
func (s *State) dropDecoy(d *Decoy) {
	s.Space.Despawn(&d.Body)
	d.HP, d.Left = 0, 0
	d.St.clear()
}

// decoyDies is a decoy brought to 0 by a hit: EvDeath, and nothing else
// (no XP, no kill, no assist, no refund).
func (s *State) decoyDies(d *Decoy, by UnitID) {
	x, y := pxOf(d.Body.Pos())
	s.emit(Event{K: EvDeath, A: d.ID, B: by, X: x, Y: y, T: uint8(UnitDecoy)})
	s.dropDecoy(d)
}

// offerDecoy offers team t's decoy to a search from from within r, ranked
// as a 社畜 (after the six seats on a tie).
func (s *State) offerDecoy(p *pick, t world.Team, from world.Pt, r float64) {
	d := &s.Decoy[t]
	if !d.Body.Live() || d.HP <= 0 {
		return
	}
	if dist := world.DistPx(from, d.Body.Pos()); dist <= r {
		p.offer(cand{id: d.ID, d: dist, hp: share(d.HP, d.MaxHP), index: MaxSeats})
	}
}

// decoyTakes is whether effect op lands on a decoy: damage and damage
// over time only.
func decoyTakes(op kit.Op) bool { return op == kit.OpDamage || op == kit.OpDoT }
