package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The abilities of the three supports, 人資, 專案經理 and 秘書 (design.md
// "Ranged" 9-10 and "Added by the owner" 13), with the exact numbers of
// their rows. Seat 0 is the support (blue), seat 2 a blue ally, seats 1
// and 3 red.

// TestEmployeeCare: 員工關懷 heals the nearest hurt allied 社畜 within
// 150 px for 120 (+16 a level), herself first when she is hurt too, and
// herself when everyone is whole (then it heals nothing, but goes off).
func TestEmployeeCare(t *testing.T) {
	s := sceneT(t, []kit.CharID{hr, sal, mgr, svc}, at(0, 0), at(300, 0), at(100, 0))
	s.Heroes[2].HP = 600
	evs := cast0(t, s, 0, 0)
	if c := casts(evs); len(c) != 1 || c[0].B != s.Heroes[2].ID {
		t.Fatalf("casts %+v, want the 主管", c)
	}
	wantHP(t, &s.Heroes[2].Core, 720)
	if s.Heroes[0].Stats.Healing != 120 {
		t.Fatalf("healing %v", s.Heroes[0].Stats.Healing)
	}

	s = sceneT(t, []kit.CharID{hr, sal}, at(0, 0))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != s.Heroes[0].ID {
		t.Fatalf("everyone whole: %+v, want herself", c)
	}
	wantCD(t, s, 0, 0, 9*TPS)
}

// TestMyOffice: 來我辦公室一下 roots the nearest enemy 社畜 within 140 px
// after 0.25 s, for 1.5 s, and deals 40 (+6 a level); the rooted 社畜
// still attacks and casts, but does not walk. A silence on 人資 during the
// wind-up cancels it.
func TestMyOffice(t *testing.T) {
	s := sceneT(t, []kit.CharID{hr, sal}, at(0, 0), at(100, 0))
	cast0(t, s, 0, 1)
	waitT(t, s, 14)
	if s.Heroes[1].St.has(SKRoot) {
		t.Fatal("rooted before the wind-up ran out")
	}
	waitT(t, s, 1)
	wantHP(t, &s.Heroes[1].Core, 900-40)
	if st := statusT(t, &s.Heroes[1].Core, SKRoot); st.Left != 90 {
		t.Fatalf("root of %d ticks", st.Left)
	}
	noRush(s, 1)
	if s.Speed(1) != 0 {
		t.Fatal("a rooted 社畜 walks")
	}
	if n := len(casts(cast0(t, s, 1, 1))); n != 1 {
		t.Fatal("a rooted 社畜 could not cast 應酬")
	}

	s = sceneT(t, []kit.CharID{hr, eng}, at(0, 0), at(100, 0))
	cast0(t, s, 0, 1)
	cast0(t, s, 1, 1) // 已讀不回 on her
	evs := waitT(t, s, 20)
	if len(of(evs, EvCancel)) != 1 || s.Heroes[1].St.has(SKRoot) {
		t.Fatal("a silence did not cancel the wind-up")
	}
}

// TestYearEndBonus: 尾牙紅包 (level 3) heals every allied 社畜 within
// 160 px for 160 (+22 a level) and speeds it 30% for 3 s, and fully heals
// the allied minions there; enemies get nothing.
func TestYearEndBonus(t *testing.T) {
	s := sceneT(t, []kit.CharID{hr, sal, mgr, svc}, at(0, 0), at(60, 0), at(100, 0))
	m := addMinionT(t, s, world.TeamBlue, world.KindDispatch, at(-60, 0), 0)
	m.HP = 10
	levelT(s, 0, 3)
	s.Heroes[2].HP, s.Heroes[1].HP = 500, 500
	cast0(t, s, 0, 2)
	wantHP(t, &s.Heroes[2].Core, 500+204)
	wantHP(t, &s.Heroes[1].Core, 500)
	mc := &s.Minions[s.minionAt(m.ID)].Core
	wantHP(t, mc, mc.MaxHP)
	noRush(s, 2)
	if s.Speed(2) != 94 { // 72 × 1.3 = 93.6
		t.Fatalf("speed %v, want 94", s.Speed(2))
	}
}

// TestChangeRequest: 改需求 deals 55 (+9 a level) to the nearest enemy
// 社畜 within 160 px; each of its abilities on cooldown gets +2.5 s and
// each ready one a 1.5 s cooldown; a locked ability 3 is left alone; and
// the +2.5 s lands on one target at most once in 4 s.
func TestChangeRequest(t *testing.T) {
	s := sceneT(t, []kit.CharID{pm, sal}, at(0, 0), at(100, 0))
	v := &s.Heroes[1]
	v.CD = [3]int32{101, 0, 0}
	cast0(t, s, 0, 0)
	wantHP(t, &v.Core, 900-55)
	if v.CD != [3]int32{100 + 150, 90, 0} {
		t.Fatalf("cooldowns %v, want [250 90 0]", v.CD)
	}
	s.Heroes[0].CD[0] = 0
	waitT(t, s, 59)
	cast0(t, s, 0, 0) // 1 s later: the ready-one part again, not the +2.5 s
	if v.CD != [3]int32{250 - 60, 90 - 60, 0} {
		t.Fatalf("again within 4 s: cooldowns %v, want [190 30 0]", v.CD)
	}
	s.Heroes[0].CD[0] = 0
	waitT(t, s, 4*TPS)
	cast0(t, s, 0, 0)
	if v.CD[0] != 0+90 || v.CD[1] != 0+90 {
		t.Fatalf("after 4 s: cooldowns %v", v.CD)
	}
	levelT(s, 1, 3)
	v.CD = [3]int32{0, 0, 300}
	s.Heroes[0].CD[0] = 0
	waitT(t, s, 4*TPS)
	cast0(t, s, 0, 0)
	if v.CD[2] != 300-4*TPS-1+150 {
		t.Fatalf("an unlocked ability 3: %d", v.CD[2])
	}
}

// TestStandUp: 站立會議 gives the nearest allied 社畜 within 160 px (else
// herself) 30% speed and attacks 25% faster (interval × 0.8) for 4 s.
func TestStandUp(t *testing.T) {
	s := sceneT(t, []kit.CharID{pm, svc, sal, mgr}, at(0, 0), at(300, 0), at(100, 0))
	cast0(t, s, 0, 1)
	noRush(s, 2)
	if s.Speed(2) != 122 || s.Heroes[2].interval(kit.Get(sal)) != 48 {
		t.Fatalf("業務: speed %v, interval %d", s.Speed(2), s.Heroes[2].interval(kit.Get(sal)))
	}
	s = sceneT(t, []kit.CharID{pm, sal}, at(0, 0))
	if c := casts(cast0(t, s, 0, 1)); len(c) != 1 || c[0].B != s.Heroes[0].ID {
		t.Fatalf("alone: %+v, want herself", c)
	}
}

// TestDeadlineMovedUp: 死線提前 cuts every allied 社畜's running cooldowns,
// wherever it is: abilities 1 and 2 by 60%, 3 by 25%, and speeds it 20%
// for 5 s; her own 死線提前, just spent, is not cut; enemies keep theirs.
func TestDeadlineMovedUp(t *testing.T) {
	s := sceneT(t, []kit.CharID{pm, sal, mgr, svc}, at(0, 0), at(100, 0))
	levelT(s, 0, 3)
	levelT(s, 2, 3)
	a, foe := &s.Heroes[2], &s.Heroes[1]
	a.CD, foe.CD = [3]int32{101, 201, 1001}, [3]int32{101, 0, 0}
	s.Heroes[0].CD = [3]int32{101, 0, 0}
	cast0(t, s, 0, 2)
	if a.CD != [3]int32{40, 80, 750} {
		t.Fatalf("ally cooldowns %v, want [40 80 750]", a.CD)
	}
	if foe.CD[0] != 100 || s.Heroes[0].CD != [3]int32{40, 0, 45 * TPS} {
		t.Fatalf("enemy %v, her own %v", foe.CD, s.Heroes[0].CD)
	}
	noRush(s, 2)
	if s.Speed(2) != 86 { // 72 × 1.2 = 86.4
		t.Fatalf("speed %v", s.Speed(2))
	}
}

// TestBossCoffee: 老闆的咖啡 frees the nearest held allied 社畜 within
// 150 px of stun, slow, root, silence, seize and taunt (even past a nearer
// free one) and makes it immune to control and slows for 1.5 s, not to
// knockbacks; with nobody held, the nearest ally; alone, herself.
func TestBossCoffee(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, acc, sal, svc, mgr, eng}, at(0, 0), at(200, 0), at(100, 0), at(-300, 0), at(50, 0))
	v := &s.Heroes[2]
	for _, k := range []SK{SKStun, SKRoot, SKSilence, SKSeize} {
		s.control(&v.Core, ctl(k, 120, s.Heroes[1].ID))
	}
	v.St.add(Status{Kind: SKSlow, Class: kit.ClassSlow, Src: 2, Left: 120, Mag: 0.4})
	c := casts(cast0(t, s, 0, 0))
	if len(c) != 1 || c[0].B != v.ID {
		t.Fatalf("casts %+v, want the held 業務", c)
	}
	if v.St.controlled() || v.St.has(SKSlow) {
		t.Fatal("still held")
	}
	if st := statusT(t, &v.Core, SKImmune); st.Left != 90 {
		t.Fatalf("immunity of %d ticks", st.Left)
	}
	if s.control(&v.Core, ctl(SKStun, 60, 9)) || v.St.has(SKStun) {
		t.Fatal("stunned through the coffee")
	}
	cast0(t, s, 1, 0) // 會計's 退件 on him: the knockback still lands
	if v.Forced.Left == 0 {
		t.Fatal("the coffee blocked a knockback")
	}

	s = sceneT(t, []kit.CharID{sec, sal, mgr, svc}, at(0, 0), at(300, 0), at(100, 0))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != s.Heroes[2].ID {
		t.Fatalf("nobody held: %+v, want the nearest ally", c)
	}
	s = sceneT(t, []kit.CharID{sec, sal}, at(0, 0))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != s.Heroes[0].ID {
		t.Fatalf("alone: %+v, want herself", c)
	}
}

// TestClearedSchedule: 幫您排開行程 makes the next ability 1 or 2 of the
// nearest allied 社畜 within 150 px free (no cooldown) within 5 s; never
// ability 3, and never 幫您排開行程 itself; the free cast then goes.
func TestClearedSchedule(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, svc, sal, mgr}, at(0, 0), at(300, 0), at(100, 0))
	levelT(s, 2, 3)
	cast0(t, s, 0, 1)
	if !s.Heroes[2].St.has(SKFreeCast) {
		t.Fatal("no free cast on the 業務")
	}
	cast0(t, s, 2, 2) // 年底衝業績: ability 3 is never free
	wantCD(t, s, 2, 2, 40*TPS)
	cast0(t, s, 2, 1) // 應酬: free
	wantCD(t, s, 2, 1, 0)
	if s.Heroes[2].St.has(SKFreeCast) {
		t.Fatal("the free cast was not used up")
	}
	waitT(t, s, 1)
	cast0(t, s, 2, 1)
	wantCD(t, s, 2, 1, 12*TPS)

	s = sceneT(t, []kit.CharID{sec, sal}, at(0, 0))
	cast0(t, s, 0, 1) // on herself
	s.Heroes[0].CD[1] = 0
	waitT(t, s, 1)
	cast0(t, s, 0, 1) // 幫您排開行程 itself is never free
	wantCD(t, s, 0, 1, 14*TPS)
	cast0(t, s, 0, 0) // 老闆的咖啡 is
	wantCD(t, s, 0, 0, 0)

	s = sceneT(t, []kit.CharID{sec, sal}, at(0, 0))
	cast0(t, s, 0, 1)
	waitT(t, s, 5*TPS)
	if s.Heroes[0].St.has(SKFreeCast) {
		t.Fatal("the free cast outlived 5 s")
	}
}
