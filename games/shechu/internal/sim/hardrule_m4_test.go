package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Scenarios built to break the hard rule with the movers of M4 (the task's
// list and architecture 8.2): 退件's knockback doubled by the puddle into
// a wall and a corner, the decoy set against every building and in a map
// corner, the 限時動態 return after a knockback, and a chain through units
// pressed against walls. stepT runs CheckSolid after every tick.

// TestSendBackThroughThePuddle: 會計 stamps a red 社畜 standing in a blue
// 總務's puddle: the 70 px knockback becomes 140 px and stops at the wall.
func TestSendBackThroughThePuddle(t *testing.T) {
	for _, c := range []struct {
		name          string
		acc, gen, foe world.Pt
	}{
		{"into the north wall", at(0, 60), at(0, -20), at(0, -40)},
		{"into a corner", at(-60, 60), at(-10, -20), at(10, -40)},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := sceneT(t, []kit.CharID{acc, sal, gen, svc}, c.acc, c.foe, c.gen)
			cast0(t, s, 2, 1)
			cast0(t, s, 0, 0)
			if f := s.Heroes[1].Forced; f.N != 14 {
				t.Fatalf("knockback of %d ticks, want 14 (doubled)", f.N)
			}
			waitT(t, s, 20)
			p := s.Heroes[1].Body.Pos()
			if !pressed(s, world.LayerWalk, p, c.foe.Sub(c.acc)) || world.DistPx(p, c.foe) >= 140 {
				t.Fatalf("thrown to %v, %.1f px: want stopped against the solid", p, world.DistPx(p, c.foe))
			}
		})
	}
}

// TestStandeeAgainstEveryBuilding: a 秘書 pressed against each of the 14
// buildings, facing it with no enemy near, sets her decoy toward it: it
// lands on free ground beside the box, never in it.
func TestStandeeAgainstEveryBuilding(t *testing.T) {
	w := world.Get()
	for i := range w.Buildings {
		s := sceneT(t, []kit.CharID{sec, sal}, beside(t, newT(2, 1), i, 2))
		levelT(s, 0, 3)
		h := &s.Heroes[0]
		c := boxCentre(w.Buildings[i].Box)
		h.Walked = uint8(dirToward(h.Body.Pos(), c))
		cast0(t, s, 0, 2)
		d := &s.Decoy[world.TeamBlue]
		if !d.Body.Live() || overlap(d.Body.Foot().Box(d.Body.Pos()), w.Buildings[i].Box) {
			t.Fatalf("%s: decoy at %v", w.Buildings[i].Name, d.Body.Pos())
		}
		waitT(t, s, 30)
	}
}

// TestStandeeInACorner: in the corner of each 員工廣場, facing the corner,
// the decoy lands on free ground inside the map.
func TestStandeeInACorner(t *testing.T) {
	for _, corner := range []world.Pt{world.PX(100, 1340), world.PX(2460, 100), world.PX(100, 1060)} {
		s := sceneT(t, []kit.CharID{sec, sal})
		p := s.Space.PlaceNear(world.LayerWalk, heroFoot, corner, world.Get().Respawn[world.TeamBlue])
		put(t, s, 0, p)
		levelT(s, 0, 3)
		s.Heroes[0].Walked = uint8(dirToward(p, corner))
		cast0(t, s, 0, 2)
		d := &s.Decoy[world.TeamBlue]
		if !d.Body.Live() || !onMap(d.Body.Pos()) {
			t.Fatalf("corner %v: decoy at %v", corner, d.Body.Pos())
		}
		waitT(t, s, 10)
	}
}

// TestReturnAfterAKnockback: knocked into the wall by 退件 with a marker
// down, she warps back to it once the knockback is over (refused while it
// carries her).
func TestReturnAfterAKnockback(t *testing.T) {
	s := sceneT(t, []kit.CharID{mkt, acc}, at(0, 0), at(0, 60))
	cast0(t, s, 0, 1)
	put(t, s, 0, at(0, -20))
	waitT(t, s, 1)
	cast0(t, s, 1, 0)
	if evs := cast0(t, s, 0, 1); len(of(evs, EvRecast)) != 0 {
		t.Fatal("returned in the middle of a knockback")
	}
	waitT(t, s, 10)
	if evs := cast0(t, s, 0, 1); len(of(evs, EvRecast)) != 1 {
		t.Fatal("no return after the knockback")
	}
	wantPos(t, s, 0, at(0, 0))
}

// TestChainAlongTheWall: 爆紅 through 社畜 and minions pressed against the
// north wall moves nobody (a jump is damage only).
func TestChainAlongTheWall(t *testing.T) {
	s := sceneT(t, []kit.CharID{mkt, sal}, at(0, 40), at(0, -40))
	levelT(s, 0, 3)
	stepTo(t, s, [6]Keys{1: KeyUp}, 60, func() bool {
		return pressed(s, world.LayerWalk, s.Heroes[1].Body.Pos(), world.PX(0, -1))
	})
	var ids []UnitID // (pointers into s.Minions go stale as it grows)
	for _, x := range []float64{60, 120, 180} {
		p := s.Space.PlaceNear(world.LayerMinionLane, world.FootOf(world.KindDispatch), at(x, -80), at(x, 0))
		ids = append(ids, addMinionT(t, s, world.TeamRed, world.KindDispatch, p, 0).ID)
	}
	before := map[UnitID]world.Pt{s.Heroes[1].ID: s.Heroes[1].Body.Pos()}
	for _, id := range ids {
		m := &s.Minions[s.minionAt(id)]
		before[id] = m.Body.Pos()
		m.St.add(Status{Kind: SKStun, Left: 10})
	}
	evs := cast0(t, s, 0, 2)
	if n := len(of(evs, EvChain)); n != 3 {
		t.Fatalf("%d jumps, want 3", n)
	}
	if p := s.Heroes[1].Body.Pos(); p != before[s.Heroes[1].ID] {
		t.Fatalf("the 業務 moved to %v", p)
	}
	for _, id := range ids {
		if p := s.Minions[s.minionAt(id)].Body.Pos(); p != before[id] {
			t.Fatalf("minion %d moved to %v", id, p)
		}
	}
}
