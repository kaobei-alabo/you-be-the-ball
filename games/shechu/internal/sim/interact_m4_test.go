package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The interactions design.md names between the eight 社畜 of M4 and the
// rest ("Control rules" and the 社畜's own lines).

// TestNoticeOnTheHeld: 存證信函 deals 30% more to a target that is
// seized (假扣押), and plain damage to one that is not.
func TestNoticeOnTheHeld(t *testing.T) {
	s := sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
	hold(t, s, [6]Keys{0: KeyAttack}, 30)
	wantHP(t, &s.Heroes[1].Core, 900-46)
	s.Heroes[0].AtkT = 0
	castT(t, s, 0, 1, [6]Keys{})
	hp := s.Heroes[1].HP
	stepTo(t, s, [6]Keys{0: KeyAttack}, 90, func() bool { return s.Heroes[1].HP < hp })
	waitT(t, s, 20)
	wantHP(t, &s.Heroes[1].Core, hp-46*1.3)
}

// TestPanIgnoresZoneTicks: 甩鍋 throws back direct hits only: the ticks of
// 改稿第 27 版's zone are not thrown, 可以再跳一點嗎's burst is.
func TestPanIgnoresZoneTicks(t *testing.T) {
	s := sceneT(t, []kit.CharID{dsg, mgr}, at(0, 0), at(100, 0))
	cast0(t, s, 1, 1) // 甩鍋
	evs := cast0(t, s, 0, 1)
	evs = append(evs, waitT(t, s, 61)...)
	for _, e := range of(evs, EvShot) {
		if ShotKind(e.T) == ShotPan {
			t.Fatalf("a zone tick was thrown back: %+v", e)
		}
	}
	evs = cast0(t, s, 0, 0)
	evs = append(evs, waitT(t, s, 1)...)
	n := 0
	for _, e := range of(evs, EvShot) {
		if ShotKind(e.T) == ShotPan {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d pans for the burst, want 1", n)
	}
}

// TestCoffeeInsideNonCompete: 老闆的咖啡 frees an ally standing in an
// enemy 競業禁止, but the circle still refuses its casts (it is no
// status).
func TestCoffeeInsideNonCompete(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, lgl, sal, svc}, at(0, 0), at(200, 0), at(100, 0))
	levelT(s, 1, 3)
	cast0(t, s, 1, 2) // on the 業務, the nearest enemy 社畜
	s.control(&s.Heroes[2].Core, ctl(SKSilence, 120, s.Heroes[1].ID))
	cast0(t, s, 0, 0)
	if s.Heroes[2].St.silenced() {
		t.Fatal("not freed")
	}
	if evs := cast0(t, s, 2, 1); len(casts(evs)) != 0 {
		t.Fatal("the coffee let a cast out of a 競業禁止")
	}
}

// TestShareJumpsToTheStandee: 爆紅 jumps to an enemy decoy as to a 社畜.
func TestShareJumpsToTheStandee(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, mkt}, at(0, 0), at(200, 0))
	levelT(s, 0, 3)
	levelT(s, 1, 3)
	cast0(t, s, 0, 2)
	d := &s.Decoy[world.TeamBlue]
	put(t, s, 1, at(160, 0)) // the decoy at 100 px is the nearest; 秘書 60 px past it
	waitT(t, s, 1)
	evs := cast0(t, s, 1, 2)
	ch := of(evs, EvChain)
	if len(ch) != 1 || ch[0].A != d.ID || ch[0].B != s.Heroes[0].ID {
		t.Fatalf("chain %+v, want the decoy then the 秘書", ch)
	}
	wantHP(t, &d.Core, 430-146)
	wantHP(t, &s.Heroes[0].Core, s.Heroes[0].MaxHP-146*0.85)
}

// TestPaybackIgnoresTheStandee: 帳目不符 counts what its target dealt her
// team's 社畜, never what it dealt their decoy.
func TestPaybackIgnoresTheStandee(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, eng, aud, svc}, at(0, 0), at(150, 0), at(60, -40))
	levelT(s, 0, 3)
	levelT(s, 2, 3)
	cast0(t, s, 0, 2)
	put(t, s, 1, at(130, 0))
	waitT(t, s, 1)
	hold(t, s, [6]Keys{1: KeyAttack}, 30) // the 工程師 shoots the decoy (the nearest)
	if s.Decoy[world.TeamBlue].HP == 430 {
		t.Fatal("the decoy was not hit")
	}
	put(t, s, 2, at(40, 0))
	waitT(t, s, 1)
	hp := s.Heroes[1].HP
	cast0(t, s, 2, 2)
	wantHP(t, &s.Heroes[1].Core, hp-(120+2*20))
}
