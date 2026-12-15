package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The cast pipeline (design.md "Keys" and "Aim rules", architecture 4.7):
// presses as edges, the lock at the press, cooldowns, the locked ability
// 3, the aim ladders and ties, no target no cost, fizzling, and what
// cancels a wind-up.

// TestHoldingCastsOnce: a key held 15 s (past the 12 s cooldown) casts
// once; a press is an edge.
func TestHoldingCastsOnce(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0))
	evs := hold(t, s, [6]Keys{0: KeyAb2}, 15*TPS)
	if n := len(casts(evs)); n != 1 {
		t.Fatalf("%d casts while held, want 1", n)
	}
	waitT(t, s, 1)
	if n := len(casts(cast0(t, s, 0, 1))); n != 1 {
		t.Fatalf("%d casts on a fresh press, want 1", n)
	}
}

// TestCooldowns: the cooldown is spent at the press; a press while it
// runs does nothing; ability 3 does nothing (and costs nothing) below
// level 3; unwritten rows (M4's 社畜) do nothing.
func TestCooldowns(t *testing.T) {
	s := sceneT(t, []kit.CharID{mgr, sal}, at(0, 0))
	cast0(t, s, 0, 1)
	wantCD(t, s, 0, 1, 840)
	waitT(t, s, 1)
	if n := len(casts(cast0(t, s, 0, 1))); n != 0 {
		t.Fatal("cast again on cooldown")
	}
	if evs := cast0(t, s, 0, 2); len(evs) != 0 {
		t.Fatalf("ability 3 at level 1: %+v", evs)
	}
	wantCD(t, s, 0, 2, 0)
	levelT(s, 0, 3)
	waitT(t, s, 1)
	if n := len(casts(cast0(t, s, 0, 2))); n != 1 {
		t.Fatal("ability 3 at level 3 did not go")
	}

	s = sceneT(t, []kit.CharID{eng, sal}, at(0, 0), at(60, 0))
	if evs := cast0(t, s, 0, 0); len(evs) != 0 || s.Heroes[0].CD[0] != 0 {
		t.Fatalf("an unwritten row: %+v", evs)
	}
}

// TestNoTargetNoCost: an aimed row with no valid target does not fire and
// costs nothing (EvNoTarget); a self or movement row always fires.
func TestNoTargetNoCost(t *testing.T) {
	s := sceneT(t, []kit.CharID{svc, sal}, at(0, 0))
	if evs := cast0(t, s, 0, 1); len(of(evs, EvNoTarget)) != 1 || len(casts(evs)) != 0 {
		t.Fatalf("幫您轉接 with nobody near: %+v", evs)
	}
	wantCD(t, s, 0, 1, 0)
	s = sceneT(t, []kit.CharID{gen, sal}, at(0, 0))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != 0 {
		t.Fatalf("送水來了 (a movement row) with nobody near: %+v, want a charge along the facing", c)
	}
	waitT(t, s, 30)
	if n := len(casts(cast0(t, s, 0, 1))); n != 1 {
		t.Fatal("小心地滑 (self) did not go")
	}
	s = sceneT(t, []kit.CharID{mgr, sal}, at(0, 0))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != HeroID(0) {
		t.Fatalf("畫大餅 alone: %+v, want it on himself", c)
	}
}

// TestEnemyHeroComesFirst: an enemy-aimed row takes the nearest enemy
// 社畜 in range even with a minion nearer, and a minion only with no 社畜;
// a row that says "enemy 社畜" never takes a minion.
func TestEnemyHeroComesFirst(t *testing.T) {
	s := sceneT(t, []kit.CharID{itn, sal}, at(0, 0), at(150, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(40, 0), 0)
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != HeroID(1) {
		t.Fatalf("跑腿 aimed %+v, want the 社畜", c)
	}
	s = sceneT(t, []kit.CharID{itn, sal}, at(0, 0))
	m = addMinionT(t, s, world.TeamRed, world.KindDispatch, at(40, 0), 0)
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != m.ID {
		t.Fatalf("跑腿 aimed %+v, want the minion", c)
	}
	s = sceneT(t, []kit.CharID{aud, sal}, at(0, 0))
	addMinionT(t, s, world.TeamRed, world.KindDispatch, at(40, 0), 0)
	if evs := cast0(t, s, 0, 0); len(casts(evs)) != 0 || s.Heroes[0].CD[0] != 0 {
		t.Fatal("列管 took a minion")
	}
}

// TestAimTies: at equal distance the lower share of health goes first,
// then the lower seat.
func TestAimTies(t *testing.T) {
	s := sceneT(t, []kit.CharID{aud, sal, itn, svc}, at(0, 0), at(100, 0), at(-300, 0), at(-100, 0))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != HeroID(1) {
		t.Fatalf("both whole: %+v, want the lower seat", c)
	}
	s = sceneT(t, []kit.CharID{aud, sal, itn, svc}, at(0, 0), at(100, 0), at(-300, 0), at(-100, 0))
	s.Heroes[3].HP -= 300
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != HeroID(3) {
		t.Fatalf("seat 3 hurt: %+v, want it", c)
	}
}

// TestFizzle: a target that dies before the wind-up ends fizzles the
// ability: nobody moves, the cooldown stays spent, the screen is told.
func TestFizzle(t *testing.T) {
	s := sceneT(t, []kit.CharID{svc, sal}, at(0, 0), at(100, 0))
	cast0(t, s, 0, 1)
	waitT(t, s, 3)
	hitNow(s, Hit{From: HeroID(0), Seat: 0, Team: world.TeamBlue, To: HeroID(1), Dmg: 5000, Kind: HitAbility})
	evs := waitT(t, s, 6)
	if len(of(evs, EvCancel)) != 1 {
		t.Fatalf("events %+v, want an EvCancel", evs)
	}
	wantPos(t, s, 0, at(0, 0))
	wantCD(t, s, 0, 1, 660-9)
}

// TestWindUpCancelled: a stun or a silence on the caster during a wind-up
// cancels it (the cooldown stays spent); a root does not.
func TestWindUpCancelled(t *testing.T) {
	for _, k := range []SK{SKStun, SKSilence, SKRoot} {
		s := sceneT(t, []kit.CharID{gen, sal}, at(0, 0), at(100, 0))
		levelT(s, 0, 3)
		cast0(t, s, 0, 2)
		waitT(t, s, 10)
		s.control(&s.Heroes[0].Core, Status{Kind: k, Class: kit.ClassControl, Left: 20})
		evs := waitT(t, s, 25)
		hit := s.Heroes[1].HP < s.Heroes[1].MaxHP
		if want := k == SKRoot; hit != want || (len(of(evs, EvCancel)) == 1) == want {
			t.Errorf("status %d: hit %v, events %+v", k, hit, evs)
		}
		wantCD(t, s, 0, 2, 2400-35)
	}
}

// TestControlStopsCasting: stunned, silenced or taunted, no ability goes;
// rooted, a moving ability does not go but another does.
func TestControlStopsCasting(t *testing.T) {
	for _, k := range []SK{SKStun, SKSilence, SKTaunt} {
		s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(100, 0))
		s.control(&s.Heroes[0].Core, Status{Kind: k, Class: kit.ClassControl, Src: HeroID(1), Left: 60})
		for slot := range int8(2) {
			if evs := cast0(t, s, 0, slot); len(casts(evs)) != 0 {
				t.Errorf("status %d: slot %d went", k, slot)
			}
			waitT(t, s, 1)
		}
	}
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(100, 0))
	s.control(&s.Heroes[0].Core, Status{Kind: SKRoot, Class: kit.ClassControl, Left: 60})
	if len(casts(cast0(t, s, 0, 0))) != 0 {
		t.Error("rooted, 陌生開發 dashed")
	}
	if len(casts(cast0(t, s, 0, 1))) != 1 {
		t.Error("rooted, 應酬 did not go")
	}
}

// TestFreeCast: a waiting free cast is used up by the next ability 1 or 2
// instead of its cooldown, never by ability 3.
func TestFreeCast(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0))
	levelT(s, 0, 3)
	s.Heroes[0].St.add(Status{Kind: SKFreeCast, Class: kit.ClassBuff, Left: 300})
	cast0(t, s, 0, 2)
	wantCD(t, s, 0, 2, 2400)
	cast0(t, s, 0, 1)
	wantCD(t, s, 0, 1, 0)
	if s.Heroes[0].St.has(SKFreeCast) {
		t.Fatal("the free cast was not used up")
	}
}

// TestLineMustBeClear: the four abilities that move their caster to the
// target take only targets with a clear straight line on the walk mask;
// one across a block is no target (跑腿 then runs along the facing, as
// a movement row with none does), while an ability without the rule takes
// it.
func TestLineMustBeClear(t *testing.T) {
	s := sceneT(t, []kit.CharID{itn, sal}, at(0, 0))
	p, q, ok := acrossABlock(s, 170)
	if !ok {
		t.Fatal("no pair of points across a block found")
	}
	put(t, s, 0, p)
	put(t, s, 1, q)
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != 0 {
		t.Fatalf("跑腿 across a block: %+v, want a run with no target", c)
	}
	s = sceneT(t, []kit.CharID{aud, sal}, p, q)
	if len(casts(cast0(t, s, 0, 0))) != 1 {
		t.Fatal("列管 refused a target across a block")
	}
}

// acrossABlock is a pair of free points within r px of each other with no
// clear line between them, searched along the centre's street.
func acrossABlock(s *State, r float64) (world.Pt, world.Pt, bool) {
	f := world.FootOf(world.KindHero)
	for x := -300.0; x <= 300; x += 8 {
		p := at(x, 100)
		if !s.Space.Free(world.LayerWalk, f, p) {
			continue
		}
		for dy := 60.0; dy <= r; dy += 4 {
			for _, dx := range []float64{0, -40, 40, -80, 80} {
				q := px(p, dx, -dy)
				if world.DistPx(p, q) <= r && s.Space.Free(world.LayerWalk, f, q) &&
					!s.Space.LineClear(world.LayerWalk, f, p, q) {
					return p, q, true
				}
			}
		}
	}
	return world.Pt{}, world.Pt{}, false
}
