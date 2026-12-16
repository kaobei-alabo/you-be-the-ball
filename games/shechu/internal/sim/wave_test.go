package sim

import (
	"fmt"
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The wave tests (architecture 4.9, 8.1, 4.15; map.md sections 5 and 9).

// cast6 is six different 社畜 for the wave tests (nobody fights in them).
var cast6 = []kit.CharID{kit.CharSales, kit.CharIntern, kit.CharService, kit.CharGeneral, kit.CharMarketing, kit.CharLegal}

// twins6 gives each pair of twin seats (2k blue, 2k+1 red) the same 社畜,
// so an idle map can be compared with its half-turn exactly (only sim
// allows a 社畜 twice; the rules never do).
var twins6 = []kit.CharID{kit.CharSales, kit.CharSales, kit.CharService, kit.CharService, kit.CharGeneral, kit.CharGeneral}

// idleT is a match of n seats, the fight on, nobody pressing anything;
// cfg.Picks defaults to cast6.
func idleT(t testing.TB, n int, cfg Config) *State {
	t.Helper()
	if cfg.Picks == nil {
		cfg.Picks = cast6[:n]
	}
	cfg.Seats, cfg.Team = n, alternate(n)
	s := New(cfg)
	toFight(t, s)
	return s
}

// laneOf counts team t's live minions on lane by kind.
func laneOf(s *State, t world.Team, lane int8) (dispatch, temp int) {
	for i := range s.Minions {
		if m := &s.Minions[i]; m.Team == t && m.Lane == lane {
			if m.BK == world.KindDispatch {
				dispatch++
			} else {
				temp++
			}
		}
	}
	return dispatch, temp
}

// TestWaveTiming: the first wave leaves at 0:10, then one every 20 s (14 s
// with 節奏 加班), from both 總公司 down all three lanes at the same tick:
// 2 派遣人員 and 1 工讀生 on each, at the world's wave slots, with the
// +6% a minute growth of the clock they leave at.
func TestWaveTiming(t *testing.T) {
	for _, tc := range []struct {
		name   string
		period kit.Sec
		start  kit.Sec
	}{
		{"標準", 0, 0}, {"標準", WavePeriodStd, 0}, {"加班", WavePeriodFast, 0}, {"14:00", WavePeriodStd, 14 * 60},
	} {
		s := idleT(t, 2, Config{Seed: 1, WavePeriod: tc.period, StartAt: tc.start})
		period := tc.period
		if period == 0 {
			period = WavePeriodStd
		}
		var at []int32
		for s.Clock < Ticks(tc.start)+Ticks(FirstWave)+3*Ticks(period) {
			if es := of(stepT(t, s, [6]Keys{}), EvWave); len(es) > 0 {
				at = append(at, s.Clock-Ticks(tc.start))
				if len(at) == 1 {
					checkFirstWave(t, tc.name, s)
				}
			}
		}
		// From 14:00 too the waves keep to the match clock: 14:10, 14:30 …
		want := []int32{Ticks(FirstWave), Ticks(FirstWave) + Ticks(period), Ticks(FirstWave) + 2*Ticks(period), Ticks(FirstWave) + 3*Ticks(period)}
		if fmt.Sprint(at) != fmt.Sprint(want) {
			t.Errorf("%s from %v: waves at %v ticks, want %v", tc.name, tc.start, at, want)
		}
	}
}

// checkFirstWave: the wave just spawned is 2 + 1 a lane a team, on its
// slots, grown for the clock.
func checkFirstWave(t *testing.T, name string, s *State) {
	t.Helper()
	if len(s.Minions) != 18 {
		t.Fatalf("%s: %d minions in the first wave, want 18", name, len(s.Minions))
	}
	for i := range s.Minions {
		m := &s.Minions[i]
		slot := int(m.Spawn % 3)
		want := WaveSlots()[m.Team][m.Lane][slot]
		if m.BK != minionFormation[slot] || world.DistPx(m.Body.Pos(), want) > 1.5 || !near(m.Grow, s.MinionGrow()) ||
			!near(m.MaxHP, minionStats[m.BK].HP*m.Grow) {
			t.Errorf("%s: minion %d kind %d at %v (slot %v), grow %v HP %v", name, m.ID, m.BK, m.Body.Pos(), want, m.Grow, m.MaxHP)
		}
	}
	if g := s.MinionGrow(); s.Clock == Ticks(FirstWave) && !near(g, 1+MinionGrowth/6) {
		t.Errorf("%s: growth at 0:10 is %v", name, g)
	}
}

// TestWaveCap: a team at 9 alive on a lane gets nothing there; at 8 only
// the first 派遣人員; at 7 both 派遣人員 and no 工讀生. The other team and
// the other lanes get their whole wave.
func TestWaveCap(t *testing.T) {
	for _, tc := range []struct{ alive, dispatch, temp int }{{9, 0, 0}, {8, 1, 0}, {7, 2, 0}, {6, 2, 1}} {
		s := idleT(t, 2, Config{Seed: 1})
		l := &world.Get().Lanes[world.LaneTop]
		for k := range tc.alive { // standing in the lane near the blue base, out of every fight
			s.AddMinion(world.TeamBlue, world.LaneTop, world.KindTemp, l.Offset(300+float64(k)*30, 0))
		}
		before := len(s.Minions)
		for s.Clock < Ticks(FirstWave) {
			stepT(t, s, [6]Keys{})
		}
		d, tp := laneOf(s, world.TeamBlue, world.LaneTop)
		if d != tc.dispatch || tp != tc.alive+tc.temp {
			t.Errorf("%d alive: the wave added %d 派遣人員 and %d 工讀生, want %d and %d", tc.alive, d, tp-tc.alive, tc.dispatch, tc.temp)
		}
		if got := len(s.Minions) - before; got != 15+tc.dispatch+tc.temp {
			t.Errorf("%d alive: %d minions left in all, want %d", tc.alive, got, 15+tc.dispatch+tc.temp)
		}
		if n := s.MinionsOn(world.TeamBlue, world.LaneTop); n > MinionCap {
			t.Errorf("%d alive on a lane", n)
		}
	}
}

// TestFirstContact: with nobody moving, the waves meet on 宵夜街: on 中路
// at about 0:33 at 宵夜圓環, on 上路 and 下路 at about 0:36 at the arches
// (map.md section 5, counted from the door: the 工讀生 walks from d = 100,
// 1380 px and 1548 px at 60 px/s), the 工讀生 throwing no later than the
// 派遣人員's first swing. Within contactSlack: map.md counts from the
// 工讀生's spot, but the 派遣人員 lead 28 px ahead of it (architecture 0,
// item 21), and the 40 px look-ahead cuts a little off each bend (中路 has
// six), so 中路 meets about 1.4 s early and the side lanes about 1 s early.
func TestFirstContact(t *testing.T) {
	s := idleT(t, 2, Config{Seed: 1})
	var shot, melee [3]float64
	for s.Clock < 45*TPS {
		for _, e := range stepT(t, s, [6]Keys{}) {
			i := s.minionAt(e.A)
			if i < 0 || s.Minions[i].Team != world.TeamBlue {
				continue
			}
			l := s.Minions[i].Lane
			switch {
			case e.K == EvShot && shot[l] == 0:
				shot[l] = float64(s.Clock) / TPS
			case e.K == EvHit && HitKind(e.T) == HitMinion && s.Minions[i].BK == world.KindDispatch && melee[l] == 0:
				melee[l] = float64(s.Clock) / TPS
				if p := s.Minions[i].Body.Pos(); !onNightMarket(p) {
					t.Errorf("lane %d: the 派遣人員 met at %v, not on 宵夜街", l, p)
				}
			}
		}
	}
	t.Logf("first throw %v s, first swing %v s (上 中 下)", shot, melee)
	for l, want := range [3]float64{35.8, 33, 35.8} {
		if math.Abs(melee[l]-want) > contactSlack || shot[l] == 0 || shot[l] > melee[l] {
			t.Errorf("lane %d: first throw at %.2f s and first swing at %.2f s, want about %.0f", l, shot[l], melee[l], want)
		}
	}
}

// contactSlack is how far from map.md's first contact times the waves may
// meet, in s.
const contactSlack = 2.25

// onNightMarket is whether p is within 120 px of 宵夜街's line, the
// diagonal from 北口 (736,176) to 南口 (1824,1264).
func onNightMarket(p world.Pt) bool {
	x, y := p.PxF()
	return math.Abs((x-736)-(y-176))/math.Sqrt2 <= 120
}

// TestNobodyMoves: a 3v3 in which nobody presses a key for 20 game minutes
// (2 under -short): every lane holds at 宵夜街 by itself. The waves meet
// there and wipe each other; no minion gets more than holdPx past the
// middle of its lane, no building loses any health, and the state is
// exactly point-symmetric every 30 ticks (every minion, building and
// 社畜 the half-turn of its twin; architecture 4.15). Minions also never
// leave their band: CheckSolid after every tick, and every foot clear of
// every building box and within the band of its lane line.
func TestNobodyMoves(t *testing.T) {
	minutes := 20
	if testing.Short() {
		minutes = 2
	}
	// holdPx: the fronts sway with each wave, but stay short of every
	// 營業所's fire (the nearest is 648 − 200 = 448 px past the middle along
	// its lane; map.md section 4).
	const holdPx = 420
	s := idleT(t, 6, Config{Seed: 1, Picks: twins6})
	deaths := 0
	var most [2][3]float64
	for s.Clock < int32(minutes)*60*TPS {
		deaths += len(of(stepT(t, s, [6]Keys{}), EvDeath))
		if s.Clock%30 != 0 {
			continue
		}
		if err := mirrored6(s); err != "" {
			t.Fatalf("clock %d: %s", s.Clock, err)
		}
		checkBands(t, s)
		for i := range s.Minions {
			m := &s.Minions[i]
			ln := fwdLane(m)
			d, _ := ln.Project(fwd(m.Team, m.Body.Pos()))
			most[m.Team][m.Lane] = max(most[m.Team][m.Lane], d-ln.Len/2)
			if d-ln.Len/2 > holdPx {
				t.Fatalf("clock %d: minion %d of team %d is %.0f px past the middle of lane %d", s.Clock, m.ID, m.Team, d-ln.Len/2, m.Lane)
			}
		}
		for i := range s.Bldg {
			if b := &s.Bldg[i]; b.HP != b.MaxHP {
				t.Fatalf("clock %d: %s took damage (%v of %v)", s.Clock, world.Get().Buildings[i].Name, b.HP, b.MaxHP)
			}
		}
	}
	t.Logf("%d min: %d minion deaths, %d standing; farthest past the middle (px, team by lane) %.0f", minutes, deaths, len(s.Minions), most)
	if deaths == 0 || s.Phase != PhaseFight && minutes < 20 {
		t.Errorf("%d deaths, phase %d", deaths, s.Phase)
	}
}

// mirrored6 is what breaks the point symmetry of s (seats 2k and 2k+1
// twins), or "".
func mirrored6(s *State) string {
	for k := 0; k+1 < s.NHeroes; k += 2 {
		a, b := &s.Heroes[k], &s.Heroes[k+1]
		if a.Body.Pos().Mirror() != b.Body.Pos() || a.HP != b.HP || a.XP != b.XP {
			return fmt.Sprintf("seats %d and %d", k, k+1)
		}
	}
	if len(s.Minions)%2 != 0 {
		return fmt.Sprintf("%d minions", len(s.Minions))
	}
	for i := 0; i < len(s.Minions); i += 2 {
		a, b := &s.Minions[i], &s.Minions[i+1]
		if a.ID^1 != b.ID || a.Body.Pos().Mirror() != b.Body.Pos() || a.HP != b.HP || twinID(a.Target) != b.Target {
			return fmt.Sprintf("minions %d and %d: %v HP %v / %v HP %v", a.ID, b.ID, a.Body.Pos(), a.HP, b.Body.Pos(), b.HP)
		}
	}
	for i := range world.NBuildings {
		if a, b := &s.Bldg[i], &s.Bldg[i+world.NBuildings]; a.HP != b.HP || a.Locked != b.Locked || twinID(a.Target) != b.Target {
			return fmt.Sprintf("buildings %d and %d", i, i+world.NBuildings)
		}
	}
	return ""
}

// twinID is the id of the twin of unit id under 輪流 teams: a minion's
// pair partner, the other team's building, the next or previous seat; 0
// (no target) for 0.
func twinID(id UnitID) UnitID {
	switch {
	case id == 0:
		return 0
	case id >= IDMinion:
		return id ^ 1
	case id >= IDBuilding && id < IDBuilding+2*world.NBuildings:
		return IDBuilding + (id-IDBuilding+world.NBuildings)%(2*world.NBuildings)
	case id >= IDHero && id < IDHero+MaxSeats:
		return IDHero + ((id - IDHero) ^ 1)
	}
	return id
}

// checkBands fails t on a minion whose foot overlaps a building box (the
// boxes themselves, apart from the masks) or that stands farther from its
// lane line than the band, the base plazas and 宵夜圓環 allow.
func checkBands(t testing.TB, s *State) {
	t.Helper()
	w := world.Get()
	for i := range s.Minions {
		m := &s.Minions[i]
		fb := world.FootOf(m.BK).Box(m.Body.Pos())
		for j := range w.Buildings {
			if b := w.Buildings[j].Box; fb.X0 < b.X1 && b.X0 < fb.X1 && fb.Y0 < b.Y1 && b.Y0 < fb.Y1 {
				t.Fatalf("tick %d: minion %d at %v stands in %s", s.Tick, m.ID, m.Body.Pos(), w.Buildings[j].Name)
			}
		}
		if _, off := w.Lanes[m.Lane].Project(m.Body.Pos()); math.Abs(off) > world.LaneHalfW && !onPlaza(m.Body.Pos()) {
			t.Fatalf("tick %d: minion %d at %v is %.1f px off lane %d", s.Tick, m.ID, m.Body.Pos(), off, m.Lane)
		}
	}
}

// onPlaza is whether p is on a base plaza or 宵夜圓環, where the MinionLane
// mask is wider than the lane bands (architecture 3.2).
func onPlaza(p world.Pt) bool {
	k := world.Get().ShapeAt(p)
	return k >= 0 && (world.Get().Shapes[k].Kind == world.ShapePlaza || world.Get().Shapes[k].Kind == world.ShapeMarketPlaza ||
		world.Get().Shapes[k].Kind == world.ShapeRoundabout)
}

// TestAPushedLaneSwingsBack: in a 3v3, red's 上路 waves are wiped as they
// leave for a minute, so blue's waves walk on into the red 營業所's fire;
// once red's waves come again the tower and they push the lane back to
// 宵夜街 within a few waves, and the tower stands (map.md sections 5 and
// 9).
func TestAPushedLaneSwingsBack(t *testing.T) {
	s := idleT(t, 6, Config{Seed: 1})
	office := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneTop)
	ln := &world.Get().Lanes[world.LaneTop]
	front := func() float64 { // the farthest blue minion on 上路, px from the blue end
		f := 0.0
		for i := range s.Minions {
			if m := &s.Minions[i]; m.Team == world.TeamBlue && m.Lane == world.LaneTop {
				d, _ := ln.Project(m.Body.Pos())
				f = max(f, d)
			}
		}
		return f
	}
	pushed := 0.0
	for s.Clock < 110*TPS {
		if s.Clock >= 50*TPS {
			for i := range s.Minions {
				if m := &s.Minions[i]; m.Team == world.TeamRed && m.Lane == world.LaneTop {
					s.queueHit(Hit{Seat: -1, Team: world.TeamBlue, To: m.ID, Dmg: 1e9})
				}
			}
		}
		stepT(t, s, [6]Keys{})
		pushed = max(pushed, front())
	}
	if hp := s.Bldg[office].HP; pushed < ln.Len-1000-200 || hp >= s.Bldg[office].MaxHP {
		t.Fatalf("the push reached %.0f px and the 營業所 has %.0f HP: the lane was not pushed", pushed, hp)
	}
	back := 0.0
	for s.Clock < 210*TPS {
		stepT(t, s, [6]Keys{})
		back = front()
	}
	t.Logf("pushed to %.0f px (the 營業所 at %.0f HP), back to %.0f px of %.0f", pushed, s.Bldg[office].HP, back, ln.Len)
	if back > ln.Len/2+320 || s.Bldg[office].Fallen {
		t.Errorf("100 s after red's waves came again blue's front is at %.0f px (the middle is %.0f); fallen %v", back, ln.Len/2, s.Bldg[office].Fallen)
	}
}

// TestMinionTargets: the lane rule's order and limits, on a quiet map: the
// next enemy building of the lane with nobody near; an enemy 社畜 near the
// line before it; a nearer enemy minion before that; a unit it fights is
// kept only while in reach; the 分公司 once the 營業所 has fallen.
func TestMinionTargets(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	ln := &world.Get().Lanes[world.LaneMid]
	d := ln.Len/2 - 100
	at := ln.Offset(d, 0)
	m := addMinionT(t, s, world.TeamBlue, world.KindDispatch, at, 0)
	office := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneMid)
	if got := s.minionTarget(m); got != BldgID(office) {
		t.Errorf("alone: target %d, want the red 中路 營業所 %d", got, BldgID(office))
	}
	put(t, s, 1, px(at, 0, -60))
	if got := s.minionTarget(m); got != HeroID(1) {
		t.Errorf("a 社畜 near: target %d", got)
	}
	foe := addMinionT(t, s, world.TeamRed, world.KindDispatch, ln.Offset(d+40, 10), 0).ID
	m = &s.Minions[s.minionAt(m.ID)] // the append may have moved it
	if got := s.minionTarget(m); got != foe {
		t.Errorf("a nearer minion: target %d, want %d", got, foe)
	}
	m.Target = HeroID(1) // 60 px away, out of a 派遣人員's 30 px reach
	if got := s.minionTarget(m); got != foe {
		t.Errorf("kept a target out of reach: %d", got)
	}
	put(t, s, 1, px(at, 0, 200)) // out of the corridor
	m.Target = 0
	s.Minions[s.minionAt(foe)].HP = 0
	if got := s.minionTarget(m); got != BldgID(office) {
		t.Errorf("the 社畜 left the corridor: target %d", got)
	}
	s.Bldg[office].HP, s.Bldg[office].Fallen = 0, true
	s.Bldg[office+1].Locked = false
	if got := s.minionTarget(m); got != BldgID(office+1) {
		t.Errorf("營業所 fallen: target %d, want the 分公司 %d", got, BldgID(office+1))
	}
}

// TestMinionsWalkToTheHQ: with red's 上路 營業所 and 分公司 down, red's 上路
// waves wiped as they leave and the red 社畜 去開會 (so the minions have
// only the building to go for), blue's 上路 waves walk the whole lane to
// the red 總公司 and strike its box from the plaza, never entering it or
// any building box (checked every tick), never leaving the band.
func TestMinionsWalkToTheHQ(t *testing.T) {
	s := idleT(t, 2, Config{Seed: 1})
	s.Away(1)
	for _, tier := range []world.Tier{world.TierOffice, world.TierBranch} {
		i := bldgOf(t, world.TeamRed, tier, world.LaneTop)
		s.Bldg[i].HP, s.Bldg[i].Fallen = 0, true
	}
	hq := BldgID(world.HQ(world.TeamRed))
	hits := 0
	for s.Clock < 90*TPS && hits < 10 && s.Phase == PhaseFight {
		s.Heroes[1].AwayFor = 0 // the scene's meeting never runs long enough to forfeit
		for i := range s.Minions {
			if m := &s.Minions[i]; m.Team == world.TeamRed && m.Lane == world.LaneTop {
				s.queueHit(Hit{Seat: -1, Team: world.TeamBlue, To: m.ID, Dmg: 1e9})
			}
		}
		for _, e := range stepT(t, s, [6]Keys{}) {
			if e.K == EvHit && e.B == hq && s.minionAt(e.A) >= 0 {
				hits++
			}
		}
		checkBands(t, s)
	}
	if hits < 10 {
		t.Fatalf("by %.0f s the minions struck the red 總公司 %d times", float64(s.Clock)/TPS, hits)
	}
	t.Logf("the 總公司 struck %d times by %.1f s", hits, float64(s.Clock)/TPS)
}

// TestMeleeMinionsSkipWhatTheyCannotReach: a 社畜 in the mouth of 外送弄,
// 106 px off 中路's line (within the 140 px corridor, past the band's 68 px
// plus a 派遣人員's 30 px reach), is a 工讀生's target but not a 派遣人員's.
func TestMeleeMinionsSkipWhatTheyCannotReach(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	put(t, s, 1, world.PX(544, 870))
	d := addMinionT(t, s, world.TeamBlue, world.KindDispatch, world.PX(560, 960), 0).ID
	tp := addMinionT(t, s, world.TeamBlue, world.KindTemp, world.PX(520, 960), 0).ID
	if got := s.minionTarget(&s.Minions[s.minionAt(d)]); got == HeroID(1) {
		t.Error("the 派遣人員 goes for a 社畜 it cannot reach")
	}
	if got := s.minionTarget(&s.Minions[s.minionAt(tp)]); got != HeroID(1) {
		t.Errorf("the 工讀生 targets %d, want the 社畜", got)
	}
}
