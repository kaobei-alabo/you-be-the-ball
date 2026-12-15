package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The abilities of the two fighters, 業務 and 總務 (design.md "Melee"
// 3-4), with the exact numbers of their rows.

// TestColdCall: 陌生開發 dashes to the nearest enemy within 170 px at
// 600 px/s, stopping beside it (24 px short), deals 70 and makes the next
// attack instant; with no target it dashes 90 px along the facing and
// deals nothing.
func TestColdCall(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(120, 0))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != HeroID(1) {
		t.Fatalf("cast %+v", c)
	}
	s.Heroes[0].AtkT = 30 // a swing just made: the dash must make the next one instant
	waitT(t, s, 9)        // 96 px at 10 px a tick: 10 ticks in all
	wantPos(t, s, 0, at(96, 0))
	wantHP(t, &s.Heroes[1].Core, 1000-70)
	if s.Heroes[0].AtkT != 0 {
		t.Fatalf("attack wait %d after the dash, want 0", s.Heroes[0].AtkT)
	}
	stepT(t, s, [6]Keys{0: KeyAttack})
	wantHP(t, &s.Heroes[1].Core, 1000-70-52)
	wantCD(t, s, 0, 0, 480-10)

	s = sceneT(t, []kit.CharID{sal, svc}, at(0, 0))
	s.Heroes[0].Facing, s.Heroes[0].Walked = 0, 0 // east
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != 0 {
		t.Fatalf("no-target cast %+v", c)
	}
	waitT(t, s, 8)
	wantPos(t, s, 0, at(90, 0))
	wantCD(t, s, 0, 0, 480-8)
}

// TestEntertaining: 應酬 — for 4 s 業務's attacks heal him 35% of their
// damage and come 25% faster (interval 0.9 s × 0.8 = 0.72 s, 43 ticks).
func TestEntertaining(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(30, 0))
	s.Heroes[0].HP -= 100
	cast0(t, s, 0, 1)
	if st := statusT(t, &s.Heroes[0].Core, SKAtkInterval); st.Mag != 0.8 || st.Left != 240 {
		t.Fatalf("attack interval %+v", st)
	}
	evs := stepT(t, s, [6]Keys{0: KeyAttack})
	wantHP(t, &s.Heroes[1].Core, 1000-52)
	wantHP(t, &s.Heroes[0].Core, 800+52*0.35)
	if h := of(evs, EvHeal); len(h) != 1 || h[0].N != 18 || h[0].B != HeroID(0) {
		t.Fatalf("heals %+v", h)
	}
	if s.Heroes[0].AtkT != 43 {
		t.Fatalf("attack wait %d, want 43", s.Heroes[0].AtkT)
	}
}

// TestYearEndPush: 年底衝業績 (level 3) — +30% speed for 6 s (94 → 122
// px/s), and every 陌生開發 cast in that time gets a 2 s cooldown; after
// it, 陌生開發 is back to 8 s.
func TestYearEndPush(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(-100, 0), at(150, 0))
	levelT(s, 0, 3)
	noRush(s, 0)
	cast0(t, s, 0, 2)
	if got := s.Speed(0); got != 122 {
		t.Fatalf("speed %v, want 122", got)
	}
	cast0(t, s, 0, 0)
	wantCD(t, s, 0, 0, 120)
	waitT(t, s, 120)
	cast0(t, s, 0, 0)
	wantCD(t, s, 0, 0, 120)
	waitT(t, s, 360-120-2)
	if s.Heroes[0].St.has(SKCDOverride) || s.Speed(0) != 94 {
		t.Fatalf("after 6 s: override %v, speed %v", s.Heroes[0].St.has(SKCDOverride), s.Speed(0))
	}
	cast0(t, s, 0, 0)
	wantCD(t, s, 0, 0, 480)
}

// TestWaterDelivery: 送水來了 charges the nearest enemy within 160 px at
// 360 px/s; the first enemy touched takes 60 and is knocked back 90 px
// along the charge, and the charge stops there.
func TestWaterDelivery(t *testing.T) {
	s := sceneT(t, []kit.CharID{gen, sal}, at(0, 0), at(100, 0))
	cast0(t, s, 0, 0)
	stepTo(t, s, [6]Keys{}, 30, func() bool { return s.Heroes[1].HP < s.Heroes[1].MaxHP })
	wantHP(t, &s.Heroes[1].Core, 900-60)
	stop := s.Heroes[0].Body.Pos()
	if gap := world.DistPx(stop, at(100, 0)); gap > 24+TouchPx || gap < 24+TouchPx-6 {
		t.Fatalf("the charge stopped %.1f px from the target", gap)
	}
	waitT(t, s, 9)
	wantPos(t, s, 1, at(190, 0))
	wantPos(t, s, 0, stop)
}

// TestWetFloor: 小心地滑 — a 60 px puddle at 總務's feet for 4 s slows the
// enemies in it 40% (業務 94 → 56 px/s) until they step out, and doubles
// the knockbacks on them: 送水來了 then throws one 180 px. One puddle at a
// time.
func TestWetFloor(t *testing.T) {
	s := sceneT(t, []kit.CharID{gen, sal}, at(0, 0), at(40, 0))
	noRush(s, 1)
	cast0(t, s, 0, 1)
	waitT(t, s, 1)
	if got := s.Speed(1); got != 56 {
		t.Fatalf("speed in the puddle %v, want 56", got)
	}
	put(t, s, 1, at(100, 0))
	waitT(t, s, 1)
	if got := s.Speed(1); got != 94 {
		t.Fatalf("speed out of it %v, want 94", got)
	}
	waitT(t, s, 660)
	cast0(t, s, 0, 1)
	if len(s.Zones) != 1 {
		t.Fatalf("%d puddles, want one", len(s.Zones))
	}

	s = sceneT(t, []kit.CharID{gen, sal}, at(-60, 0), at(-20, 0))
	cast0(t, s, 0, 1)
	cast0(t, s, 0, 0)
	stepTo(t, s, [6]Keys{}, 20, func() bool { return s.Heroes[1].HP < s.Heroes[1].MaxHP })
	waitT(t, s, 18)
	wantPos(t, s, 1, at(160, 0))
}

// TestPowerCut: 全棟停電 (level 3) — after 0.5 s, enemies within 140 px of
// where 總務 stood take 100 (+15 a level: 130) and are slowed 40% for 2 s;
// allies are untouched; an enemy building within 160 px stops shooting
// for 4 s (and takes its 50%, 70% less while no minion is near).
func TestPowerCut(t *testing.T) {
	s := sceneT(t, []kit.CharID{gen, sal, itn}, at(0, 0), at(100, 0), at(50, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(-120, 0), 0)
	levelT(s, 0, 3)
	if c := casts(cast0(t, s, 0, 2)); len(c) != 1 || c[0].T != 30 {
		t.Fatalf("cast %+v, want a 30-tick wind-up", c)
	}
	waitT(t, s, 29)
	wantHP(t, &s.Heroes[1].Core, 900)
	waitT(t, s, 1)
	wantHP(t, &s.Heroes[1].Core, 900-130)
	wantHP(t, &s.Minions[s.minionAt(m.ID)].Core, 300-130)
	wantHP(t, &s.Heroes[2].Core, 640)
	if st := statusT(t, &s.Heroes[1].Core, SKSlow); st.Mag != 0.4 || st.Left != 120 {
		t.Fatalf("slow %+v", st)
	}

	s = sceneT(t, []kit.CharID{gen, sal}, world.PX(1600, 592))
	levelT(s, 0, 3)
	bi := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneMid)
	cast0(t, s, 0, 2)
	waitT(t, s, 30)
	// Dark counts down in step 7 of the same tick: 239 left, dark for 240.
	if b := &s.Bldg[bi]; b.Dark != 240-1 || !near(b.HP, b.MaxHP-130*HeroToBldg*(1-ProtectCut)) {
		t.Fatalf("building dark %d HP %v of %v", b.Dark, b.HP, b.MaxHP)
	}
	waitT(t, s, 240)
	if s.Bldg[bi].Dark != 0 {
		t.Fatal("the building stayed dark")
	}
}
