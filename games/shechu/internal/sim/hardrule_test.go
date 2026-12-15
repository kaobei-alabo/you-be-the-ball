package sim

import (
	"fmt"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Scenarios built to break the hard rule with abilities (architecture 8.2):
// knockbacks doubled by the puddle into a wall and a corner, a pull
// through a building, a swap beside a wall, blinks and warps at a target
// against a building, dashes from alley mouths, a charge along a wall,
// and a knockback into every building face and both 總公司 corners. Every
// step goes through stepT, which runs CheckSolid (every live body free on
// its layer, and its path since the last tick free unless it warped).

var heroFoot = world.FootOf(world.KindHero)

// pressed is whether the foot at p is free but would not be one step of
// 1/16 px further along dir: it stands against a solid that way.
func pressed(s *State, l world.Layer, p, dir world.Pt) bool {
	f := heroFoot
	return s.Space.Free(l, f, p) && !s.Space.FreeHull(l, f, p, p.Add(scaleTo(dir, 0.5)))
}

// TestPuddleKnockbackIntoWalls: 送水來了 into an enemy standing in 總務's
// puddle throws it 180 px; thrown north into the street's wall, and
// north-east into a corner, it stops against the solid, never in it.
func TestPuddleKnockbackIntoWalls(t *testing.T) {
	for _, c := range []struct {
		name     string
		gen, foe world.Pt
	}{
		{"into the north wall", at(0, 10), at(0, -40)},
		{"into a corner", at(-10, 10), at(20, -20)},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := sceneT(t, []kit.CharID{gen, sal}, c.gen, c.foe)
			cast0(t, s, 0, 1)
			cast0(t, s, 0, 0)
			stepTo(t, s, [6]Keys{}, 20, func() bool { return s.Heroes[1].Forced.Left > 0 })
			if s.Heroes[1].Forced.N != 18 {
				t.Fatalf("knockback of %d ticks, want 18 (doubled)", s.Heroes[1].Forced.N)
			}
			waitT(t, s, 30)
			p := s.Heroes[1].Body.Pos()
			if !pressed(s, world.LayerWalk, p, c.foe.Sub(c.gen)) || world.DistPx(p, c.foe) >= 180 {
				t.Fatalf("thrown to %v, %.1f px: want stopped against the solid", p, world.DistPx(p, c.foe))
			}
		})
	}
}

// blockedPair is a pair of free points d0..d1 px apart round c (within
// r px) with no clear straight line between them: a solid lies between.
func blockedPair(s *State, l world.Layer, c world.Pt, r, d0, d1 float64) (world.Pt, world.Pt, bool) {
	for y := -r; y <= r; y += 8 {
		for x := -r; x <= r; x += 8 {
			p := px(c, x, y)
			if !s.Space.Free(l, heroFoot, p) {
				continue
			}
			for _, u := range unit8 {
				for d := d0; d <= d1; d += 8 {
					q := px(p, u[0]*d, u[1]*d)
					if s.Space.Free(l, heroFoot, q) && !s.Space.LineClear(l, heroFoot, p, q) {
						return p, q, true
					}
				}
			}
		}
	}
	return world.Pt{}, world.Pt{}, false
}

// TestPullThroughABuilding: 臨時開會 on an enemy whose straight way to
// 主管 crosses a building (or a block at its corner): the pull is swept
// and stops at the first solid.
func TestPullThroughABuilding(t *testing.T) {
	w := world.Get()
	found := 0
	for i := range w.Buildings {
		s := sceneT(t, []kit.CharID{mgr, sal}, at(0, 0))
		p, q, ok := blockedPair(s, world.LayerWalk, boxCentre(w.Buildings[i].Box), 110, 60, 112)
		if !ok {
			continue
		}
		found++
		put(t, s, 0, p)
		put(t, s, 1, q)
		levelT(s, 0, 3)
		cast0(t, s, 0, 2)
		waitT(t, s, 10)
		if d := world.DistPx(s.Heroes[1].Body.Pos(), p); d <= StopBeside+0.5 {
			t.Fatalf("%s: pulled to beside 主管 (%.1f px) through a solid", w.Buildings[i].Name, d)
		}
	}
	t.Logf("%d buildings with a pair across them", found)
	if found < 4 {
		t.Fatalf("only %d buildings had a pair across them", found)
	}
}

// TestSwapBesideAWall: 幫您轉接 with an enemy minion while 客服 stands
// where minions may not (off the lane corridor): she lands on its spot,
// it lands on free minion ground by phys's search, never in a solid or
// off its layer; and a swap with a 社畜 pressed against a wall.
func TestSwapBesideAWall(t *testing.T) {
	s := sceneT(t, []kit.CharID{svc, sal}, at(0, 0))
	p, q, ok := offCorridor(s)
	if !ok {
		t.Fatal("no walkable point off the minion corridor with a minion spot near it")
	}
	put(t, s, 0, p)
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, q, 0)
	cast0(t, s, 0, 1)
	waitT(t, s, 8)
	q = s.Minions[s.minionAt(m.ID)].Body.Pos() // where it has walked to by the release
	waitT(t, s, 1)
	wantPos(t, s, 0, q)
	mp := s.Minions[s.minionAt(m.ID)].Body.Pos()
	if !s.Space.Free(world.LayerMinionLane, world.FootOf(world.KindDispatch), mp) || world.DistPx(mp, p) > 80 {
		t.Fatalf("the minion landed at %v, %.0f px from her spot", mp, world.DistPx(mp, p))
	}

	s = sceneT(t, []kit.CharID{svc, sal}, at(30, 0), at(60, -80))
	stepTo(t, s, [6]Keys{1: KeyUp}, 120, func() bool { return pressed(s, world.LayerWalk, s.Heroes[1].Body.Pos(), world.Pt{Y: -1}) })
	wall := s.Heroes[1].Body.Pos()
	cast0(t, s, 0, 1)
	waitT(t, s, 9)
	wantPos(t, s, 0, wall)
	wantPos(t, s, 1, at(30, 0))
}

// offCorridor is a point free for a 社畜 but not for a minion, and a
// point within 120 px of it free for a minion, searched round the centre.
func offCorridor(s *State) (world.Pt, world.Pt, bool) {
	mf := world.FootOf(world.KindDispatch)
	for y := -400.0; y <= 400; y += 8 {
		for x := -400.0; x <= 400; x += 8 {
			p := at(x, y)
			if !s.Space.Free(world.LayerWalk, heroFoot, p) || s.Space.Free(world.LayerMinionLane, mf, p) {
				continue
			}
			for d := 8.0; d <= 120; d += 4 {
				for _, u := range unit8 {
					if q := px(p, u[0]*d, u[1]*d); s.Space.Free(world.LayerMinionLane, mf, q) {
						return p, q, true
					}
				}
			}
		}
	}
	return world.Pt{}, world.Pt{}, false
}

// TestBlinkAndWarpAtABuilding: 轉正機會 and 突擊檢查 on an enemy 社畜
// standing against a building's face, from straight out and from 45°:
// the blink lands beside it, the warp (30 px past it, which is inside the
// building) on the free ground nearest, both by phys's search.
func TestBlinkAndWarpAtABuilding(t *testing.T) {
	w := world.Get()
	went := 0
	defer func() {
		t.Logf("%d of %d blinks and warps went", went, len(w.Buildings)*6)
		if went < len(w.Buildings)*2 {
			t.Errorf("only %d went", went)
		}
	}()
	for i := range w.Buildings {
		for _, char := range []kit.CharID{itn, aud} {
			for _, side := range []float64{-1, 0, 1} {
				s := sceneT(t, []kit.CharID{char, sal}, at(0, 0))
				foe := beside(t, s, i, 0)
				out := foe.Sub(boxCentre(w.Buildings[i].Box))
				dir := scaleTo(out, 120)
				side := world.Pt{X: -dir.Y * int32(side), Y: dir.X * int32(side)}
				me := s.Space.PlaceNear(world.LayerWalk, heroFoot, foe.Add(dir).Add(scaleTo(side, 100)), foe)
				put(t, s, 0, me)
				put(t, s, 1, foe)
				levelT(s, 0, 3)
				slot := int8(2)
				if char == aud {
					slot = 1
					s.Heroes[0].Flag.On, s.Heroes[0].Flag.Left = HeroID(1), 300
				}
				if len(casts(cast0(t, s, 0, slot))) != 1 {
					continue // no clear line from there: refused, which is the rule
				}
				went++
				if d := world.DistPx(s.Heroes[0].Body.Pos(), foe); d > 30+48+1 {
					t.Errorf("%s by %s: landed %.0f px from the target", w.Buildings[i].Name, kit.Get(char).Name, d)
				}
			}
		}
	}
}

// TestDashesFromAlleyMouths: 陌生開發 (90 px) and 準時下班 (120 px) with no
// target, along every facing, from the middle and the mouth of every
// alley: each dash is swept and ends at the first solid.
func TestDashesFromAlleyMouths(t *testing.T) {
	w := world.Get()
	n := 0
	for i := range w.Shapes {
		sh := &w.Shapes[i]
		if sh.Kind != world.ShapeAlley {
			continue
		}
		b := sh.Bounds()
		for _, p := range []world.Pt{boxCentre(b), {X: b.X0, Y: (b.Y0 + b.Y1) / 2}, {X: (b.X0 + b.X1) / 2, Y: b.Y1}} {
			for d := range uint8(8) {
				for _, c := range []struct {
					char kit.CharID
					slot int8
				}{{sal, 0}, {itn, 1}} {
					s := sceneT(t, []kit.CharID{c.char, svc})
					teleport(s, 0, s.Space.PlaceNear(world.LayerWalk, heroFoot, p, p))
					s.Heroes[0].Facing, s.Heroes[0].Walked = d, d
					cast0(t, s, 0, c.slot)
					waitT(t, s, 14)
					n++
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no alleys")
	}
	t.Logf("%d dashes", n)
}

// TestChargeAlongAWall: 送水來了 from a spot against the street's north
// wall at an enemy along it: the charge slides its whole way along the
// wall, its hull touching it, never in it.
func TestChargeAlongAWall(t *testing.T) {
	for x := -320.0; x <= 200; x += 20 {
		s := sceneT(t, []kit.CharID{gen, sal}, at(x, 0))
		stepTo(t, s, [6]Keys{0: KeyUp}, 120, func() bool { return pressed(s, world.LayerWalk, s.Heroes[0].Body.Pos(), world.Pt{Y: -1}) })
		me := s.Heroes[0].Body.Pos()
		foe := px(me, 120, 0)
		if !pressed(s, world.LayerWalk, foe, world.Pt{Y: -1}) || !s.Space.FreeHull(world.LayerWalk, heroFoot, me, foe) {
			continue // the wall does not run straight on from here
		}
		put(t, s, 1, foe)
		cast0(t, s, 0, 0)
		stepTo(t, s, [6]Keys{}, 40, func() bool { return s.Heroes[1].HP < s.Heroes[1].MaxHP })
		if p := s.Heroes[0].Body.Pos(); p.Y != me.Y || p.X <= me.X+80*world.Sub {
			t.Fatalf("the charge went to %v from %v", p, me)
		}
		return
	}
	t.Fatal("no straight wall found along the street")
}

// TestKnockbackIntoEveryBuilding: an enemy 4 px out from the middle of
// each of the 14 buildings' faces, knocked 90 px straight at it, and one
// at each corner of both 總公司 knocked diagonally into it: it stops
// against the box, never inside.
func TestKnockbackIntoEveryBuilding(t *testing.T) {
	w := world.Get()
	knock := func(t *testing.T, name string, foe, toward world.Pt) {
		s := sceneT(t, []kit.CharID{gen, sal}, at(0, 0))
		put(t, s, 1, foe)
		ctx := s.ctxOf(&s.Heroes[0], 0, HeroID(1))
		ctx.push = toward.Sub(foe)
		s.apply(&ctx, kit.Effect{Op: kit.OpKnockback, Class: kit.ClassDisplace, Base: 90}, HeroID(1))
		waitT(t, s, 12)
		if p := s.Heroes[1].Body.Pos(); !pressed(s, world.LayerWalk, p, ctx.push) {
			t.Errorf("%s: knocked to %v, not against the box", name, p)
		}
	}
	for i := range w.Buildings {
		b := &w.Buildings[i]
		s := sceneT(t, []kit.CharID{gen, sal}, at(0, 0))
		knock(t, b.Name, beside(t, s, i, 4), boxCentre(b.Box))
	}
	for _, team := range []world.Team{world.TeamBlue, world.TeamRed} {
		b := w.Buildings[world.HQ(team)].Box
		g := int32(20 * world.Sub)
		for k, c := range [4]world.Pt{{X: b.X0, Y: b.Y0}, {X: b.X1, Y: b.Y0}, {X: b.X0, Y: b.Y1}, {X: b.X1, Y: b.Y1}} {
			out := world.Pt{X: g, Y: g}
			if c.X == b.X0 {
				out.X = -g
			}
			if c.Y == b.Y0 {
				out.Y = -g
			}
			s := sceneT(t, []kit.CharID{gen, sal}, at(0, 0))
			foe := c.Add(out)
			if !s.Space.Free(world.LayerWalk, heroFoot, foe) {
				continue // that corner stands on closed ground
			}
			knock(t, fmt.Sprintf("總公司 %d corner %d", team, k), foe, c)
		}
	}
}
