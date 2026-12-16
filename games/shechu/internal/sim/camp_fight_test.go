package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// How the creatures fight (map.md section 6, architecture 4.11): the
// copier's shots and jam, the mugs' spread aggro and speed-up, the
// whiteboard's root and its notes' cover, the clock's ring and sleep,
// control on each, and the reset and leash rules, with exact numbers.

// shotsBy is the ticks (counted from 0) at which unit id fired an EvShot.
func shotsBy(t testing.TB, s *State, in [6]Keys, n int, id UnitID) []int {
	t.Helper()
	var at []int
	for k := range n {
		for _, e := range stepT(t, s, in) {
			if e.K == EvShot && e.A == id {
				at = append(at, k)
			}
		}
	}
	return at
}

// gaps is the differences between successive ticks.
func gaps(at []int) []int {
	var out []int
	for i := 1; i < len(at); i++ {
		out = append(out, at[i]-at[i-1])
	}
	return out
}

// TestCopierShootsAndJams: once awake the copier shoots every 1.4 s (84
// ticks) for 32 × growth, and after every third shot jams for exactly 2 s
// (卡紙, pictured as ActJam), then shoots again.
func TestCopierShootsAndJams(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, campCopier, 0, 30))
	cop := s.member(campCopier, 0)
	at := shotsBy(t, s, [6]Keys{KeyAttack}, 13*TPS, cop.ID)
	want := []int{84, 84, 204, 84, 84, 204} // the jam comes after the reload (map.md: 1.4 + 1.4 + 3.4 s)
	g := gaps(at)
	if len(g) < len(want) {
		t.Fatalf("shots at %v", at)
	}
	for i, w := range want {
		if g[i] != w {
			t.Fatalf("gaps between shots %v, want %v…", g, want)
		}
	}
	s2 := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, campCopier, 0, 30))
	c2 := s2.member(campCopier, 0)
	hold(t, s2, [6]Keys{KeyAttack}, at[2]+2)
	if c2.Act != ActJam || c2.Jam != Ticks(CopierJam)-1 {
		t.Errorf("after the third shot: act %d jam %d", c2.Act, c2.Jam)
	}
	hold(t, s2, [6]Keys{KeyAttack}, 30) // the third sheet lands
	hp := s2.Heroes[0].HP
	hold(t, s2, [6]Keys{KeyAttack}, int(Ticks(CopierJam))-32)
	if s2.Heroes[0].HP != hp {
		t.Errorf("a jammed copier hurt the 社畜 (%v → %v)", hp, s2.Heroes[0].HP)
	}
}

// TestControlOnTheCopier: a stunned copier does not shoot and its shot
// timer waits; a silenced one still shoots (it has no abilities); root and
// slow land and change nothing; knockback, pull and swap never move it,
// and 幫您轉接 never picks it.
func TestControlOnTheCopier(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, campCopier, 0, 30))
	cop := s.member(campCopier, 0)
	if !s.slowable(&cop.Core) || movable(&cop.Core) {
		t.Error("the copier: a slow should land and a displacement never")
	}
	stepTo(t, s, [6]Keys{KeyAttack}, 3*TPS, func() bool { return cop.AtkT > 0 })
	left := cop.AtkT
	s.control(&cop.Core, Status{Kind: SKStun, Class: kit.ClassControl, Src: HeroID(0), Left: 2 * TPS})
	if at := shotsBy(t, s, [6]Keys{KeyAttack}, 2*TPS-1, cop.ID); len(at) != 0 || cop.AtkT != left {
		t.Fatalf("stunned: shots %v, timer %d (was %d)", at, cop.AtkT, left)
	}
	s.control(&cop.Core, Status{Kind: SKSilence, Class: kit.ClassControl, Src: HeroID(0), Left: 3 * TPS})
	if at := shotsBy(t, s, [6]Keys{KeyAttack}, 2*TPS, cop.ID); len(at) == 0 {
		t.Error("a silenced copier stopped shooting")
	}
	p := cop.Body.Pos()
	put(t, s, 0, inArea(t, campCopier, 0, 60))
	if id := s.abilityTarget(&s.Heroes[0], &kit.Get(svc).Ab[1]); id != 0 {
		t.Errorf("幫您轉接 picked %d", id)
	}
	if cop.Body.Pos() != p {
		t.Error("the copier moved")
	}
}

// TestDrawnCreaturesGoForTheCaller: 很高興為您服務 near an awake copier that
// fights another 社畜 makes it shoot 客服 for 3 s, then the camp's target
// again (map.md: a taunted copier shoots the taunter).
func TestDrawnCreaturesGoForTheCaller(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn, svc}, inArea(t, campCopier, 0, 30), at(0, 0), inArea(t, campCopier, 40, 50))
	cop := s.member(campCopier, 0)
	hold(t, s, [6]Keys{KeyAttack}, 3)
	if s.Camps[campCopier].Target != HeroID(0) {
		t.Fatalf("target %d", s.Camps[campCopier].Target)
	}
	castT(t, s, 2, 0, [6]Keys{KeyAttack})
	var to []UnitID
	for range 3*TPS - 2 {
		for _, e := range stepT(t, s, [6]Keys{KeyAttack}) {
			if e.K == EvShot && e.A == cop.ID {
				to = append(to, e.B)
			}
		}
	}
	for _, id := range to {
		if id != HeroID(2) {
			t.Fatalf("drawn for 3 s, the copier shot %v", to)
		}
	}
	stepTo(t, s, [6]Keys{KeyAttack}, 4*TPS, func() bool { return cop.Target == HeroID(0) })
}

// TestCampResetsWithNo社畜Damage: a camp hit once and then left alone
// resets 4 s after the last 社畜 damage (EvCamp CampReset), fades 0.5 s
// out of play, and stands on its spot again whole, with one more warp.
func TestCampResetsWithNo社畜Damage(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, campCopier, 0, 30))
	cop := s.member(campCopier, 0)
	stepTo(t, s, [6]Keys{KeyAttack}, TPS, func() bool { return cop.HP < cop.MaxHP })
	hit, warp := s.Camps[campCopier].LastHurt, cop.Body.WarpN()
	var reset int32
	for range 6 * TPS {
		for _, e := range stepT(t, s, [6]Keys{}) {
			if e.K == EvCamp && e.T == CampReset {
				reset = s.Clock
			}
		}
		if reset > 0 && s.Clock == reset+Ticks(CampFade)-1 && (s.live(cop.ID) || cop.Fade != 1) {
			t.Fatalf("clock %d: fading copier live %v fade %d", s.Clock, s.live(cop.ID), cop.Fade)
		}
	}
	if reset != hit+Ticks(CampQuiet) {
		t.Fatalf("reset at clock %d, want %d", reset, hit+Ticks(CampQuiet))
	}
	if cop.HP != cop.MaxHP || !s.live(cop.ID) || cop.Body.WarpN() != warp+1 || cop.Body.Pos() != home(campCopier) || s.Camps[campCopier].Awake {
		t.Errorf("after the reset: HP %v/%v live %v warp %d (was %d) at %v", cop.HP, cop.MaxHP, s.live(cop.ID), cop.Body.WarpN(), warp, cop.Body.Pos())
	}
}

// TestCampResetsWhenItCannotHitBack: a whiteboard with its notes gone,
// shot from beyond its 50 px reach, resets 4 s after it woke although it
// is hit all the time (map.md: farmed over a wall, or kited); the copier
// is exempt from that rule and only from that one.
func TestCampResetsWhenItCannotHitBack(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{acc, itn}, inArea(t, campMeet, 0, 110))
	for m := 1; m <= 2; m++ {
		killCreature(s, s.member(campMeet, m), 0)
	}
	var woke, reset int32
	for range 8 * TPS {
		for _, e := range stepT(t, s, [6]Keys{KeyAttack}) {
			if e.K == EvCamp && e.T == CampWake && woke == 0 {
				woke = s.Clock
			}
			if e.K == EvCamp && e.T == CampReset && reset == 0 {
				reset = s.Clock
			}
		}
	}
	if woke == 0 || reset != woke+Ticks(CampQuiet) {
		t.Fatalf("woke at %d, reset at %d, want %d", woke, reset, woke+Ticks(CampQuiet))
	}
	for _, c := range []struct {
		camp int
		want bool
	}{{campCopier, false}, {campMugs, true}, {campMeet, true}} {
		cp := &s.Camps[c.camp]
		*cp = Camp{Up: true, Awake: true, WakeAt: s.Clock - Ticks(CampQuiet), LastDealt: s.Clock - Ticks(CampQuiet), LastHurt: s.Clock}
		if got := s.campResets(c.camp); got != c.want {
			t.Errorf("camp %d hit now, dealing nothing for 4 s: reset %v, want %v", c.camp, got, c.want)
		}
	}
}

// TestCampLeashAndAggroSwitch: a camp fights the 社畜 that hurt it last;
// when that one leaves the 220 px leash it switches to the nearest one
// inside that hurt it in the last 4 s; when none is left it resets at
// once.
func TestCampLeashAndAggroSwitch(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{acc, itn, eng, gen}, inArea(t, campMugs, 0, 60), at(0, 0), inArea(t, campMugs, -60, 0))
	in := [6]Keys{KeyAttack, 0, KeyAttack}
	stepTo(t, s, in, 3*TPS, func() bool {
		return s.Camps[campMugs].Hitters[0] > 0 && s.Camps[campMugs].Hitters[2] > 0
	})
	far := ringPt(t, home(campMugs), 230, 300, func(world.Pt) bool { return true })
	put(t, s, 0, far)
	stepTo(t, s, [6]Keys{0, 0, KeyAttack}, 3, func() bool { return s.Camps[campMugs].Target == HeroID(2) })
	put(t, s, 2, ringPt(t, home(campMugs), 230, 300, func(p world.Pt) bool { return world.DistPx(p, far) > 30 }))
	evs := hold(t, s, [6]Keys{}, 2)
	if len(of(evs, EvCamp)) == 0 || s.Camps[campMugs].Awake {
		t.Fatalf("with nobody left in the leash: awake %v, events %v", s.Camps[campMugs].Awake, of(evs, EvCamp))
	}
}

// TestCampTargetsTheLatestAttacker: a second 社畜 opening up on an awake
// camp takes its aggro from the first.
func TestCampTargetsTheLatestAttacker(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{acc, itn, eng, gen}, inArea(t, campCopier, 0, 60), at(0, 0), inArea(t, campCopier, 50, 60))
	stepTo(t, s, [6]Keys{KeyAttack}, 2*TPS, func() bool { return s.Camps[campCopier].Target == HeroID(0) })
	hold(t, s, [6]Keys{}, 10)
	stepTo(t, s, [6]Keys{0, 0, KeyAttack}, 2*TPS, func() bool { return s.Camps[campCopier].Target == HeroID(2) })
}

// TestMugsSpreadAndSpeedUp: hitting one mug wakes all three on the hitter
// (傳開了); each broken mug gives the others +25% attack speed, stacking:
// interval 1.0 s, then 0.8 s (48 ticks), then 0.64 s (38 ticks).
func TestMugsSpreadAndSpeedUp(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{gen, itn}, inArea(t, campMugs, 0, 40))
	h := &s.Heroes[0]
	h.MaxHP, h.HP = 1e6, 1e6
	stepTo(t, s, [6]Keys{KeyAttack}, TPS, func() bool { return s.Camps[campMugs].Awake })
	for m := range 3 {
		s.member(campMugs, m).MaxHP, s.member(campMugs, m).HP = 1e6, 1e6 // the 社畜's blows must not break one
	}
	for m := range 3 {
		if c := s.member(campMugs, m); s.creatureTarget(c) != HeroID(0) {
			t.Errorf("mug %d goes for %d", m, s.creatureTarget(c))
		}
	}
	interval := func(m int) int32 {
		c := s.member(campMugs, m)
		var got int32
		stepT(t, s, [6]Keys{KeyAttack}) // not the strike measured last time
		stepTo(t, s, [6]Keys{KeyAttack}, 6*TPS, func() bool {
			if c.Act == ActAttack && c.ActT == Ticks(AttackAnim)-1 {
				got = c.AtkT + 1 // it struck on the tick before: its timer has run one
			}
			return got > 0
		})
		return got
	}
	if got := interval(2); got != Ticks(1.0) {
		t.Errorf("three mugs: interval %d ticks, want 60", got)
	}
	killCreature(s, s.member(campMugs, 0), 0)
	if got := interval(2); got != 48 {
		t.Errorf("one broken: interval %d ticks, want 48", got)
	}
	killCreature(s, s.member(campMugs, 1), 0)
	if got := interval(2); got != 38 {
		t.Errorf("two broken: interval %d ticks, want 38", got)
	}
}

// TestWhiteboard: while a note lives it takes 50% less (待辦事項未結);
// with both gone, all of it. Its slam (45 × growth every 1.6 s) roots the
// target 0.75 s on the first slam 10 s after it woke and once every 10 s
// after (會議延長), counted by the chain limit as control.
func TestWhiteboard(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, campMeet, 0, 30))
	h := &s.Heroes[0]
	h.MaxHP, h.HP = 1e6, 1e6
	b := s.member(campMeet, 0)
	hit := func() float64 {
		before := b.HP
		s.queueHit(Hit{From: h.ID, Seat: 0, Team: h.Team, To: b.ID, Dmg: 100, Kind: HitMelee})
		s.resolveHits()
		s.takeEvents()
		return before - b.HP
	}
	if got := hit(); !near(got, 50) {
		t.Errorf("with its notes: took %v of 100", got)
	}
	killCreature(s, s.member(campMeet, 1), 0)
	if got := hit(); !near(got, 50) {
		t.Errorf("with one note: took %v of 100", got)
	}
	woke := s.Camps[campMeet].WakeAt
	var roots []int32
	for range 26 * TPS {
		stepT(t, s, [6]Keys{KeyAttack})
		if i := h.St.find(SKRoot); i >= 0 && h.St.A[i].Left == Ticks(BoardRoot) {
			roots = append(roots, s.Clock-woke)
			if h.St.A[i].Src != b.ID || h.St.A[i].Class != kit.ClassControl {
				t.Errorf("root %v", h.St.A[i])
			}
		}
	}
	if len(roots) < 2 || roots[0] < Ticks(BoardRootEvery) || roots[0] > Ticks(BoardRootEvery)+Ticks(1.6) ||
		roots[1]-roots[0] < Ticks(BoardRootEvery) || roots[1]-roots[0] > Ticks(BoardRootEvery)+Ticks(1.6) {
		t.Errorf("roots at %v ticks after it woke, want one about every 10 s", roots)
	}
	killCreature(s, s.member(campMeet, 2), 0)
	if got := hit(); !near(got, 100) {
		t.Errorf("with no notes: took %v of 100", got)
	}
}

// TestClockRingsAndSleeps: hit, the clock wakes; 3.4 s later its ring is
// shown (EvRing T 0) and at 4 s every 社畜 of both teams within 200 px
// takes 60 × growth, nobody farther; with no damage for 6 s it falls
// asleep and is whole at once, without a fade or a warp. Control does
// nothing to it; damage-taken modifiers still do.
func TestClockRingsAndSleeps(t *testing.T) {
	c := s0clock()
	s := campScene(t, 60, []kit.CharID{sal, itn, gen, svc}, px(c, 0, 30), px(c, 0, -30),
		ringPt(t, c, 205, 230, func(world.Pt) bool { return true }))
	clock := s.member(campClockS, 0)
	stepTo(t, s, [6]Keys{KeyAttack}, TPS, func() bool { return s.Camps[campClockS].Awake })
	woke, warp := s.Camps[campClockS].WakeAt, clock.Body.WarpN()
	hp := [3]float64{s.Heroes[0].HP, s.Heroes[1].HP, s.Heroes[2].HP}
	var tele, rang, slept int32
	for range 8 * TPS {
		for _, e := range stepT(t, s, [6]Keys{}) {
			switch {
			case e.K == EvRing && e.T == 0 && tele == 0:
				tele = s.Clock - woke
			case e.K == EvRing && e.T == 1 && rang == 0:
				rang = s.Clock - woke
			case e.K == EvCamp && e.T == CampSleep:
				slept = s.Clock - woke
			}
		}
	}
	if tele != Ticks(ClockRingEvery-ClockTelegraph) || rang != Ticks(ClockRingEvery) || slept != Ticks(ClockAwake) {
		t.Errorf("telegraph at %d, ring at %d, asleep at %d ticks after waking", tele, rang, slept)
	}
	want := ClockRingDmg * clock.Grow
	if !near(hp[0]-s.Heroes[0].HP, want) || !near(hp[1]-s.Heroes[1].HP, want) || s.Heroes[2].HP != hp[2] {
		t.Errorf("ring damage %v / %v / %v, want %v / %v / 0", hp[0]-s.Heroes[0].HP, hp[1]-s.Heroes[1].HP, hp[2]-s.Heroes[2].HP, want, want)
	}
	if clock.HP != clock.MaxHP || clock.Body.WarpN() != warp || s.Camps[campClockS].Awake {
		t.Errorf("asleep: HP %v/%v warp %d (was %d)", clock.HP, clock.MaxHP, clock.Body.WarpN(), warp)
	}
	if s.control(&clock.Core, Status{Kind: SKStun, Class: kit.ClassControl, Left: 60}) || s.slowable(&clock.Core) || movable(&clock.Core) {
		t.Error("control, a slow or a displacement lands on the clock")
	}
	clock.St.add(Status{Kind: SKMark, Left: 60, Mag: 0.25})
	before := clock.HP
	s.queueHit(Hit{From: HeroID(0), Seat: 0, Team: world.TeamBlue, To: clock.ID, Dmg: 100})
	s.resolveHits()
	if !near(before-clock.HP, 125) {
		t.Errorf("a marked clock took %v of 100", before-clock.HP)
	}
}

// s0clock is the 南 clock's spot.
func s0clock() world.Pt { return world.Get().Camps[campClockS].Spots[0] }

// TestCreaturesMinionsAndBuildingsIgnoreEachOther: an awake mug put
// beside an enemy minion and in a building's range is never their target,
// and creatures go only for 社畜.
func TestCreaturesMinionsAndBuildingsIgnoreEachOther(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, campMugs, 0, 40))
	mug := s.member(campMugs, 0)
	s.campHurt(mug, 0)
	w := world.Get()
	b := w.Buildings[0]
	spot := s.Space.PlaceNear(world.LayerWalk, mug.Body.Foot(), px(boxCentre(b.Box), 0, 0), w.Respawn[world.TeamBlue])
	s.Tick++
	s.Space.Place(&mug.Body, spot, mug.Body.Pos(), s.Tick)
	id := s.AddMinion(world.TeamRed, b.Lane, world.KindDispatch, spot)
	m := &s.Minions[s.minionAt(id)]
	if got := s.minionTarget(m); got == mug.ID {
		t.Error("a minion went for a creature")
	}
	for i := range s.Bldg {
		if got := s.bldgTarget(i); got == mug.ID {
			t.Errorf("building %d went for a creature", i)
		}
	}
	if got := s.creatureTarget(mug); got != 0 && s.heroOf(got) == nil {
		t.Errorf("a creature went for %d", got)
	}
}
