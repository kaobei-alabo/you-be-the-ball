package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Cases the M5 reviews found: a camp appearing over a body every screen
// still draws, solid creatures with no phys box, reach and clear lines to
// a solid box, the copier's jam, and a reset that kept its reload.

// killHero brings seat to 0 as a blow by seat by would.
func killHero(s *State, seat, by int) {
	s.Heroes[seat].HP = 0
	s.dead = append(s.dead, death{id: HeroID(seat), by: HeroID(by)})
	s.deaths()
	s.takeEvents()
}

// TestCampWaitsForACorpseOnItsSpot: a 社畜 killed on the copier's spot is
// drawn lying there until it respawns, so the copier must not come up over
// it, and comes up once the body is gone.
func TestCampWaitsForACorpseOnItsSpot(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sec, itn})
	killCreature(s, s.member(campCopier, 0), 0)
	spot := world.Get().Camps[campCopier].Spots[0]
	put(t, s, 0, px(spot, 8, 6))
	put(t, s, 1, outside(t, campCopier, home(campCopier), 300, 400))
	killHero(s, 0, 1)
	if !s.Heroes[0].Dead {
		t.Fatal("seat 0 did not die")
	}
	s.Camps[campCopier].Next = s.Clock + 1
	hold(t, s, [6]Keys{}, TPS)
	if s.Camps[campCopier].Up {
		t.Fatal("the copier appeared on a dead 社畜's body")
	}
	stepTo(t, s, [6]Keys{}, 60*TPS, func() bool { return s.Camps[campCopier].Up })
	if !s.Camps[campCopier].Up || s.Heroes[0].Dead {
		t.Fatalf("after the respawn: copier up %v, seat 0 dead %v", s.Camps[campCopier].Up, s.Heroes[0].Dead)
	}
}

// TestCampWaitsForAMinionOnItsSpot: the wait is for any live foot, not
// only a decoy's.
func TestCampWaitsForAMinionOnItsSpot(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sec, itn})
	killCreature(s, s.member(campCopier, 0), 0)
	put(t, s, 0, outside(t, campCopier, home(campCopier), 300, 400))
	put(t, s, 1, outside(t, campCopier, home(campCopier), 300, 400))
	s.Tick++
	at := px(world.Get().Camps[campCopier].Spots[0], -10, 4)
	id := s.addMinion(world.TeamRed, 0, world.KindDispatch, at, 0)
	m := &s.Minions[s.minionAt(id)]
	s.Space.Spawn(&m.Body, world.KindDispatch, world.LayerWalk, at, s.Tick) // a minion pushed off its lane into the alley
	if m.Body.Pos() != at {
		t.Fatalf("the minion stands at %v, not %v", m.Body.Pos(), at)
	}
	s.Camps[campCopier].Next = s.Clock
	s.campSpawns()
	if s.Camps[campCopier].Up {
		t.Fatal("the copier appeared on a minion")
	}
	s.Space.Despawn(&m.Body)
	s.campSpawns()
	if !s.Camps[campCopier].Up {
		t.Fatal("the copier did not appear once the minion was gone")
	}
}

// TestTheSpotIsOpenOnceTheCopierFalls: its box goes off with it, so a 社畜
// walks straight across where it stood, the tick after.
func TestTheSpotIsOpenOnceTheCopierFalls(t *testing.T) {
	spot := world.Get().Camps[campCopier].Spots[0]
	s := campScene(t, 60, []kit.CharID{sal, itn}, px(spot, 40, 0))
	killCreature(s, s.member(campCopier, 0), 0)
	noRush(s, 0)
	box := world.FootOf(world.KindCopier).Box(spot)
	crossed := false
	for range TPS {
		stepT(t, s, [6]Keys{KeyLeft})
		crossed = crossed || overlaps(heroFoot.Box(s.Heroes[0].Body.Pos()), box)
	}
	if !crossed {
		t.Fatalf("the 社畜 never walked over the fallen copier's spot (at %v)", s.Heroes[0].Body.Pos())
	}
}

// TestEverySolidCreatureHasABox: each fixed member of a camp owns its own
// phys dynamic box (setSolid panics otherwise), so none is ever walk-
// through for want of one.
func TestEverySolidCreatureHasABox(t *testing.T) {
	seen := map[int]bool{}
	n := 0
	for c, wc := range world.Get().Camps {
		for _, k := range wc.Members {
			if !world.FixedKind(k) {
				continue
			}
			n++
			i := solidSlot[c]
			if i < 0 || i >= phys.MaxDynamic || seen[i] {
				t.Errorf("camp %d's kind %d: slot %d of %d (or shared)", c, k, i, phys.MaxDynamic)
			}
			seen[i] = true
		}
	}
	if n > phys.MaxDynamic {
		t.Errorf("%d solid creatures, phys has %d dynamic boxes", n, phys.MaxDynamic)
	}
}

// TestMeleeHitsASolidCreatureFromEveryFace: from every point where a melee
// 社畜's foot touches the copier's, the whiteboard's or the clock's box,
// the box is within the shortest melee reach, because reach is to its edge.
func TestMeleeHitsASolidCreatureFromEveryFace(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn})
	reach := 1e9
	for i := range kit.All() {
		if r := kit.All()[i].Atk.Reach; r < reach {
			reach = r
		}
	}
	for _, c := range []int{campCopier, campMeet, campClockS} {
		cr := s.member(c, 0)
		b := cr.Body.Foot().Box(cr.Body.Pos())
		for _, p := range touchingPoints(b, heroFoot) {
			if d := s.distTo(cr.ID, p); d > reach {
				t.Errorf("camp %d: from %v the box is %.1f px away, reach %.0f", c, p, d, reach)
			}
		}
	}
}

// touchingPoints are foot f's centres all round box b, its edge just
// touching b, every 2 px.
func touchingPoints(b world.Box, f world.Foot) []world.Pt {
	var out []world.Pt
	step := int32(2 * world.Sub)
	for x := b.X0 - f.HW; x <= b.X1+f.HW; x += step {
		out = append(out, world.Pt{X: x, Y: b.Y0 - f.HH}, world.Pt{X: x, Y: b.Y1 + f.HH})
	}
	for y := b.Y0 - f.HH; y <= b.Y1+f.HH; y += step {
		out = append(out, world.Pt{X: b.X0 - f.HW, Y: y}, world.Pt{X: b.X1 + f.HW, Y: y})
	}
	return out
}

// TestLineAbilitiesLockOntoSolidCreatures: 陌生開發 at an awake copier,
// whiteboard and clock locks it and lands its damage (the line's end in the
// creature's own box does not count as blocked).
func TestLineAbilitiesLockOntoSolidCreatures(t *testing.T) {
	for _, c := range []int{campCopier, campMeet, campClockS} {
		s := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, c, 0, 40))
		s.Heroes[1].Body = phys.Body{} // nobody else near
		cr := s.member(c, 0)
		a := &kit.Get(sal).Ab[0]
		if !a.Line {
			t.Fatal("業務's first ability should need a clear line")
		}
		s.campHurt(cr, 0)
		put(t, s, 0, px(cr.Body.Pos(), 0, 50))
		if id := s.abilityTarget(&s.Heroes[0], a); id != cr.ID {
			t.Errorf("camp %d: 陌生開發 locked %d, want the creature %d", c, id, cr.ID)
		}
	}
}

// TestResetCampStrikesAtOnceOnWaking: a reset sends a camp home as new,
// so its reload left from before is gone and a woken copier shoots on its
// first awake tick again.
func TestResetCampStrikesAtOnceOnWaking(t *testing.T) {
	s := campScene(t, 60, []kit.CharID{sal, itn}, inArea(t, campCopier, 0, 30))
	cop := s.member(campCopier, 0)
	stepTo(t, s, [6]Keys{KeyAttack}, 3*TPS, func() bool { return cop.AtkT > 40 })
	s.campReset(campCopier)
	if cop.AtkT != 0 {
		t.Errorf("after a reset the copier still reloads %d ticks", cop.AtkT)
	}
}
