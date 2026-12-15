package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The tests here set a scene by hand on a crew's sight (what one picture
// would show) and ask one seat what it does, case by case.

// scene is a crew of six computer seats in the fight at 5:00, every 社畜
// out of play until placed.
func scene(t *testing.T, str int) *Crew {
	t.Helper()
	c := NewCrew(gametest.Setup(rules.Info.ID, nil, 6), StrengthOf(str))
	s := &c.sight
	s.phase, s.clock, s.nHeroes = rules.PhaseFight, 3000, 6
	for i := range s.heroes {
		s.heroes[i] = heroSeen{team: c.teams[i], lane: -1}
	}
	for i := range s.flagOn {
		s.flagOn[i] = -1
	}
	return c
}

// place puts seat id's 社畜 at, with hp of maxHP, and has the seat meet it.
func place(c *Crew, id int, char kit.CharID, at world.Pt, hp, maxHP float64) *heroSeen {
	h := &c.sight.heroes[id]
	h.in, h.at, h.char, h.hp, h.maxHP, h.share, h.lvl = true, at, char, hp, maxHP, hp/maxHP, 1
	h.lane, h.d = laneAt(at)
	for _, b := range c.seats {
		if int(b.id) == id {
			b.meet(char)
			b.lane = int(world.LaneMid)
		}
	}
	return h
}

// onMid is the point of 中路 at team t's progress p, off px across it.
func onMid(t world.Team, p, off float64) world.Pt {
	return world.Get().Lanes[world.LaneMid].Offset(dOf(t, int(world.LaneMid), p), off)
}

// TestHealsGoOnWounds: 人資's two heals go when an ally is missing a good
// part of what they give, not only when it is nearly dead (it seldom is:
// a computer seat goes home early), and never on nobody hurt.
func TestHealsGoOnWounds(t *testing.T) {
	cases := []struct {
		name           string
		str, slot      int
		selfHP, allyHP float64 // of 1000
		fight          bool
		want           bool
	}{
		{"員工關懷 on an ally missing 200, 普通", StrengthNormal, 0, 1000, 800, false, true},
		{"員工關懷 on an ally missing 200, 簡單", StrengthEasy, 0, 1000, 800, false, true},
		{"員工關懷 on an ally missing 100, 普通", StrengthNormal, 0, 1000, 900, false, true},
		{"員工關懷 waits for a deeper wound, 簡單", StrengthEasy, 0, 1000, 900, false, false},
		{"員工關懷 on herself", StrengthNormal, 0, 700, 1000, false, true},
		{"員工關懷 with nobody hurt", StrengthNormal, 0, 1000, 990, false, false},
		{"尾牙紅包 on two hurt", StrengthNormal, 2, 900, 900, false, true},
		{"尾牙紅包 not on one scratch", StrengthNormal, 2, 1000, 900, false, false},
		{"尾牙紅包 not on herself hurt beside a teammate", StrengthNormal, 2, 700, 1000, false, false},
		{"尾牙紅包 on one very low", StrengthNormal, 2, 1000, 400, false, true},
		{"尾牙紅包 not on one scratch in a fight", StrengthNormal, 2, 1000, 900, true, false},
		{"尾牙紅包 on one at 75% in a fight", StrengthNormal, 2, 1000, 750, true, true},
	}
	for _, k := range cases {
		c := scene(t, k.str)
		me := place(c, 0, kit.CharHR, onMid(world.TeamBlue, 900, 0), k.selfHP, 1000)
		place(c, 2, kit.CharEngineer, onMid(world.TeamBlue, 960, 0), k.allyHP, 1000)
		if got := c.seats[0].wantsHeal(&c.sight, me, &situation{fight: k.fight}, k.slot); got != k.want {
			t.Errorf("%s: heals %v, want %v", k.name, got, k.want)
		}
	}
}

// TestSmallZonesAndBuffsGo: 總務's 60 px puddle goes with a foe just
// outside it (who walks in), and 業務's buffs go while it chases a foe a
// little beyond its reach, not only once it is in reach.
func TestSmallZonesAndBuffsGo(t *testing.T) {
	cases := []struct {
		name        string
		char        kit.CharID
		slot        int
		foeD        float64
		chase, want bool
	}{
		{"小心地滑 with a foe 80 px off", kit.CharGeneral, 1, 80, false, true},
		{"小心地滑 not with one 150 px off", kit.CharGeneral, 1, 150, false, false},
		{"年底衝業績 chasing a foe 180 px off", kit.CharSales, 2, 180, true, true},
		{"應酬 chasing a foe 180 px off", kit.CharSales, 1, 180, true, true},
		{"年底衝業績 not at a foe 180 px off it leaves alone", kit.CharSales, 2, 180, false, false},
		{"年底衝業績 not at a foe 300 px off", kit.CharSales, 2, 300, true, false},
	}
	for _, k := range cases {
		c := scene(t, StrengthNormal)
		at := onMid(world.TeamBlue, 900, 0)
		me := place(c, 0, k.char, at, 1000, 1000)
		foe := place(c, 1, kit.CharEngineer, onMid(world.TeamBlue, 900+k.foeD, 0), 1000, 1000)
		sit := situation{foe: 1, foeD: world.DistPx(at, foe.at), foeAt: foe.at, chase: k.chase, low: -1, held: -1, flagged: -1}
		if got := c.seats[0].wants(&c.sight, me, &sit, k.slot); got != k.want {
			t.Errorf("%s: goes %v, want %v", k.name, got, k.want)
		}
	}
}

// TestNoRunIntoABuilding: 實習生's 跑腿 carries it past its target; it is
// not pressed at a target outside an enemy building's range when it would
// land inside, with nothing of its own there to be shot first, but it is
// once that building has fallen.
func TestNoRunIntoABuilding(t *testing.T) {
	w := world.Get()
	tower := -1
	for i, b := range w.Buildings {
		if b.Team == world.TeamRed && b.Lane == world.LaneMid && (tower < 0 || theGeo().zone[0][1][i].enter < theGeo().zone[0][1][tower].enter) {
			tower = i
		}
	}
	z := theGeo().zone[world.TeamBlue][world.LaneMid][tower]
	for _, fallen := range []bool{false, true} {
		c := scene(t, StrengthNormal)
		c.sight.bldg[tower].Fallen = fallen
		me := place(c, 0, kit.CharIntern, onMid(world.TeamBlue, z.enter-120, 0), 1000, 1000)
		place(c, 1, kit.CharEngineer, onMid(world.TeamBlue, z.enter-40, 0), 1000, 1000)
		b := c.seats[0]
		sit := b.see(&c.sight, me)
		if sit.foe != 1 || !sit.foeSafe {
			t.Fatalf("the scene: foe %d, safe %v", sit.foe, sit.foeSafe)
		}
		land := b.landing(me, &sit, &b.tr[0])
		if d := world.DistPx(me.at, land); d < b.tr[0].runDist-2 {
			t.Errorf("跑腿 lands %.0f px on, not past its %.0f", d, b.tr[0].runDist)
		}
		if got := b.wantsFoe(&c.sight, me, &sit, 0); got != fallen {
			t.Errorf("the building fallen %v: 跑腿 goes %v", fallen, got)
		}
	}
}

// TestStuckIsCaughtOverAWindow: a seat that walks 2 px a step but back
// and forth over the same few px is caught and stepped aside, while one
// walking on (or fighting) is never.
func TestStuckIsCaughtOverAWindow(t *testing.T) {
	at := onMid(world.TeamBlue, 900, 0)
	cases := []struct {
		name  string
		step  func(i int) world.Pt
		fight bool
		nudge bool
	}{
		{"back and forth over 30 px", func(i int) world.Pt { return at.Add(unit(1, float64(2*(i%15)))) }, false, true},
		{"standing against a wall", func(int) world.Pt { return at }, false, true},
		{"walking on", func(i int) world.Pt { return at.Add(unit(0, float64(2*i))) }, false, false},
		{"back and forth in a fight", func(i int) world.Pt { return at.Add(unit(1, float64(2*(i%15)))) }, true, false},
	}
	for _, k := range cases {
		c := scene(t, StrengthEasy)
		b := c.seats[0]
		me := place(c, 0, kit.CharDesigner, at, 1000, 1000)
		nudged := false
		for i := range 2 * stuckTicks {
			me.at = k.step(i)
			nudged = nudged || b.unstick(me, 1, k.fight) != 1
		}
		if nudged != k.nudge {
			t.Errorf("%s: stepped aside %v, want %v", k.name, nudged, k.nudge)
		}
	}
}

// TestEasyDecidesEveryStepOffTheStreet: off the lane street (a flow field
// round the base) even 簡單 decides its way every step, so it cannot hold
// one way past a turn; on the street it keeps a way for its Think.
func TestEasyDecidesEveryStepOffTheStreet(t *testing.T) {
	c := scene(t, StrengthEasy)
	b := c.seats[0]
	// where a 簡單 seat once walked back and forth for minutes: in its base,
	// 231 px off 中路's line, the flow field to its gate turning there.
	me := place(c, 0, kit.CharDesigner, world.PX(124, 989), 1000, 1000)
	b.next(c)
	if b.steady || !b.flow {
		t.Errorf("in the base off the street: steady %v, on the flow field %v", b.steady, b.flow)
	}
	me.at = onMid(world.TeamBlue, 900, 0)
	me.lane, me.d = laneAt(me.at)
	b.think = 0
	b.next(c)
	if !b.steady || b.think != b.str.Think {
		t.Errorf("on the street: steady %v, think %d", b.steady, b.think)
	}
}

// TestALaneIsNeverLeftEmpty is the lane plan with a stalled lane: a team
// of three holding the three lanes keeps them; a seat about to switch
// holds both its lanes, so a teammate does not take either; and a seat
// far out on a stalled lane stays on it until it can switch at once.
func TestALaneIsNeverLeftEmpty(t *testing.T) {
	top, mid, bot := int(world.LaneTop), int(world.LaneMid), int(world.LaneBot)
	home := world.Get().Respawn[world.TeamBlue]
	far := onMid(world.TeamBlue, 1200, 0)
	cases := []struct {
		name    string
		lanes   [3]int // the blue seats' lanes (seats 0, 2, 4), -1: that seat is a person's
		pending [3]int
		at      [3]world.Pt
		stalled int
		want    [3]int // the lanes they walk (want) after the plan
	}{
		{"three on three lanes keep them", [3]int{mid, top, bot}, [3]int{-1, -1, -1}, [3]world.Pt{home, home, home}, mid, [3]int{mid, top, bot}},
		{"two: a stalled seat at its base takes the empty lane", [3]int{mid, top, -1}, [3]int{-1, -1, -1}, [3]world.Pt{home, home, home}, mid, [3]int{bot, top, -1}},
		{"two: a stalled seat far out stays", [3]int{mid, top, -1}, [3]int{-1, -1, -1}, [3]world.Pt{far, home, home}, mid, [3]int{mid, top, -1}},
		{"a switching seat holds both lanes", [3]int{top, mid, -1}, [3]int{bot, -1, -1}, [3]world.Pt{far, home, home}, mid, [3]int{bot, mid, -1}},
	}
	for _, k := range cases {
		c := scene(t, StrengthNormal)
		var blue []*seat
		for _, b := range c.seats {
			if b.team == world.TeamBlue {
				blue = append(blue, b)
			}
		}
		for i, b := range blue {
			b.lane, b.pending = k.lanes[i], k.pending[i]
			if k.lanes[i] < 0 {
				b.team = world.TeamNeutral // out of the plan
				continue
			}
			place(c, int(b.id), kit.CharDesigner, k.at[i], 1000, 1000)
			b.lane, b.pending = k.lanes[i], k.pending[i]
		}
		c.plan.since[world.TeamBlue][k.stalled] = stallSecs
		c.plan.assign(c, world.TeamBlue)
		for i, b := range blue {
			if k.lanes[i] >= 0 && b.want() != k.want[i] {
				t.Errorf("%s: seat %d walks lane %d, want %d", k.name, b.id, b.want(), k.want[i])
			}
		}
	}
}

// TestPeoplesTeammatesHelp: with people on one side only, the computer
// seats beside them play at the preset's Mates strength, the others at
// the room's; with people on both sides, everyone at the room's.
func TestPeoplesTeammatesHelp(t *testing.T) {
	practice := NewCrew(gametest.Setup(rules.Info.ID, []string{"me"}, 5), StrengthOf(StrengthEasy))
	for _, b := range practice.seats {
		want := StrengthOf(StrengthEasy)
		if b.team == world.TeamBlue {
			want = StrengthOf(StrengthOf(StrengthEasy).Mates)
		}
		if b.str != want {
			t.Errorf("practice: seat %d (team %d) plays %+v", b.id, b.team, b.str)
		}
	}
	both := NewCrew(gametest.Setup(rules.Info.ID, []string{"a", "b"}, 4), StrengthOf(StrengthEasy))
	for _, b := range both.seats {
		if b.str != StrengthOf(StrengthEasy) {
			t.Errorf("people on both sides: seat %d plays %+v", b.id, b.str)
		}
	}
}

// TestEasyWalksOutOfItsBase walks a 簡單 seat, alone on the map, from the
// spots in its base where computer seats once walked back and forth for
// minutes (and their mirrors in the red base), toward each lane, each
// step moved 2 px the way it holds wherever the walk mask lets its foot
// go: it reaches its lane's street by the gate within baseLeave.
func TestEasyWalksOutOfItsBase(t *testing.T) {
	spots := []world.Pt{world.PX(124, 989), world.PX(268, 1103), world.PX(128, 957), world.PX(325, 1173), world.PX(284, 1120)}
	for _, spot := range spots {
		for _, team := range []world.Team{world.TeamBlue, world.TeamRed} {
			for lane := range 3 {
				at := spot
				if team == world.TeamRed {
					at = spot.Mirror()
				}
				if n := walkOut(t, team, lane, at); n > baseLeave {
					t.Errorf("team %d from %v to lane %d: not out on its lane after %d s", team, at, lane, n/sim.TPS)
				}
			}
		}
	}
}

// baseLeave is how long a seat may take from anywhere in its base to its
// lane's street, ticks.
const baseLeave = 30 * sim.TPS

// walkOut is how many steps a 簡單 seat of team takes from at to lane's
// street at its gate, where it waits for its wave (baseLeave+1 when it does not get there).
func walkOut(t *testing.T, team world.Team, lane int, at world.Pt) int {
	c := scene(t, StrengthEasy)
	id := 0
	if team == world.TeamRed {
		id = 1
	}
	me := place(c, id, kit.CharDesigner, at, 1000, 1000)
	var b *seat
	for _, s := range c.seats {
		if int(s.id) == id {
			b = s
		}
	}
	b.lane = lane
	c.sight.waveIn = 20
	foot := world.FootOf(world.KindHero)
	walk := &world.Get().Masks[world.LayerWalk]
	for n := range baseLeave + 1 {
		c.sight.tick++
		in := b.next(c)
		if d := dirOf(in); d >= 0 {
			v := unit(d, 2)
			for _, to := range [3]world.Pt{me.at.Add(v), me.at.Add(world.Pt{X: v.X}), me.at.Add(world.Pt{Y: v.Y})} {
				if to != me.at && walk.FreeBox(foot.Box(to)) { // as the sim does, sliding along a wall
					me.at = to
					break
				}
			}
		}
		me.lane, me.d = laneAt(me.at)
		if _, dist := lineDist(&world.Get().Lanes[lane], me.at); dist < world.LaneHalfW && b.progress(me) >= gateProg-2*laneNear {
			return n
		}
	}
	return baseLeave + 1
}

// dirOf is the way the arrows of in point (-1: none).
func dirOf(in rules.Input) int {
	for d, a := range dirs {
		if in.Up == a.Up && in.Down == a.Down && in.Left == a.Left && in.Right == a.Right {
			return d
		}
	}
	return -1
}

// TestADeadPersonKeepsItsLane: a person who has walked 中路 and dies
// keeps it in the lane plan while dead (it comes back there), so no
// computer teammate moves onto it only to share it once the person is
// back, leaving its own lane empty.
func TestADeadPersonKeepsItsLane(t *testing.T) {
	c := NewCrew(gametest.Setup(rules.Info.ID, []string{"me"}, 5), StrengthOf(StrengthNormal))
	s := &c.sight
	s.phase, s.clock, s.nHeroes = rules.PhaseFight, 3000, 6
	me := &s.heroes[0]
	*me = heroSeen{in: true, team: world.TeamBlue, at: onMid(world.TeamBlue, 900, 0), char: kit.CharEngineer}
	me.lane, me.d = laneAt(me.at)
	for n := range 40 {
		s.tick += laneEvery
		me.in = n < 8 // on 中路 for 8 s, then dead for 32
		c.plan.update(c)
	}
	if got := c.plan.seen[0][world.LaneMid]; got < humanSeen {
		t.Errorf("dead for 32 s, the person's 中路 counts %d s, under %d", got, humanSeen)
	}
}
