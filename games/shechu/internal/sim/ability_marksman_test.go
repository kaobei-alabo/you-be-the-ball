package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The abilities of the three marksmen, 工程師, 會計 and 行銷 (design.md
// "Ranged" 6-7 and "Added by the owner" 12), with the exact numbers of
// their rows, on the free street through 宵夜圓環.

// TestHotfix: 緊急上線 is a line 200 px long and 20 px wide toward the
// nearest enemy: 60 (+13 a level) to every enemy on it, nobody off it,
// no ally; with no enemy near it fires along the way the 社畜 last walked.
func TestHotfix(t *testing.T) {
	s := sceneT(t, []kit.CharID{eng, sal, mgr, svc}, at(0, 0), at(100, 0), at(50, 0))
	on := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(190, 8), 0)
	off := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(150, 30), 0)
	past := addMinionT(t, s, world.TeamRed, world.KindTemp, at(230, 0), 0)
	levelT(s, 0, 2)
	evs := cast0(t, s, 0, 0)
	if c := casts(evs); len(c) != 1 || c[0].B != s.Heroes[1].ID {
		t.Fatalf("casts %+v, want one at 業務", c)
	}
	wantHP(t, &s.Heroes[1].Core, 900-73)
	wantHP(t, &s.Minions[s.minionAt(on.ID)].Core, 300-73)
	wantHP(t, &s.Minions[s.minionAt(off.ID)].Core, 300)
	wantHP(t, &s.Minions[s.minionAt(past.ID)].Core, 200)
	wantHP(t, &s.Heroes[2].Core, 1100)
	wantCD(t, s, 0, 0, 7*TPS)

	s = sceneT(t, []kit.CharID{eng, sal}, at(0, 0))
	s.Heroes[0].Walked = 4
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != 0 {
		t.Fatalf("with nobody near: %+v, want a cast along the facing", c)
	}
	wantCD(t, s, 0, 0, 7*TPS)
}

// TestLeftOnRead: 已讀不回 silences the nearest enemy 社畜 within 170 px
// for 1.6 s and deals 40 (+6 a level); a silenced 社畜 cannot cast; with
// only a minion near it does not fire and costs nothing.
func TestLeftOnRead(t *testing.T) {
	s := sceneT(t, []kit.CharID{eng, sal}, at(0, 0), at(160, 0))
	cast0(t, s, 0, 1)
	wantHP(t, &s.Heroes[1].Core, 900-40)
	if st := statusT(t, &s.Heroes[1].Core, SKSilence); st.Left != 96 {
		t.Fatalf("silence of %d ticks, want 96", st.Left)
	}
	if n := len(casts(cast0(t, s, 1, 1))); n != 0 {
		t.Fatal("a silenced 業務 cast")
	}
	waitT(t, s, 95)
	if n := len(casts(cast0(t, s, 1, 1))); n != 1 {
		t.Fatal("the silence outlived 1.6 s")
	}

	s = sceneT(t, []kit.CharID{eng, sal}, at(0, 0))
	addMinionT(t, s, world.TeamRed, world.KindDispatch, at(80, 0), 0)
	if evs := cast0(t, s, 0, 1); len(of(evs, EvNoTarget)) != 1 || len(casts(evs)) != 0 {
		t.Fatalf("with only a minion: %+v", evs)
	}
	wantCD(t, s, 0, 1, 0)
}

// TestAllNighter: 通宵加班 (level 3) makes the attack interval 0.55 of the
// kit's and the reach 30 px longer for 7 s; then 爆肝, 30% less speed for
// 2 s, comes on as the buff ends, and goes.
func TestAllNighter(t *testing.T) {
	s := sceneT(t, []kit.CharID{eng, sal}, at(0, 0))
	levelT(s, 0, 3)
	h := &s.Heroes[0]
	cast0(t, s, 0, 2)
	noRush(s, 0)
	c := kit.Get(eng)
	if got := h.interval(c); got != Ticks(c.Atk.Interval*0.55) {
		t.Fatalf("interval %d ticks, want %d", got, Ticks(c.Atk.Interval*0.55))
	}
	if got := s.reach(h); got != 190 {
		t.Fatalf("reach %v, want 190", got)
	}
	waitT(t, s, 7*TPS-1)
	if s.Speed(0) != 78 || h.St.has(SKBurnout) || s.reach(h) != 190 {
		t.Fatalf("at 7 s less a tick: speed %v, reach %v", s.Speed(0), s.reach(h))
	}
	waitT(t, s, 1)
	if s.Speed(0) != 55 || s.reach(h) != 160 || h.interval(c) != Ticks(c.Atk.Interval) {
		t.Fatalf("爆肝: speed %v (want 55), reach %v, interval %d", s.Speed(0), s.reach(h), h.interval(c))
	}
	waitT(t, s, 2*TPS)
	if s.Speed(0) != 78 {
		t.Fatalf("爆肝 outlived 2 s: speed %v", s.Speed(0))
	}
}

// TestSendBack: 退件 stamps the nearest enemy within 170 px for 80 (+12 a
// level) and knocks it 70 px straight away from her.
func TestSendBack(t *testing.T) {
	s := sceneT(t, []kit.CharID{acc, sal}, at(0, 0), at(100, 0))
	cast0(t, s, 0, 0)
	wantHP(t, &s.Heroes[1].Core, 900-80)
	waitT(t, s, 10)
	wantPos(t, s, 1, at(170, 0))
	wantCD(t, s, 0, 0, 8*TPS-10)
}

// TestLedgerMat: 對帳中勿擾 lays a 70 px mat at her feet for 5 s; while
// she stands on it each of her attacks also hits the nearest other enemy
// within 60 px of the target, and off it, it does not.
func TestLedgerMat(t *testing.T) {
	s := sceneT(t, []kit.CharID{acc, sal}, at(0, 0), at(100, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(140, 0), 0)
	far := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(180, 40), 0) // 89 px from the target
	cast0(t, s, 0, 1)
	if len(s.Zones) != 1 || s.Zones[0].At != at(0, 0) {
		t.Fatalf("zones %+v", s.Zones)
	}
	hold(t, s, [6]Keys{0: KeyAttack}, 40)
	wantHP(t, &s.Heroes[1].Core, 900-58)
	wantHP(t, &s.Minions[s.minionAt(m.ID)].Core, 300-58)
	wantHP(t, &s.Minions[s.minionAt(far.ID)].Core, 300)

	put(t, s, 0, at(-80, 0)) // off the mat (80 px from its centre)
	put(t, s, 1, at(20, 0))
	waitT(t, s, 1)
	stepTo(t, s, [6]Keys{0: KeyAttack}, 90, func() bool { return s.Heroes[1].HP < 900-58 })
	waitT(t, s, 40)
	wantHP(t, &s.Minions[s.minionAt(m.ID)].Core, 300-58)
}

// TestAudit: 查帳 marks every enemy 社畜 within 180 px for 5 s (+25%
// damage from every source) and bleeds it 20 (+4 a level) a second; the
// minions round her are not marked. The tenth blow of the bleed lands on
// the tick the mark ends, so it alone is not grown.
func TestAudit(t *testing.T) {
	s := sceneT(t, []kit.CharID{acc, sal}, at(0, 0), at(170, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(60, 0), 0)
	levelT(s, 0, 3)
	cast0(t, s, 0, 2)
	if !s.Heroes[1].St.has(SKMark) || s.Minions[s.minionAt(m.ID)].St.N != 0 {
		t.Fatal("the mark is on the 社畜 only")
	}
	waitT(t, s, 30)
	wantHP(t, &s.Heroes[1].Core, 900-14*1.25)
	hitNow(s, Hit{From: 99, Seat: -1, Team: world.TeamBlue, To: s.Heroes[1].ID, Dmg: 100, Kind: HitMinion})
	wantHP(t, &s.Heroes[1].Core, 900-14*1.25-125)
	waitT(t, s, 270)
	wantHP(t, &s.Heroes[1].Core, 900-9*14*1.25-14-125)
	if s.Heroes[1].St.has(SKMark) || s.Heroes[1].St.has(SKDoT) {
		t.Fatal("the audit outlived 5 s")
	}
}

// TestReach: 觸及率's post hurts by how far the target was at the press:
// 50 (+12 a level) at 0 px up to 110 at 210 px, flying at 380 px/s.
func TestReach(t *testing.T) {
	for _, c := range []struct {
		d, lvl int
		want   float64
	}{{105, 1, 80}, {210, 1, 110}, {42, 2, 50 + 12 + 12}} {
		s := sceneT(t, []kit.CharID{mkt, sal}, at(0, 0), at(float64(c.d), 0))
		levelT(s, 0, c.lvl)
		cast0(t, s, 0, 0)
		put(t, s, 1, at(30, 0)) // walking up afterwards changes nothing
		stepTo(t, s, [6]Keys{}, 60, func() bool { return s.Heroes[1].HP < 900 })
		wantHP(t, &s.Heroes[1].Core, s.Heroes[1].MaxHP-c.want)
	}
}

// TestStoryMarker: 限時動態 gives 35% speed for 3 s and leaves a marker;
// pressing the key again within 6 s warps her back to it (a warp, no
// cooldown spent), once.
func TestStoryMarker(t *testing.T) {
	s := sceneT(t, []kit.CharID{mkt, sal}, at(0, 0))
	h := &s.Heroes[0]
	cast0(t, s, 0, 1)
	noRush(s, 0)
	if s.Speed(0) != 124 || h.Recast.Left != 6*TPS || h.Recast.Marker != at(0, 0) {
		t.Fatalf("speed %v, marker %v for %d", s.Speed(0), h.Recast.Marker, h.Recast.Left)
	}
	hold(t, s, [6]Keys{0: KeyRight}, 60)
	w := h.Body.WarpN()
	evs := cast0(t, s, 0, 1)
	if len(of(evs, EvRecast)) != 1 || len(casts(evs)) != 0 {
		t.Fatalf("the return: %+v", evs)
	}
	wantPos(t, s, 0, at(0, 0))
	if h.Body.WarpN() != w+1 || h.Recast.Left != 0 {
		t.Fatalf("warp %d (was %d), marker %d", h.Body.WarpN(), w, h.Recast.Left)
	}
	wantCD(t, s, 0, 1, 12*TPS-61)
	if evs := cast0(t, s, 0, 1); len(evs) != 0 {
		t.Fatalf("a third press: %+v", evs)
	}

	s = sceneT(t, []kit.CharID{mkt, sal}, at(0, 0))
	cast0(t, s, 0, 1)
	waitT(t, s, 6*TPS)
	if s.Heroes[0].Recast.Left != 0 {
		t.Fatal("the marker outlived 6 s")
	}
}

// TestGoingViral: 爆紅 hits the nearest enemy within 170 px for 110 (+18
// a level), then jumps to the nearest other enemy within 90 px of the
// last, up to 4 more times, 15% weaker a jump, never twice on one unit;
// one EvChain a jump, all in the cast's tick; buildings are skipped.
func TestGoingViral(t *testing.T) {
	s := sceneT(t, []kit.CharID{mkt, sal}, at(0, 0), at(100, 0))
	levelT(s, 0, 3)
	var ms []*Minion
	for _, p := range []world.Pt{at(150, 0), at(200, 0), at(250, 0), at(300, 0), at(300, -50)} {
		ms = append(ms, addMinionT(t, s, world.TeamRed, world.KindDispatch, p, 0))
	}
	ids := []UnitID{ms[0].ID, ms[1].ID, ms[2].ID, ms[3].ID, ms[4].ID}
	evs := cast0(t, s, 0, 2)
	if ch := of(evs, EvChain); len(ch) != 4 || ch[0].A != s.Heroes[1].ID || ch[0].B != ids[0] || ch[3].B != ids[3] {
		t.Fatalf("chain events %+v", ch)
	}
	base := 110.0 + 36
	wantHP(t, &s.Heroes[1].Core, s.Heroes[1].MaxHP-base)
	f := 1.0
	for i := range 4 {
		f *= 0.85
		wantHP(t, &s.Minions[s.minionAt(ids[i])].Core, 300-base*f)
	}
	wantHP(t, &s.Minions[s.minionAt(ids[4])].Core, 300)
}
