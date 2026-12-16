package bot

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestAWinningSeatFightsOn: a 普通 seat low on health keeps fighting a
// foe lower still (and does not walk home), but backs off from one that
// is healthier or from a fight its side is losing. Before, both sides of
// an even fight backed off at a third of their health and nobody fell.
func TestAWinningSeatFightsOn(t *testing.T) {
	cases := []struct {
		name                  string
		me, foe               float64 // health shares
		secondFoe             bool    // a second enemy beside the foe
		danger, home, winning bool
	}{
		{"low, foe lower: fights on", 0.2, 0.1, false, false, false, true},
		{"low, foe healthier: backs off", 0.2, 0.6, false, true, true, false},
		{"low, foe lower but two of them: backs off", 0.2, 0.1, true, true, true, false},
		{"healthy, even: fights", 0.8, 0.8, false, false, false, true},
	}
	for _, k := range cases {
		c := scene(t, StrengthNormal)
		at := onMid(world.TeamBlue, 1500, 0)
		me := place(c, 0, kit.CharSales, at, 1000*k.me, 1000)
		place(c, 1, kit.CharEngineer, onMid(world.TeamBlue, 1560, 0), 1000*k.foe, 1000)
		if k.secondFoe {
			place(c, 3, kit.CharEngineer, onMid(world.TeamBlue, 1580, 0), 1000, 1000)
		}
		b := c.seats[0]
		sit := b.see(&c.sight, me)
		b.goHomeOrNot(me, &sit)
		if sit.danger != k.danger || b.home != k.home || sit.winning != k.winning {
			t.Errorf("%s: danger %v home %v winning %v, want %v %v %v", k.name, sit.danger, b.home, sit.winning, k.danger, k.home, k.winning)
		}
	}
}

// TestTheWeakestFoeInReach: among the enemy 社畜 within striking distance
// a seat goes for the weakest, so teammates close on one wounded foe; a
// weak foe out of that distance does not pull it past a nearer one.
func TestTheWeakestFoeInReach(t *testing.T) {
	cases := []struct {
		name        string
		nearD, farD float64 // px from the seat: a healthy foe and one at 20%
		want        int     // the seat of the foe it goes for
	}{
		{"both in reach: the weak one", 40, 120, 3},
		{"weak one out of reach: the near one", 40, 600, 1},
	}
	for _, k := range cases {
		c := scene(t, StrengthNormal)
		me := place(c, 0, kit.CharSales, onMid(world.TeamBlue, 1500, 0), 1000, 1000)
		place(c, 1, kit.CharEngineer, onMid(world.TeamBlue, 1500+k.nearD, 0), 1000, 1000)
		place(c, 3, kit.CharEngineer, onMid(world.TeamBlue, 1500+k.farD, 0), 200, 1000)
		if got := c.seats[0].see(&c.sight, me).foe; got != k.want {
			t.Errorf("%s: goes for seat %d, want %d", k.name, got, k.want)
		}
	}
}

// TestOneLaneOrderForBothTeams: the lanes are shared streets, so both
// teams take the side streets in the same order and lane opponents meet
// (a 2v2 with the person on 中路 once had the two other seats on
// different side streets, each pushing an empty one).
func TestOneLaneOrderForBothTeams(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		s := gametest.Setup(rules.Info.ID, []string{"me"}, 3)
		s.Seed = seed
		c := NewCrew(s, StrengthOf(StrengthNormal))
		if c.plan.order[0] != c.plan.order[1] {
			t.Errorf("seed %d: blue takes %v, red %v", seed, c.plan.order[0], c.plan.order[1])
		}
	}
}

// helpScene is a 3v3 practice crew (the person at seat 0, blue) in the
// fight at clock: the person on 上路 with a red 社畜 beside it at share
// of its health, blue's computer seats on 中路 and 下路, seat 2 near its
// base and seat 4 far out.
func helpScene(t *testing.T, clock int, share float64) *Crew {
	t.Helper()
	c := NewCrew(gametest.Setup(rules.Info.ID, []string{"me"}, 5), StrengthOf(StrengthEasy))
	s := &c.sight
	s.phase, s.clock, s.nHeroes, s.tick = rules.PhaseFight, clock, 6, 1000
	for i := range s.heroes {
		s.heroes[i] = heroSeen{team: c.teams[i], lane: -1}
	}
	for i := range s.flagOn {
		s.flagOn[i] = -1
	}
	top, mid, bot := int(world.LaneTop), int(world.LaneMid), int(world.LaneBot)
	on := func(l int, p float64) world.Pt {
		return world.Get().Lanes[l].Offset(dOf(world.TeamBlue, l, p), 0)
	}
	place(c, 0, kit.CharSales, on(top, 1500), 1000*share, 1000)
	place(c, 1, kit.CharEngineer, on(top, 1560), 1000, 1000)
	place(c, 2, kit.CharDesigner, on(mid, gateProg+60), 1000, 1000)
	place(c, 4, kit.CharHR, on(bot, 1600), 1000, 1000)
	for _, b := range c.seats {
		switch b.id {
		case 2:
			b.lane = mid
		case 4:
			b.lane = bot
		}
	}
	return c
}

// TestATeammateComesToALosingPerson: from 2:00 on, a person losing a
// fight on a lane brings the blue computer seat nearest its base to that
// lane, by way of the base; a person not losing, or in the first two
// minutes, brings nobody, and every seat keeps its lane.
func TestATeammateComesToALosingPerson(t *testing.T) {
	top := int(world.LaneTop)
	cases := []struct {
		name  string
		clock int
		share float64
		comes bool
	}{
		{"losing at 5:00", 3000, 0.3, true},
		{"healthy at 5:00", 3000, 0.9, false},
		{"losing at 1:00", 600, 0.3, false},
	}
	for _, k := range cases {
		c := helpScene(t, k.clock, k.share)
		c.plan.update(c)
		var helper *seat
		for _, b := range c.seats {
			if b.team == world.TeamBlue && b.want() == top {
				helper = b
			}
		}
		if (helper != nil) != k.comes {
			t.Fatalf("%s: a teammate comes %v, want %v", k.name, helper != nil, k.comes)
		}
		if helper == nil {
			continue
		}
		if helper.id != 2 || !helper.helping {
			t.Errorf("%s: seat %d comes (helping %v), want seat 2, the one near its base", k.name, helper.id, helper.helping)
		}
		me := &c.sight.heroes[helper.id]
		sit := helper.see(&c.sight, me)
		if d := helper.move(&c.sight, me, &sit); d != helper.goHome(me) {
			t.Errorf("%s: the helper walks %d, not home (%d) to change lane", k.name, d, helper.goHome(me))
		}
	}
}

// TestComputerFightsEndInKills: whole computer-only 3v3s at both
// strengths have 社畜 falling, not only buildings: at least minKills a
// match on average. Before the fight was tuned it was under two.
func TestComputerFightsEndInKills(t *testing.T) {
	if testing.Short() {
		t.Skip("whole matches")
	}
	for _, str := range []int{StrengthEasy, StrengthNormal} {
		kills, n := 0, 0
		for seed := uint64(101); seed <= 103; seed++ {
			sv := surveyOf(t, "none", str, seed, 0, nil)
			if !sv.ended {
				t.Fatalf("strength %d seed %d: the match did not end", str, seed)
			}
			kills, n = kills+sv.r.kills, n+1
		}
		if kills < minKills*n {
			t.Errorf("strength %d: %d kills in %d matches, want at least %d a match", str, kills, n, minKills)
		}
		t.Logf("strength %d: %.1f kills a match", str, float64(kills)/float64(n))
	}
}

// minKills is TestComputerFightsEndInKills' floor, per match.
const minKills = 4
