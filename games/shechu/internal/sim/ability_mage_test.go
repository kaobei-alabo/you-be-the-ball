package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The abilities of the two mages, 設計師 and 法務 (design.md "Ranged" 8
// and "Added by the owner" 11), with the exact numbers of their rows.

// TestJumpABit: 可以再跳一點嗎 deals 85 (+13 a level) to the nearest enemy
// within 180 px and half of it to the other enemies within 40 px of it;
// the target is hit once, a unit 50 px away not at all.
func TestJumpABit(t *testing.T) {
	s := sceneT(t, []kit.CharID{dsg, sal}, at(0, 0), at(150, 0))
	near := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(180, 0), 0)
	out := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(150, 50), 0)
	evs := cast0(t, s, 0, 0)
	wantHP(t, &s.Heroes[1].Core, 900-85)
	wantHP(t, &s.Minions[s.minionAt(near.ID)].Core, 300-42.5)
	wantHP(t, &s.Minions[s.minionAt(out.ID)].Core, 300)
	n := 0
	for _, e := range of(evs, EvHit) {
		if e.B == s.Heroes[1].ID {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("the target was hit %d times", n)
	}
}

// TestRevision27: 改稿第 27 版 lays a 70 px zone on the nearest enemy for
// 4 s, ticking once a second on the zone's own clock: 15, 25, 35, 45 (+3
// each a level); a unit walking in late takes the step the clock is on.
func TestRevision27(t *testing.T) {
	s := sceneT(t, []kit.CharID{dsg, sal}, at(0, 0), at(150, 0))
	levelT(s, 0, 2)
	cast0(t, s, 0, 1)
	if len(s.Zones) != 1 || s.Zones[0].At != at(150, 0) {
		t.Fatalf("zones %+v", s.Zones)
	}
	v := &s.Heroes[1].Core
	waitT(t, s, 1)
	wantHP(t, v, 900-18)
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(120, 0), 0)
	m.St.add(Status{Kind: SKStun, Left: 999}) // it stays in the zone
	waitT(t, s, 60)
	wantHP(t, v, 900-18-28)
	mc := &s.Minions[s.minionAt(m.ID)].Core
	wantHP(t, mc, mc.MaxHP-28) // came in on the second second
	waitT(t, s, 120)
	wantHP(t, v, 900-18-28-38-48)
	waitT(t, s, 120)
	if len(s.Zones) != 0 || v.HP != 900-132 {
		t.Fatalf("after 4 s: zones %d, HP %v", len(s.Zones), v.HP)
	}
}

// TestBiggerLogo: Logo 再大一點 (level 3) drops on the nearest enemy 社畜
// within 190 px and grows for 1 s; then 220 (+35 a level) to every enemy
// within 120 px of where it dropped. One that walked out is not hit; a
// minion alone is no target.
func TestBiggerLogo(t *testing.T) {
	s := sceneT(t, []kit.CharID{dsg, sal}, at(0, 0), at(150, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(60, 0), 0)
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	if len(s.Drops) != 1 || s.Drops[0].At != at(150, 0) {
		t.Fatalf("drops %+v", s.Drops)
	}
	waitT(t, s, 59)
	if s.Heroes[1].HP != 900 {
		t.Fatal("the logo landed early")
	}
	evs := waitT(t, s, 1)
	if len(of(evs, EvLand)) != 1 {
		t.Fatalf("no EvLand: %+v", evs)
	}
	wantHP(t, &s.Heroes[1].Core, 900-290)
	wantHP(t, &s.Minions[s.minionAt(m.ID)].Core, 300-290)

	s = sceneT(t, []kit.CharID{dsg, sal}, at(0, 0), at(150, 0))
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	put(t, s, 1, at(150+130, 0)) // out of the logo before it lands
	waitT(t, s, 61)
	wantHP(t, &s.Heroes[1].Core, 900)

	s = sceneT(t, []kit.CharID{dsg, sal}, at(0, 0))
	addMinionT(t, s, world.TeamRed, world.KindDispatch, at(60, 0), 0)
	levelT(s, 0, 3)
	if evs := cast0(t, s, 0, 2); len(of(evs, EvNoTarget)) != 1 {
		t.Fatalf("a minion alone: %+v", evs)
	}
}

// TestSummons: 法院傳票 draws a 55 px circle on the nearest enemy; 0.8 s
// later every enemy inside takes 90 (+14 a level) and is rooted 1.25 s. It
// can be walked out of; a minion inside is hit too.
func TestSummons(t *testing.T) {
	s := sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(130, 0), 0)
	cast0(t, s, 0, 0)
	waitT(t, s, 47)
	if s.Heroes[1].HP != 900 {
		t.Fatal("the summons landed early")
	}
	waitT(t, s, 1)
	wantHP(t, &s.Heroes[1].Core, 900-90)
	wantHP(t, &s.Minions[s.minionAt(m.ID)].Core, 300-90)
	if st := statusT(t, &s.Heroes[1].Core, SKRoot); st.Left != 75 {
		t.Fatalf("root of %d ticks, want 75", st.Left)
	}

	s = sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
	cast0(t, s, 0, 0)
	noRush(s, 1)
	hold(t, s, [6]Keys{1: KeyRight}, 48) // 94 px/s: 75 px in 0.8 s, out of 55
	if s.Heroes[1].HP != 900 || s.Heroes[1].St.has(SKRoot) {
		t.Fatal("a 社畜 who walked out was hit")
	}
}

// TestProvisionalSeizure: 假扣押 strips the nearest enemy 社畜's shields
// and the timed buffs of abilities 1 and 2 (never ability 3's), seizes
// its normal attack for 2 s and deals 30 (+5 a level). Under control
// immunity only the seize is blocked.
func TestProvisionalSeizure(t *testing.T) {
	s := sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
	v := &s.Heroes[1]
	levelT(s, 1, 3)
	v.St.add(Status{Kind: SKShield, Class: kit.ClassShield, Src: 9, Abil: 0, Left: 99, Mag: 150})
	cast0(t, s, 1, 1) // 應酬: lifesteal and faster attacks (ability 2)
	cast0(t, s, 1, 2) // 年底衝業績: haste and the cd override (ability 3)
	hp := v.HP
	cast0(t, s, 0, 1)
	if v.St.has(SKShield) || v.St.has(SKLifesteal) || v.St.has(SKAtkInterval) {
		t.Fatal("a shield or an ability 2 buff survived the strip")
	}
	if !v.St.has(SKHaste) || !v.St.has(SKCDOverride) {
		t.Fatal("the strip took an ability 3 buff")
	}
	wantHP(t, &v.Core, hp-30)
	if st := statusT(t, &v.Core, SKSeize); st.Left != 120 {
		t.Fatalf("seize of %d ticks", st.Left)
	}
	put(t, s, 1, at(30, 0))
	hp0 := s.Heroes[0].HP
	hold(t, s, [6]Keys{1: KeyAttack}, 60)
	if s.Heroes[0].HP != hp0 {
		t.Fatal("a seized 社畜 attacked")
	}
	if n := len(casts(cast0(t, s, 1, 0))); n != 1 {
		t.Fatal("a seized 社畜 could not cast")
	}

	s = sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
	v = &s.Heroes[1]
	v.St.add(Status{Kind: SKShield, Class: kit.ClassShield, Src: 9, Left: 99, Mag: 150})
	v.St.add(Status{Kind: SKChainImmune, Left: 90})
	cast0(t, s, 0, 1)
	if v.St.has(SKShield) || v.St.has(SKSeize) {
		t.Fatalf("immune: shield %v seize %v, want stripped and not seized", v.St.has(SKShield), v.St.has(SKSeize))
	}
}

// TestNonCompete: 競業禁止 (level 3) lays a 90 px circle on the nearest
// enemy 社畜 for 4 s, where it was cast: an enemy 社畜 whose centre is
// inside cannot start an ability (refused at no cost, checked at the
// press); out of it, it can; 存證信函 does 30% more to a unit inside.
func TestNonCompete(t *testing.T) {
	s := sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	if len(s.Zones) != 1 || s.Zones[0].At != at(100, 0) {
		t.Fatalf("zones %+v", s.Zones)
	}
	if evs := cast0(t, s, 1, 1); len(evs) != 0 || s.Heroes[1].CD[1] != 0 {
		t.Fatalf("a cast inside: %+v", evs)
	}
	hold(t, s, [6]Keys{0: KeyAttack}, 30)
	wantHP(t, &s.Heroes[1].Core, 900-(46+2*6)*1.3)
	put(t, s, 1, at(195, 0))
	waitT(t, s, 1)
	if n := len(casts(cast0(t, s, 1, 1))); n != 1 {
		t.Fatal("no cast just outside the circle")
	}
	waitT(t, s, 4*TPS)
	if len(s.Zones) != 0 {
		t.Fatal("the circle outlived 4 s")
	}
}
