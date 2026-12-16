package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The abilities of the two tanks, 主管 and 客服 (design.md "Melee" 1-2),
// with the exact numbers of their rows. Scenes are on the street through
// the centre; seats 0 and 2 are blue, 1 and 3 red.

// TestPieInTheSky: 畫大餅 shields the nearest allied 社畜 within 160 px
// (150, +25 a level, 4 s) and the shield takes hits first; with nobody in
// range it shields 主管 himself.
func TestPieInTheSky(t *testing.T) {
	s := sceneT(t, []kit.CharID{mgr, sal, itn}, at(0, 0), at(130, 0), at(100, 0))
	evs := cast0(t, s, 0, 0)
	if c := casts(evs); len(c) != 1 || c[0].B != HeroID(2) {
		t.Fatalf("casts %+v, want one on seat 2", c)
	}
	if st := statusT(t, &s.Heroes[2].Core, SKShield); st.Mag != 150 || st.Left != 240 {
		t.Fatalf("shield %+v, want 150 for 240 ticks", st)
	}
	wantCD(t, s, 0, 0, 600)
	stepT(t, s, [6]Keys{1: KeyAttack}) // 業務 hits the nearest, the shielded 實習生, for 48
	wantHP(t, &s.Heroes[2].Core, 640)
	if got := s.Heroes[2].St.shield(); got != 102 {
		t.Fatalf("shield left %v, want 102", got)
	}

	s = sceneT(t, []kit.CharID{mgr, sal, itn}, at(0, 0), at(300, 0), at(170, 0))
	levelT(s, 0, 2)
	cast0(t, s, 0, 0)
	if st := statusT(t, &s.Heroes[0].Core, SKShield); st.Mag != 175 {
		t.Fatalf("self shield %+v, want 175 at level 2", st)
	}
	if s.Heroes[2].St.has(SKShield) {
		t.Fatal("the ally 170 px away was shielded")
	}
}

// TestPassTheBuck: 甩鍋 — for 3 s 主管 takes 35% less, and a fifth of each
// hit (before his reduction) flies back as a pan at the nearest enemy
// within 130 px, landing on the next tick.
func TestPassTheBuck(t *testing.T) {
	s := sceneT(t, []kit.CharID{mgr, sal}, at(0, 0), at(30, 0))
	cast0(t, s, 0, 1)
	if st := statusT(t, &s.Heroes[0].Core, SKDmgTaken); st.Mag != -0.35 || st.Left != 180 {
		t.Fatalf("damage taken %+v", st)
	}
	evs := stepT(t, s, [6]Keys{1: KeyAttack})
	wantHP(t, &s.Heroes[0].Core, 1100-48*0.65)
	wantHP(t, &s.Heroes[1].Core, 900)
	if sh := of(evs, EvShot); len(sh) != 1 || sh[0].T != uint8(ShotPan) || sh[0].B != HeroID(1) {
		t.Fatalf("shots %+v, want one pan at seat 1", sh)
	}
	evs = waitT(t, s, 1)
	wantHP(t, &s.Heroes[1].Core, 900-48*0.2)
	if h := of(evs, EvHit); len(h) != 1 || h[0].T != uint8(HitPan) || h[0].A != HeroID(0) {
		t.Fatalf("hits %+v, want the pan", h)
	}
}

// TestSuddenMeeting: 臨時開會 (level 3) — every enemy within 120 px is
// pulled 70 px toward 主管 (stopping beside him) and stunned 1 s; allied
// 社畜 within 120 px, him too, take 15% less for 3 s.
func TestSuddenMeeting(t *testing.T) {
	s := sceneT(t, []kit.CharID{mgr, sal, itn, svc}, at(0, 0), at(100, 0), at(60, 0), at(-90, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(0, 110), 0)
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	for _, seat := range []int{1, 3} {
		if st := statusT(t, &s.Heroes[seat].Core, SKStun); st.Left != 60 {
			t.Fatalf("seat %d stun %+v, want 60 ticks", seat, st)
		}
	}
	for _, seat := range []int{0, 2} {
		if st := statusT(t, &s.Heroes[seat].Core, SKDmgTaken); st.Mag != -0.15 || st.Left != 180 {
			t.Fatalf("seat %d damage taken %+v", seat, st)
		}
	}
	if !m.St.stunned() {
		t.Fatal("the minion inside was not stunned")
	}
	hold(t, s, [6]Keys{1: KeyRight, 3: KeyLeft}, 6) // stunned: holding keys does nothing
	wantPos(t, s, 1, at(30, 0))
	wantPos(t, s, 3, at(-24, 0)) // 66 px away: pulled only to beside him
	if p := s.Minions[s.minionAt(m.ID)].Body.Pos(); p != at(0, 40) {
		t.Fatalf("minion at %v, want 70 px nearer", p)
	}
	if s.Heroes[2].Body.Pos() != at(60, 0) {
		t.Fatal("the ally moved")
	}
}

// TestAtYourService: 很高興為您服務 — enemy 社畜 within 90 px are taunted
// 1.25 s (they walk to her and attack her, whatever they hold, and cast
// nothing); enemy minions within 90 px go for her for 3 s; she takes 30%
// less for 2 s.
func TestAtYourService(t *testing.T) {
	s := sceneT(t, []kit.CharID{svc, sal}, at(0, 0), at(60, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(-50, 0), 0)
	cast0(t, s, 0, 0)
	if st := statusT(t, &s.Heroes[1].Core, SKTaunt); st.Left != 75 || st.Src != HeroID(0) {
		t.Fatalf("taunt %+v", st)
	}
	if st := statusT(t, &m.Core, SKAggro); st.Left != 180 || st.Src != HeroID(0) {
		t.Fatalf("aggro %+v", st)
	}
	if st := statusT(t, &s.Heroes[0].Core, SKDmgTaken); st.Mag != -0.30 || st.Left != 120 {
		t.Fatalf("damage taken %+v", st)
	}
	evs := stepT(t, s, [6]Keys{1: KeyUp | KeyAb1})
	if p := s.Heroes[1].Body.Pos(); p.Y != at(0, 0).Y || p.X >= at(60, 0).X || len(casts(evs)) != 0 {
		t.Fatalf("taunted 業務 at %v, casts %v: want it walking west, casting nothing", p, casts(evs))
	}
	if s.Minions[0].Target != HeroID(0) {
		t.Fatalf("minion target %d, want her", s.Minions[0].Target)
	}
	stepTo(t, s, [6]Keys{1: KeyUp}, 40, func() bool { return s.Heroes[0].HP < s.Heroes[0].MaxHP-20 })
	if got := s.Heroes[0].MaxHP - s.Heroes[0].HP; !near(got, 48*0.7) && !near(got, 48*0.7+18*0.7) {
		t.Fatalf("she lost %v, want 業務's 48 less 30%%", got)
	}
}

// TestTransfer: 幫您轉接 — after 0.15 s (9 ticks) 客服 and the nearest
// enemy within 140 px swap places (both placed by phys), and it is slowed
// 40% for 1 s. The target is locked at the press: where it has walked to
// by the release is where she lands.
func TestTransfer(t *testing.T) {
	s := sceneT(t, []kit.CharID{svc, sal}, at(0, 0), at(100, 0))
	evs := cast0(t, s, 0, 1)
	if c := casts(evs); len(c) != 1 || c[0].T != 9 || c[0].B != HeroID(1) {
		t.Fatalf("cast %+v, want a 9-tick wind-up on seat 1", c)
	}
	hold(t, s, [6]Keys{1: KeyRight}, 8)
	walked := s.Heroes[1].Body.Pos()
	if walked == at(100, 0) {
		t.Fatal("the target did not walk")
	}
	w0, w1 := s.Heroes[0].Body.WarpN(), s.Heroes[1].Body.WarpN()
	stepT(t, s, [6]Keys{1: KeyRight}) // the release: it walks this tick no more, it is swapped
	wantPos(t, s, 0, walked)
	wantPos(t, s, 1, at(0, 0))
	if s.Heroes[0].Body.WarpN() != w0+1 || s.Heroes[1].Body.WarpN() != w1+1 {
		t.Fatal("a swap must count as a warp for both")
	}
	if st := statusT(t, &s.Heroes[1].Core, SKSlow); st.Mag != 0.40 || st.Left != 60 {
		t.Fatalf("slow %+v", st)
	}
}

// TestThisCallIsRecorded: 本通電話將會錄音 (level 3) — a 100 px circle
// follows 客服 for 4 s; enemies inside deal 35% less; at its end the enemy
// 社畜 still inside are stunned 1.25 s, the ones outside are not.
func TestThisCallIsRecorded(t *testing.T) {
	s := sceneT(t, []kit.CharID{svc, sal, itn, gen}, at(0, 0), at(30, 0), at(-200, 0), at(-130, 0))
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	waitT(t, s, 1)
	if st := statusT(t, &s.Heroes[1].Core, SKDmgDealt); st.Mag != -0.35 {
		t.Fatalf("damage dealt %+v", st)
	}
	if s.Heroes[3].St.has(SKDmgDealt) {
		t.Fatal("總務 130 px away is weakened")
	}
	stepT(t, s, [6]Keys{1: KeyAttack})
	wantHP(t, &s.Heroes[0].Core, 1200-48*0.65)
	hold(t, s, [6]Keys{0: KeyLeft}, 30)                   // she walks 40 px west; the circle follows, 總務 is now inside
	if z := s.Zones[0]; z.At != s.Heroes[0].Body.Last() { // where she stood as the tick began
		t.Fatalf("zone at %v, she was at %v", z.At, s.Heroes[0].Body.Last())
	}
	put(t, s, 1, at(300, 0)) // 業務 leaves it
	waitT(t, s, 240-32)
	if len(s.Zones) != 0 {
		t.Fatalf("%d zones after 4 s", len(s.Zones))
	}
	if st := statusT(t, &s.Heroes[3].Core, SKStun); st.Left != 75 {
		t.Fatalf("總務 stun %+v, want 75 ticks", st)
	}
	if s.Heroes[1].St.stunned() || s.Heroes[2].St.stunned() {
		t.Fatal("a 社畜 outside, or her ally, was stunned")
	}
}
