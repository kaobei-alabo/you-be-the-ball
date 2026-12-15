package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// HitKind is what a hit came from, for the view's number and sound
// (Event.T of an EvHit).
type HitKind uint8

const (
	HitMelee    HitKind = iota // a 社畜's swing
	HitShot                    // a 社畜's shot arriving
	HitDoT                     // damage over time
	HitBldg                    // a building's shot
	HitMinion                  // a minion's swing or shot
	HitAbility                 // a 社畜's ability
	HitPan                     // a frying pan 甩鍋 threw back (never thrown back again)
	HitCreature                // a camp creature's blow or shot, or a clock's ring (M5)
)

// Hit is one blow waiting for resolveHits: who dealt it (Seat is the
// dealer's seat, -1 unless a 社畜), to whom, how much before the target's
// factors, and the riders that land with it.
type Hit struct {
	From UnitID
	Seat int8
	Team world.Team
	To   UnitID
	Dmg  float64
	Kind HitKind
	Ride []kit.Effect // a slow or a DoT; never applied to a building
}

// queueHit adds a hit to this tick's queue.
func (s *State) queueHit(h Hit) { s.Hits = append(s.Hits, h) }

// seatOf is the seat of the 社畜 an id names, or -1.
func (s *State) seatOf(id UnitID) int8 {
	if h := s.heroOf(id); h != nil {
		return h.Seat
	}
	return -1
}

// resolveHits is step 10 of 4.3: every hit of the tick, in the order they
// were queued, against the units as they stood after the moves. Hits are
// simultaneous: nobody dies until step 11, so two 社畜 who strike each
// other on the same tick both fall and mirror twins trade identically. The
// unit whose hit took a target to 0 is its killer; later hits on it that
// tick are wasted.
func (s *State) resolveHits() {
	s.updateProtection()
	for i := range s.Hits {
		h := &s.Hits[i]
		raw := h.Dmg // 甩鍋 throws the hit as dealt, before the dealer's bonus
		if h.Seat >= 0 && s.Heroes[h.Seat].Short > 0 {
			h.Dmg *= shortMult(s.Heroes[h.Seat].Short) // a team playing short hits harder
		}
		if bi, ok := bldgIndex(h.To); ok {
			s.hitBuilding(bi, h)
		} else {
			s.hitUnit(h, raw)
		}
	}
	clear(s.Hits)
	s.Hits = s.Hits[:0]
	s.stealBack()
}

// hitUnit is the damage pipeline for a 社畜 or minion (architecture 4.8;
// the dealer's damage-dealt modifiers are already in h.Dmg): the 帳目不符
// record and 甩鍋's pan, both from the hit before reductions → the
// target's damage-taken modifiers (multiplied) → shields → health; then
// lifesteal, the assist and aggro records, the stats, the riders.
// raw is h.Dmg before the dealer's short-handed bonus, for the pan.
func (s *State) hitUnit(h *Hit, raw float64) {
	c := s.coreOf(h.To)
	if c == nil || c.HP <= 0 || !s.live(h.To) {
		return // died or left before the hit landed: it fizzles
	}
	v := s.heroOf(h.To)
	if v != nil && h.Seat >= 0 && s.Heroes[h.Seat].Team != v.Team {
		d := &s.Heroes[h.Seat]
		d.DealtQ[s.Clock/Ticks(DealtBucket)%int32(len(d.DealtQ))] += float32(h.Dmg)
	}
	if h.Kind != HitDoT && h.Kind != HitPan {
		s.throwPan(c, raw)
	}
	dmg := h.Dmg * c.St.factor(SKDmgTaken, SKMark)
	cr := s.creatureOf(h.To)
	if cr != nil {
		dmg *= s.boardCut(cr)
	}
	before := c.HP
	c.HP = max(0, c.HP-c.St.absorb(dmg))
	if c.HP <= 0 && before > 0 {
		s.dead = append(s.dead, death{id: h.To, by: h.From})
	}
	if cr != nil {
		s.campHurt(cr, h.Seat)
	}
	if o := s.creatureOf(h.From); o != nil && v != nil && dmg > 0 {
		s.Camps[o.Camp].LastDealt = s.Clock // the camp hits back: no reset for farming it
	}
	if h.Seat >= 0 {
		s.Heroes[h.Seat].Stats.Damage += before - c.HP
		s.lifesteal(&s.Heroes[h.Seat], h, dmg)
	}
	if v != nil {
		s.hurtHero(v, h)
	}
	if c.HP > 0 {
		s.ride(c, h)
	}
	x, y := pxOf(c.Body.Pos())
	s.emit(Event{K: EvHit, A: h.From, B: h.To, X: x, Y: y, N: int16(math.Round(dmg)), T: uint8(h.Kind)})
}

// throwPan is 甩鍋 (design.md 主管): while it lasts, half of each direct
// hit on its holder (before his reductions) flies as a frying pan at the
// nearest enemy within its radius — a 社畜 first, then a minion — and lands
// next tick as his hit. Damage over time, zone ticks and pans are not
// thrown (the caller leaves them out; zones deal no damage in M3).
func (s *State) throwPan(c *Core, dmg float64) {
	i := c.St.find(SKReflect)
	o := s.heroOf(c.ID)
	if i < 0 || o == nil {
		return
	}
	st := c.St.A[i]
	var p pick
	s.offerHeroes(&p, enemy(o.Team), o.Body.Pos(), st.Aux)
	if !p.ok {
		s.offerMinions(&p, enemy(o.Team), o.Body.Pos(), st.Aux)
	}
	if !p.ok {
		return
	}
	s.pans = append(s.pans, Hit{From: o.ID, Seat: o.Seat, Team: o.Team, To: p.id(), Dmg: dmg * st.Mag, Kind: HitPan})
	x, y := pxOf(o.Body.Pos())
	s.emit(Event{K: EvShot, A: o.ID, B: p.id(), X: x, Y: y, N: 1, T: uint8(ShotPan)})
}

// lifesteal counts what the dealer of a normal attack heals by its
// lifesteal share of the damage it did (應酬: 35%). The heal itself waits
// for the end of resolveHits (stealBack): two twins striking each other
// in one tick must each take the blow and then heal, in the same order,
// or their health would differ in the last bit and the halves would no
// longer be mirrors.
func (s *State) lifesteal(d *Hero, h *Hit, dmg float64) {
	if h.Kind != HitMelee && h.Kind != HitShot || !d.inPlay() || d.HP <= 0 {
		return
	}
	if pct := d.St.strongest(SKLifesteal); pct > 0 {
		s.steal[d.Seat] += pct * dmg
	}
}

// stealBack heals every 社畜 what its lifesteal took this tick, seats in
// order, once every hit has landed.
func (s *State) stealBack() {
	for i := range s.NHeroes {
		if v := s.steal[i]; v > 0 {
			s.steal[i] = 0
			if d := &s.Heroes[i]; d.inPlay() && d.HP > 0 {
				s.heal(d, &d.Core, v)
			}
		}
	}
}

// hurtHero records a hit on a 社畜: 趕打卡 is off for RushQuiet; a 社畜
// dealer gets an assist window; and every building of the victim's team
// with the victim in range turns on that dealer (map.md section 4).
func (s *State) hurtHero(v *Hero, h *Hit) {
	v.Hurt = s.Clock + Ticks(RushQuiet)
	if h.Seat < 0 {
		return
	}
	v.Touched[h.Seat] = s.Clock + Ticks(AssistTime)
	w := world.Get()
	at := v.Body.Pos()
	for i := range s.Bldg {
		wb := &w.Buildings[i]
		if wb.Team == v.Team && !s.Bldg[i].Fallen && boxDist(at, wb.Box) <= wb.Range {
			s.Bldg[i].Aggro[h.Seat] = s.Clock + Ticks(BldgAggroTime)
		}
	}
}

// ride puts a hit's riders on the unit it struck.
func (s *State) ride(c *Core, h *Hit) {
	for _, e := range h.Ride {
		if c.Kind == UnitDecoy && !decoyTakes(e.Op) {
			continue // a decoy takes damage only
		}
		switch e.Op {
		case kit.OpSlow:
			if !s.slowable(c) {
				continue // the coffee-cup immunity blocks a rider's slow too
			}
			c.St.add(Status{Kind: SKSlow, Class: e.Class, Src: h.From, Left: Ticks(e.Dur), Mag: e.Pct})
		case kit.OpDoT:
			every := Ticks(DoTEvery)
			n := max(1, Ticks(e.Dur)/every)
			c.St.add(Status{Kind: SKDoT, Class: e.Class, Src: h.From, Left: n * every, Mag: e.Base / float64(n), Aux: float64(every)})
		}
	}
}

// hitBuilding is the pipeline for a building: a 社畜's hit deals 50% (100%
// to a 總公司 from 15:00), a minion's 100%; a locked building takes
// nothing and shows a grey 0; a protected one (no enemy minion within
// 200 px, before 15:00) takes 70% less. Riders never touch a building.
func (s *State) hitBuilding(i int, h *Hit) {
	b := &s.Bldg[i]
	if b.Fallen || b.HP <= 0 {
		return
	}
	wb := &world.Get().Buildings[i]
	x, y := pxOf(boxCentre(wb.Box))
	dmg := 0.0
	if !b.Locked {
		dmg = h.Dmg * s.bldgFactor(wb.Tier, h)
		if b.Protected {
			dmg *= 1 - ProtectCut
		}
	}
	s.emit(Event{K: EvHit, A: h.From, B: BldgID(i), X: x, Y: y, N: int16(math.Round(dmg)), T: uint8(h.Kind)})
	if dmg <= 0 {
		return
	}
	before := b.HP
	b.HP = max(0, b.HP-dmg)
	b.HitAt = s.Clock
	if h.Seat >= 0 {
		s.Heroes[h.Seat].Stats.BldgDamage += before - b.HP
	}
	if b.HP <= 0 && before > 0 {
		s.dead = append(s.dead, death{id: BldgID(i), by: h.From})
	}
}

// bldgFactor is the share of a hit a building of tier takes from its
// dealer: 50% from a 社畜 (100% to a 總公司 from 15:00), all of it from
// anything else.
func (s *State) bldgFactor(tier world.Tier, h *Hit) float64 {
	if h.Seat < 0 {
		return 1
	}
	if tier == world.TierHQ && s.late() {
		return HeroToHQLate
	}
	return HeroToBldg
}

// late is whether 15:00 末班捷運 has come.
func (s *State) late() bool { return s.Clock >= Ticks(LastTrain) }

// updateProtection sets every building's Protected flag from where the
// minions stand now: before 15:00, a building with no enemy minion within
// ProtectR of its box takes 70% less.
func (s *State) updateProtection() {
	w := world.Get()
	for i := range s.Bldg {
		b := &s.Bldg[i]
		b.Protected = false
		if b.Fallen || s.late() {
			continue
		}
		b.Protected = true
		wb := &w.Buildings[i]
		for j := range s.Minions {
			m := &s.Minions[j]
			if m.Team != wb.Team && m.HP > 0 && m.Body.Live() && boxDist(m.Body.Pos(), wb.Box) <= ProtectR {
				b.Protected = false
				break
			}
		}
	}
}
