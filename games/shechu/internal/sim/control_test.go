package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The control rules of design.md, each on its own: one control of a kind,
// the 2 s chain limit, 3 s in 6 s immunity, the coffee immunity, what each
// control stops, modifiers multiplying, shields replacing.

// ctl is a control status of kind k for n ticks from src.
func ctl(k SK, n int32, src UnitID) Status {
	return Status{Kind: k, Class: kit.ClassControl, Src: src, Left: n}
}

// TestSameControlDoesNotAdd: a second control of a kind already on does
// not add; the longer remaining time wins, whichever came first.
func TestSameControlDoesNotAdd(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0))
	c := &s.Heroes[0].Core
	s.control(c, ctl(SKStun, 60, 2))
	s.control(c, ctl(SKStun, 30, 2))
	if st := statusT(t, c, SKStun); st.Left != 60 || c.St.N != 1 {
		t.Fatalf("stun %+v (%d statuses)", st, c.St.N)
	}
	s.control(c, ctl(SKStun, 90, 2))
	if st := statusT(t, c, SKStun); st.Left != 90 || c.St.N != 1 {
		t.Fatalf("stun %+v", st)
	}
}

// TestChainLimit: a control landing within 2 s after the last one ended
// lasts half as long; later, its full length.
func TestChainLimit(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0))
	c := &s.Heroes[0].Core
	s.control(c, ctl(SKStun, 30, 2))
	waitT(t, s, 30)
	if c.St.controlled() {
		t.Fatal("still stunned")
	}
	waitT(t, s, 100)
	s.control(c, ctl(SKRoot, 60, 2))
	if st := statusT(t, c, SKRoot); st.Left != 30 {
		t.Fatalf("root 1.7 s after: %+v, want halved", st)
	}
	waitT(t, s, 30+121)
	s.control(c, ctl(SKRoot, 60, 2))
	if st := statusT(t, c, SKRoot); st.Left != 60 {
		t.Fatalf("root 2 s after: %+v, want whole", st)
	}
}

// TestChainImmunity: 3 s of control inside 6 s makes the unit immune to
// control for 1.5 s (shown as SKChainImmune); control then does not land.
func TestChainImmunity(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0))
	c := &s.Heroes[0].Core
	s.control(c, ctl(SKStun, 100, 2))
	waitT(t, s, 90)
	s.control(c, ctl(SKSilence, 100, 2)) // still stunned: not halved
	waitT(t, s, 89)
	if c.St.has(SKChainImmune) {
		t.Fatal("immune before 3 s")
	}
	waitT(t, s, 1)
	if st := statusT(t, c, SKChainImmune); st.Left != 90 {
		t.Fatalf("immunity %+v", st)
	}
	if s.control(c, ctl(SKStun, 60, 2)) || c.St.stunned() {
		t.Fatal("a stun landed on an immune unit")
	}
}

// TestCoffeeImmunity: the coffee-cup immunity blocks control and slows,
// not displacement.
func TestCoffeeImmunity(t *testing.T) {
	s := sceneT(t, []kit.CharID{gen, sal}, at(0, 0), at(40, 0))
	v := &s.Heroes[1].Core
	v.St.add(Status{Kind: SKImmune, Class: kit.ClassBuff, Left: 600})
	if s.control(v, ctl(SKStun, 60, 1)) {
		t.Fatal("stunned through coffee")
	}
	ctx := s.ctxOf(&s.Heroes[0], 0, v.ID)
	s.apply(&ctx, kit.Effect{Op: kit.OpSlow, Class: kit.ClassSlow, Pct: 0.4, Dur: 1}, v.ID)
	s.apply(&ctx, kit.Effect{Op: kit.OpKnockback, Class: kit.ClassDisplace, Base: 90}, v.ID)
	s.settleDisplacements()
	if v.St.has(SKSlow) || v.Forced.Left == 0 {
		t.Fatalf("slow %v, knockback %+v", v.St.has(SKSlow), v.Forced)
	}
}

// TestWhatControlStops: a stunned 社畜 neither walks nor attacks, even
// taunted (stun overrides taunt); a rooted one attacks but does not walk;
// a silenced one walks and attacks; a seized one walks but does not
// attack.
func TestWhatControlStops(t *testing.T) {
	for _, c := range []struct {
		k            []SK
		walk, attack bool
	}{
		{[]SK{SKStun}, false, false},
		{[]SK{SKTaunt, SKStun}, false, false},
		{[]SK{SKRoot}, false, true},
		{[]SK{SKSilence}, true, true},
		{[]SK{SKSeize}, true, false},
	} {
		s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(30, 0))
		for _, k := range c.k {
			s.control(&s.Heroes[0].Core, ctl(k, 120, HeroID(1)))
		}
		stepT(t, s, [6]Keys{0: KeyDown | KeyAttack})
		walked := s.Heroes[0].Body.Pos() != at(0, 0)
		hit := s.Heroes[1].HP < s.Heroes[1].MaxHP
		if walked != c.walk || hit != c.attack {
			t.Errorf("%v: walked %v, attacked %v; want %v, %v", c.k, walked, hit, c.walk, c.attack)
		}
	}
}

// TestStunEndsADash: a stun stops the 社畜's own dash where it is, and its
// hits never come; a knockback on a stunned unit carries on.
func TestStunEndsADash(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(150, 0))
	cast0(t, s, 0, 0)
	waitT(t, s, 3)
	s.control(&s.Heroes[0].Core, ctl(SKStun, 60, 2))
	stop := s.Heroes[0].Body.Pos()
	waitT(t, s, 20)
	wantPos(t, s, 0, stop)
	wantHP(t, &s.Heroes[1].Core, 1000)
}

// TestModifiersMultiply: damage-taken modifiers multiply (−35% and −15%
// make × 0.65 × 0.85), and so do damage-dealt ones; the strongest slow
// wins.
func TestModifiersMultiply(t *testing.T) {
	s := sceneT(t, []kit.CharID{mgr, sal}, at(0, 0), at(30, 0))
	c := &s.Heroes[0].Core
	c.St.add(Status{Kind: SKDmgTaken, Src: 1, Left: 99, Mag: -0.35})
	c.St.add(Status{Kind: SKDmgTaken, Src: 3, Left: 99, Mag: -0.15})
	c.St.add(Status{Kind: SKSlow, Src: 2, Left: 99, Mag: 0.2})
	c.St.add(Status{Kind: SKSlow, Src: 4, Left: 99, Mag: 0.4})
	s.Heroes[1].St.add(Status{Kind: SKDmgDealt, Src: 7, Left: 99, Mag: -0.35})
	stepT(t, s, [6]Keys{1: KeyAttack})
	wantHP(t, c, 1100-52*0.65*0.65*0.85)
	noRush(s, 0)
	if got := s.Speed(0); got != 43 { // 72 × 0.6 = 43.2
		t.Fatalf("speed %v, want the 40%% slow alone", got)
	}
}

// TestNewestShieldReplaces: a second 畫大餅 on the same 社畜 replaces the
// first (one shield of the ability, refreshed), never stacks.
func TestNewestShieldReplaces(t *testing.T) {
	s := sceneT(t, []kit.CharID{mgr, sal}, at(0, 0))
	cast0(t, s, 0, 0)
	s.Heroes[0].St.absorb(100)
	s.Heroes[0].CD[0] = 0
	waitT(t, s, 1)
	cast0(t, s, 0, 0)
	if n, sh := s.Heroes[0].St.N, s.Heroes[0].St.shield(); n != 1 || sh != 150 {
		t.Fatalf("%d statuses, shield %v, want one of 150", n, sh)
	}
}

// TestAssistsFromAbilities: a control on an enemy 社畜 makes an assist on
// its death, and so does a shield on the killer.
func TestAssistsFromAbilities(t *testing.T) {
	s := sceneT(t, []kit.CharID{svc, sal, mgr}, at(0, 0), at(60, 0), at(-100, 0))
	cast0(t, s, 0, 0) // 客服 taunts 業務
	cast0(t, s, 2, 0) // 主管 shields 客服
	hitNow(s, Hit{From: HeroID(0), Seat: 0, Team: world.TeamBlue, To: HeroID(1), Dmg: 5000, Kind: HitMelee})
	if a := s.Heroes[2].Stats.Assists; a != 1 {
		t.Fatalf("主管 assists %d, want 1 (he shielded the killer)", a)
	}
	s = sceneT(t, []kit.CharID{svc, sal, mgr}, at(0, 0), at(60, 0), at(-100, 0))
	cast0(t, s, 0, 0)
	hitNow(s, Hit{From: HeroID(2), Seat: 2, Team: world.TeamBlue, To: HeroID(1), Dmg: 5000, Kind: HitMelee})
	if a := s.Heroes[0].Stats.Assists; a != 1 {
		t.Fatalf("客服 assists %d, want 1 (she taunted the victim)", a)
	}
}
