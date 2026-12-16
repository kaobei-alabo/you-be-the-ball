package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// deaths is step 11 of 4.3: every unit the tick's hits brought to 0, in
// the order it happened. A 社畜 leaves the map until its respawn and its
// killers share the XP; a creature gives its camp XP to the killer's team
// (camp.go); a minion gives its XP to the enemy 社畜 near it and
// is removed; a building falls, opens the next ones and pays every enemy
// 社畜. The 總公司's fall itself is the end rules' (step 12).
func (s *State) deaths() {
	if len(s.dead) == 0 {
		return
	}
	for _, d := range s.dead {
		switch {
		case s.heroOf(d.id) != nil:
			s.heroDies(s.heroOf(d.id), d.by)
		case s.decoyOf(d.id) != nil:
			s.decoyDies(s.decoyOf(d.id), d.by)
		case s.creatureOf(d.id) != nil:
			s.creatureDies(s.creatureOf(d.id), d.by)
		case d.id >= IDMinion:
			s.minionDies(d.id, d.by)
		default:
			if i, ok := bldgIndex(d.id); ok {
				s.bldgFalls(i, d.by)
			}
		}
	}
	s.dead = s.dead[:0]
	s.dropDeadMinions()
}

// heroDies takes a 社畜 off the map until its respawn: 6 s + 2 s per
// level, x1.5 from 15:00 (map.md section 8). The kill XP goes to the
// killer and the assists. A death counts for the other team's kills (the
// top bar and the 20:00 tie-break, "more 社畜 kills") only when an enemy
// 社畜 is credited with it (killXP), so the team's kills are always the sum
// of its seats' kills on the result card.
func (s *State) heroDies(v *Hero, by UnitID) {
	t := RespawnBase + RespawnPerLvl*kit.Sec(v.Level)
	if s.late() {
		t *= RespawnLate
	}
	x, y := pxOf(v.Body.Pos())
	v.Dead, v.Respawn, v.HP, v.Regen = true, Ticks(t), 0, 0 // no regeneration while dead
	v.Act, v.ActT, v.AtkT = ActIdle, 0, 0
	v.Combo.Target, v.Combo.N = 0, 0
	s.refunds(&v.Core)
	s.leavePlay(v)
	s.Space.Despawn(&v.Body)
	v.Stats.Deaths++
	s.emit(Event{K: EvDeath, A: v.ID, B: by, X: x, Y: y, T: uint8(UnitHero)})
	if s.killXP(v, by) {
		s.Kills[enemy(v.Team)]++
	}
	v.Touched = [6]int32{}
}

// respawns is step 2 of 4.3 for the 社畜: a dead one counts down and comes
// back at full health on its spot by its team's respawn point (through
// phys: Spawn, so the warp count goes up and no screen slides). An away
// one comes back straight into its meeting.
func (s *State) respawns() {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if !h.Dead {
			continue
		}
		if h.Respawn--; h.Respawn > 0 {
			continue
		}
		h.Dead, h.Respawn = false, 0
		h.HP = h.MaxHP
		h.Hurt = 0
		s.Space.Spawn(&h.Body, world.KindHero, world.LayerWalk, s.homeOf(i), s.Tick)
		h.Meeting = h.Away
		h.Facing, h.Walked = homeFacing[h.Team], homeFacing[h.Team]
		x, y := pxOf(h.Body.Pos())
		s.emit(Event{K: EvRespawn, A: h.ID, X: x, Y: y})
	}
}

// minionDies gives a dead minion's XP to the enemy 社畜 near it; dropDead
// removes it afterwards.
func (s *State) minionDies(id, by UnitID) {
	i := s.minionAt(id)
	if i < 0 {
		return
	}
	m := &s.Minions[i]
	x, y := pxOf(m.Body.Pos())
	s.emit(Event{K: EvDeath, A: id, B: by, X: x, Y: y, T: uint8(UnitMinion)})
	s.minionXP(m)
	s.Space.Despawn(&m.Body)
}

// dropDeadMinions removes the minions with no health left, keeping the
// rest in id order.
func (s *State) dropDeadMinions() {
	keep := s.Minions[:0]
	for _, m := range s.Minions {
		if m.HP > 0 && m.Body.Live() {
			keep = append(keep, m)
		}
	}
	clear(s.Minions[len(keep):])
	s.Minions = keep
}

// bldgFalls is building i's fall: a ruin (still solid, by the world
// masks), EvBldgDown, the XP for every living enemy 社畜 (營業所 100,
// 分公司 150), and the buildings it opens unlock at once.
func (s *State) bldgFalls(i int, by UnitID) {
	b := &s.Bldg[i]
	wb := &world.Get().Buildings[i]
	b.Fallen, b.HP, b.Target, b.Locked = true, 0, 0, false
	s.emit(Event{K: EvBldgDown, A: BldgID(i), B: by, T: uint8(wb.Team)})
	s.unlocks()
	if xp := bldgXP[wb.Tier]; xp > 0 {
		for j := range s.NHeroes {
			if h := &s.Heroes[j]; h.Team != wb.Team && h.inPlay() && h.HP > 0 {
				s.giveXP(h, xp)
			}
		}
	}
}

// killXP shares the XP of a 社畜's death: 100 + 20 × its level, split
// between the killer (if a 社畜) and the assists, the enemy 社畜 that hurt
// it in the last 5 s or healed the killer in the last 5 s (design.md
// "Levels"). Only those in play and alive take a share; the counts go to
// every one of them all the same. When a building or a minion dealt the
// last blow, the kill is credited to the enemy 社畜 that hurt the victim
// last within those 5 s (as MOBAs do; with nobody, no 社畜 is credited and
// the death is nobody's kill). It reports whether a 社畜 was credited.
func (s *State) killXP(v *Hero, by UnitID) bool {
	killer := s.heroOf(by)
	if killer != nil && killer.Team == v.Team {
		killer = nil
	}
	var in [MaxSeats]bool
	for j := range s.NHeroes {
		o := &s.Heroes[j]
		if o.Team == v.Team || o.Away {
			continue // a player away has no part in it (design.md: out of every XP share)
		}
		in[j] = v.Touched[j] > s.Clock || killer != nil && killer.Helped[j] > s.Clock
	}
	if killer == nil {
		killer = s.lastHurt(v)
	}
	if killer != nil {
		killer.Stats.Kills++
		in[killer.Seat] = false
	}
	takers := 0
	for j := range s.NHeroes {
		if in[j] {
			s.Heroes[j].Stats.Assists++
		}
		if (in[j] || killer != nil && j == int(killer.Seat)) && s.Heroes[j].inPlay() && s.Heroes[j].HP > 0 {
			takers++
		}
	}
	if takers > 0 {
		xp := (KillXPBase + KillXPPerLvl*float64(v.Level)) / float64(takers)
		for j := range s.NHeroes {
			h := &s.Heroes[j]
			if (in[j] || killer != nil && j == int(killer.Seat)) && h.inPlay() && h.HP > 0 {
				s.giveXP(h, xp)
			}
		}
	}
	return killer != nil
}

// lastHurt is the enemy 社畜 that hurt v most recently within the assist
// window, or nil; a seat away is not credited. A tie goes to the lower seat, which keeps twin matches
// mirrors (twins hold the same place in their teams).
func (s *State) lastHurt(v *Hero) *Hero {
	best := -1
	for j := range s.NHeroes {
		if s.Heroes[j].Team != v.Team && !s.Heroes[j].Away && v.Touched[j] > s.Clock && (best < 0 || v.Touched[j] > v.Touched[best]) {
			best = j
		}
	}
	if best < 0 {
		return nil
	}
	return &s.Heroes[best]
}

// minionXP shares a dead minion's XP (派遣人員 12, 工讀生 18) between the
// enemy 社畜 in play within 220 px of it (map.md section 7), whoever
// killed it.
func (s *State) minionXP(m *Minion) {
	st := minionStats[m.BK]
	at := m.Body.Pos()
	n := 0
	for j := range s.NHeroes {
		if h := &s.Heroes[j]; h.Team != m.Team && h.inPlay() && h.HP > 0 && world.DistPx(at, h.Body.Pos()) <= MinionXPR {
			n++
		}
	}
	for j := range s.NHeroes {
		if h := &s.Heroes[j]; n > 0 && h.Team != m.Team && h.inPlay() && h.HP > 0 && world.DistPx(at, h.Body.Pos()) <= MinionXPR {
			s.giveXP(h, st.XP/float64(n))
		}
	}
}

// giveXP adds xp to a 社畜 and levels it up as far as the curve says (up
// to 8): each level adds its HP step to both its most and its current
// health, and its attack grows (kit.Attack.DmgAt).
func (s *State) giveXP(h *Hero, xp float64) {
	h.XP += xp
	lvl := int32(kit.LevelOf(int(math.Floor(h.XP + xpEps))))
	c := kit.Get(h.Char)
	for h.Level < min(lvl, MaxLevel) {
		h.Level++
		grow := c.HPLvl * shortMult(h.Short)
		h.MaxHP += grow
		h.HP += grow
		s.emit(Event{K: EvLevel, A: h.ID, N: int16(h.Level)})
	}
}

// leavePlay ends what a 社畜 had going when it dies or goes 去開會: its
// statuses, its wind-up, its forced move, its 限時動態 marker, the effects
// held back for it (爆肝), its own flag and every flag on it (design.md:
// the flag ends when its target dies or is 去開會; the marker when she
// dies or is 去開會). A zone that follows it ends on the next zone tick.
func (s *State) leavePlay(v *Hero) {
	if v.Cast.On { // the screens drop its wind-up's circle (EvCancel), as for a stun
		s.emit(Event{K: EvCancel, A: v.ID, N: int16(abilityKind(v.Char, v.Cast.Slot))})
	}
	v.St.clear()
	v.Cast, v.Forced = CastJob{}, Forced{}
	v.Recast.Marker, v.Recast.Left = world.Pt{}, 0
	keep := s.Later[:0]
	for _, l := range s.Later {
		if l.To != v.ID {
			keep = append(keep, l)
		}
	}
	clear(s.Later[len(keep):])
	s.Later = keep
	s.unflag(v)
	for i := range s.NHeroes {
		if o := &s.Heroes[i]; o.Flag.On == v.ID {
			s.unflag(o)
		}
	}
}

// refunds pays 轉正機會's refund (SKRefund) for a unit dying with one on
// it: the caster gets that share of the ability's cooldown back.
func (s *State) refunds(c *Core) {
	for i := range int(c.St.N) {
		st := &c.St.A[i]
		if st.Kind != SKRefund {
			continue
		}
		if h := s.heroOf(st.Src); h != nil {
			k := int8(st.Abil)
			back := int32(math.Round(st.Mag * float64(Ticks(kit.Get(h.Char).Ab[k].CD))))
			h.CD[k] = max(0, h.CD[k]-back)
		}
	}
}
