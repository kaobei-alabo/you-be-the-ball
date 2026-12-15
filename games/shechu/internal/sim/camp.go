package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Neutral camps (map.md section 6, architecture 4.11): when a camp appears
// and resets, how it wakes, whom it fights, and what its creatures are
// worth. What the creatures do each tick is creature.go's.
//
// The owner's hard rule holds for camps as for everyone: every creature is
// a phys body spawned and placed through phys, and the copier, the
// whiteboard and the clock, which never move, are also dynamic solid boxes
// while they stand. A camp therefore never appears while any foot is on a
// member's spot (it waits), so no unit is ever left inside a box that
// turns on; and a box turns off as its creature falls.

// campFirst is the first creature index (in State.Creatures) of each camp.
// The fixed kinds come first in id order (copiers 0-1, clocks 2-3, then the
// whiteboards at 10 and 13), so a screen that has room for only the first
// few solid boxes of the picture takes the ones the host has.
var campFirst = [8]int{0, 1, 4, 7, 10, 13, 2, 3}

// solidSlot is the phys dynamic box of each camp's fixed creature, or -1:
// the copiers 0-1, the clocks 2-3, the whiteboards 4-5.
var solidSlot = [8]int{0, 1, -1, -1, 4, 5, 2, 3}

// Camp event kinds (Event.T of an EvCamp; N is the camp, world.Camps
// order).
const (
	CampUp      uint8 = iota // the camp appeared (1:00, or its respawn)
	CampWake                 // a 社畜 damaged it: it fights (A that 社畜)
	CampReset                // it fades and goes home whole
	CampSleep                // the clock fell asleep and is whole again
	CampCleared              // its last creature fell (A the 社畜 that did it)
)

// CreatureID is the id of member m of camp c (world.Camps order).
func CreatureID(c, m int) UnitID { return IDCreature + UnitID(campFirst[c]+m) }

// CampOf is the camp and member an id names, if it names a creature.
func CampOf(id UnitID) (c, m int, ok bool) {
	w := world.Get()
	for c := range w.Camps {
		if k := int(id) - int(IDCreature) - campFirst[c]; k >= 0 && k < len(w.Camps[c].Members) {
			return c, k, true
		}
	}
	return 0, 0, false
}

// creatureOf is the creature an id names while its body is on the map
// (fading included), or nil.
func (s *State) creatureOf(id UnitID) *Creature {
	if id < IDCreature || id >= IDCreature+UnitID(len(s.Creatures)) {
		return nil
	}
	if c := &s.Creatures[id-IDCreature]; c.Body.Live() {
		return c
	}
	return nil
}

// member is the creature slot of member m of camp c.
func (s *State) member(c, m int) *Creature { return &s.Creatures[campFirst[c]+m] }

// initCamps sets every camp to appear first at CampFirst.
func (s *State) initCamps() {
	for c := range s.Camps {
		s.Camps[c] = Camp{Next: Ticks(CampFirst)}
	}
}

// campSpawns is step 2 of 4.3 for the camps: a camp that is down appears
// once its time has come and nothing stands in its way (campBlocked).
func (s *State) campSpawns() {
	if s.noCamps {
		return
	}
	for c := range s.Camps {
		if cp := &s.Camps[c]; !cp.Up && s.Clock >= cp.Next && !s.campBlocked(c) {
			s.campUp(c)
		}
	}
}

// campBlocked is whether camp c must wait to appear (map.md section 6): a
// 社畜 in play stands in its area, or any live body's foot (a 社畜, a
// decoy, a minion, a creature) overlaps the foot of one of its members on
// its spot. The second is the hard rule's: a solid creature must never
// appear on top of anyone.
func (s *State) campBlocked(c int) bool {
	w := world.Get()
	wc := &w.Camps[c]
	for i := range s.NHeroes {
		if h := &s.Heroes[i]; h.inPlay() && campArea(int8(c), h.Body.Pos()) {
			return true
		}
	}
	for m, k := range wc.Members {
		b := world.FootOf(k).Box(wc.Spots[m])
		if s.footOn(b) || s.corpseOn(b) {
			return true
		}
	}
	return false
}

// corpseOn is whether a dead 社畜's body overlaps box b. Its phys body is
// off the map, but every screen draws it lying at its death point (the
// picture keeps it there, HeroDead) until it respawns, so a solid creature
// that came up over it would be drawn with a body inside it.
func (s *State) corpseOn(b world.Box) bool {
	f := world.FootOf(world.KindHero)
	for i := range s.NHeroes {
		if h := &s.Heroes[i]; h.Dead && overlaps(f.Box(h.Body.Pos()), b) {
			return true
		}
	}
	return false
}

// footOn is whether any live body's foot overlaps box b.
func (s *State) footOn(b world.Box) bool {
	for i := range s.NHeroes {
		if bodyOn(&s.Heroes[i].Body, b) {
			return true
		}
	}
	for t := range s.Decoy {
		if bodyOn(&s.Decoy[t].Body, b) {
			return true
		}
	}
	for i := range s.Creatures {
		if bodyOn(&s.Creatures[i].Body, b) {
			return true
		}
	}
	for i := range s.Minions {
		if bodyOn(&s.Minions[i].Body, b) {
			return true
		}
	}
	return false
}

// bodyOn is whether body bd is on the map with its foot overlapping b.
func bodyOn(bd *phys.Body, b world.Box) bool {
	return bd.Live() && overlaps(bd.Foot().Box(bd.Pos()), b)
}

// campUp puts camp c's creatures on their spots through phys (Spawn: the
// warp count goes up), whole, grown for the clock, and turns its solid box
// on. Its spots are free of every foot (campBlocked) and of the masks
// (world.Check), so each lands exactly on its spot.
func (s *State) campUp(c int) {
	wc := &world.Get().Camps[c]
	grow := 1 + CampGrowth*float64(s.Clock)/float64(60*TPS)
	for m, k := range wc.Members {
		cr := s.member(c, m)
		body := cr.Body // keeps the warp count, so no screen slides an old creature to the new one
		*cr = Creature{Camp: int8(c), Member: int8(m), Grow: grow}
		cr.Body = body
		cr.ID, cr.Kind, cr.BK, cr.Team = CreatureID(c, m), UnitCreature, k, world.TeamNeutral
		cr.MaxHP = creatureStats[k].HP * grow
		cr.HP = cr.MaxHP
		cr.Spawn = uint32(c/2*4 + m) // the same for twins: ties never look at the half
		cr.Facing = homeFacing[wc.Half]
		s.Space.Spawn(&cr.Body, k, world.LayerWalk, wc.Spots[m], s.Tick)
		s.setSolid(c, cr)
	}
	s.Camps[c] = Camp{Up: true}
	s.emit(Event{K: EvCamp, N: int16(c), T: CampUp})
}

// setSolid turns camp c's dynamic box on over its fixed creature cr while
// it stands, and off otherwise. Only a fixed kind has one. A fixed
// creature with no phys box to stand in would be walked through, so a slot
// beyond phys.MaxDynamic is a build mistake and panics rather than passing
// quietly (TestEverySolidCreatureHasABox).
func (s *State) setSolid(c int, cr *Creature) {
	i := solidSlot[c]
	if !world.FixedKind(cr.BK) {
		return
	}
	if i < 0 || i >= phys.MaxDynamic {
		panic("sim: a solid creature has no phys dynamic box")
	}
	on := cr.Body.Live() && cr.HP > 0
	s.Space.SetDynamic(i, cr.Body.Foot().Box(cr.Body.Pos()), on)
}

// campHurt records a 社畜's damage to creature cr (map.md section 6): an
// idle camp wakes and fights it; every hit keeps the camp awake, and the
// latest one decides whom it fights next (campTarget).
func (s *State) campHurt(cr *Creature, seat int8) {
	cp := &s.Camps[cr.Camp]
	if seat < 0 || !cp.Up {
		return
	}
	cp.LastHurt = s.Clock
	cp.Hitters[seat] = s.Clock
	if cp.Awake {
		return
	}
	cp.Awake, cp.WakeAt, cp.LastDealt = true, s.Clock, s.Clock
	cp.RootAt = s.Clock + Ticks(BoardRootEvery)
	cp.Target = HeroID(int(seat))
	if cr.BK == world.KindClock {
		cr.Ring = Ticks(ClockRingEvery)
	}
	s.emit(Event{K: EvCamp, A: HeroID(int(seat)), N: int16(cr.Camp), T: CampWake})
}

// campThink is the camps' part of step 6, before their creatures act: a
// clock with no 社畜 damage for ClockAwake falls asleep and is whole again;
// any other awake camp picks its target (campTarget) and resets when the
// rules of map.md say (campResets).
func (s *State) campThink() {
	for c := range s.Camps {
		cp := &s.Camps[c]
		if !cp.Up || !cp.Awake {
			continue
		}
		if world.Get().Camps[c].Kind == world.CampClock {
			if s.Clock-cp.LastHurt >= Ticks(ClockAwake) {
				s.clockSleeps(c)
			}
			continue
		}
		cp.Target = s.campTarget(c)
		if cp.Target == 0 || s.campResets(c) {
			s.campReset(c)
		}
	}
}

// campTarget is whom awake camp c fights now: the 社畜 that hurt it last
// (on the tick before, the nearest to its home if several did); while the
// one it fights stays in play inside the leash, that one; else the nearest
// 社畜 inside the leash that hurt it in the last CampHitterTime (the aggro
// switch); else none, and the camp resets.
func (s *State) campTarget(c int) UnitID {
	cp := &s.Camps[c]
	wc := &world.Get().Camps[c]
	inLeash := func(i int) bool {
		h := &s.Heroes[i]
		return h.inPlay() && h.HP > 0 && world.DistPx(wc.Home, h.Body.Pos()) <= wc.Leash
	}
	nearest := func(since int32) (UnitID, bool) {
		var p pick
		for i := range s.NHeroes {
			if h := &s.Heroes[i]; cp.Hitters[i] > 0 && cp.Hitters[i] >= since && h.inPlay() && h.HP > 0 {
				p.offer(cand{id: h.ID, d: world.DistPx(wc.Home, h.Body.Pos()), hp: share(h.HP, h.MaxHP), index: uint32(i)})
			}
		}
		return p.id(), p.ok
	}
	if id, ok := nearest(s.Clock - 1); ok {
		cp.Target = id
	}
	if h := s.heroOf(cp.Target); h != nil && inLeash(int(h.Seat)) {
		return cp.Target
	}
	var p pick
	for i := range s.NHeroes {
		if h := &s.Heroes[i]; cp.Hitters[i] > 0 && cp.Hitters[i] > s.Clock-Ticks(CampHitterTime) && inLeash(i) {
			p.offer(cand{id: h.ID, d: world.DistPx(wc.Home, h.Body.Pos()), hp: share(h.HP, h.MaxHP), index: uint32(i)})
		}
	}
	return p.id()
}

// campResets is whether awake camp c resets by time (map.md section 6): no
// 社畜 damage for CampQuiet, or none of its creatures has dealt damage for
// CampQuiet since it woke (it is being farmed from where it cannot hit
// back). The copier is exempt from the second: its 200 px reach ignores
// walls and its jam is short.
func (s *State) campResets(c int) bool {
	cp := &s.Camps[c]
	quiet := Ticks(CampQuiet)
	if s.Clock-cp.LastHurt >= quiet {
		return true
	}
	return world.Get().Camps[c].Kind != world.CampCopier && s.Clock-max(cp.WakeAt, cp.LastDealt) >= quiet
}

// campReset sends camp c home: every creature still standing fades for
// CampFade (out of play), then is placed on its spot whole (creature.go's
// fadeHome); the camp is idle again.
func (s *State) campReset(c int) {
	wc := &world.Get().Camps[c]
	for m := range wc.Members {
		cr := s.member(c, m)
		if !cr.Body.Live() || cr.HP <= 0 {
			continue
		}
		cr.Fade = Ticks(CampFade) + 1 // this tick's countdown comes next: it is out of play CampFade in all
		cr.St.clear()
		cr.Forced = Forced{}
		cr.Act, cr.ActT, cr.Target = ActIdle, 0, 0
		cr.Shots, cr.Jam, cr.Ring, cr.AtkT = 0, 0, 0, 0 // home as new: its first blow comes on its next wake
	}
	s.Camps[c] = Camp{Up: true}
	s.emit(Event{K: EvCamp, N: int16(c), T: CampReset})
}

// clockSleeps is the clock's own rule (architecture 4.11): asleep, whole
// at once, its ring called off; no fade and no warp, since it never moves.
func (s *State) clockSleeps(c int) {
	cr := s.member(c, 0)
	cr.HP, cr.Ring, cr.Act = cr.MaxHP, 0, ActIdle
	s.Camps[c] = Camp{Up: true}
	s.emit(Event{K: EvCamp, N: int16(c), T: CampSleep})
}

// creatureDies is a creature brought to 0: EvDeath, its XP to the killer's
// team (campXPShare), its body and solid box off the map; when it was the
// camp's last, the camp is down until its respawn, counted from now.
func (s *State) creatureDies(cr *Creature, by UnitID) {
	x, y := pxOf(cr.Body.Pos())
	s.emit(Event{K: EvDeath, A: cr.ID, B: by, X: x, Y: y, T: uint8(UnitCreature)})
	s.campXPShare(cr, by)
	s.Space.Despawn(&cr.Body)
	cr.St.clear()
	cr.Forced = Forced{}
	c := int(cr.Camp)
	s.setSolid(c, cr)
	wc := &world.Get().Camps[c]
	for m := range wc.Members {
		if o := s.member(c, m); o.Body.Live() && o.HP > 0 {
			return
		}
	}
	wait := CampRespawn
	if wc.Kind == world.CampClock {
		wait = ClockRespawn
	}
	s.Camps[c] = Camp{Next: s.Clock + Ticks(wait)}
	s.emit(Event{K: EvCamp, A: by, N: int16(c), T: CampCleared})
}

// campXP is what a creature of kind k is worth in a match of seats seats:
// its 3v3 XP times the format factor (team size / 3), rounded half up to a
// whole number (architecture 4.11's table). Integer maths, so 13 × 2/3 is
// exactly 8.67 → 9 and 13/3 is 4.33 → 4.
func campXP(k world.BodyKind, seats int) int {
	n := seats / 2
	return (2*creatureStats[k].XP*n + 3) / 6
}

// campXPShare gives a dying creature's XP to the team of the 社畜 that
// dealt the killing blow: split between that team's 社畜 in play within
// CampXPR of it (ClockXPR for the clock), the split keeping its fractions,
// given in seat order. A creature no 社畜 killed gives nothing.
func (s *State) campXPShare(cr *Creature, by UnitID) {
	k := s.heroOf(by)
	if k == nil {
		return
	}
	r := CampXPR
	if cr.BK == world.KindClock {
		r = ClockXPR
	}
	at := cr.Body.Pos()
	in := func(h *Hero) bool {
		return h.Team == k.Team && h.inPlay() && h.HP > 0 && world.DistPx(at, h.Body.Pos()) <= r
	}
	n := 0
	for i := range s.NHeroes {
		if in(&s.Heroes[i]) {
			n++
		}
	}
	if n == 0 {
		return
	}
	xp := float64(campXP(cr.BK, s.NHeroes)) / float64(n)
	for i := range s.NHeroes {
		if h := &s.Heroes[i]; in(h) {
			s.giveXP(h, xp)
		}
	}
}

// campArea is whether p is in camp c's area (the idle-camp aim rule and
// the respawn wait). A red camp asks its blue twin about the mirrored
// point: a rectangle is half-open, so a point on the edge of a blue
// clearing is inside it while its mirror, on the twin's other edge, would
// not be, and the halves would no longer be exact mirrors.
func campArea(c int8, p world.Pt) bool {
	if c%2 == 1 {
		return world.Get().InCampArea(int(c-1), p.Mirror())
	}
	return world.Get().InCampArea(int(c), p)
}

// mugsBroken is how many of camp c's mugs have fallen since it appeared.
func (s *State) mugsBroken(c int8) int {
	n := 0
	for m := range world.Get().Camps[c].Members {
		if o := s.member(int(c), m); !o.Body.Live() || o.HP <= 0 {
			n++
		}
	}
	return n
}

// mugFactor is the attack-interval factor of camp c's surviving mugs: ×
// 1/(1 + MugSpeedUp) for each broken one (architecture 4.6: "+X% attack
// speed" is stored as 1/(1+X), and factors multiply).
func (s *State) mugFactor(c int8) float64 {
	return math.Pow(1/(1+MugSpeedUp), float64(s.mugsBroken(c)))
}
