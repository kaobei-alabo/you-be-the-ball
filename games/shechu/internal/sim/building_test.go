package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestBuildingHPByFormat: map.md section 9's table, 1080 / 1440 / 2160 in
// 1v1 up to 1800 / 2400 / 3600 in 3v3.
func TestBuildingHPByFormat(t *testing.T) {
	want := map[int][3]float64{2: {1080, 1440, 2160}, 4: {1440, 1920, 2880}, 6: {1800, 2400, 3600}}
	for seats, hp := range want {
		s := newT(seats, 1)
		for i, b := range world.Get().Buildings {
			if got := s.Bldg[i]; got.MaxHP != hp[b.Tier] || got.HP != got.MaxHP {
				t.Errorf("%d seats: %s HP %v of %v, want %v", seats, b.Name, got.HP, got.MaxHP, hp[b.Tier])
			}
		}
	}
}

// TestBuildingDamage: the pipeline on buildings (design.md, map.md
// sections 4 and 8): a 社畜 deals 50%, and with no enemy minion within
// 200 px only 30% of that until 15:00; a minion deals 100%; from 15:00 a
// 社畜 deals 100% to a 總公司, the protection is off, and a locked building
// takes nothing and shows a 0.
func TestBuildingDamage(t *testing.T) {
	office := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneTop)
	hq := world.HQ(world.TeamRed)
	for _, tc := range []struct {
		name   string
		start  kit.Sec
		target int
		minion bool // a blue minion stands 40 px from the building
		want   float64
	}{
		{"protected 營業所", 0, office, false, 48 * 0.5 * 0.3},
		{"營業所 with a wave", 0, office, true, 48 * 0.5},
		{"營業所 after 15:00", LastTrain, office, false, 48 * 0.5},
		{"總公司 after 15:00", LastTrain, hq, false, 48},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := fightT(t, tc.start, kit.CharSales, kit.CharManager)
			put(t, s, 0, beside(t, s, tc.target, 10))
			if tc.minion {
				addMinionT(t, s, world.TeamBlue, world.KindDispatch, beside(t, s, tc.target, 40), 0)
			}
			evs := hold(t, s, atk, 1)
			b := &s.Bldg[tc.target]
			if !near(b.MaxHP-b.HP, tc.want) || b.HitAt != s.Clock || !near(s.Heroes[0].Stats.BldgDamage, tc.want) {
				t.Errorf("took %v, want %v (events %v)", b.MaxHP-b.HP, tc.want, of(evs, EvHit))
			}
		})
	}
	t.Run("a minion's hit", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharManager)
		m := addMinionT(t, s, world.TeamBlue, world.KindDispatch, beside(t, s, office, 10), BldgID(office))
		grow := m.Grow
		hold(t, s, [6]Keys{}, 1)
		if b := &s.Bldg[office]; !near(b.MaxHP-b.HP, 18*grow) {
			t.Errorf("took %v, want %v", b.MaxHP-b.HP, 18*grow)
		}
	})
	t.Run("locked", func(t *testing.T) {
		s := fightT(t, 0, kit.CharSales, kit.CharManager)
		branch := bldgOf(t, world.TeamRed, world.TierBranch, world.LaneTop)
		evs := hitNow(s, Hit{From: HeroID(0), Seat: 0, Team: world.TeamBlue, To: BldgID(branch), Dmg: 500})
		if hits := of(evs, EvHit); len(hits) != 1 || hits[0].N != 0 || s.Bldg[branch].HP != s.Bldg[branch].MaxHP {
			t.Errorf("a locked 分公司: %+v, HP %v", hits, s.Bldg[branch].HP)
		}
	})
}

// TestUnlockOrder: map.md section 4. A 分公司 opens when its lane's
// 營業所 falls (and no other does); a 總公司 when any one of its 分公司
// falls, or at 15:00. Each fall pays every living enemy 社畜: 100 for a
// 營業所, 150 for a 分公司.
func TestUnlockOrder(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	red := world.TeamRed
	kill := func(i int) []Event {
		return hitNow(s, Hit{From: HeroID(0), Seat: -1, Team: world.TeamBlue, To: BldgID(i), Dmg: 1e6})
	}
	for i := range s.Bldg {
		if want := world.Get().Buildings[i].Tier != world.TierOffice; s.Bldg[i].Locked != want {
			t.Errorf("building %d: locked %v at the start", i, s.Bldg[i].Locked)
		}
	}
	evs := kill(bldgOf(t, red, world.TierOffice, world.LaneMid))
	branch := bldgOf(t, red, world.TierBranch, world.LaneMid)
	if u := of(evs, EvUnlock); len(u) != 1 || u[0].A != BldgID(branch) || s.Bldg[branch].Locked {
		t.Fatalf("after the 中路 營業所: unlocks %+v", u)
	}
	if !s.Bldg[bldgOf(t, red, world.TierBranch, world.LaneTop)].Locked || !s.Bldg[world.HQ(red)].Locked {
		t.Error("another 分公司 or the 總公司 opened")
	}
	if h := &s.Heroes[0]; h.XP != 100 || h.Level != 2 || len(of(evs, EvBldgDown)) != 1 {
		t.Errorf("XP %v level %d after a 營業所", h.XP, h.Level)
	}
	evs = kill(branch)
	if u := of(evs, EvUnlock); len(u) != 1 || u[0].A != BldgID(world.HQ(red)) {
		t.Fatalf("after the 分公司: unlocks %+v", u)
	}
	if h := &s.Heroes[0]; h.XP != 250 || h.Level != 3 || s.Heroes[1].XP != 0 {
		t.Errorf("XP %v level %d after a 分公司; red has %v", h.XP, h.Level, s.Heroes[1].XP)
	}

	s = fightT(t, LastTrain-1, kit.CharSales, kit.CharManager)
	evs = hold(t, s, [6]Keys{}, TPS)
	if u := of(evs, EvUnlock); len(u) != 2 || s.Bldg[world.HQ(red)].Locked || s.Bldg[world.HQ(world.TeamBlue)].Locked {
		t.Errorf("at 15:00: unlocks %+v", u)
	}
	if a := of(evs, EvAlert); len(a) != 1 || a[0].N != int16(AlertLastTrain) {
		t.Errorf("at 15:00: alerts %+v", a)
	}
}

// TestBuildingTargets: map.md section 4. A building shoots the nearest
// enemy minion before a 社畜, keeps its target while it stays in range,
// switches at once to an enemy 社畜 that hurt an allied 社畜 in range, and
// its shots (70 from a 營業所, every 1.0 s) always arrive.
func TestBuildingTargets(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	office := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneTop)
	put(t, s, 0, beside(t, s, office, 10))
	far := addMinionT(t, s, world.TeamBlue, world.KindDispatch, beside(t, s, office, 120), 0)
	farID, farHP := far.ID, far.HP
	evs := hold(t, s, [6]Keys{}, 1)
	if sh := of(evs, EvShot); len(sh) != 1 || sh[0].A != BldgID(office) || sh[0].B != farID || sh[0].T != uint8(ShotBldg) {
		t.Fatalf("first shot %+v, want at the minion %d", sh, farID)
	}
	addMinionT(t, s, world.TeamBlue, world.KindDispatch, beside(t, s, office, 30), 0) // a nearer one
	evs = hold(t, s, [6]Keys{}, int(Ticks(BldgInterval)))
	if sh := of(evs, EvShot); len(sh) != 1 || sh[0].B != farID {
		t.Errorf("second shot %+v: it should keep its target %d", sh, farID)
	}
	if m := &s.Minions[s.minionAt(farID)]; !near(farHP-m.HP, 70) && !near(farHP-m.HP, 140) {
		t.Errorf("the minion took %v", farHP-m.HP)
	}
	// The red 主管 comes into range; the blue 業務 hits him: the building
	// turns on the 業務 at once.
	put(t, s, 0, beside(t, s, office, 60))
	put(t, s, 1, beside(t, s, office, 35))
	evs = hold(t, s, atk, int(Ticks(BldgInterval)))
	if sh := of(evs, EvShot); len(sh) == 0 || sh[len(sh)-1].B != HeroID(0) || s.Bldg[office].Target != HeroID(0) {
		t.Errorf("after the 業務 hurt the 主管: shots %+v, target %d", sh, s.Bldg[office].Target)
	}
}

// TestLockedBuildingsStillShoot: a locked 分公司 cannot be hurt but
// shoots like any other (map.md section 4).
func TestLockedBuildingsStillShoot(t *testing.T) {
	s := fightT(t, 0, kit.CharSales, kit.CharManager)
	branch := bldgOf(t, world.TeamRed, world.TierBranch, world.LaneTop)
	put(t, s, 0, beside(t, s, branch, 20))
	evs := hold(t, s, atk, 2*TPS)
	if len(of(evs, EvShot)) != 2 || s.Heroes[0].HP != 900-2*80 || s.Bldg[branch].HP != s.Bldg[branch].MaxHP {
		t.Errorf("shots %d, 業務 HP %v, 分公司 HP %v", len(of(evs, EvShot)), s.Heroes[0].HP, s.Bldg[branch].HP)
	}
}
