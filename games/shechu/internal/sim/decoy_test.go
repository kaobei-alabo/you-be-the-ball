package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 董事長立牌 rule in full (design.md 秘書 3 and "Control rules"): it
// counts as an enemy 社畜 for every target search, takes damage only,
// gives nothing when it falls, is nobody's teammate, stands on free ground
// placed through phys (CheckSolid covers it: every stepT checks), and
// there is at most one.

// standeeT is a 秘書 (level 3, seat 0) at the centre who has just set her
// decoy toward an enemy at at(200, 0), with the picks after her.
func standeeT(t *testing.T, picks ...kit.CharID) *State {
	t.Helper()
	s := sceneT(t, append([]kit.CharID{sec}, picks...), at(0, 0), at(200, 0))
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	return s
}

// TestStandeeIsSet: 60 px from her toward the nearest enemy, 350 (+40 a
// level) HP, a fixed body on the Walk layer, for 6 s; a second one
// replaces the first.
func TestStandeeIsSet(t *testing.T) {
	s := standeeT(t, eng)
	d := &s.Decoy[world.TeamBlue]
	if !d.Body.Live() || d.Body.Pos() != at(60, 0) || d.HP != 430 || d.Left != 6*TPS || d.BK != world.KindDecoy {
		t.Fatalf("decoy %+v at %v", d.Core, d.Body.Pos())
	}
	if world.BodyKind(kit.DecoyKind) != world.KindDecoy {
		t.Fatal("kit.DecoyKind is not world.KindDecoy")
	}
	w := d.Body.WarpN()
	put(t, s, 0, at(-100, 0))
	s.Heroes[0].CD[2] = 0
	waitT(t, s, 1)
	cast0(t, s, 0, 2)
	if d.Body.Pos() != at(-40, 0) || d.Body.WarpN() != w+1 {
		t.Fatalf("the second decoy at %v (warp %d, was %d)", d.Body.Pos(), d.Body.WarpN(), w)
	}
	waitT(t, s, 6*TPS)
	if d.Body.Live() {
		t.Fatal("the decoy outlived 6 s")
	}
}

// TestStandeeDrawsFire: an enemy marksman between them shoots the nearer
// decoy, an "enemy 社畜" row (已讀不回) picks it, and only its damage
// lands; 退件 does not move it; a minion goes for it; it gives no XP.
func TestStandeeDrawsFire(t *testing.T) {
	s := standeeT(t, eng)
	d := &s.Decoy[world.TeamBlue]
	put(t, s, 1, at(150, 0))
	waitT(t, s, 1)
	hold(t, s, [6]Keys{1: KeyAttack}, 20)
	wantHP(t, &d.Core, 430-54)
	if c := casts(cast0(t, s, 1, 1)); len(c) != 1 || c[0].B != d.ID {
		t.Fatalf("已讀不回 at %+v, want the decoy", c)
	}
	wantHP(t, &d.Core, 430-54-40)
	if d.St.N != 0 {
		t.Fatalf("statuses on the decoy: %v", d.St.A[:d.St.N])
	}
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(100, 0), 0)
	s.minionTargets()
	if m := &s.Minions[s.minionAt(m.ID)]; m.Target != d.ID {
		t.Fatalf("the minion goes for %d, want the decoy", m.Target)
	}
	xp := s.Heroes[1].XP
	d.HP = 1
	evs := hold(t, s, [6]Keys{1: KeyAttack}, 70)
	if d.Body.Live() || s.Heroes[1].XP != xp || s.Kills[world.TeamRed] != 0 {
		t.Fatalf("the decoy fell: live %v, XP %v (was %v), kills %v", d.Body.Live(), s.Heroes[1].XP, xp, s.Kills)
	}
	if dd := of(evs, EvDeath); len(dd) != 1 || dd[0].A != d.ID || dd[0].T != uint8(UnitDecoy) {
		t.Fatalf("deaths %+v", dd)
	}
}

// TestStandeeTakesDamageOnly: knockback, the flag, seize and strip,
// cooldown changes and the mark do nothing to it; its damage does.
func TestStandeeTakesDamageOnly(t *testing.T) {
	for _, c := range []struct {
		char kit.CharID
		slot int8
		dmg  float64
	}{{acc, 0, 80}, {aud, 0, 40}, {lgl, 1, 30}, {pm, 0, 55}} {
		s := standeeT(t, c.char)
		d := &s.Decoy[world.TeamBlue]
		put(t, s, 1, at(120, 0))
		waitT(t, s, 1)
		evs := cast0(t, s, 1, c.slot)
		waitT(t, s, 30)
		if cs := casts(evs); len(cs) != 1 || cs[0].B != d.ID {
			t.Fatalf("%s: casts %+v, want at the decoy", kit.Get(c.char).Ab[c.slot].Name, cs)
		}
		wantHP(t, &d.Core, 430-c.dmg)
		if d.Body.Pos() != at(60, 0) || d.St.N != 0 || s.Heroes[1].Flag.On != 0 {
			t.Fatalf("%s: decoy at %v with %v, flag %d", kit.Get(c.char).Ab[c.slot].Name, d.Body.Pos(), d.St.A[:d.St.N], s.Heroes[1].Flag.On)
		}
	}
}

// TestStandeeIsNoTeammate: a heal never picks it, and 稽核's 抽查 still
// counts the 秘書 standing by it as alone (+25%).
func TestStandeeIsNoTeammate(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, aud, hr, svc}, at(0, 0), at(200, 0), at(-100, 0))
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	d := &s.Decoy[world.TeamBlue]
	d.HP = 100
	put(t, s, 2, at(-80, 0))
	waitT(t, s, 1)
	if c := casts(cast0(t, s, 2, 0)); len(c) != 1 || c[0].B != s.Heroes[2].ID {
		t.Fatalf("員工關懷 at %+v, want herself", c)
	}
	put(t, s, 1, at(30, 30))
	put(t, s, 2, at(-300, 0))
	waitT(t, s, 1)
	if !s.isolated(s.Heroes[0].ID, kit.IsolatedR) {
		t.Fatal("the decoy counted as her teammate")
	}
}

// TestBuildingsRankTheStandeeAfterMinions: a building shoots the decoy
// over a 社畜, a minion over the decoy, and drops the decoy as soon as a
// minion comes into range.
func TestBuildingsRankTheStandeeAfterMinions(t *testing.T) {
	i := bldgOf(t, world.TeamRed, world.TierOffice, world.LaneMid)
	s := sceneT(t, []kit.CharID{sec, sal}, beside(t, newT(2, 1), i, 60))
	levelT(s, 0, 3)
	d := &s.Decoy[world.TeamBlue]
	cast0(t, s, 0, 2) // no enemy near: along her facing
	if !d.Body.Live() {
		t.Fatal("no decoy")
	}
	waitT(t, s, 2)
	if s.Bldg[i].Target != d.ID {
		t.Fatalf("the 營業所 shoots %d, want the decoy", s.Bldg[i].Target)
	}
	addMinionT(t, s, world.TeamBlue, world.KindDispatch, s.Space.PlaceNear(world.LayerMinionLane,
		world.FootOf(world.KindDispatch), beside(t, s, i, 40), beside(t, s, i, 40)), 0)
	waitT(t, s, 1)
	if id := s.Bldg[i].Target; id < IDMinion {
		t.Fatalf("the 營業所 kept %d, want the minion", id)
	}
}
