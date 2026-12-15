package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// atk is seat 0 holding Attack, everyone else nothing.
var atk = [6]Keys{KeyAttack}

// TestMeleeAttack: 業務 holding Attack beside a 主管 hits at once for 48,
// again every 1.0 s (60 ticks), the third hit with the business card's
// +20 (design.md); one px beyond his 36 px reach nothing happens.
func TestMeleeAttack(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	put(t, s, 0, centre)
	put(t, s, 1, px(centre, 36, 0))
	v := &s.Heroes[1]
	evs := hold(t, s, atk, 1)
	if hits := of(evs, EvHit); len(hits) != 1 || hits[0].N != 48 || hits[0].A != HeroID(0) || hits[0].B != HeroID(1) || v.HP != 1100-48 {
		t.Fatalf("first swing: HP %v, hits %+v", v.HP, hits)
	}
	if got := s.Heroes[0].Act; got != ActAttack {
		t.Errorf("act %d while swinging", got)
	}
	for n, want := range []float64{1100 - 48, 1100 - 96, 1100 - 144 - 20} {
		if v.HP != want {
			t.Fatalf("hit %d: HP %v, want %v", n+1, v.HP, want)
		}
		hold(t, s, atk, int(Ticks(1.0)))
	}
	s2 := fightT(t, 0, kit.CharSales, kit.CharManager)
	put(t, s2, 0, centre)
	put(t, s2, 1, px(centre, 37, 0))
	if evs := hold(t, s2, atk, 60); len(of(evs, EvHit)) != 0 || s2.Heroes[1].HP != 1100 {
		t.Errorf("37 px away: HP %v", s2.Heroes[1].HP)
	}
}

// TestShotsHomeAndArrive: 工程師's bug leaves at once (an EvShot with its
// flight time, 150 px at 360 px/s = 25 ticks), follows the 主管 walking
// away and always arrives for 54; a shot whose target goes 去開會 first
// vanishes.
func TestShotsHomeAndArrive(t *testing.T) {
	s := fightT(t, 0, kit.CharEngineer, kit.CharManager)
	put(t, s, 0, centre)
	put(t, s, 1, px(centre, 150, 0))
	evs := hold(t, s, [6]Keys{KeyAttack, KeyRight}, 1)
	shots := of(evs, EvShot)
	if len(shots) != 1 || shots[0].N != 25 || shots[0].T != uint8(ShotHero) || len(s.Missiles) != 1 {
		t.Fatalf("shots %+v, %d in flight", shots, len(s.Missiles))
	}
	evs = stepTo(t, s, [6]Keys{0, KeyRight}, 120, func() bool { return len(s.Missiles) == 0 })
	if hits := of(evs, EvHit); len(hits) != 1 || hits[0].N != 54 || s.Heroes[1].HP != 1100-54 {
		t.Fatalf("HP %v, hits %+v", s.Heroes[1].HP, hits)
	}
	if moved := world.DistPx(px(centre, 150, 0), s.Heroes[1].Body.Pos()); moved < 30 {
		t.Errorf("the target walked only %.0f px: the shot did not chase it", moved)
	}

	s = fightT(t, 0, kit.CharEngineer, kit.CharManager)
	put(t, s, 0, centre)
	put(t, s, 1, px(centre, 150, 0))
	hold(t, s, atk, 1)
	s.Away(1)
	if evs := hold(t, s, [6]Keys{}, 60); len(of(evs, EvHit)) != 0 || len(s.Missiles) != 0 {
		t.Errorf("a shot at a 社畜 in a meeting: %d hits, %d in flight", len(of(evs, EvHit)), len(s.Missiles))
	}
}

// TestRiders: the attack riders that change a hit's damage, with
// design.md's exact numbers (the business card is in TestMeleeAttack).
func TestRiders(t *testing.T) {
	t.Run("總務 +30% to minions", func(t *testing.T) {
		s := fightT(t, 0, kit.CharGeneral, kit.CharManager)
		put(t, s, 0, centre)
		m := addMinionT(t, s, world.TeamRed, world.KindDispatch, px(centre, 30, 0), 0)
		id := m.ID
		hold(t, s, atk, 1)
		m = &s.Minions[s.minionAt(id)]
		if want := m.MaxHP - 52*1.3; !near(m.HP, want) {
			t.Errorf("minion HP %v, want %v", m.HP, want)
		}
	})
	t.Run("行銷 +5% a hit in a row, up to +25%", func(t *testing.T) {
		s := fightT(t, 0, kit.CharMarketing, kit.CharManager)
		put(t, s, 0, centre)
		put(t, s, 1, px(centre, 30, 0))
		var got []int16
		for range 7 {
			for _, e := range of(hold(t, s, atk, int(Ticks(0.85))), EvHit) {
				got = append(got, e.N)
			}
		}
		want := []int16{40, 42, 44, 46, 48, 50, 50}
		if len(got) != len(want) {
			t.Fatalf("hits %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("hits %v, want %v", got, want)
			}
		}
		if !near(s.Heroes[1].HP, 1100-320) {
			t.Errorf("HP %v, want %v", s.Heroes[1].HP, 1100-320)
		}
	})
	t.Run("稽核 +15% to a 社畜 alone", func(t *testing.T) {
		s := fightT(t, 0, kit.CharAuditor, kit.CharManager, kit.CharSales, kit.CharService)
		put(t, s, 0, centre)
		put(t, s, 1, px(centre, 30, 0))
		if evs := hold(t, s, atk, 1); of(evs, EvHit)[0].N != 64 { // 56 × 1.15 = 64.4
			t.Errorf("alone: %+v, want 64", of(evs, EvHit))
		}
		put(t, s, 3, px(centre, 140, 0)) // a teammate 110 px from it
		hold(t, s, [6]Keys{}, int(Ticks(0.9)))
		if evs := hold(t, s, atk, 1); of(evs, EvHit)[0].N != 56 {
			t.Errorf("with a teammate near: %+v, want 56", of(evs, EvHit))
		}
	})
	t.Run("法務 +30% to a rooted target", func(t *testing.T) {
		s := fightT(t, 0, kit.CharLegal, kit.CharManager)
		put(t, s, 0, centre)
		put(t, s, 1, px(centre, 30, 0))
		evs := stepTo(t, s, atk, 30, func() bool { return s.Heroes[1].HP < 1100 })
		if s.Heroes[1].HP != 1100-46 {
			t.Fatalf("plain envelope: HP %v, events %v", s.Heroes[1].HP, kinds(evs))
		}
		s.Heroes[1].St.add(Status{Kind: SKRoot, Class: kit.ClassControl, Src: HeroID(0), Left: 10 * TPS})
		stepTo(t, s, atk, 90, func() bool { return s.Heroes[1].HP < 1100-46 })
		if !near(s.Heroes[1].HP, 1100-46-46*1.3) {
			t.Errorf("rooted: HP %v, want %v", s.Heroes[1].HP, 1100-46-46*1.3)
		}
	})
}

// TestRidersThatLand: the riders that stay on the target after the hit,
// with design.md's numbers.
func TestRidersThatLand(t *testing.T) {
	t.Run("工程師 every fourth bug, 24 over 2 s", func(t *testing.T) {
		s := fightT(t, 0, kit.CharEngineer, kit.CharManager)
		put(t, s, 0, centre)
		put(t, s, 1, px(centre, 30, 0))
		evs := hold(t, s, atk, 3*int(Ticks(1.1))+1)        // four bugs: at 0, 1.1, 2.2 and 3.3 s
		evs = append(evs, hold(t, s, [6]Keys{}, 3*TPS)...) // the DoT runs out
		var dots []int16
		for _, e := range of(evs, EvHit) {
			if e.T == uint8(HitDoT) {
				dots = append(dots, e.N)
			}
		}
		if len(dots) != 4 || dots[0] != 6 || !near(s.Heroes[1].HP, 1100-4*54-24) {
			t.Errorf("DoT ticks %v, HP %v, want 4 × 6 and %v", dots, s.Heroes[1].HP, 1100-4*54-24)
		}
	})
	t.Run("專案經理 third note in a row slows 20% for 1 s", func(t *testing.T) {
		s := fightT(t, 0, kit.CharPM, kit.CharManager)
		put(t, s, 0, centre)
		put(t, s, 1, px(centre, 30, 30)) // the red 主管 on the blue half: no 趕打卡
		hold(t, s, atk, 2*TPS+15)
		if got := s.Speed(1); got != 58 { // round(72 × 0.8)
			t.Fatalf("speed after three notes %v, want 58", got)
		}
		s.Heroes[0].Keys = 0
		hold(t, s, [6]Keys{}, TPS)
		if got := s.Speed(1); got != 72 {
			t.Errorf("speed after the slow %v, want 72", got)
		}
	})
}

// TestAimRules: the normal attack takes the nearest enemy in reach; on a
// tie the lower health share, then the lower seat; never a 社畜 out of
// play, a fallen building or one that cannot be damaged yet.
func TestAimRules(t *testing.T) {
	t.Run("nearest, then health, then seat", func(t *testing.T) {
		s := fightT(t, 0, kit.CharAccount, kit.CharManager, kit.CharSales, kit.CharService)
		put(t, s, 0, centre)
		put(t, s, 1, px(centre, 100, 0))
		put(t, s, 3, px(centre, -120, 0))
		if got := s.attackTarget(world.TeamBlue, centre, 170); got != HeroID(1) {
			t.Errorf("nearest: %d", got)
		}
		put(t, s, 3, px(centre, -100, 0))
		if got := s.attackTarget(world.TeamBlue, centre, 170); got != HeroID(1) {
			t.Errorf("a tie at full health: %d, want the lower seat", got)
		}
		s.Heroes[3].HP = s.Heroes[3].MaxHP * 0.5
		if got := s.attackTarget(world.TeamBlue, centre, 170); got != HeroID(3) {
			t.Errorf("a tie: %d, want the lower health share", got)
		}
		s.Away(3)
		hold(t, s, [6]Keys{}, 1)
		if got := s.attackTarget(world.TeamBlue, centre, 170); got != HeroID(1) {
			t.Errorf("one in a meeting: %d", got)
		}
	})
	t.Run("map.md's locked 分公司", func(t *testing.T) {
		// map.md section 4: a red marksman at (800,1000) is 118 px from the
		// blue 中區分公司 and 122 px from the blue 中路 營業所; while the
		// 營業所 stands the 分公司 is locked, so she shoots the 營業所.
		s := fightT(t, 0, kit.CharSales, kit.CharAccount)
		at := world.PX(800, 1000)
		office, branch := bldgOf(t, world.TeamBlue, world.TierOffice, world.LaneMid), bldgOf(t, world.TeamBlue, world.TierBranch, world.LaneMid)
		if got := s.attackTarget(world.TeamRed, at, 170); got != BldgID(office) {
			t.Fatalf("target %d, want the 營業所 %d", got, BldgID(office))
		}
		hitNow(s, Hit{From: HeroID(1), Seat: -1, Team: world.TeamRed, To: BldgID(office), Dmg: 1e6})
		if got := s.attackTarget(world.TeamRed, at, 170); got != BldgID(branch) {
			t.Errorf("open 分公司: target %d, want %d", got, BldgID(branch))
		}
	})
	t.Run("minion before a farther building", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharAccount)
		office := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneTop)
		at := beside(t, s, office, 60)
		m := addMinionT(t, s, world.TeamRed, world.KindDispatch, px(at, 0, 0), 0)
		if got := s.attackTarget(world.TeamBlue, at, 170); got != m.ID {
			t.Errorf("target %d, want the minion %d", got, m.ID)
		}
	})
}
