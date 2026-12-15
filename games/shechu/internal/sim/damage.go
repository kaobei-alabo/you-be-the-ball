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
	HitMelee  HitKind = iota // a 社畜's swing
	HitShot                  // a 社畜's shot arriving
	HitDoT                   // damage over time
	HitBldg                  // a building's shot
	HitMinion                // a minion's swing or shot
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
		if bi, ok := bldgIndex(h.To); ok {
			s.hitBuilding(bi, h)
		} else {
			s.hitUnit(h)
		}
	}
	clear(s.Hits)
	s.Hits = s.Hits[:0]
}

// hitUnit is the damage pipeline for a 社畜 or minion (architecture 4.8):
// base → dealer and target modifiers (none before M3) → shields (M3) →
// health; then the assist and aggro records, the stats, the riders.
func (s *State) hitUnit(h *Hit) {
	c := s.coreOf(h.To)
	if c == nil || c.HP <= 0 || !s.live(h.To) {
		return // died or left before the hit landed: it fizzles
	}
	dmg := h.Dmg
	before := c.HP
	c.HP = max(0, c.HP-dmg)
	if c.HP <= 0 && before > 0 {
		s.dead = append(s.dead, death{id: h.To, by: h.From})
	}
	if h.Seat >= 0 {
		s.Heroes[h.Seat].Stats.Damage += before - c.HP
	}
	if v := s.heroOf(h.To); v != nil {
		s.hurtHero(v, h)
	}
	if c.HP > 0 {
		s.ride(c, h)
	}
	x, y := pxOf(c.Body.Pos())
	s.emit(Event{K: EvHit, A: h.From, B: h.To, X: x, Y: y, N: int16(math.Round(dmg)), T: uint8(h.Kind)})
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
		switch e.Op {
		case kit.OpSlow:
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
