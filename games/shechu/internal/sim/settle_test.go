package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Tests of how displacements and own moves meet (displace.go): the seat a
// 社畜 sits in never decides the outcome, a displacement cannot be
// escaped by moving oneself, and a displacement cuts an own move short.

// gap is the distance in px between seats a and b.
func gap(s *State, a, b int) float64 {
	return world.DistPx(s.Heroes[a].Body.Pos(), s.Heroes[b].Body.Pos())
}

// TestSameTickCastsIgnoreTheSeat: 主管 presses 臨時開會 on the tick 業務
// presses 陌生開發 at him (and 實習生 轉正機會), 100 px apart. Whichever
// seat each sits in, the pull wins: the mover ends 30 px from 主管 (pulled
// 70 px, then stunned, which stops his own move), never left where he
// stood or dashed in.
func TestSameTickCastsIgnoreTheSeat(t *testing.T) {
	for _, c := range []struct {
		name  string
		mover kit.CharID
		slot  int8
	}{{"陌生開發", sal, 0}, {"轉正機會", itn, 2}} {
		for _, mgrSeat := range []int{0, 1} {
			mover := 1 - mgrSeat
			picks := make([]kit.CharID, 2)
			picks[mgrSeat], picks[mover] = mgr, c.mover
			spots := make([]world.Pt, 2)
			spots[mgrSeat], spots[mover] = at(0, 0), at(100, 0)
			s := sceneT(t, picks, spots...)
			levelT(s, 0, 3)
			levelT(s, 1, 3)
			var in [6]Keys
			in[mgrSeat], in[mover] = KeyAb3, abKeys[c.slot]
			if n := len(casts(stepT(t, s, in))); n != 2 {
				t.Fatalf("%s, 主管 on seat %d: %d casts, want 2", c.name, mgrSeat, n)
			}
			waitT(t, s, 30)
			if d := gap(s, 0, 1); d < 29 || d > 31 {
				t.Errorf("%s, 主管 on seat %d: ends %.1f px from 主管, want 30 (pulled)", c.name, mgrSeat, d)
			}
		}
	}
}

// TestADisplacementIsNotEscaped: 實習生 knocked back by 送水來了 cannot
// press 跑腿 or 準時下班 until the knockback is over; the press costs
// nothing, and she lands the full 90 px away.
func TestADisplacementIsNotEscaped(t *testing.T) {
	for _, slot := range []int8{0, 1} {
		s := sceneT(t, []kit.CharID{gen, itn}, at(0, 0), at(80, 0))
		levelT(s, 1, 3)
		cast0(t, s, 0, 0)
		stepTo(t, s, [6]Keys{}, 30, func() bool { return s.Heroes[1].Forced.Kind == forcedKnock })
		from := s.Heroes[1].Body.Pos()
		if evs := cast0(t, s, 1, slot); len(casts(evs)) != 0 {
			t.Fatalf("slot %d: cast while knocked back", slot)
		}
		wantCD(t, s, 1, slot, 0)
		stepTo(t, s, [6]Keys{}, 30, func() bool { return s.Heroes[1].Forced.Left == 0 })
		if d := world.DistPx(from, s.Heroes[1].Body.Pos()); d < 80 {
			t.Errorf("slot %d: knocked %.1f px after the press, the knockback was cut", slot, d)
		}
	}
}

// TestASwapCutsARunShort: 客服 swaps with 實習生 in the middle of her 跑腿
// at 客服. The run ends where the swap puts her, its hits never come, and
// (as when a wall stops it) with no 社畜 hit its cooldown is halved.
func TestASwapCutsARunShort(t *testing.T) {
	s := sceneT(t, []kit.CharID{itn, svc}, at(0, 0), at(130, 0))
	// 幫您轉接's 0.15 s wind-up ends with 實習生 90 px into her 170 px run,
	// 40 px short of 客服.
	if n := len(casts(stepT(t, s, [6]Keys{0: KeyAb1, 1: KeyAb2}))); n != 2 {
		t.Fatalf("%d casts, want 2", n)
	}
	waitT(t, s, 40)
	if s.Heroes[1].CD[1] == 0 {
		t.Fatal("no swap")
	}
	wantHP(t, &s.Heroes[1].Core, s.Heroes[1].MaxHP)
	if cd, full := s.Heroes[0].CD[0], Ticks(7); cd > full/2 {
		t.Errorf("cooldown %d after a run cut short with no 社畜 hit, want at most %d", cd, full/2)
	}
}

// TestMovesWithNoTargetGoTheWayWalked: 送水來了 and 跑腿 with no enemy in
// range are movement abilities, so they still go (design.md "Aim rules"):
// along the way the 社畜 last walked, even after a swing turned it toward
// what it hit (map.md 12.21), with the cooldown spent.
func TestMovesWithNoTargetGoTheWayWalked(t *testing.T) {
	for _, c := range []struct {
		char kit.CharID
		slot int8
		dist float64
	}{{gen, 0, 160}, {itn, 0, 150}, {sal, 0, 90}} {
		s := sceneT(t, []kit.CharID{c.char, svc}, at(0, 0), at(15, 0))
		hold(t, s, [6]Keys{0: KeyLeft}, 3)
		hold(t, s, [6]Keys{0: KeyAttack}, 2)
		if s.Heroes[0].Facing != 0 {
			t.Fatalf("char %d: facing %d after swinging east, want 0", c.char, s.Heroes[0].Facing)
		}
		put(t, s, 1, at(330, 0))
		from := s.Heroes[0].Body.Pos()
		if n := len(casts(cast0(t, s, 0, c.slot))); n != 1 {
			t.Fatalf("char %d: %d casts with no target, want 1", c.char, n)
		}
		waitT(t, s, 40)
		got := s.Heroes[0].Body.Pos().Sub(from)
		gx, gy := got.PxF()
		if gx > -c.dist+1 || gx < -c.dist-1 || gy != 0 {
			t.Errorf("char %d: went (%.1f, %.1f), want %.0f px west", c.char, gx, gy, c.dist)
		}
		if s.Heroes[0].CD[c.slot] == 0 {
			t.Errorf("char %d: no cooldown spent", c.char)
		}
	}
}

// TestATauntLetsAWindUpFinish: a taunt landing during 全棟停電's 0.5 s
// wind-up does not cancel it (design.md's control rules: only a stun or a
// silence cancels a wind-up; the taunt stops new abilities).
func TestATauntLetsAWindUpFinish(t *testing.T) {
	s := sceneT(t, []kit.CharID{gen, svc}, at(0, 0), at(60, 0))
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	cast0(t, s, 1, 0)
	if s.Heroes[0].St.taunter() == 0 {
		t.Fatal("總務 not taunted")
	}
	waitT(t, s, 40)
	if hp := s.Heroes[1].HP; hp >= s.Heroes[1].MaxHP {
		t.Error("the blackout did not go off under the taunt")
	}
}
