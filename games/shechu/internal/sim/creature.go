package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// What the creatures of the camps do each tick (map.md section 6): an idle
// camp stands at home; an awake one fights its target (camp.go chooses
// it). The copier shoots and jams after every third shot; the mugs and the
// notes walk at their target, never past their leash, and back home when
// they have none; the whiteboard slams what stands in its reach, rooting
// once every 10 s; the clock rings. A creature under 很高興為您服務's aggro
// or a taunt goes for that 社畜 instead, for its time. Every move is phys's
// (Slide, Sweep, Place), and the fixed ones never move at all.

// creatures is step 6 of 4.3: the camps think (campThink), then every
// creature on the map counts down its fade or acts.
func (s *State) creatures() {
	if s.noCamps {
		return
	}
	s.campThink()
	for i := range s.Creatures {
		cr := &s.Creatures[i]
		if !cr.Body.Live() || cr.HP <= 0 {
			continue
		}
		if cr.ActT > 0 {
			if cr.ActT--; cr.ActT == 0 && cr.Act == ActAttack {
				cr.Act = ActIdle
			}
		}
		if cr.Fade > 0 {
			if cr.Fade--; cr.Fade == 0 {
				s.fadeHome(cr)
			}
			continue
		}
		s.creatureActs(cr)
	}
}

// fadeHome ends a reset's fade: the creature is placed on its spot through
// phys (a warp, so screens snap), whole. A fixed creature's own box is
// turned off for the Place (phys would push it off its own spot) and on
// again after; it never left the spot, so no unit can be inside it.
func (s *State) fadeHome(cr *Creature) {
	spot := world.Get().Camps[cr.Camp].Spots[cr.Member]
	if world.FixedKind(cr.BK) {
		s.Space.SetDynamic(solidSlot[cr.Camp], world.Box{}, false)
	}
	s.Space.Place(&cr.Body, spot, cr.Body.Pos(), s.Tick)
	s.setSolid(int(cr.Camp), cr)
	cr.HP = cr.MaxHP
	cr.Act, cr.ActT = ActIdle, 0
}

// creatureActs is one creature's turn while it stands: the copier's jam
// counts down, then its attack's reload; an awake creature that is not
// stunned or seized and whose attack is ready strikes its target if it is
// in reach.
func (s *State) creatureActs(cr *Creature) {
	if cr.BK == world.KindClock || !s.Camps[cr.Camp].Awake {
		return
	}
	if cr.Jam > 0 {
		// 卡紙: after the third shot it is stuck for CopierJam and only then
		// reloads, so the gap after every third shot is the reload plus the
		// jam (map.md section 6: the jam is the window to hit it for free;
		// its difficulty check, about 300 damage taken by a level-1
		// marksman, fits 1.4 + 1.4 + 3.4 s).
		if cr.Jam--; cr.Jam > 0 {
			return
		}
		cr.Act = ActIdle
		return
	}
	if cr.AtkT > 0 && !cr.St.stunned() {
		cr.AtkT-- // a stunned creature's attack waits: a stunned copier does not shoot
	}
	cr.Target = s.creatureTarget(cr)
	st := &creatureStats[cr.BK]
	if cr.AtkT > 0 || cr.St.stunned() || cr.St.seized() || cr.Target == 0 || s.distTo(cr.Target, cr.Body.Pos()) > st.Reach {
		return
	}
	s.creatureStrikes(cr, st)
}

// creatureTarget is whom cr goes for: a live 社畜 that taunted it or drew
// it with 很高興為您服務 (it ignores the camp's choice for that long), else
// its camp's target.
func (s *State) creatureTarget(cr *Creature) UnitID {
	for _, k := range [...]SK{SKTaunt, SKAggro} {
		if i := cr.St.find(k); i >= 0 && s.heroOf(cr.St.A[i].Src) != nil && s.live(cr.St.A[i].Src) {
			return cr.St.A[i].Src
		}
	}
	if id := s.Camps[cr.Camp].Target; s.live(id) {
		return id
	}
	return 0
}

// creatureStrikes is one attack of cr on its target: a blow that lands at
// once (a mug's, the whiteboard's slam) or a shot that homes in (the
// copier's paper, a note's), its damage grown with the camp and by its
// damage-dealt modifiers. The copier jams after every third shot; the
// whiteboard's slam roots once every BoardRootEvery (會議延長, counted by
// the chain limit as every control is).
func (s *State) creatureStrikes(cr *Creature, st *CreatureStats) {
	interval := float64(st.Interval) * cr.St.product(SKAtkInterval)
	if cr.BK == world.KindMug {
		interval *= s.mugFactor(cr.Camp)
	}
	cr.AtkT = max(1, Ticks(kit.Sec(max(interval, float64(AtkIntervalFloor)))))
	cr.Act, cr.ActT = ActAttack, Ticks(AttackAnim)
	at := cr.Body.Pos()
	if p, ok := s.pointOf(cr.Target, at); ok && p != at {
		cr.Facing = uint8(dirToward(at, p))
	}
	dmg := st.Dmg * cr.Grow * cr.St.factor(SKDmgDealt, SKDmgDealt)
	if st.ShotSpeed > 0 {
		s.launch(Missile{From: cr.ID, Seat: -1, Team: world.TeamNeutral, To: cr.Target, At: at,
			Speed: st.ShotSpeed, Dmg: dmg, Kind: ShotCreature, Hit: HitCreature})
	} else {
		s.queueHit(Hit{From: cr.ID, Seat: -1, Team: world.TeamNeutral, To: cr.Target, Dmg: dmg, Kind: HitCreature})
	}
	switch cr.BK {
	case world.KindCopier:
		if cr.Shots++; cr.Shots >= CopierJamEvery {
			cr.Shots, cr.Jam, cr.Act, cr.ActT = 0, Ticks(CopierJam), ActJam, 0
		}
	case world.KindBoard:
		cp := &s.Camps[cr.Camp]
		if v := s.heroOf(cr.Target); v != nil && s.Clock >= cp.RootAt {
			cp.RootAt = s.Clock + Ticks(BoardRootEvery)
			s.control(&v.Core, Status{Kind: SKRoot, Class: kit.ClassControl, Src: cr.ID, Left: Ticks(BoardRoot)})
		}
	}
}

// clockRings is the clocks' part of step 3 (整點打卡): an awake clock
// counts to its ring; ClockTelegraph before it, the ring is shown
// (EvRing, T 0); then every 社畜 of both teams in play within ClockRingR
// takes ClockRingDmg (grown with the camp), and the next ring is
// ClockRingEvery away. Control never touches its timer.
func (s *State) clockRings() {
	for _, c := range [...]int{6, 7} {
		cr := s.member(c, 0)
		if !s.Camps[c].Awake || !cr.Body.Live() || cr.HP <= 0 || cr.Ring <= 0 {
			continue
		}
		cr.Ring--
		x, y := pxOf(cr.Body.Pos())
		switch cr.Ring {
		case Ticks(ClockTelegraph):
			cr.Act = ActRing
			s.emit(Event{K: EvRing, A: cr.ID, X: x, Y: y, N: int16(Ticks(ClockTelegraph))})
		case 0:
			s.ring(cr)
			s.emit(Event{K: EvRing, A: cr.ID, X: x, Y: y, T: 1})
			cr.Ring, cr.Act = Ticks(ClockRingEvery), ActIdle
		}
	}
}

// ring is one ring of clock cr: a hit on every 社畜 in play within reach.
func (s *State) ring(cr *Creature) {
	at := cr.Body.Pos()
	dmg := ClockRingDmg * cr.Grow * cr.St.factor(SKDmgDealt, SKDmgDealt)
	for i := range s.NHeroes {
		if h := &s.Heroes[i]; h.inPlay() && h.HP > 0 && world.DistPx(at, h.Body.Pos()) <= ClockRingR {
			s.queueHit(Hit{From: cr.ID, Seat: -1, Team: world.TeamNeutral, To: h.ID, Dmg: dmg, Kind: HitCreature})
		}
	}
}

// moveCreatures is step 8 of 4.3 for the creatures that walk (the mugs and
// the notes; the copier, the whiteboard and the clock never move): one
// phys call each, a forced move (a knockback, pull or swap on it) or one
// Slide on the Walk layer of its walk plus the soft separation from the
// other walkers of its camp, all worked out from where they stood before
// any of them moved.
func (s *State) moveCreatures() {
	var snap [len(State{}.Creatures)]world.Pt
	for i := range s.Creatures {
		snap[i] = s.Creatures[i].Body.Pos()
	}
	for i := range s.Creatures {
		cr := &s.Creatures[i]
		if !s.walker(cr) || s.forcedMove(&cr.Core) || immobile(&cr.Core) {
			continue
		}
		var push world.Pt
		for j := range s.Creatures {
			if o := &s.Creatures[j]; j != i && o.Camp == cr.Camp && s.walker(o) {
				push = push.Add(phys.Push(cr.Body.Foot(), snap[i], o.Body.Foot(), snap[j]))
			}
		}
		step := s.creatureWalk(cr).Add(phys.ClampPush(push))
		if step == (world.Pt{}) {
			s.setCreatureWalking(cr, false)
			continue
		}
		before := cr.Body.Pos()
		after := s.Space.Slide(&cr.Body, step, s.Tick)
		if after != before {
			cr.Facing = uint8(dirToward(before, after))
		}
		s.setCreatureWalking(cr, after != before)
	}
}

// walker is whether cr is a creature that walks and is on the map now.
func (s *State) walker(cr *Creature) bool {
	return cr.Body.Live() && cr.HP > 0 && cr.Fade == 0 && creatureStats[cr.BK].Speed > 0
}

// creatureWalk is cr's walk this tick before separation, in 1/16 px: at
// its target until within reach, never a step that would take it farther
// than its leash from home; with no target (idle, or between targets),
// back to its spot.
func (s *State) creatureWalk(cr *Creature) world.Pt {
	wc := &world.Get().Camps[cr.Camp]
	st := &creatureStats[cr.BK]
	at := cr.Body.Pos()
	speed := st.Speed * (1 - cr.St.slowShare())
	goal := wc.Spots[cr.Member]
	if s.Camps[cr.Camp].Awake && cr.Target != 0 {
		if s.distTo(cr.Target, at) <= st.Reach {
			return world.Pt{}
		}
		goal, _ = s.pointOf(cr.Target, at)
	}
	step := stepToward(at, goal, speed)
	if world.DistPx(wc.Home, at.Add(step)) > wc.Leash && world.DistPx(wc.Home, at.Add(step)) > world.DistPx(wc.Home, at) {
		return world.Pt{} // never out of its leash (and back toward home if pushed out)
	}
	return step
}

// setCreatureWalking sets cr's Act from whether it walked, letting a
// pictured attack play out first.
func (s *State) setCreatureWalking(cr *Creature, walked bool) {
	if cr.Act == ActAttack && cr.ActT > 0 || cr.Act == ActJam {
		return
	}
	cr.Act = ActIdle
	if walked {
		cr.Act = ActWalk
	}
}

// boardCut is the share of a hit creature cr takes from its own kind's
// rule: a whiteboard takes BoardNoteCut less while one of its notes lives
// (待辦事項未結); everything else all of it.
func (s *State) boardCut(cr *Creature) float64 {
	if cr.BK != world.KindBoard {
		return 1
	}
	for m := range world.Get().Camps[cr.Camp].Members {
		if o := s.member(int(cr.Camp), m); o.BK == world.KindNote && o.Body.Live() && o.HP > 0 {
			return 1 - BoardNoteCut
		}
	}
	return 1
}

// creatureTicks is the creatures' part of step 3: their statuses count
// down (damage over time on them lands as hits from its 社畜).
func (s *State) creatureTicks() {
	for i := range s.Creatures {
		if cr := &s.Creatures[i]; cr.Body.Live() && cr.HP > 0 && cr.Fade == 0 {
			s.tickUnit(&cr.Core)
		}
	}
}
