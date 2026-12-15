package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The control rules and cast order that came with the eight 社畜 of M4
// (design.md "Control rules", architecture 4.7 and 8.1): the 限時動態
// return against every control, the free cast against the return, the
// cleanse against the chain limit, seize as control, strip against a
// follow-up, a locked ability 3 against the cooldown cut.

// returnT is a 行銷 (seat 0) whose marker lies at the centre, 60 px
// behind her, beside a red 社畜 of char.
func returnT(t *testing.T, foe kit.CharID) *State {
	t.Helper()
	s := sceneT(t, []kit.CharID{mkt, foe}, at(0, 0), at(150, 0))
	cast0(t, s, 0, 1)
	put(t, s, 0, at(60, 0))
	waitT(t, s, 1)
	return s
}

// TestReturnAgainstControl: silence and an enemy 競業禁止 do not block
// the return; root, stun and taunt refuse it at no cost (the marker
// stays); a waiting free cast is not spent on it.
func TestReturnAgainstControl(t *testing.T) {
	works := map[string]func(s *State){
		"silenced": func(s *State) { s.control(&s.Heroes[0].Core, ctl(SKSilence, 120, 2)) },
		"in a 競業禁止": func(s *State) {
			s.Zones = append(s.Zones, Zone{Owner: 2, Seat: 1, Team: world.TeamRed, Char: lgl, Slot: 2, At: at(60, 0), Left: 240})
		},
		"with a free cast": func(s *State) {
			s.Heroes[0].St.add(Status{Kind: SKFreeCast, Class: kit.ClassBuff, Src: 9, Left: 300})
		},
	}
	for name, set := range works {
		s := returnT(t, sal)
		set(s)
		if s.Heroes[0].Recast.Left == 0 {
			t.Fatalf("%s: no marker", name)
		}
		if evs := cast0(t, s, 0, 1); len(of(evs, EvRecast)) != 1 {
			t.Fatalf("%s: no return: %+v", name, evs)
		}
		wantPos(t, s, 0, at(0, 0))
		if name == "with a free cast" && !s.Heroes[0].St.has(SKFreeCast) {
			t.Fatal("the return spent the free cast")
		}
	}
	refused := map[string]func(s *State){
		"rooted":  func(s *State) { s.control(&s.Heroes[0].Core, ctl(SKRoot, 120, 2)) },
		"stunned": func(s *State) { s.control(&s.Heroes[0].Core, ctl(SKStun, 120, 2)) },
		"taunted": func(s *State) { s.control(&s.Heroes[0].Core, ctl(SKTaunt, 120, 2)) },
	}
	for name, set := range refused {
		s := returnT(t, sal)
		set(s)
		cd := s.Heroes[0].CD[1]
		if evs := cast0(t, s, 0, 1); len(of(evs, EvRecast))+len(casts(evs)) != 0 {
			t.Fatalf("%s: %+v", name, evs) // (a taunted one shoots its taunter: that is its attack)
		}
		if s.Heroes[0].Recast.Left == 0 || s.Heroes[0].CD[1] != cd-1 || s.Heroes[0].Body.Pos() == at(0, 0) {
			t.Fatalf("%s: the refusal cost something", name)
		}
	}
}

// TestMarkerGoesWithHer: the marker ends when she dies or goes 去開會.
func TestMarkerGoesWithHer(t *testing.T) {
	s := returnT(t, sal)
	kill(s, 0, 1)
	if s.Heroes[0].Recast.Left != 0 {
		t.Fatal("the marker outlived her death")
	}
	s = returnT(t, sal)
	s.Away(0)
	waitT(t, s, 1)
	if s.Heroes[0].Recast.Left != 0 {
		t.Fatal("the marker outlived her meeting")
	}
}

// TestCleanseCountsTowardTheChain: control cut short by 老闆的咖啡 still
// counts toward the 3 s in 6 s, and the coffee's own immunity blocks the
// next control; once it ends, 1 s more control completes the 3 s and the
// chain immunity follows.
func TestCleanseCountsTowardTheChain(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, sal, mgr, svc}, at(0, 0), at(300, 0), at(100, 0))
	v := &s.Heroes[2]
	s.control(&v.Core, ctl(SKStun, 300, 2))
	waitT(t, s, 2*TPS)
	cast0(t, s, 0, 0)
	if v.St.stunned() || !v.St.has(SKImmune) {
		t.Fatal("not freed")
	}
	if s.control(&v.Core, ctl(SKRoot, 60, 2)) {
		t.Fatal("rooted through the coffee")
	}
	waitT(t, s, 90)
	if !s.control(&v.Core, ctl(SKRoot, 120, 2)) {
		t.Fatal("no root after the coffee")
	}
	// The root lands within 2 s of the cleanse: halved to 60 ticks.
	if st := statusT(t, &v.Core, SKRoot); st.Left != 60 {
		t.Fatalf("root of %d ticks, want 60 (the chain gap)", st.Left)
	}
	stepTo(t, s, [6]Keys{}, 90, func() bool { return v.St.has(SKChainImmune) })
}

// TestSeizeIsControl: a seize counts for the chain limit (a stun soon
// after it is halved), and the coffee removes it.
func TestSeizeIsControl(t *testing.T) {
	s := sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
	cast0(t, s, 0, 1)
	waitT(t, s, 120)
	if s.Heroes[1].St.seized() {
		t.Fatal("the seize outlived 2 s")
	}
	s.control(&s.Heroes[1].Core, ctl(SKStun, 60, 1))
	if st := statusT(t, &s.Heroes[1].Core, SKStun); st.Left != 30 {
		t.Fatalf("a stun after a seize lasts %d ticks, want 30", st.Left)
	}

	s = sceneT(t, []kit.CharID{sec, lgl, sal, svc}, at(0, 0), at(200, 0), at(100, 0))
	cast0(t, s, 1, 1)
	if !s.Heroes[2].St.seized() {
		t.Fatal("not seized")
	}
	cast0(t, s, 0, 0)
	if s.Heroes[2].St.seized() {
		t.Fatal("the coffee did not remove the seize")
	}
}

// TestBurnoutComesThroughStrip: 假扣押 on a 工程師 under 通宵加班 leaves
// the ability 3 buff and its 爆肝 alike.
func TestBurnoutComesThroughStrip(t *testing.T) {
	s := sceneT(t, []kit.CharID{lgl, eng}, at(0, 0), at(100, 0))
	levelT(s, 1, 3)
	cast0(t, s, 1, 2)
	cast0(t, s, 0, 1)
	if !s.Heroes[1].St.has(SKAtkInterval) || len(s.Later) != 1 {
		t.Fatal("the strip took 通宵加班 or its 爆肝")
	}
	waitT(t, s, 7*TPS)
	if !s.Heroes[1].St.has(SKBurnout) {
		t.Fatal("no 爆肝")
	}
}

// TestLockedAbilityThreeKeepsItsCooldown: 死線提前 and 改需求 leave the
// cooldown of an ability 3 below level 3 alone (it shows locked).
func TestLockedAbilityThreeKeepsItsCooldown(t *testing.T) {
	s := sceneT(t, []kit.CharID{pm, sal, mgr, svc}, at(0, 0), at(100, 0), at(-100, 0))
	levelT(s, 0, 3)
	s.Heroes[2].CD = [3]int32{0, 0, 600}
	cast0(t, s, 0, 2)
	if s.Heroes[2].CD[2] != 599 {
		t.Fatalf("a locked ability 3 was cut to %d", s.Heroes[2].CD[2])
	}
}

// TestReturnLandsBesideAWallAndABox: a marker pressed against the north
// wall of the street is free, so the return lands on it; a marker under a
// box that came up since (the copier's, say) sends her to the nearest
// free point instead. CheckSolid holds at every tick (stepT).
func TestReturnLandsBesideAWallAndABox(t *testing.T) {
	s := sceneT(t, []kit.CharID{mkt, sal}, at(0, 0))
	stepTo(t, s, [6]Keys{0: KeyUp}, 120, func() bool {
		return pressed(s, world.LayerWalk, s.Heroes[0].Body.Pos(), world.PX(0, -1))
	})
	wall := s.Heroes[0].Body.Pos()
	waitT(t, s, 1)
	cast0(t, s, 0, 1)
	hold(t, s, [6]Keys{0: KeyDown | KeyRight}, 40)
	cast0(t, s, 0, 1)
	wantPos(t, s, 0, wall)

	s = sceneT(t, []kit.CharID{mkt, sal}, at(0, 0))
	cast0(t, s, 0, 1)
	hold(t, s, [6]Keys{0: KeyRight}, 60)
	s.Space.SetDynamic(0, world.FootOf(world.KindCopier).Box(at(0, 0)), true)
	cast0(t, s, 0, 1)
	if p := s.Heroes[0].Body.Pos(); p == at(0, 0) || world.DistPx(p, at(0, 0)) > 60 {
		t.Fatalf("returned to %v under the box", p)
	}
}

// TestSameTickStripAndCleanseAreSeatFree: 假扣押 on a 主管 casting 甩鍋 on
// the same tick strips it whichever of the two sits in the lower seat, and
// 老闆的咖啡 on an ally silenced by 已讀不回 on the same tick frees it
// either way; two controls landing on one tick after the chain gap are
// halved alike.
func TestSameTickStripAndCleanseAreSeatFree(t *testing.T) {
	for _, order := range [][]kit.CharID{{lgl, mgr}, {mgr, lgl}} {
		s := sceneT(t, order, at(0, 0), at(100, 0))
		l, m := 0, 1
		if order[0] == mgr {
			l, m = 1, 0
		}
		in := [6]Keys{}
		in[m] = KeyAb2
		castT(t, s, l, 1, in)
		if s.Heroes[m].St.has(SKReflect) || s.Heroes[m].St.has(SKDmgTaken) {
			t.Errorf("法務 in seat %d: 甩鍋 survived a same-tick 假扣押", l)
		}
	}
	for _, order := range [][]kit.CharID{{sec, eng, sal, svc}, {eng, sec, svc, sal}} {
		s := sceneT(t, order)
		sc, en, ally := 0, 1, 2
		if order[0] == eng {
			sc, en, ally = 1, 0, 3
		}
		put(t, s, sc, at(0, 0))
		put(t, s, ally, at(60, 0))
		put(t, s, en, at(160, 0))
		waitT(t, s, 1)
		in := [6]Keys{}
		in[en] = KeyAb2 // 已讀不回 on the ally (the nearest enemy 社畜 to the 工程師)
		castT(t, s, sc, 0, in)
		if v := &s.Heroes[ally]; v.St.silenced() || !v.St.has(SKImmune) {
			t.Errorf("seat order %v: the ally silenced %v, immune %v", order, v.St.silenced(), v.St.has(SKImmune))
		}
	}
	for _, first := range []SK{SKStun, SKRoot} {
		s := sceneT(t, []kit.CharID{sal, mgr}, at(0, 0))
		v := &s.Heroes[0].Core
		s.control(v, ctl(SKSilence, 30, 2))
		waitT(t, s, 31) // ended a tick ago: within the 2 s gap
		other := SKRoot
		if first == SKRoot {
			other = SKStun
		}
		s.control(v, ctl(first, 60, 2))
		s.control(v, ctl(other, 60, 2))
		if a, b := statusT(t, v, SKStun).Left, statusT(t, v, SKRoot).Left; a != 30 || b != 30 {
			t.Errorf("%d first: stun %d and root %d ticks, want both halved to 30", first, a, b)
		}
	}
}
