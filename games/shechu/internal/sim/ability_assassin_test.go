package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The abilities of the two melee assassins, 實習生 and 稽核 (design.md
// "Melee" 5 and "Added by the owner" 14), with the exact numbers of their
// rows.

// TestErrand: 跑腿 runs through the nearest enemy within 180 px and on
// behind it (150 px, or 40 px past a farther target), 80 to every enemy on
// the path; if no 社畜 was on it the cooldown is halved.
func TestErrand(t *testing.T) {
	s := sceneT(t, []kit.CharID{itn, sal}, at(0, 0), at(100, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(60, 8), 0)
	cast0(t, s, 0, 0)
	waitT(t, s, 14) // 150 px at 10 px a tick
	wantPos(t, s, 0, at(150, 0))
	wantHP(t, &s.Heroes[1].Core, 900-80)
	wantHP(t, &s.Minions[s.minionAt(m.ID)].Core, 300-80)
	wantCD(t, s, 0, 0, 420-14)

	s = sceneT(t, []kit.CharID{itn, sal}, at(0, 0))
	m = addMinionT(t, s, world.TeamRed, world.KindDispatch, at(140, 0), 0)
	cast0(t, s, 0, 0)
	waitT(t, s, 17) // 180 px (140 + 40 past) at 10 px a tick
	wantPos(t, s, 0, at(180, 0))
	wantHP(t, &s.Minions[s.minionAt(m.ID)].Core, 300-80)
	wantCD(t, s, 0, 0, 420-17-210)
}

// TestOffOnTime: 準時下班 dashes 120 px away from the nearest enemy (along
// the facing with none), then 2 s of +40% speed and +60% on the next
// attack within 3 s.
func TestOffOnTime(t *testing.T) {
	s := sceneT(t, []kit.CharID{itn, sal}, at(0, 0), at(50, 0))
	cast0(t, s, 0, 1)
	waitT(t, s, 11)
	wantPos(t, s, 0, at(-120, 0))
	noRush(s, 0)
	if got := s.Speed(0); got != 140 {
		t.Fatalf("speed %v, want 140", got)
	}
	put(t, s, 1, at(-90, 0))
	stepT(t, s, [6]Keys{0: KeyAttack})
	wantHP(t, &s.Heroes[1].Core, 900-56*1.6)
	if s.Heroes[0].St.has(SKNextAttack) {
		t.Fatal("the bonus was not used up")
	}

	s = sceneT(t, []kit.CharID{itn, sal}, at(0, 0))
	s.Heroes[0].Facing, s.Heroes[0].Walked = 4, 4 // west
	cast0(t, s, 0, 1)
	waitT(t, s, 11)
	wantPos(t, s, 0, at(-120, 0))
}

// TestFullTimeOffer: 轉正機會 (level 3) blinks beside the nearest enemy
// 社畜 within 220 px (placed by phys, a warp): 180 (+30 a level) plus 15% of
// its missing health; if it dies within 0.5 s, 80% of the cooldown comes
// back. A minion alone is no target.
func TestFullTimeOffer(t *testing.T) {
	s := sceneT(t, []kit.CharID{itn, sal}, at(0, 0), at(150, 0))
	levelT(s, 0, 3)
	s.Heroes[1].HP = 700
	w := s.Heroes[0].Body.WarpN()
	cast0(t, s, 0, 2)
	wantPos(t, s, 0, at(126, 0))
	if s.Heroes[0].Body.WarpN() != w+1 {
		t.Fatal("a blink is a warp")
	}
	wantHP(t, &s.Heroes[1].Core, 700-(180+60+0.15*200))
	wantCD(t, s, 0, 2, 2280)
	waitT(t, s, 30)
	if s.Heroes[1].St.has(SKRefund) {
		t.Fatal("the refund watch outlived 0.5 s")
	}

	s = sceneT(t, []kit.CharID{itn, sal}, at(0, 0), at(150, 0))
	levelT(s, 0, 3)
	s.Heroes[1].HP = 100
	cast0(t, s, 0, 2)
	if !s.Heroes[1].Dead {
		t.Fatal("the target lived")
	}
	wantCD(t, s, 0, 2, 2280-1824)

	s = sceneT(t, []kit.CharID{itn, sal}, at(0, 0))
	addMinionT(t, s, world.TeamRed, world.KindDispatch, at(100, 0), 0)
	levelT(s, 0, 3)
	if evs := cast0(t, s, 0, 2); len(of(evs, EvNoTarget)) != 1 || len(casts(evs)) != 0 {
		t.Fatalf("with a minion only: %+v", evs)
	}
	wantCD(t, s, 0, 2, 0)
}

// TestPutOnWatch: 列管 — a stamp flies (480 px/s) to the nearest enemy
// 社畜 within 200 px: 40 (+6 a level) and it is flagged for 6 s; one flag
// at a time.
func TestPutOnWatch(t *testing.T) {
	s := sceneT(t, []kit.CharID{aud, sal, itn, svc}, at(0, 0), at(100, 0), at(-300, 0), at(-150, 0))
	evs := cast0(t, s, 0, 0)
	if sh := of(evs, EvShot); len(sh) != 1 || sh[0].T != uint8(ShotAbility) || sh[0].B != HeroID(1) {
		t.Fatalf("shots %+v", sh)
	}
	stepTo(t, s, [6]Keys{}, 20, func() bool { return s.Heroes[1].HP < s.Heroes[1].MaxHP })
	wantHP(t, &s.Heroes[1].Core, 900-40)
	if f := s.Heroes[0].Flag; f.On != HeroID(1) || f.Left != 360 {
		t.Fatalf("flag %+v", f)
	}
	waitT(t, s, 540)
	put(t, s, 3, at(-60, 0))
	cast0(t, s, 0, 0)
	stepTo(t, s, [6]Keys{}, 20, func() bool { return s.Heroes[0].Flag.On == HeroID(3) })
}

// TestSurpriseAudit: 突擊檢查 — with the flagged 社畜 within 360 px 稽核
// warps 30 px past it, on the side away from her, and deals 110 (+16 a
// level); the flag is used up. With no flag, or the flag too far, the key
// does nothing and costs nothing.
func TestSurpriseAudit(t *testing.T) {
	s := sceneT(t, []kit.CharID{aud, sal}, at(0, 0), at(100, 0))
	if evs := cast0(t, s, 0, 1); len(of(evs, EvNoTarget)) != 1 {
		t.Fatalf("no flag: %+v", evs)
	}
	wantCD(t, s, 0, 1, 0)
	waitT(t, s, 1) // let the key go: the next press is a new edge
	s.Heroes[0].Flag.On, s.Heroes[0].Flag.Left = HeroID(1), 300
	cast0(t, s, 0, 1)
	wantPos(t, s, 0, at(130, 0))
	wantHP(t, &s.Heroes[1].Core, 900-110)
	if s.Heroes[0].Flag.On != 0 {
		t.Fatal("the flag was not used up")
	}
	wantCD(t, s, 0, 1, 720)

	s = sceneT(t, []kit.CharID{aud, sal}, at(-180, 0), at(190, 0))
	s.Heroes[0].Flag.On, s.Heroes[0].Flag.Left = HeroID(1), 300
	if evs := cast0(t, s, 0, 1); len(of(evs, EvNoTarget)) != 1 {
		t.Fatalf("flag 370 px away: %+v", evs)
	}
}

// TestBooksDontBalance: 帳目不符 (level 3) — the nearest enemy 社畜 within
// 140 px takes 120 (+20 a level) plus 40% of what it dealt her team's 社畜
// in the last 4 s, at most 400 more; damage to minions does not count.
func TestBooksDontBalance(t *testing.T) {
	s := sceneT(t, []kit.CharID{aud, sal}, at(0, 0), at(30, 0))
	levelT(s, 0, 3)
	stepT(t, s, [6]Keys{1: KeyAttack}) // 業務 hits her for 48
	cast0(t, s, 0, 2)
	wantHP(t, &s.Heroes[1].Core, 900-(160+0.4*48))

	s = sceneT(t, []kit.CharID{aud, sal}, at(0, 0), at(30, 0))
	levelT(s, 0, 3)
	s.Heroes[1].DealtQ[3] = 5000
	cast0(t, s, 0, 2)
	wantHP(t, &s.Heroes[1].Core, 900-(160+400))

	s = sceneT(t, []kit.CharID{aud, sal}, at(-100, 0), at(30, 0))
	addMinionT(t, s, world.TeamBlue, world.KindDispatch, at(55, 0), 0)
	stepT(t, s, [6]Keys{1: KeyAttack})
	if d := s.Heroes[1].dealt(); d != 0 {
		t.Fatalf("hits on a minion counted %v", d)
	}
}
