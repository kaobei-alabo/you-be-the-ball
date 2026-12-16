package sim

import (
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// More drop rules (architecture 4.13), found in review: a drop while
// dead, a drop in the middle of any cast, three drops on one tick, the
// Lineup not counting as away time, and the pan not carrying the
// attacker's short-handed bonus.

// TestAwayWhileDeadEndsItsThings: a 社畜 whose player drops while it is
// dead goes 去開會 at once all the same: its decoy and its zones go and
// every screen gets one EvMeeting, so the drop line comes with the return
// line. Its respawn adds no second EvMeeting.
func TestAwayWhileDeadEndsItsThings(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, svc, sal, gen}, at(0, 0), at(200, 0))
	s.noCamps = true
	levelT(s, 0, 8)
	stepT(t, s, [6]Keys{0: KeyRight})
	cast0(t, s, 0, 2) // 董事長立牌
	waitT(t, s, 1)
	if !s.Decoy[world.TeamBlue].Body.Live() {
		t.Fatal("no decoy")
	}
	s.Zones = append(s.Zones, Zone{Owner: s.Heroes[0].ID, Seat: 0, Team: world.TeamBlue, Char: gen, Slot: 1, At: s.Heroes[0].Body.Pos(), Left: 10 * TPS})
	kill(s, 0, 1)
	s.Away(0)
	evs := stepT(t, s, [6]Keys{})
	if m := of(evs, EvMeeting); len(m) != 1 || m[0].A != s.Heroes[0].ID {
		t.Fatalf("meeting events %+v, want one", m)
	}
	if s.Decoy[world.TeamBlue].Body.Live() {
		t.Fatal("the decoy outlived a drop while dead")
	}
	for _, z := range s.Zones {
		if z.Owner == s.Heroes[0].ID {
			t.Fatal("a zone outlived a drop while dead")
		}
	}
	h := &s.Heroes[0]
	evs = stepTo(t, s, [6]Keys{}, 30*TPS, func() bool { return !h.Dead })
	if len(of(evs, EvMeeting)) != 0 {
		t.Fatalf("a second EvMeeting at the respawn: %+v", of(evs, EvMeeting))
	}
	wantMeeting(t, s, 0)
	s.Back(0)
	if evs := stepT(t, s, [6]Keys{}); len(of(evs, EvBack)) != 1 {
		t.Fatalf("back: %+v", evs)
	}
}

// TestAwayFromEveryCast: for each 社畜 and each of its abilities, the
// caster or its target drops 0 to 15 ticks after the cast, so in the
// middle of a dash, a knockback, a pull or a wind-up. Each one meets on
// its free home spot (stepT checks CheckSolid every tick), comes back and
// walks about.
func TestAwayFromEveryCast(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 23))
	for _, c := range allChars() {
		for slot := range int8(3) {
			for _, target := range []bool{false, true} {
				for _, delay := range []int{0, 1, 2, 4, 8, 15} {
					s := sceneT(t, []kit.CharID{c, svc}, at(0, 0), at(70, 0))
					levelT(s, 0, 8)
					stepT(t, s, [6]Keys{0: KeyRight, 1: KeyLeft})
					cast0(t, s, 0, slot)
					waitT(t, s, delay)
					seat := map[bool]int{false: 0, true: 1}[target]
					if s.Heroes[seat].Dead {
						continue
					}
					s.Away(seat)
					stepT(t, s, [6]Keys{})
					wantMeeting(t, s, seat)
					waitT(t, s, 20)
					wantMeeting(t, s, seat)
					s.Back(seat)
					for range 60 {
						var in [6]Keys
						in[seat] = Keys(1 << r.IntN(4))
						stepT(t, s, in)
					}
				}
			}
		}
	}
}

// TestThreeMeetOnOneTick: a whole 3v3 team going away on one tick meets on
// three separate free spots, and comes back from them on one tick.
func TestThreeMeetOnOneTick(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		s := newT(6, seed)
		s.noWaves = true
		toFight(t, s)
		r := rand.New(rand.NewPCG(seed, 5))
		for range 120 {
			var in [6]Keys
			for i := range in {
				in[i] = Keys(1<<r.IntN(4)) | KeyAttack
			}
			stepT(t, s, in)
		}
		team := []int{1, 3, 5}
		for _, i := range team {
			s.Away(i)
		}
		stepT(t, s, [6]Keys{})
		seen := map[world.Pt]bool{}
		for _, i := range team {
			if s.Heroes[i].Dead {
				continue
			}
			wantMeeting(t, s, i)
			if p := s.Heroes[i].Body.Pos(); seen[p] {
				t.Fatalf("seed %d: two meet on one spot %v", seed, p)
			} else {
				seen[p] = true
			}
		}
		for _, i := range team {
			s.Back(i)
		}
		for range 60 {
			stepT(t, s, [6]Keys{1: KeyUp, 3: KeyLeft, 5: KeyDown})
		}
	}
}

// TestTheLineupIsNotAwayTime: a seat away from the Lineup on starts its
// away count with the 3-2-1, as the forfeit and the bonus say.
func TestTheLineupIsNotAwayTime(t *testing.T) {
	s := newT(2, 1)
	for s.Phase != PhaseLineup {
		stepT(t, s, [6]Keys{})
	}
	s.Away(1)
	for s.Phase == PhaseLineup {
		stepT(t, s, [6]Keys{})
	}
	if got := s.Heroes[1].AwayFor; got > 1 {
		t.Fatalf("away for %d ticks at the 3-2-1, want at most 1", got)
	}
}

// TestThePanCarriesOnlyItsOwnersBonus: a short-handed team's hit on a
// 主管 under 甩鍋 throws a pan of a fifth of the hit as dealt, before the
// attacker's bonus; the pan is the 主管's, so only his bonus (none here)
// applies to it.
func TestThePanCarriesOnlyItsOwnersBonus(t *testing.T) {
	s := sceneT(t, []kit.CharID{mgr, sal, itn, gen}, at(0, 0), at(30, 0))
	s.noCamps = true
	s.Away(3)
	waitT(t, s, int(Ticks(ShortAfter))+1)
	if s.Heroes[1].Short != 1 {
		t.Fatalf("red is not short: %d", s.Heroes[1].Short)
	}
	cast0(t, s, 0, 1) // 甩鍋
	hp := s.Heroes[1].HP
	stepT(t, s, [6]Keys{1: KeyAttack})
	waitT(t, s, 1)
	if got := hp - s.Heroes[1].HP; !near(got, 48*0.2) {
		t.Fatalf("the pan took %v, want %v (the hit before the attacker's bonus)", got, 48*0.2)
	}
}

// TestNobodyScoredNoMVP: 本月最佳員工 is the best score above 0 on the
// winning side; when nobody scored (a draw with every score at zero) it is
// nobody (-1, 「本月從缺」), not the first seat.
func TestNobodyScoredNoMVP(t *testing.T) {
	s := newT(4, 1)
	if got := s.MVP(); got != -1 {
		t.Fatalf("nobody scored, MVP %d", got)
	}
	s.Heroes[2].Stats.Damage = 300
	if got := s.MVP(); got != 2 {
		t.Fatalf("MVP %d, want seat 2, the only one who scored", got)
	}
}
