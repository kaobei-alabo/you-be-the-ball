package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The rules for a player who drops (design.md "Flow", architecture 4.13):
// the 社畜 goes 去開會 at its spot by the 總公司 (through phys), is out of
// every search, area, aura and share, has nothing of its own left in
// play, and comes back from that spot when the player does.

// wantMeeting fails t unless seat is in its meeting: on its home spot,
// which is free ground for its foot, and out of play.
func wantMeeting(t *testing.T, s *State, seat int) {
	t.Helper()
	h := &s.Heroes[seat]
	if !h.Meeting || h.Body.Pos() != s.homeOf(seat) || s.live(h.ID) {
		t.Fatalf("seat %d: meeting %v at %v (home %v), live %v", seat, h.Meeting, h.Body.Pos(), s.homeOf(seat), s.live(h.ID))
	}
	if !s.Space.Free(world.LayerWalk, world.FootOf(world.KindHero), h.Body.Pos()) {
		t.Fatalf("seat %d meets inside a solid at %v", seat, h.Body.Pos())
	}
	if h.St.N != 0 || h.Cast.On || h.Forced.Left != 0 || h.Recast.Left != 0 || h.Flag.On != 0 {
		t.Fatalf("seat %d took things into its meeting: %d statuses, cast %v, forced %d, marker %d, flag %d",
			seat, h.St.N, h.Cast.On, h.Forced.Left, h.Recast.Left, h.Flag.On)
	}
}

// TestAMeetingEndsWhatItHadGoing: Away in the middle of each thing a 社畜
// can have going sends it to its meeting on the next tick with an
// EvMeeting and a warp, ends that thing exactly as the case says, and
// Back brings it out from the same free spot (EvBack), walking again.
func TestAMeetingEndsWhatItHadGoing(t *testing.T) {
	cases := []struct {
		name  string
		picks []kit.CharID
		set   func(t *testing.T, s *State)
		check func(t *testing.T, s *State, evs []Event)
	}{
		{"fighting", []kit.CharID{sal, svc}, func(t *testing.T, s *State) {
			hold(t, s, [6]Keys{KeyAttack, KeyAttack}, 30)
		}, func(t *testing.T, s *State, evs []Event) {
			hp := s.Heroes[0].HP
			hold(t, s, [6]Keys{1: KeyAttack | KeyLeft}, 2*TPS)
			if s.Heroes[0].HP != hp {
				t.Errorf("hurt in a meeting: %v → %v", hp, s.Heroes[0].HP)
			}
		}},
		{"winding up", []kit.CharID{gen, svc}, func(t *testing.T, s *State) {
			levelT(s, 0, 3)
			cast0(t, s, 0, 2) // 全棟停電: a 0.5 s wind-up
			if !s.Heroes[0].Cast.On {
				t.Fatal("no wind-up")
			}
		}, func(t *testing.T, s *State, evs []Event) {
			c := of(evs, EvCancel)
			if len(c) != 1 || c[0].A != HeroID(0) || int(c[0].N) != abilityKind(gen, 2) {
				t.Errorf("cancel events %+v", c)
			}
			hp := s.Heroes[1].HP
			waitT(t, s, TPS)
			if s.Heroes[1].HP != hp {
				t.Error("the cancelled 全棟停電 went off")
			}
		}},
		{"flagged", []kit.CharID{sal, aud}, func(t *testing.T, s *State) {
			cast0(t, s, 1, 0)
			stepTo(t, s, [6]Keys{}, 30, func() bool { return s.Heroes[1].Flag.On == HeroID(0) })
		}, func(t *testing.T, s *State, evs []Event) {
			if s.Heroes[1].Flag.On != 0 {
				t.Error("the flag on a 社畜 in a meeting stayed")
			}
		}},
		{"flagging", []kit.CharID{aud, sal}, func(t *testing.T, s *State) {
			cast0(t, s, 0, 0)
			stepTo(t, s, [6]Keys{}, 30, func() bool { return s.Heroes[0].Flag.On == HeroID(1) })
		}, func(t *testing.T, s *State, evs []Event) {}},
		{"decoy out", []kit.CharID{sec, eng}, func(t *testing.T, s *State) {
			levelT(s, 0, 3)
			cast0(t, s, 0, 2)
			if !s.Decoy[world.TeamBlue].Body.Live() {
				t.Fatal("no decoy")
			}
		}, func(t *testing.T, s *State, evs []Event) {
			if d := &s.Decoy[world.TeamBlue]; d.Body.Live() || d.HP != 0 {
				t.Errorf("her decoy outlived her leaving: live %v HP %v", d.Body.Live(), d.HP)
			}
			if len(of(evs, EvDeath)) != 0 {
				t.Error("the decoy was killed, not taken away")
			}
		}},
		{"marker set", []kit.CharID{mkt, sal}, func(t *testing.T, s *State) {
			cast0(t, s, 0, 1)
			if s.Heroes[0].Recast.Left == 0 {
				t.Fatal("no marker")
			}
		}, func(t *testing.T, s *State, evs []Event) {}},
		{"zone laid", []kit.CharID{gen, sal}, func(t *testing.T, s *State) {
			cast0(t, s, 0, 1) // 小心地滑: a puddle that stays where it was laid
			if len(s.Zones) != 1 {
				t.Fatalf("%d zones", len(s.Zones))
			}
		}, func(t *testing.T, s *State, evs []Event) {
			if len(s.Zones) != 0 {
				t.Errorf("its puddle stayed: %+v", s.Zones)
			}
		}},
		{"slowed and stunned", []kit.CharID{sal, svc}, func(t *testing.T, s *State) {
			s.Heroes[0].St.add(Status{Kind: SKSlow, Src: HeroID(1), Left: 5 * TPS, Mag: 0.3})
			s.control(&s.Heroes[0].Core, ctl(SKStun, 120, 1))
		}, func(t *testing.T, s *State, evs []Event) {}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := sceneT(t, c.picks, at(0, 0), at(100, 0))
			c.set(t, s)
			h := &s.Heroes[0]
			warp := h.Body.WarpN()
			s.Away(0)
			evs := stepT(t, s, [6]Keys{KeyAttack | KeyAb1 | KeyAb2 | KeyAb3})
			wantMeeting(t, s, 0)
			if m := of(evs, EvMeeting); len(m) != 1 || m[0].A != h.ID || h.Body.WarpN() != warp+1 {
				t.Fatalf("meeting events %+v, warp %d (was %d)", m, h.Body.WarpN(), warp)
			}
			c.check(t, s, evs)
			waitT(t, s, 2*TPS)
			wantMeeting(t, s, 0)
			s.Back(0)
			evs = stepT(t, s, [6]Keys{KeyUp})
			if len(of(evs, EvBack)) != 1 || h.Meeting || h.Away || !s.live(h.ID) {
				t.Fatalf("back: events %+v, meeting %v, live %v", evs, h.Meeting, s.live(h.ID))
			}
			home := s.homeOf(0)
			hold(t, s, [6]Keys{KeyUp}, TPS)
			if h.Body.Pos() == home {
				t.Error("back, but it does not walk")
			}
		})
	}
}

// TestAMeetingIsOutOfPlay: a 社畜 in a meeting is no target, in no area,
// healed by nothing (not even its 總公司, beside which it sits), and gets
// no share of a kill it helped with or of a building's fall; its teammate
// takes the whole.
func TestAMeetingIsOutOfPlay(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc, gen, itn}, at(0, 0), at(60, 0), at(-30, 0))
	s.noCamps = true
	hitNow(s, Hit{From: HeroID(2), Seat: 2, Team: world.TeamBlue, To: HeroID(1), Dmg: 10, Kind: HitMelee})
	mate := &s.Heroes[2]
	mate.HP = 500
	s.Away(2)
	waitT(t, s, 1)
	wantMeeting(t, s, 2)
	home := mate.Body.Pos()
	for _, id := range s.inCircle(nil, home, 300) {
		if id == mate.ID {
			t.Fatal("an area found the 社畜 in its meeting")
		}
	}
	var p pick
	s.offerHeroes(&p, world.TeamBlue, home, 300)
	if p.ok && p.id() == mate.ID {
		t.Fatal("a search found the 社畜 in its meeting")
	}
	waitT(t, s, 2*TPS)
	if mate.HP != 500 {
		t.Fatalf("healed in a meeting by its 總公司: %v", mate.HP)
	}
	xp0, xp2 := s.Heroes[0].XP, mate.XP
	kill(s, 1, 0)
	if got := s.Heroes[0].XP - xp0; got != 120 || mate.XP != xp2 || mate.Stats.Assists != 0 {
		t.Fatalf("kill: the killer got %v XP (want all 120), the one away %v XP and %d assists",
			got, mate.XP-xp2, mate.Stats.Assists)
	}
	xp0 = s.Heroes[0].XP
	i := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneMid)
	hitNow(s, Hit{From: HeroID(0), Seat: 0, Team: world.TeamBlue, To: BldgID(i), Dmg: 1e9, Kind: HitMelee})
	if !s.Bldg[i].Fallen || s.Heroes[0].XP-xp0 != bldgXP[world.TierOffice] || mate.XP != xp2 {
		t.Fatalf("building: fallen %v, XP %v and %v", s.Bldg[i].Fallen, s.Heroes[0].XP-xp0, mate.XP-xp2)
	}
}

// TestAwayWhileDead: a 社畜 that goes away while dead respawns straight
// into its meeting (on its spot, no second EvMeeting: the drop sent it) and comes
// out on Back; one that is back before its respawn respawns as usual.
func TestAwayWhileDead(t *testing.T) {
	for _, backFirst := range []bool{false, true} {
		s := sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(100, 0))
		h := &s.Heroes[0]
		kill(s, 0, 1)
		s.Away(0)
		waitT(t, s, TPS)
		if backFirst {
			s.Back(0)
		}
		evs := stepTo(t, s, [6]Keys{}, 20*TPS, func() bool { return !h.Dead })
		backs := 0
		if backFirst {
			backs = 1 // the meeting began at the drop, so Back ends it
		}
		if len(of(evs, EvRespawn)) != 1 || len(of(evs, EvMeeting)) != 0 || len(of(evs, EvBack)) != backs {
			t.Fatalf("back first %v: events %+v", backFirst, evs)
		}
		if backFirst {
			if h.Meeting || !s.live(h.ID) {
				t.Fatalf("respawned into a meeting it had come back from")
			}
			continue
		}
		wantMeeting(t, s, 0)
		s.Back(0)
		if evs := stepT(t, s, [6]Keys{}); len(of(evs, EvBack)) != 1 || !s.live(h.ID) {
			t.Fatalf("back: %+v", evs)
		}
	}
}

// TestForfeitAfterFifteenSeconds: a team whose every player has been away
// ForfeitAfter (900 ticks) loses on exactly that tick, with a forfeit
// ending and result; coming back resets the count; a team with one
// player left plays on; both teams gone at once is a draw.
func TestForfeitAfterFifteenSeconds(t *testing.T) {
	n := int(Ticks(ForfeitAfter))
	cases := []struct {
		name   string
		seats  int
		away   []int
		backAt int // ticks after Away when every away seat comes back and leaves again; 0 never
		want   int // ticks until the Ending; 0: none within 2n
		reason EndReason
		loser  world.Team
	}{
		{"1v1", 2, []int{1}, 0, n, EndForfeit, world.TeamRed},
		{"blue 1v1", 2, []int{0}, 0, n, EndForfeit, world.TeamBlue},
		{"back just in time", 2, []int{1}, n - 1, 2*n - 1, EndForfeit, world.TeamRed},
		{"one of two", 4, []int{1}, 0, 0, EndNone, 0},
		{"both of two", 4, []int{1, 3}, 0, n, EndForfeit, world.TeamRed},
		{"everyone", 4, []int{0, 1, 2, 3}, 0, n, EndDraw, world.TeamNeutral},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newT(c.seats, 1)
			s.noWaves = true
			toFight(t, s)
			for _, i := range c.away {
				s.Away(i)
			}
			got := 0
			for k := 1; k <= 2*n && got == 0; k++ {
				if k == c.backAt+1 && c.backAt > 0 {
					for _, i := range c.away {
						s.Back(i)
						s.Away(i)
					}
				}
				stepT(t, s, [6]Keys{})
				if s.Phase == PhaseEnding {
					got = k
				}
			}
			if got != c.want || s.End.Reason != c.reason || c.want > 0 && s.End.Loser != c.loser {
				t.Fatalf("ending after %d ticks (want %d), %+v", got, c.want, s.End)
			}
			if c.want == 0 {
				return
			}
			hold(t, s, [6]Keys{}, int(Ticks(EndingTime)))
			over, r := s.Over()
			if !over || r.Reason != reasonNames[c.reason] || r.Winner != map[world.Team]string{world.TeamRed: "blue", world.TeamBlue: "red", world.TeamNeutral: ""}[c.loser] {
				t.Fatalf("over %v, result %+v", over, r)
			}
		})
	}
}

// TestShortHandedBonus: once a teammate has been away longer than
// ShortAfter, a 社畜's most health grows by ShortBonus (its health keeping
// its share) and every hit it deals by the same; a level-up grows by the
// bonus too; when the teammate is back the bonus goes. The other team is
// untouched.
func TestShortHandedBonus(t *testing.T) {
	s := sceneT(t, []kit.CharID{sal, svc, gen, itn}, at(0, 0), at(60, 0))
	red, blue := &s.Heroes[1], &s.Heroes[0]
	base := kit.Get(svc).HPAt(1)
	red.HP = base / 2
	s.Away(3)
	waitT(t, s, int(Ticks(ShortAfter)))
	if red.Short != 0 || red.MaxHP != base {
		t.Fatalf("the bonus came early: %d, %v", red.Short, red.MaxHP)
	}
	waitT(t, s, 1)
	if red.Short != 1 || !near(red.MaxHP, base*1.15) || !near(red.HP, base*1.15/2) || blue.Short != 0 || s.Heroes[3].Short != 0 {
		t.Fatalf("short %d, HP %v of %v; blue short %d", red.Short, red.HP, red.MaxHP, blue.Short)
	}
	hp := blue.HP
	hitNow(s, Hit{From: red.ID, Seat: 1, Team: world.TeamRed, To: blue.ID, Dmg: 100, Kind: HitAbility})
	if !near(hp-blue.HP, 115) {
		t.Fatalf("the short team's hit took %v, want 115", hp-blue.HP)
	}
	hp = red.HP
	hitNow(s, Hit{From: blue.ID, Seat: 0, Team: world.TeamBlue, To: red.ID, Dmg: 100, Kind: HitAbility})
	if !near(hp-red.HP, 100) {
		t.Fatalf("the full team's hit took %v, want 100", hp-red.HP)
	}
	levelT(s, 1, 3)
	if !near(red.MaxHP, kit.Get(svc).HPAt(3)*1.15) {
		t.Fatalf("level 3 with the bonus: %v, want %v", red.MaxHP, kit.Get(svc).HPAt(3)*1.15)
	}
	share := red.HP / red.MaxHP
	s.Back(3)
	waitT(t, s, 1)
	if red.Short != 0 || red.MaxHP != kit.Get(svc).HPAt(3) || !near(red.HP/red.MaxHP, share) {
		t.Fatalf("back: short %d, HP %v of %v (share %v, was %v)", red.Short, red.HP, red.MaxHP, red.HP/red.MaxHP, share)
	}
}
