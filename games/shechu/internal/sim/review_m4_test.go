package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The defects M4's review found in the rules, each pinned so that it
// stays fixed: 法務's bonus counted twice, slows through the coffee-cup
// immunity, the line missing buildings and a foe on top, the coffee
// passing a held teammate for a slowed secretary, a standee set across a
// block, a return shown that never happened, a delayed area landing for
// a caster gone 去開會, a chain at a neutral creature, 爆肝's status.

// firstHit holds Attack for seat 0 until seat 1 loses health (at most 3 s)
// and returns how much the first blow took.
func firstHit(t *testing.T, s *State) float64 {
	t.Helper()
	v := &s.Heroes[1]
	hp := v.HP
	stepTo(t, s, [6]Keys{0: KeyAttack}, 3*TPS, func() bool { return v.HP < hp })
	if v.HP >= hp {
		t.Fatal("no blow landed")
	}
	return hp - v.HP
}

// TestLegalBonusCountsOnce: 存證信函's +30% is one bonus: a target that is
// rooted, inside her 競業禁止, or both, takes ×1.3 (it used to be ×1.69
// for both, her main combo).
func TestLegalBonusCountsOnce(t *testing.T) {
	want := kit.Get(lgl).Atk.DmgAt(3) * 1.3
	for name, tc := range map[string]struct{ root, zone bool }{
		"rooted": {root: true}, "inside her circle": {zone: true}, "rooted inside her circle": {root: true, zone: true},
	} {
		s := sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
		levelT(s, 0, 3)
		if tc.zone {
			cast0(t, s, 0, 2)
		}
		if tc.root {
			s.control(&s.Heroes[1].Core, ctl(SKRoot, 600, s.Heroes[0].ID))
		}
		if got := firstHit(t, s); !near(got, want) {
			t.Errorf("%s: an envelope took %.2f, want %.2f (one +30%%)", name, got, want)
		}
	}
}

// TestNoSlowThroughTheCoffeeCup: neither immunity that shows the coffee
// cup (老闆的咖啡's, the chain limit's) lets a slow land, an attack
// rider's (專案經理's third note) or an ability's (幫您轉接).
func TestNoSlowThroughTheCoffeeCup(t *testing.T) {
	for _, k := range []SK{SKImmune, SKChainImmune} {
		s := sceneT(t, []kit.CharID{sal, pm}, at(0, 0), at(100, 0))
		v := &s.Heroes[0]
		v.St.add(Status{Kind: k, Left: 10 * TPS})
		for range 4 * TPS {
			stepT(t, s, [6]Keys{1: KeyAttack})
			if v.St.has(SKSlow) {
				t.Fatalf("immunity %d: slowed by the sticky notes at tick %d", k, s.Tick)
			}
		}
		if v.HP >= v.MaxHP {
			t.Fatalf("immunity %d: no note landed", k)
		}
		s = sceneT(t, []kit.CharID{sal, svc}, at(0, 0), at(100, 0))
		s.Heroes[0].St.add(Status{Kind: k, Left: 10 * TPS})
		cast0(t, s, 1, 1) // 幫您轉接
		waitT(t, s, 30)
		if s.Heroes[0].St.has(SKSlow) {
			t.Fatalf("immunity %d: slowed by 幫您轉接", k)
		}
	}
}

// midOffice is red's 中路 building (the 營業所 nearest the centre).
func midOffice(t *testing.T) (int, world.Box) {
	t.Helper()
	w := world.Get()
	best, bd := -1, 1e9
	for i, b := range w.Buildings {
		if b.Team == world.TeamRed && b.Lane == world.LaneMid {
			if d := boxDist(centre, b.Box); d < bd {
				best, bd = i, d
			}
		}
	}
	if best < 0 {
		t.Fatal("no red 中路 building")
	}
	return best, w.Buildings[best].Box
}

// TestLineCrossesABuildingOffCentre: 緊急上線 aimed into a building's box
// away from the point of the box nearest the engineer still hits the
// building (the strip is tested against the whole box).
func TestLineCrossesABuildingOffCentre(t *testing.T) {
	s := sceneT(t, []kit.CharID{eng, sal}, at(0, 0))
	i, b := midOffice(t)
	cx, cy := float64(b.X0+b.X1)/2/world.Sub, float64(b.Y0+b.Y1)/2/world.Sub
	hw, hh := float64(b.X1-b.X0)/2/world.Sub, float64(b.Y1-b.Y0)/2/world.Sub
	ar := kit.Get(eng).Ab[0].Area
	tried := 0
	for _, side := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		// From 60 px out in front of the middle of one face, aim at a
		// point 20 px inside the box and well to the side.
		from := world.PX(cx+side[0]*(hw+60), cy+side[1]*(hh+60))
		if !s.Space.Free(world.LayerWalk, heroFoot, from) {
			continue
		}
		lat := [2]float64{side[1], side[0]}
		reach := min(40, hw-8) // how far to the side of the face's middle
		if side[0] != 0 {
			reach = min(40, hh-8)
		}
		aim := world.PX(cx+side[0]*(hw-20)+lat[0]*reach, cy+side[1]*(hh-20)+lat[1]*reach)
		put(t, s, 0, from)
		ctx := s.ctxOf(&s.Heroes[0], 0, 0)
		ctx.centre = aim
		tried++
		if !hasID(s.inLine(nil, &ctx, ar), BldgID(i)) {
			t.Errorf("a line from %v into the box at %v misses the building", from, aim)
		}
	}
	if tried == 0 {
		t.Fatal("no free spot in front of the building")
	}
}

// TestLineAtAFoeOnTop: a foe standing exactly on the engineer is hit, and
// the line goes the way she last walked, reaching a minion there.
func TestLineAtAFoeOnTop(t *testing.T) {
	s := sceneT(t, []kit.CharID{eng, sal}, at(0, 0), at(0, 0))
	m := addMinionT(t, s, world.TeamRed, world.KindDispatch, at(60, 0), 0)
	s.Heroes[0].Walked = 0 // east
	cast0(t, s, 0, 0)
	if s.Heroes[1].HP >= s.Heroes[1].MaxHP {
		t.Error("the 業務 on top of her was not hit")
	}
	if mm := &s.Minions[s.minionAt(m.ID)]; mm.HP >= mm.MaxHP {
		t.Error("the minion along her walk was not hit")
	}
}

// TestNoTargetLineTurnsHer: with nobody near, 緊急上線 goes the way she
// last walked, and she faces that way (the picture's facing is what the
// screen draws the line along).
func TestNoTargetLineTurnsHer(t *testing.T) {
	s := sceneT(t, []kit.CharID{eng, sal}, at(0, 0))
	h := &s.Heroes[0]
	h.Walked, h.Facing = 4, 0
	cast0(t, s, 0, 0)
	if h.Facing != 4 {
		t.Fatalf("facing %d after a line along her walk (4)", h.Facing)
	}
}

// TestCoffeePutsHerselfLast: a slowed 秘書 with a stunned teammate in
// reach frees the teammate; held alone, she frees herself even with a
// free teammate beside her.
func TestCoffeePutsHerselfLast(t *testing.T) {
	s := sceneT(t, []kit.CharID{sec, acc, sal, svc}, at(0, 0), at(300, 0), at(100, 0))
	s.Heroes[0].St.add(Status{Kind: SKSlow, Class: kit.ClassSlow, Src: 2, Left: 300, Mag: 0.2})
	s.control(&s.Heroes[2].Core, ctl(SKStun, 120, 2))
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != s.Heroes[2].ID {
		t.Fatalf("casts %+v, want the stunned 業務", c)
	}
	s = sceneT(t, []kit.CharID{sec, acc, sal, svc}, at(0, 0), at(300, 0), at(100, 0))
	s.Heroes[0].St.add(Status{Kind: SKSlow, Class: kit.ClassSlow, Src: 2, Left: 300, Mag: 0.2})
	if c := casts(cast0(t, s, 0, 0)); len(c) != 1 || c[0].B != s.Heroes[0].ID {
		t.Fatalf("casts %+v, want herself (held) before a free teammate", c)
	}
}

// TestStandeeNotAcrossABlock: the 董事長立牌 set facing a thin block lands
// on her side of it (the cases the ghost hunter found at lots 27 and 97),
// and over a grid of the whole map it always stands on free ground with a
// clear line back to her.
func TestStandeeNotAcrossABlock(t *testing.T) {
	for _, from := range []world.Pt{world.PX(1024, 240), world.PX(1280, 512)} {
		s := sceneT(t, []kit.CharID{sec, sal}, from)
		levelT(s, 0, 3)
		s.Heroes[0].Walked = 6 // south, toward the block
		cast0(t, s, 0, 2)
		d := &s.Decoy[world.TeamBlue]
		if !d.Body.Live() {
			t.Fatalf("from %v: no decoy", from)
		}
		if p := d.Body.Pos(); world.DistPx(from, p) > 61 || !s.Space.LineClear(world.LayerWalk, world.FootOf(world.KindDecoy), from, p) {
			t.Errorf("from %v the decoy stands at %v, %.0f px off, across a block", from, p, world.DistPx(from, p))
		}
	}
	s := newT(2, 1)
	k := world.KindDecoy
	f := world.FootOf(k)
	n := 0
	for y := 40.0; y < 1400; y += 24 {
		for x := 40.0; x < 2520; x += 24 {
			from := world.PX(x, y)
			if !s.Space.Free(world.LayerWalk, heroFoot, from) {
				continue
			}
			for d := range uint8(8) {
				u := unit8[d]
				p := s.standeeSpot(k, from, from.Add(world.PX(u[0]*60, u[1]*60)))
				n++
				if !s.Space.Free(world.LayerWalk, f, p) || !s.Space.LineClear(world.LayerWalk, f, from, p) {
					t.Fatalf("from %v way %d: the decoy at %v is not free or not in clear line", from, d, p)
				}
			}
		}
	}
	t.Logf("%d placements, each on free ground in a clear line from her", n)
}

// TestReturnLosesToAKnockback: a 退件 landing on the tick she presses the
// return beats the warp; she has not returned, so the screen is not told
// she did and her marker stays for another press.
func TestReturnLosesToAKnockback(t *testing.T) {
	s := sceneT(t, []kit.CharID{mkt, acc}, at(0, 0), at(0, 60))
	cast0(t, s, 0, 1)
	put(t, s, 0, at(0, -100))
	waitT(t, s, 1)
	evs := castT(t, s, 0, 1, [6]Keys{1: abKeys[0]})
	if n := len(of(evs, EvRecast)); n != 0 {
		t.Fatalf("%d returns told while the knockback won", n)
	}
	h := &s.Heroes[0]
	if h.Recast.Left == 0 {
		t.Fatal("the marker went though she never returned")
	}
	waitT(t, s, TPS)
	if evs := cast0(t, s, 0, 1); len(of(evs, EvRecast)) != 1 {
		t.Fatal("the kept marker does not take her back")
	}
	wantPos(t, s, 0, at(0, 0))
}

// TestSummonsNeedsItsCaster: 法院傳票 waiting to land is called off when
// its 法務 goes 去開會 (as an ability's missile is); one whose caster died
// in between still lands.
func TestSummonsNeedsItsCaster(t *testing.T) {
	for _, away := range []bool{true, false} {
		s := sceneT(t, []kit.CharID{lgl, sal}, at(0, 0), at(100, 0))
		cast0(t, s, 0, 0)
		if away {
			s.Away(0)
		} else {
			s.Heroes[0].HP = 1
			s.dealT(t, 0)
		}
		evs := waitT(t, s, TPS)
		landed := s.Heroes[1].St.has(SKRoot) || s.Heroes[1].HP < s.Heroes[1].MaxHP
		if landed == away {
			t.Errorf("caster away %v: the summons landed %v (events %v)", away, landed, of(evs, EvCancel))
		}
	}
}

// dealT kills seat's 社畜 at once (as a blow from nobody would).
func (s *State) dealT(t *testing.T, seat int) {
	t.Helper()
	h := &s.Heroes[seat]
	h.HP = 0
	s.dead = append(s.dead, death{id: h.ID})
	s.deaths()
	if !h.Dead {
		t.Fatalf("seat %d did not die", seat)
	}
}

// TestChainAtANeutral: 爆紅 at a neutral creature (map.md 12 lets M5's
// abilities aim at them) never indexes past the two teams' decoys: with
// nothing else standing it hits the creature and stops (M5: it jumps on
// to the caster's enemies and other creatures, TestChainJumpsToCreatures).
func TestChainAtANeutral(t *testing.T) {
	s := newT(2, 1)
	got := s.chain(nil, world.TeamBlue, IDCreature, kit.Get(mkt).Ab[2].Area)
	if len(got) != 1 || got[0] != IDCreature {
		t.Fatalf("chain at a creature: %v", got)
	}
}

// TestBurnoutIsItsOwnStatus: 通宵加班's 爆肝 comes 7 s after the press as
// SKBurnout (so the picture says 爆肝), slows by 30% like any slow, and is
// cleansed by 老闆的咖啡.
func TestBurnoutIsItsOwnStatus(t *testing.T) {
	s := sceneT(t, []kit.CharID{eng, sal, sec, svc}, at(0, 0), at(300, 300), at(60, 0))
	levelT(s, 0, 3)
	noRush(s, 0)
	h := &s.Heroes[0]
	base := s.Speed(0)
	cast0(t, s, 0, 2)
	waitT(t, s, 7*TPS+1)
	noRush(s, 0)
	if !h.St.has(SKBurnout) || h.St.has(SKSlow) {
		t.Fatalf("after 7 s: burnout %v, plain slow %v", h.St.has(SKBurnout), h.St.has(SKSlow))
	}
	if got := s.Speed(0); !near(got, base*0.7) && !near(got, float64(int(base*0.7+0.5))) {
		t.Errorf("speed under 爆肝 %v, want %v", got, base*0.7)
	}
	cast0(t, s, 2, 0) // 老闆的咖啡
	if h.St.has(SKBurnout) {
		t.Error("the coffee did not cleanse 爆肝")
	}
}
