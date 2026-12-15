package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// kill brings seat's 社畜 to 0 with one hit from from (a 社畜 seat, or -1
// for a building of the other team) and returns the events.
func kill(s *State, seat, from int) []Event {
	v := &s.Heroes[seat]
	h := Hit{From: BldgID(world.HQ(enemy(v.Team))), Seat: -1, Team: enemy(v.Team), To: v.ID, Dmg: 1e6}
	if from >= 0 {
		h.From, h.Seat = HeroID(from), int8(from)
	}
	return hitNow(s, h)
}

// TestRespawnTimes: 6 s + 2 s per level, x1.5 from 15:00 (map.md section
// 8): 8 s at level 1, 16 s at 5, 22 s at 8, 33 s at 8 after 15:00. The
// 社畜 is off the map meanwhile and comes back on its spot at full health,
// with a warp (no screen slides it there).
func TestRespawnTimes(t *testing.T) {
	for _, tc := range []struct {
		start kit.Sec
		level int32
		secs  kit.Sec
	}{
		{0, 1, 8}, {0, 5, 16}, {0, 8, 22}, {LastTrain, 8, 33}, {LastTrain, 1, 12},
	} {
		s := fightT(t, tc.start, kit.CharSales, kit.CharManager)
		v := &s.Heroes[1]
		v.Level = tc.level
		put(t, s, 1, centre)
		warp := v.Body.WarpN()
		evs := kill(s, 1, 0)
		if d := of(evs, EvDeath); len(d) != 1 || d[0].A != v.ID || d[0].B != HeroID(0) || !v.Dead || v.Body.Live() {
			t.Fatalf("level %d: deaths %+v, dead %v", tc.level, d, v.Dead)
		}
		n := 0
		for v.Dead {
			if n++; n > 60*TPS {
				t.Fatal("never respawned")
			}
			if evs := stepT(t, s, [6]Keys{}); len(of(evs, EvRespawn)) != 0 && v.Dead {
				t.Fatal("a respawn event while dead")
			}
		}
		if n != int(Ticks(tc.secs)) {
			t.Errorf("start %v level %d: respawned after %d ticks, want %d", tc.start, tc.level, n, Ticks(tc.secs))
		}
		if v.Body.Pos() != s.homeOf(1) || v.HP != v.MaxHP || v.Body.WarpN() == warp {
			t.Errorf("back at %v (home %v) HP %v of %v, warp %d → %d", v.Body.Pos(), s.homeOf(1), v.HP, v.MaxHP, warp, v.Body.WarpN())
		}
		if s.Kills[world.TeamBlue] != 1 || v.Stats.Deaths != 1 || s.Heroes[0].Stats.Kills != 1 {
			t.Errorf("kills %v, deaths %d", s.Kills, v.Stats.Deaths)
		}
	}
}

// TestDeadDoNothing: a dead 社畜 cannot be targeted, and its keys move
// nothing.
func TestDeadDoNothing(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	put(t, s, 0, centre)
	put(t, s, 1, px(centre, 20, 0))
	kill(s, 1, -1)
	at := s.Heroes[1].Body.Pos()
	evs := hold(t, s, [6]Keys{KeyAttack, KeyAttack | KeyLeft}, TPS)
	if len(of(evs, EvHit)) != 0 || s.Heroes[1].Body.Pos() != at || s.attackTarget(world.TeamBlue, centre, 100) != 0 {
		t.Errorf("hits %v; the dead walked to %v", of(evs, EvHit), s.Heroes[1].Body.Pos())
	}
}

// TestHQHeals: beside its own 總公司 (within 90 px of the box) a 社畜
// regains 8% of its most health a second; farther, nothing.
func TestHQHeals(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	h := &s.Heroes[0]
	h.HP = 100
	hold(t, s, [6]Keys{}, TPS) // at its respawn point, 83 px from the box
	if !near(h.HP, 100+0.08*900) {
		t.Errorf("HP %v after 1 s at home, want %v", h.HP, 100+0.08*900)
	}
	put(t, s, 0, centre)
	h.HP = 100
	hold(t, s, [6]Keys{}, TPS)
	if h.HP != 100 {
		t.Errorf("HP %v away from home", h.HP)
	}
}

// TestEveryHomeHeals: every seat of every format, under both kinds of
// team, starts and respawns free, a foot apart from its teammates and
// inside its 總公司's 90 px heal zone (map.md section 8: "inside the 90 px
// heal zone"). The third of a team used to come back 98 px away.
func TestEveryHomeHeals(t *testing.T) {
	foot := world.FootOf(world.KindHero)
	for _, c := range []struct {
		name  string
		teams []world.Team
	}{
		{"1v1", alternate(2)},
		{"2v2 輪流", alternate(4)},
		{"3v3 輪流", alternate(6)},
		{"2v2 分隊", []world.Team{0, 0, 1, 1}},
		{"3v3 分隊", []world.Team{0, 0, 0, 1, 1, 1}},
	} {
		s := New(Config{Seats: len(c.teams), Team: c.teams, Seed: 1})
		for i := range s.NHeroes {
			p, team := s.homeOf(i), s.Heroes[i].Team
			if d := boxDist(p, world.Get().Buildings[world.HQ(team)].Box); d > HQHealR {
				t.Errorf("%s: seat %d's home %v is %.1f px from its 總公司, outside the %v px heal zone", c.name, i, p, d, HQHealR)
			}
			if !s.Space.Free(world.LayerWalk, foot, p) {
				t.Errorf("%s: seat %d's home %v is not free", c.name, i, p)
			}
			for j := range i {
				q := s.homeOf(j)
				if s.Heroes[j].Team == team && abs(p.X-q.X) < 2*foot.HW && abs(p.Y-q.Y) < 2*foot.HH {
					t.Errorf("%s: seats %d and %d share a spot (%v, %v)", c.name, j, i, q, p)
				}
			}
		}
	}
}

// TestHRAura: 人資's 發公文 aura: allied 社畜 within 80 px (herself too)
// regain 4 HP a second, +0.5 a level; one 100 px away nothing.
func TestHRAura(t *testing.T) {
	s := fightT(t, 0, kit.CharHR, kit.CharManager, kit.CharSales, kit.CharService)
	put(t, s, 0, centre)
	put(t, s, 2, px(centre, -70, 0))
	hr, mate := &s.Heroes[0], &s.Heroes[2]
	hr.Level = 3
	hr.HP, mate.HP = 100, 100
	hold(t, s, [6]Keys{}, TPS)
	if !near(hr.HP, 105) || !near(mate.HP, 105) || !near(hr.Stats.Healing, 10) || mate.Helped[0] <= s.Clock {
		t.Errorf("HP %v and %v, healing %v; helped until %d", hr.HP, mate.HP, hr.Stats.Healing, mate.Helped[0])
	}
	put(t, s, 2, px(centre, -100, 0))
	hold(t, s, [6]Keys{}, TPS)
	if !near(mate.HP, 105) {
		t.Errorf("100 px away: HP %v", mate.HP)
	}
}

// TestKillXP: a 社畜's death is worth 100 + 20 × its level, split between
// the killer and the enemy 社畜 that hurt it in the last 5 s (design.md);
// a building's kill is shared by the assists alone; an old hit is no
// assist.
func TestKillXP(t *testing.T) {
	t.Run("killer and assist", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharManager, kit.CharIntern, kit.CharService)
		s.Heroes[1].Level = 3
		hitNow(s, Hit{From: HeroID(2), Seat: 2, Team: world.TeamBlue, To: HeroID(1), Dmg: 10})
		kill(s, 1, 0)
		if a, b := s.Heroes[0], s.Heroes[2]; a.XP != 80 || b.XP != 80 || a.Stats.Kills != 1 || b.Stats.Assists != 1 || a.Stats.Assists != 0 {
			t.Errorf("XP %v and %v; kills %d, assists %d", a.XP, b.XP, a.Stats.Kills, b.Stats.Assists)
		}
	})
	t.Run("a building's kill goes to the last 社畜 that hurt", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharManager, kit.CharIntern, kit.CharService)
		hitNow(s, Hit{From: HeroID(2), Seat: 2, Team: world.TeamBlue, To: HeroID(1), Dmg: 10})
		stepT(t, s, [6]Keys{})
		hitNow(s, Hit{From: HeroID(0), Seat: 0, Team: world.TeamBlue, To: HeroID(1), Dmg: 10})
		kill(s, 1, -1)
		a, b := s.Heroes[0], s.Heroes[2]
		if a.XP != 60 || b.XP != 60 || a.Stats.Kills != 1 || a.Stats.Assists != 0 || b.Stats.Assists != 1 || s.Kills[world.TeamBlue] != 1 {
			t.Errorf("XP %v and %v; kills %d, assists %d and %d; team kills %d", a.XP, b.XP, a.Stats.Kills, a.Stats.Assists, b.Stats.Assists, s.Kills[world.TeamBlue])
		}
	})
	t.Run("a building's kill with nobody near is nobody's", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharManager, kit.CharIntern, kit.CharService)
		kill(s, 1, -1)
		if s.Heroes[0].XP != 0 || s.Heroes[0].Stats.Kills != 0 || s.Kills[world.TeamBlue] != 0 || s.Heroes[1].Stats.Deaths != 1 {
			t.Errorf("XP %v, kills %d, team kills %d", s.Heroes[0].XP, s.Heroes[0].Stats.Kills, s.Kills[world.TeamBlue])
		}
	})
	t.Run("an old hit", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharManager, kit.CharIntern, kit.CharService)
		hitNow(s, Hit{From: HeroID(2), Seat: 2, Team: world.TeamBlue, To: HeroID(1), Dmg: 10})
		hold(t, s, [6]Keys{}, int(Ticks(AssistTime))+1)
		kill(s, 1, 0)
		if s.Heroes[0].XP != 120 || s.Heroes[2].XP != 0 {
			t.Errorf("XP %v and %v", s.Heroes[0].XP, s.Heroes[2].XP)
		}
	})
	t.Run("three ways keep the fraction", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharManager, kit.CharIntern, kit.CharService, kit.CharGeneral, kit.CharHR)
		s.Heroes[1].Level = 2 // 140, three ways
		for _, seat := range []int{2, 4} {
			hitNow(s, Hit{From: HeroID(seat), Seat: int8(seat), Team: world.TeamBlue, To: HeroID(1), Dmg: 1})
		}
		kill(s, 1, 0)
		for _, seat := range []int{0, 2, 4} {
			if !near(s.Heroes[seat].XP, 140.0/3) {
				t.Errorf("seat %d: XP %v", seat, s.Heroes[seat].XP)
			}
		}
	})
}

// TestMinionXP: a dying enemy 派遣人員 is worth 12 and a 工讀生 18, split
// between the 社畜 within 220 px, whoever killed it (map.md section 7).
func TestMinionXP(t *testing.T) {
	for _, tc := range []struct {
		kind world.BodyKind
		near bool // the second blue 社畜 within 220 px too
		want [2]float64
	}{
		{world.KindDispatch, false, [2]float64{12, 0}},
		{world.KindDispatch, true, [2]float64{6, 6}},
		{world.KindTemp, true, [2]float64{9, 9}},
	} {
		s := fightT(t, 0, kit.CharSales, kit.CharManager, kit.CharIntern, kit.CharService)
		put(t, s, 0, centre)
		put(t, s, 2, px(centre, -240, 0))
		if tc.near {
			put(t, s, 2, px(centre, -200, 0))
		}
		m := addMinionT(t, s, world.TeamRed, tc.kind, px(centre, 10, 0), 0)
		evs := hitNow(s, Hit{From: HeroID(1), Seat: -1, Team: world.TeamBlue, To: m.ID, Dmg: 1e6})
		if got := [2]float64{s.Heroes[0].XP, s.Heroes[2].XP}; got != tc.want || len(s.Minions) != 0 || len(of(evs, EvDeath)) != 1 {
			t.Errorf("%+v: XP %v, %d minions left", tc, got, len(s.Minions))
		}
	}
}

// TestLevelUp: at 100 XP a 業務 is level 2: 85 more most and current
// health, and his swing hits for 57.
func TestLevelUp(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	h := &s.Heroes[0]
	h.HP = 500
	s.giveXP(h, 99)
	if h.Level != 1 {
		t.Fatalf("level %d at 99 XP", h.Level)
	}
	s.giveXP(h, 1)
	evs := s.takeEvents()
	if h.Level != 2 || h.MaxHP != 985 || h.HP != 585 || len(of(evs, EvLevel)) != 1 {
		t.Errorf("level %d, HP %v of %v, events %v", h.Level, h.HP, h.MaxHP, kinds(evs))
	}
	s.giveXP(h, 5000)
	if h.Level != MaxLevel || h.MaxHP != 900+7*85 {
		t.Errorf("level %d, most HP %v", h.Level, h.MaxHP)
	}
	put(t, s, 0, centre)
	put(t, s, 1, px(centre, 30, 0))
	if evs := hold(t, s, atk, 1); of(evs, EvHit)[0].N != 52+7*5 {
		t.Errorf("a level-8 swing: %+v", of(evs, EvHit))
	}
}

// TestRush: 趕打卡 (map.md section 8): on its own half with no damage for
// 3 s a 社畜 walks 50% faster; hurt, or on the other half, it does not.
func TestRush(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	if got := s.Speed(0); got != 141 || !s.Rushing(0) {
		t.Fatalf("at home: speed %v", got)
	}
	hitNow(s, Hit{From: HeroID(1), Seat: 1, Team: world.TeamRed, To: HeroID(0), Dmg: 1})
	if got := s.Speed(0); got != 94 {
		t.Errorf("just hurt: speed %v", got)
	}
	hold(t, s, [6]Keys{}, int(Ticks(RushQuiet)))
	if got := s.Speed(0); got != 141 {
		t.Errorf("3 s later: speed %v", got)
	}
	put(t, s, 0, px(centre, 60, -30)) // the red half
	if got := s.Speed(0); got != 94 || s.Rushing(0) {
		t.Errorf("on the red half: speed %v", got)
	}
}

// TestSimultaneousHits: two 社畜 who strike each other on the same tick
// both fall; neither strike is lost to the order of the seats.
func TestSimultaneousHits(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharSales)
	put(t, s, 0, centre)
	put(t, s, 1, px(centre, 30, 0))
	s.Heroes[0].HP, s.Heroes[1].HP = 50, 50
	evs := hold(t, s, [6]Keys{KeyAttack, KeyAttack}, 1)
	if d := of(evs, EvDeath); len(d) != 2 || !s.Heroes[0].Dead || !s.Heroes[1].Dead || s.Kills != [2]int{1, 1} {
		t.Errorf("deaths %+v, kills %v", d, s.Kills)
	}
}
