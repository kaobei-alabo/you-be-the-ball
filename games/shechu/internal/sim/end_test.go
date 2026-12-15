package sim

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// runOut steps s through its Ending and returns the result.
func runOut(t *testing.T, s *State) Result {
	t.Helper()
	n := 0
	for {
		if done, r := s.Over(); done {
			if n != int(Ticks(EndingTime)) {
				t.Errorf("the Ending took %d ticks, want %d", n, Ticks(EndingTime))
			}
			return r
		}
		if n++; n > 2*int(Ticks(EndingTime)) {
			t.Fatal("the Ending never ends")
		}
		stepT(t, s, [6]Keys{KeyAttack | KeyUp, KeyAttack | KeyDown}) // input is ignored
	}
}

// TestLightsOutDecides: at 20:00 大樓熄燈 the higher share of building
// health left wins; on a tie the team with more 社畜 kills; else a draw
// (map.md section 8).
func TestLightsOutDecides(t *testing.T) {
	for _, tc := range []struct {
		name       string
		set        func(s *State)
		reason     EndReason
		loser      world.Team
		winnerName string
	}{
		{"building health", func(s *State) { s.Bldg[world.NBuildings].HP -= 1 }, EndLights, world.TeamRed, "blue"},
		{"kills", func(s *State) { s.Kills = [2]int{1, 2} }, EndLights, world.TeamBlue, "red"},
		{"health before kills", func(s *State) { s.Kills = [2]int{0, 5}; s.Bldg[0].HP -= 1 }, EndLights, world.TeamBlue, "red"},
		{"nothing", func(*State) {}, EndDraw, world.TeamNeutral, ""},
	} {
		s := fightT(t, LightsOut-1, kit.CharSales, kit.CharManager)
		tc.set(s)
		stepTo(t, s, [6]Keys{}, 2*TPS, func() bool { return s.Phase == PhaseEnding })
		if s.Clock != Ticks(LightsOut) || s.End.Reason != tc.reason || s.End.Loser != tc.loser {
			t.Errorf("%s: ended at %d with %+v", tc.name, s.Clock, s.End)
		}
		if r := runOut(t, s); r.Winner != tc.winnerName || r.Seconds != 1200 {
			t.Errorf("%s: result %+v", tc.name, r)
		}
	}
}

// TestAnHQFallEnds: a 總公司 that falls ends the match on that tick; its
// team loses; both on one tick is a draw.
func TestAnHQFallEnds(t *testing.T) {
	for _, tc := range []struct {
		fall   []world.Team
		reason EndReason
		loser  world.Team
	}{
		{[]world.Team{world.TeamRed}, EndHQ, world.TeamRed},
		{[]world.Team{world.TeamBlue}, EndHQ, world.TeamBlue},
		{[]world.Team{world.TeamBlue, world.TeamRed}, EndDraw, world.TeamNeutral},
	} {
		s := fightT(t, LastTrain, kit.CharSales, kit.CharManager)
		for _, team := range tc.fall {
			s.queueHit(Hit{From: HeroID(0), Seat: -1, Team: enemy(team), To: BldgID(world.HQ(team)), Dmg: 1e6})
		}
		evs := stepT(t, s, [6]Keys{})
		if s.Phase != PhaseEnding || s.End.Reason != tc.reason || s.End.Loser != tc.loser || len(of(evs, EvEnd)) != 1 {
			t.Errorf("%v fell: phase %d, %+v", tc.fall, s.Phase, s.End)
		}
		runOut(t, s)
	}
}

// TestScriptedHQFall is a 1v1 from 15:00 that ends by the red 總公司
// falling: the blue 業務 stands at its west wall with six of his
// 派遣人員 in its range (the wave that holds its fire: map.md section 8),
// holding Attack. From 15:00 he deals 100% (52 a swing) to the 2160 HP
// 總公司 and nothing protects it; it shoots the minions first. 37 swings,
// one every 0.9 s (37 × 52 + 12 business cards × 20 = 2164), bring it
// down on the tick of the 37th, 32.4 s in; then the Ending and the
// result.
func TestScriptedHQFall(t *testing.T) {
	s := fightT(t, LastTrain, kit.CharSales, kit.CharManager)
	hq := world.HQ(world.TeamRed)
	put(t, s, 0, beside(t, s, hq, 4))
	for k := range 6 {
		s.AddMinion(world.TeamBlue, world.LaneTop, world.KindDispatch, world.PX(2200+float64(k%3)*40, 140+float64(k/3)*70))
	}
	start := s.Clock
	evs := stepTo(t, s, atk, 60*TPS, func() bool { return s.Phase == PhaseEnding })
	if s.End.Reason != EndHQ || s.End.Loser != world.TeamRed || s.Bldg[hq].HP != 0 {
		t.Fatalf("%+v, 總公司 HP %v", s.End, s.Bldg[hq].HP)
	}
	if took := s.Clock - start; took != 36*Ticks(0.9)+1 {
		t.Errorf("it fell after %d ticks, want %d", took, 36*Ticks(0.9)+1)
	}
	if n := len(of(evs, EvBldgDown)); n != 1 || s.Heroes[0].Dead {
		t.Errorf("%d buildings fell; the 業務 dead %v", n, s.Heroes[0].Dead)
	}
	r := runOut(t, s)
	if r.Winner != "blue" || r.Reason != "hq" || r.MVP != 0 || r.Seats[0].BuildingDamage != 2160 {
		b, _ := json.Marshal(r)
		t.Errorf("result %s", b)
	}
}

// TestScriptedLightsOut is a 1v1 from 19:40 that ends at 20:00: the blue
// 業務 hits the red 上路 營業所 (50%, no protection after 15:00: 26 a
// swing, 36 with the card) until its shots kill him; at 20:00 blue has the
// larger share of building health and wins.
func TestScriptedLightsOut(t *testing.T) {
	s := fightT(t, LightsOut-20, kit.CharSales, kit.CharManager)
	office := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneTop)
	put(t, s, 0, beside(t, s, office, 10))
	evs := stepTo(t, s, atk, 30*TPS, func() bool { return s.Phase == PhaseEnding })
	b := &s.Bldg[office]
	swings := 0
	for _, e := range of(evs, EvHit) {
		if e.B == BldgID(office) {
			if swings++; e.N != 26 && !(swings%3 == 0 && e.N == 36) {
				t.Fatalf("swing %d on the 營業所 for %d", swings, e.N)
			}
		}
	}
	if want := 26*float64(swings) + 10*float64(swings/3); swings == 0 || !near(b.MaxHP-b.HP, want) || len(of(evs, EvDeath)) != 1 {
		t.Errorf("%d swings, it took %v, want %v; deaths %v", swings, b.MaxHP-b.HP, want, of(evs, EvDeath))
	}
	if s.End.Reason != EndLights || s.End.Loser != world.TeamRed {
		t.Fatalf("%+v", s.End)
	}
	r := runOut(t, s)
	if r.Winner != "blue" || r.Reason != "lights" || r.Seats[0].BuildingDamage != math.Round(b.MaxHP-b.HP) || r.Seats[0].Deaths != 1 {
		t.Errorf("result %+v", r)
	}
}

// TestEndingIgnoresInput: nothing moves, strikes or fires during the
// Ending, and nothing in flight lands after the end.
func TestEndingIgnoresInput(t *testing.T) {
	s := fightT(t, LightsOut-1, kit.CharEngineer, kit.CharManager)
	put(t, s, 0, centre)
	put(t, s, 1, px(centre, 150, 0))
	stepTo(t, s, atk, 2*TPS, func() bool { return s.Phase == PhaseEnding })
	at, hp := s.Heroes[0].Body.Pos(), s.Heroes[1].HP
	evs := hold(t, s, [6]Keys{KeyAttack | KeyRight, KeyAttack | KeyLeft}, 3*TPS)
	if s.Heroes[0].Body.Pos() != at || s.Heroes[1].HP != hp || len(of(evs, EvShot))+len(of(evs, EvHit)) != 0 {
		t.Errorf("during the Ending: moved %v, HP %v → %v, events %v", at, hp, s.Heroes[1].HP, kinds(evs))
	}
}
