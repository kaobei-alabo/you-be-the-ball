package sim

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The camp rules of map.md section 6 and architecture 4.11, with the
// exact numbers: when camps appear and come back, how long they wait, the
// idle-camp aim rule, and the whole-number XP table.

// Camp indexes (world.Camps order: twins adjacent, blue first).
const (
	campCopier = 0 // 通宵影印室 (blue's half)
	campMugs   = 2 // 慣老闆茶水間
	campMeet   = 4 // 大會議室
	campClockS = 6 // 南夜市廣場's clock (blue's half)
	campClockN = 7 // 北夜市廣場's clock (red's half)
)

// campScene is a fight whose clock starts at start (1:00 or later, so the
// camps appear on the first step), with these picks and seat i put at
// spots[i] after the camps are up. An odd cast gets a 秘書 at her respawn.
func campScene(t testing.TB, start kit.Sec, picks []kit.CharID, spots ...world.Pt) *State {
	t.Helper()
	if len(picks)%2 == 1 {
		picks = append(append([]kit.CharID(nil), picks...), kit.CharSecretary)
	}
	s := fightT(t, start, picks...)
	stepT(t, s, [6]Keys{})
	for i, p := range spots {
		put(t, s, i, p)
	}
	return s
}

// byHome is the point dx px east and dy px south of camp c's home.
func byHome(c int, dx, dy float64) world.Pt { return px(world.Get().Camps[c].Home, dx, dy) }

// inArea is byHome, failing t unless the point is free for a 社畜 and in
// camp c's area.
func inArea(t testing.TB, c int, dx, dy float64) world.Pt {
	t.Helper()
	p := byHome(c, dx, dy)
	if !world.Get().Masks[world.LayerWalk].FreeBox(heroFoot.Box(p)) || !world.Get().InCampArea(c, p) {
		t.Fatalf("camp %d: (%v, %v) from home is not free ground in its area", c, dx, dy)
	}
	return p
}

// outside is a free point for a 社畜 outside camp c's area whose distance
// to from is between lo and hi px (the first found on a fixed scan, in
// whole pixels), failing t if there is none.
func outside(t testing.TB, c int, from world.Pt, lo, hi float64) world.Pt {
	t.Helper()
	w := world.Get()
	return ringPt(t, from, lo, hi, func(p world.Pt) bool { return !w.InCampArea(c, p) })
}

// ringPt is the first free point for a 社畜 lo to hi px from c (in whole
// pixels) that ok accepts, on a fixed scan; it fails t if there is none.
func ringPt(t testing.TB, c world.Pt, lo, hi float64, ok func(world.Pt) bool) world.Pt {
	t.Helper()
	w := world.Get()
	for r := lo; r <= hi; r += 4 {
		for k := range 64 {
			a := float64(k) * math.Pi / 32
			p := px(c, r*math.Cos(a), r*math.Sin(a))
			p = world.Pt{X: p.X / world.Sub * world.Sub, Y: p.Y / world.Sub * world.Sub}
			if d := world.DistPx(p, c); d >= lo && d <= hi && w.Masks[world.LayerWalk].FreeBox(heroFoot.Box(p)) && ok(p) {
				return p
			}
		}
	}
	t.Fatalf("no free point %v-%v px from %v", lo, hi, c)
	return world.Pt{}
}

// home is camp c's home.
func home(c int) world.Pt { return world.Get().Camps[c].Home }

// grow is the camp growth factor at clock sec seconds.
func grow(sec float64) float64 { return 1 + CampGrowth*sec/60 }

// TestCampsAppearAtOne: no creature stands before 1:00; at 1:00 all 16
// appear on their spots, whole, grown by 6%, with one EvCamp CampUp per
// camp, and the solid ones have their boxes on.
func TestCampsAppearAtOne(t *testing.T) {
	s := fightT(t, 59, sal, itn)
	for s.Clock < Ticks(CampFirst)-1 {
		stepT(t, s, [6]Keys{})
		for i := range s.Creatures {
			if s.Creatures[i].Body.Live() {
				t.Fatalf("clock %d: creature %d is up before 1:00", s.Clock, s.Creatures[i].ID)
			}
		}
	}
	evs := stepT(t, s, [6]Keys{})
	if s.Clock != Ticks(CampFirst) {
		t.Fatalf("clock %d", s.Clock)
	}
	if n := len(of(evs, EvCamp)); n != 8 {
		t.Errorf("%d EvCamp, want 8", n)
	}
	w := world.Get()
	n := 0
	for c := range w.Camps {
		for m, k := range w.Camps[c].Members {
			cr := s.member(c, m)
			n++
			if !cr.Body.Live() || cr.Body.Pos() != w.Camps[c].Spots[m] || cr.BK != k || cr.ID != CreatureID(c, m) {
				t.Errorf("camp %d member %d: live %v at %v kind %d id %d", c, m, cr.Body.Live(), cr.Body.Pos(), cr.BK, cr.ID)
			}
			if want := creatureStats[k].HP * grow(60); !near(cr.HP, want) || !near(cr.MaxHP, want) {
				t.Errorf("camp %d member %d: HP %v of %v, want %v", c, m, cr.HP, cr.MaxHP, want)
			}
			if world.FixedKind(k) && s.Space.Free(world.LayerWalk, heroFoot, cr.Body.Pos()) {
				t.Errorf("camp %d member %d: a 社畜 could stand on the kind %d's spot", c, m, k)
			}
		}
	}
	if n != 16 {
		t.Errorf("%d creatures, want 16", n)
	}
}

// TestCampsGrowWithTheClock: a camp appearing at 10:00 (on the fight's
// first tick, 1/60 s after) has +60% HP and damage (the minions' 6% a
// minute), fixed when it appears.
func TestCampsGrowWithTheClock(t *testing.T) {
	s := campScene(t, 600, []kit.CharID{sal, itn})
	cr := s.member(campCopier, 0)
	g := grow(600 + 1.0/TPS)
	if !near(cr.HP, 1000*g) || !near(cr.Grow, g) {
		t.Fatalf("copier at 10:00: HP %v grow %v", cr.HP, cr.Grow)
	}
	hold(t, s, [6]Keys{}, 60*TPS)
	if !near(cr.Grow, g) {
		t.Errorf("the growth changed while it stood: %v", cr.Grow)
	}
}

// killCreature brings creature cr to 0 by seat's hand (a test set-up,
// through the rules' own death step).
func killCreature(s *State, cr *Creature, seat int) {
	cr.HP = 0
	s.dead = append(s.dead, death{id: cr.ID, by: HeroID(seat)})
	s.deaths()
	s.takeEvents()
}

// TestCampRespawnTimes: a camp comes back 75 s after its last creature
// died (not its first), the clocks 90 s; nobody stands in the way.
func TestCampRespawnTimes(t *testing.T) {
	for _, c := range []struct {
		camp int
		wait kit.Sec
	}{{campCopier, 75}, {campMugs, 75}, {campMeet, 75}, {campClockS, 90}, {campClockN, 90}} {
		s := campScene(t, 60, []kit.CharID{sal, itn})
		members := len(world.Get().Camps[c.camp].Members)
		for m := range members {
			if m == members-1 {
				hold(t, s, [6]Keys{}, 2*TPS) // the last one dies 2 s after the others
			}
			killCreature(s, s.member(c.camp, m), 0)
		}
		died := s.Clock
		if s.Camps[c.camp].Up || s.Camps[c.camp].Next != died+Ticks(c.wait) {
			t.Fatalf("camp %d: up %v next %d, want %d", c.camp, s.Camps[c.camp].Up, s.Camps[c.camp].Next, died+Ticks(c.wait))
		}
		stepTo(t, s, [6]Keys{}, int(Ticks(c.wait))+2, func() bool { return s.Camps[c.camp].Up })
		if s.Clock != died+Ticks(c.wait) {
			t.Errorf("camp %d came back at clock %d, want %d", c.camp, s.Clock, died+Ticks(c.wait))
		}
	}
}

// TestCampWaitsForA社畜InItsArea: at its respawn time a camp waits while
// a 社畜 stands anywhere in its area (an alley of it too), and appears on
// the first tick after it leaves; a 社畜 just outside the area does not
// hold it.
func TestCampWaitsForA社畜InItsArea(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn})
	killCreature(s, s.member(campCopier, 0), 0)
	put(t, s, 0, inArea(t, campCopier, 0, 60))
	s.Camps[campCopier].Next = s.Clock + 1
	hold(t, s, [6]Keys{}, 3*TPS)
	if s.Camps[campCopier].Up {
		t.Fatal("the copier appeared with a 社畜 in its area")
	}
	put(t, s, 0, outside(t, campCopier, home(campCopier), 150, 220))
	evs := stepT(t, s, [6]Keys{})
	if !s.Camps[campCopier].Up || len(of(evs, EvCamp)) != 1 {
		t.Fatal("the copier did not appear once its area was empty")
	}
}

// TestCampWaitsForAFootOnItsSpot: a camp also waits while any foot is on
// a member's spot, a 董事長立牌's included (it is no 社畜, so only this rule
// holds it): a solid creature must never appear on top of anything.
func TestCampWaitsForAFootOnItsSpot(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sec, itn})
	killCreature(s, s.member(campCopier, 0), 0)
	d := &s.Decoy[world.TeamBlue]
	d.ID, d.Kind, d.BK, d.Team, d.HP, d.MaxHP, d.Left = DecoyID(world.TeamBlue), UnitDecoy, world.KindDecoy, world.TeamBlue, 100, 100, 99999
	spot := world.Get().Camps[campCopier].Home
	s.Tick++
	s.Space.Spawn(&d.Body, world.KindDecoy, world.LayerWalk, px(spot, 16, 10), s.Tick)
	s.Camps[campCopier].Next = s.Clock + 1
	hold(t, s, [6]Keys{}, 2*TPS)
	if s.Camps[campCopier].Up {
		t.Fatal("the copier appeared on a standing decoy")
	}
	s.dropDecoy(d)
	stepT(t, s, [6]Keys{})
	if !s.Camps[campCopier].Up {
		t.Fatal("the copier did not appear once its spot was clear")
	}
}

// TestIdleCampAimRule: a normal attack takes a creature of an idle camp
// only from inside its area; from outside it, in reach, nothing; an enemy
// minion in reach is taken first even inside; once the camp is awake it
// is a target from anywhere. Enemy-aimed abilities follow the same rule,
// and an "enemy 社畜" row never takes a creature. (No lane point is
// within 156 px of a camp home: map.md puts them 144-192 px from the band
// edge, so the reaches here are long enough to cross that.)
func TestIdleCampAimRule(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{mkt, itn})
	cop := s.member(campCopier, 0)
	out := outside(t, campCopier, home(campCopier), 150, 200)
	in := inArea(t, campCopier, 0, 60)
	if id := s.attackTarget(world.TeamBlue, out, 210); id != 0 {
		t.Errorf("from outside the area an attack took %d", id)
	}
	if id := s.attackTarget(world.TeamBlue, in, 150); id != cop.ID {
		t.Errorf("from inside the area an attack took %d, want the copier", id)
	}
	put(t, s, 0, out)
	if id := s.abilityTarget(&s.Heroes[0], &kit.Get(mkt).Ab[0]); id != 0 { // 觸及率 (210 px), from the lane
		t.Errorf("觸及率 from outside took %d", id)
	}
	put(t, s, 0, in)
	if id := s.abilityTarget(&s.Heroes[0], &kit.Get(mkt).Ab[0]); id != cop.ID {
		t.Errorf("觸及率 from inside took %d, want the copier", id)
	}
	if id := s.abilityTarget(&s.Heroes[0], &kit.Get(aud).Ab[0]); id != 0 { // 列管: "enemy 社畜"
		t.Errorf("列管 took %d", id)
	}
	m := s.AddMinion(world.TeamRed, world.LaneTop, world.KindDispatch, world.Get().Lanes[world.LaneTop].Offset(600, 0))
	mp := s.Minions[s.minionAt(m)].Body.Pos()
	if id := s.attackTarget(world.TeamBlue, in, world.DistPx(in, mp)+1); id != m {
		t.Errorf("with an enemy minion in reach an attack took %d, want the minion %d", id, m)
	}
	s.campHurt(cop, 0)
	if id := s.attackTarget(world.TeamBlue, out, 210); id != cop.ID {
		t.Errorf("an awake copier from outside: took %d", id)
	}
}

// TestAreasWakeIdleCamps: 爆紅 cast from outside the copier's area at an
// enemy 社畜 standing in it jumps on to the idle copier, hits it and wakes
// the camp on the caster (map.md: area effects and 爆紅 jumps that touch
// an idle creature still hit it).
func TestAreasWakeIdleCamps(t *testing.T) {
	foe := inArea(t, campCopier, 0, 60)
	me := outside(t, campCopier, foe, 120, 165)
	s := campScene(t, 60, []kit.CharID{mkt, itn}, me, foe)
	levelT(s, 0, 3)
	cop := s.member(campCopier, 0)
	before := cop.HP
	evs := cast0(t, s, 0, 2)
	evs = append(evs, waitT(t, s, 2)...)
	if cop.HP >= before || !s.Camps[campCopier].Awake || s.Camps[campCopier].Target != HeroID(0) {
		t.Fatalf("copier HP %v (was %v), awake %v target %d; chains %v", cop.HP, before, s.Camps[campCopier].Awake,
			s.Camps[campCopier].Target, of(evs, EvChain))
	}
}

// TestCampXPTable: the whole-number XP of every creature in every format,
// architecture 4.11's table exactly.
func TestCampXPTable(t *testing.T) {
	want := map[world.BodyKind][3]int{ // 1v1, 2v2, 3v3
		world.KindCopier: {14, 28, 42},
		world.KindMug:    {4, 9, 13},
		world.KindBoard:  {24, 48, 72},
		world.KindNote:   {4, 8, 12},
		world.KindClock:  {30, 60, 90},
	}
	for k, w := range want {
		for f, seats := range []int{2, 4, 6} {
			if got := campXP(k, seats); got != w[f] {
				t.Errorf("kind %d, %d seats: %d XP, want %d", k, seats, got, w[f])
			}
		}
	}
}

// TestCampXPIsShared: a creature's XP goes to the killer's team within
// 220 px (300 for the clock), split evenly; an enemy 社畜 beside it and a
// teammate farther away get nothing; nobody's kill gives nothing.
func TestCampXPIsShared(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn, gen, svc},
		inArea(t, campCopier, 0, 60), inArea(t, campCopier, -40, 60), inArea(t, campCopier, 30, 60))
	xp := func() [4]float64 { return [4]float64{s.Heroes[0].XP, s.Heroes[1].XP, s.Heroes[2].XP, s.Heroes[3].XP} }
	gained := func(was [4]float64) [4]float64 {
		now := xp()
		return [4]float64{now[0] - was[0], now[1] - was[1], now[2] - was[2], now[3] - was[3]}
	}
	was := xp()
	killCreature(s, s.member(campCopier, 0), 0)
	if g := gained(was); !near(g[0], 14) || !near(g[2], 14) || g[1] != 0 || g[3] != 0 {
		t.Errorf("2v2 copier: XP gained %v, want 14 / 0 / 14 / 0", g)
	}
	mug := s.member(campMugs, 0)
	put(t, s, 0, px(mug.Body.Pos(), 0, 30))
	put(t, s, 2, ringPt(t, mug.Body.Pos(), 230, 300, func(world.Pt) bool { return true }))
	was = xp()
	killCreature(s, mug, 0)
	if g := gained(was); !near(g[0], 9) || g[2] != 0 {
		t.Errorf("2v2 mug with the teammate 230+ px away: %v, want 9 / 0", g)
	}
	clock := s.member(campClockS, 0)
	put(t, s, 0, ringPt(t, clock.Body.Pos(), 270, 280, func(world.Pt) bool { return true }))
	put(t, s, 2, ringPt(t, clock.Body.Pos(), 290, 299, func(world.Pt) bool { return true }))
	was = xp()
	killCreature(s, clock, 2)
	if g := gained(was); !near(g[0], 30) || !near(g[2], 30) {
		t.Errorf("2v2 clock with both 270-299 px away: %v, want 30 each", g)
	}
	was = xp()
	other := s.member(campMugs, 1)
	other.HP = 0
	s.dead = append(s.dead, death{id: other.ID, by: CreatureID(campMugs, 2)})
	s.deaths()
	if g := gained(was); g != ([4]float64{}) {
		t.Errorf("a creature nobody killed gave XP %v", g)
	}
}
