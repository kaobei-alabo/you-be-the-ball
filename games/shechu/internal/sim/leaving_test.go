package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// A minion on its way out of its 總公司 (map.md section 5): nothing may
// aim at it, hit, heal, control or move it until it reaches its clear
// line; then it is an ordinary minion for every one of those rules.

// leaveScene is a fight at 2:00 (the camps are out) with blue 業務 (seat
// 0) beside red minion m at 宵夜圓環, red ordinary minion o 60 px east of
// it, blue minion b 40 px west, and red minion near, standing in range of
// blue's 中路 營業所 (building bi); m and near are on their way out.
type leaveScene struct {
	s            *State
	m, o, b, nr  UnitID
	bi           int
	heroAt, near world.Pt
}

func newLeaveScene(t *testing.T) *leaveScene {
	t.Helper()
	s := fightT(t, 120, kit.CharSales, kit.CharHR)
	put(t, s, 1, px(centre, 0, 400)) // red's 人資, well away
	sc := &leaveScene{s: s, heroAt: px(centre, -30, 0)}
	put(t, s, 0, sc.heroAt)
	sc.m = s.AddMinion(world.TeamRed, world.LaneMid, world.KindDispatch, centre)
	sc.o = s.AddMinion(world.TeamRed, world.LaneMid, world.KindDispatch, px(centre, 60, 0))
	sc.b = s.AddMinion(world.TeamBlue, world.LaneMid, world.KindDispatch, px(centre, -40, 0))
	sc.bi = bldgOf(t, world.TeamBlue, world.TierOffice, world.LaneMid)
	sc.near = pointInRange(t, s, sc.bi)
	sc.nr = s.AddMinion(world.TeamRed, world.LaneMid, world.KindTemp, sc.near)
	for _, id := range []UnitID{sc.m, sc.nr} {
		s.Minions[s.minionAt(id)].Out = true
	}
	if len(s.Creatures) == 0 {
		t.Fatal("no camp creatures at 2:00")
	}
	return sc
}

// pointInRange is a free point of 中路 well inside building i's range.
func pointInRange(t *testing.T, s *State, i int) world.Pt {
	t.Helper()
	wb := &world.Get().Buildings[i]
	ln := &world.Get().Lanes[world.LaneMid]
	f := world.FootOf(world.KindTemp)
	for d := 0.0; d < ln.Len; d += 4 {
		p := ln.Offset(d, 0)
		if boxDist(p, wb.Box) <= wb.Range-40 && s.Space.Free(world.LayerMinionLane, f, p) {
			return p
		}
	}
	t.Fatal("no lane point in the building's range")
	return world.Pt{}
}

func (sc *leaveScene) minion(id UnitID) *Minion { return &sc.s.Minions[sc.s.minionAt(id)] }

// ordinary ends the way out of m and near.
func (sc *leaveScene) ordinary() {
	sc.minion(sc.m).Out, sc.minion(sc.nr).Out = false, false
}

// TestLeavingIsUntouchable: each rule that could reach minion m (or near,
// for the building rules) does not while it is on its way out, and does
// once it is ordinary.
func TestLeavingIsUntouchable(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reaches func(sc *leaveScene) bool
	}{
		{"普攻 (nearest enemy in reach)", func(sc *leaveScene) bool {
			return sc.s.attackTarget(world.TeamBlue, sc.heroAt, 200) == sc.m
		}},
		{"nearest foe", func(sc *leaveScene) bool {
			return sc.s.nearestFoe(world.TeamBlue, sc.heroAt, 200, 0) == sc.m
		}},
		{"瞄準敵人的技能", func(sc *leaveScene) bool {
			return sc.s.foeTarget(&sc.s.Heroes[0], &kit.Ability{Aim: kit.AimEnemy, Range: 200}) == sc.m
		}},
		{"範圍 (circle; lines use it too)", func(sc *leaveScene) bool {
			return hasID(sc.s.inCircle(nil, centre, 100), sc.m)
		}},
		{"爆紅's chain", func(sc *leaveScene) bool {
			return hasID(sc.s.chain(nil, world.TeamBlue, sc.o, kit.Area{Kind: kit.AreaChain, R: 200, Jumps: 4}), sc.m)
		}},
		{"衝刺 touching", func(sc *leaveScene) bool {
			teleport(sc.s, 0, centre)
			return sc.s.touching(&sc.s.Heroes[0], 0) == sc.m
		}},
		{"enemy minion's target", func(sc *leaveScene) bool {
			teleport(sc.s, 0, px(centre, 0, 300))
			sc.minion(sc.o).HP = 0 // only m is left to fight
			return sc.s.minionTarget(sc.minion(sc.b)) == sc.m
		}},
		{"building's target", func(sc *leaveScene) bool {
			return sc.s.bldgTarget(sc.bi) == sc.nr
		}},
		{"building protection", func(sc *leaveScene) bool {
			sc.s.updateProtection()
			return !sc.s.Bldg[sc.bi].Protected
		}},
		{"creature's target", func(sc *leaveScene) bool {
			cr := &sc.s.Creatures[0]
			sc.s.Camps[cr.Camp].Target = sc.m
			return sc.s.creatureTarget(cr) == sc.m
		}},
		{"damage", func(sc *leaveScene) bool {
			sc.s.queueHit(Hit{From: sc.b, Seat: -1, Team: world.TeamBlue, To: sc.m, Dmg: 50, Kind: HitMinion})
			sc.s.resolveHits()
			return sc.minion(sc.m).HP < sc.minion(sc.m).MaxHP
		}},
		{"stun", func(sc *leaveScene) bool {
			sc.s.apply(&castCtx{h: &sc.s.Heroes[0], lvl: 1, mul: 1}, kit.Effect{Op: kit.OpStun, Dur: 1}, sc.m)
			return sc.minion(sc.m).St.stunned()
		}},
		{"knockback", func(sc *leaveScene) bool {
			sc.s.apply(&castCtx{h: &sc.s.Heroes[0], lvl: 1, mul: 1, centre: sc.heroAt}, kit.Effect{Op: kit.OpKnockback, Base: 80}, sc.m)
			sc.s.settleDisplacements()
			return sc.minion(sc.m).Forced.Left > 0
		}},
		{"ally heal (尾牙紅包's 回滿血)", func(sc *leaveScene) bool {
			sc.minion(sc.m).HP = 10
			sc.s.apply(&castCtx{h: &sc.s.Heroes[1], lvl: 1, mul: 1}, kit.Effect{Op: kit.OpHealFull}, sc.m)
			return sc.minion(sc.m).HP > 10
		}},
	} {
		for _, out := range []bool{true, false} {
			sc := newLeaveScene(t)
			if !out {
				sc.ordinary()
			}
			if got := tc.reaches(sc); got == out {
				t.Errorf("%s: on its way out %v, reached %v", tc.name, out, got)
			}
		}
	}
}

// TestLeavingDoesNotAttack: a minion on its way out beside an enemy 社畜
// and an enemy minion strikes nobody and keeps walking its lane; the
// ordinary enemy minion beside it does not push it, nor it the enemy.
func TestLeavingDoesNotAttack(t *testing.T) {
	sc := newLeaveScene(t)
	s := sc.s
	m := sc.minion(sc.m)
	m.Target = sc.b
	s.minions()
	if m.Target != 0 || m.AtkT != 0 {
		t.Errorf("on its way out: target %d, attack timer %d", m.Target, m.AtkT)
	}
	// An ordinary red minion right on top of it does not push it.
	s.AddMinion(world.TeamRed, world.LaneMid, world.KindDispatch, px(centre, 2, 0))
	s.Minions[s.minionAt(sc.m)].Target = 0
	walkOnly := s.minionWalk(&s.Minions[s.minionAt(sc.m)])
	before := s.Minions[s.minionAt(sc.m)].Body.Pos()
	s.moveMinions()
	after := s.Minions[s.minionAt(sc.m)].Body.Pos()
	if after.Sub(before) != walkOnly {
		t.Errorf("moved %v, its own walk is %v: something pushed it", after.Sub(before), walkOnly)
	}
}

// TestAttackOnHQNotSoaked: at 15:05 a blue 工程師 stands at red's 中路
// door holding Attack while red's 15:10 wave comes out on top of him;
// every hit he lands is on the 總公司. The control run makes each wave
// ordinary the tick it appears (as a wave at the door was before
// 2026-12-16): then the wave soaks his attacks.
func TestAttackOnHQNotSoaked(t *testing.T) {
	for _, leaving := range []bool{true, false} {
		s := fightT(t, LastTrain+5, kit.CharEngineer, kit.CharHR)
		s.noWaves = false
		s.leavePlay(&s.Heroes[1])
		s.Space.Despawn(&s.Heroes[1].Body)
		s.Heroes[1].Dead, s.Heroes[1].Respawn = true, 1<<30
		levelT(s, 0, 8)
		hq := world.HQ(world.TeamRed)
		door := WaveSlots()[world.TeamRed][world.LaneMid][world.SlotTemp]
		teleport(s, 0, s.Space.PlaceNear(world.LayerWalk, heroFoot, door, door))
		h := &s.Heroes[0]
		onHQ, onMinion := 0, 0
		for range 10 * TPS {
			h.HP = h.MaxHP
			for _, e := range stepT(t, s, atk) {
				if e.K != EvHit || e.A != h.ID {
					continue
				}
				if e.B == BldgID(hq) {
					onHQ++
				} else if s.minionAt(e.B) >= 0 {
					onMinion++
				}
			}
			if !leaving {
				for i := range s.Minions {
					s.Minions[i].Out = false
				}
			}
		}
		t.Logf("waves leaving %v: %d hits on the 總公司, %d on minions", leaving, onHQ, onMinion)
		switch {
		case leaving && (onMinion != 0 || onHQ < 10):
			t.Errorf("leaving waves: %d hits on minions, %d on the 總公司", onMinion, onHQ)
		case !leaving && onMinion == 0:
			t.Error("control: a wave made ordinary at the door was not hit; the test shows nothing")
		}
	}
}

// TestHeroAtEnemyDoor: a blue 社畜 stands on one of red's door spots (one
// run for each lane) as red's first wave comes out on top of him. Every
// minion appears on its own door spot (it has walked its first tick from it; a 社畜 never moves it), he is not
// pushed (he does not move at all), no foot ever overlaps a building box,
// and CheckSolid holds every tick (stepT).
func TestHeroAtEnemyDoor(t *testing.T) {
	doors := WaveSlots()[world.TeamRed]
	w := world.Get()
	for l, p := range []world.Pt{doors[0][world.SlotTemp], doors[1][world.SlotDispatchL], doors[2][world.SlotDispatchR]} {
		s := idleT(t, 2, Config{Seed: 3})
		teleport(s, 1, centre) // red's own 社畜 out of the way
		at := teleport(s, 0, s.Space.PlaceNear(world.LayerWalk, heroFoot, p, p))
		h := &s.Heroes[0]
		for s.Clock < Ticks(FirstWave)+4*TPS {
			h.HP = h.MaxHP
			stepT(t, s, [6]Keys{})
			if h.Body.Pos() != at {
				t.Fatalf("lane %d tick %d: the 社畜 moved from %v to %v", l, s.Tick, at, h.Body.Pos())
			}
			for i := range s.Minions {
				m := &s.Minions[i]
				fb := m.Body.Foot().Box(m.Body.Pos())
				for b := range w.Buildings {
					if overlaps(fb, w.Buildings[b].Box) {
						t.Fatalf("lane %d tick %d: minion %d at %v overlaps building %d", l, s.Tick, m.ID, m.Body.Pos(), b)
					}
				}
			}
			if s.Clock == Ticks(FirstWave) {
				for i := range s.Minions {
					m := &s.Minions[i]
					if want := WaveSlots()[m.Team][m.Lane][m.Spawn%3]; world.DistPx(m.Body.Pos(), want) > 1.5 || !m.Out { // it walked its first tick
						t.Errorf("lane %d: minion %d appeared at %v (on its way out %v), not on its door %v", l, m.ID, m.Body.Pos(), m.Out, want)
					}
				}
			}
		}
	}
}
