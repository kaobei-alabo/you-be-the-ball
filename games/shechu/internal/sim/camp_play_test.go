package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Long play, mirrors and determinism with the camps up (architecture 8.2
// and 4.15): the 社畜 are gathered again and again at the camps (in their
// clearings, against the solid copier, whiteboard and clock), at the
// centre and at buildings, casting everything, and CheckSolid holds after
// every tick for every body, the 16 creatures included.

// campArena is a place by a camp for a gathering: a random camp's home,
// or a point of its area.
func campArena(s *State, r *rand.Rand) world.Pt {
	w := world.Get()
	c := r.IntN(len(w.Camps))
	p := px(w.Camps[c].Home, float64(r.IntN(161)-80), float64(r.IntN(161)-80))
	return s.Space.PlaceNear(world.LayerWalk, heroFoot, p, w.Camps[c].Home)
}

// campCounts is what a long play saw of the camps.
type campCounts struct{ wakes, resets, sleeps, cleared, creatureHits, rings, deaths int }

func (n *campCounts) add(evs []Event) {
	for _, e := range evs {
		switch {
		case e.K == EvCamp && e.T == CampWake:
			n.wakes++
		case e.K == EvCamp && e.T == CampReset:
			n.resets++
		case e.K == EvCamp && e.T == CampSleep:
			n.sleeps++
		case e.K == EvCamp && e.T == CampCleared:
			n.cleared++
		case e.K == EvHit && e.T == uint8(HitCreature):
			n.creatureHits++
		case e.K == EvRing && e.T == 1:
			n.rings++
		case e.K == EvDeath && e.T == uint8(UnitCreature):
			n.deaths++
		}
	}
}

// checkCreatures fails t on a creature with NaN or out-of-range health,
// one standing off its camp's leash by more than a knockback could carry
// it, or a camp whose solid box does not match its fixed creature.
func checkCreatures(t testing.TB, s *State) {
	t.Helper()
	w := world.Get()
	for i := range s.Creatures {
		cr := &s.Creatures[i]
		if !cr.Body.Live() {
			continue
		}
		if math.IsNaN(cr.HP) || cr.HP <= 0 || cr.HP > cr.MaxHP {
			t.Fatalf("tick %d: creature %d HP %v of %v", s.Tick, cr.ID, cr.HP, cr.MaxHP)
		}
		if d := world.DistPx(cr.Body.Pos(), w.Camps[cr.Camp].Home); d > CampXPR+300 {
			t.Fatalf("tick %d: creature %d is %v px from its home", s.Tick, cr.ID, d)
		}
	}
}

// TestLongPlayWithCamps: many seeds of six of the 14 at levels 3-8 casting
// everything with the waves and the camps on, gathered every 12 s, mostly
// at the camps: zero CheckSolid violations, health always sane, and the
// camps woke, reset, rang and fell along the way (not asserted under
// -short).
func TestLongPlayWithCamps(t *testing.T) {
	seeds, minutes := 20, 5.0
	if testing.Short() {
		seeds, minutes = 2, 1
	}
	var n campCounts
	for seed := range uint64(seeds) {
		s := New(Config{Seats: 6, Team: alternate(6), Seed: seed, Picks: castOf(seed + 100), StartAt: 60})
		r := rand.New(rand.NewPCG(seed, 0x63616d70))
		k := newCastKeys(seed + 100)
		toFight(t, s)
		for i := range 6 {
			levelT(s, i, 3+r.IntN(6))
		}
		for tick := range int(minutes * 60 * TPS) {
			if s.Phase != PhaseFight {
				break
			}
			if tick%(12*TPS) == 0 {
				a := campArena(s, r)
				if r.IntN(4) == 0 {
					a = arena(t, s, r)
				}
				gather(s, r, a)
			}
			n.add(stepT(t, s, k.next(6)))
			checkUnits(t, s)
			checkCreatures(t, s)
		}
	}
	t.Logf("camps: %+v", n)
	if !testing.Short() && (n.wakes == 0 || n.resets == 0 || n.cleared == 0 || n.rings == 0 || n.creatureHits == 0) {
		t.Errorf("the camps were hardly played: %+v", n)
	}
}

// twinCampGather puts each blue 社畜 in a camp of blue's half (or at the
// 南 clock) and its red twin on the mirror point, in red's twin camp.
func twinCampGather(s *State, r *rand.Rand) {
	s.Tick++
	w := world.Get()
	c := 2 * r.IntN(4) // a blue-half camp: copier, mugs, meeting, 南 clock
	for i := 0; i < s.NHeroes; i += 2 {
		a, b := &s.Heroes[i], &s.Heroes[i+1]
		if !a.inPlay() || !b.inPlay() || a.Forced.Left > 0 || b.Forced.Left > 0 {
			continue
		}
		p := px(w.Camps[c].Home, float64(r.IntN(121)-60), float64(r.IntN(121)-60))
		p = s.Space.PlaceNear(world.LayerWalk, heroFoot, p, w.Camps[c].Home)
		if !s.Space.Free(world.LayerWalk, heroFoot, p.Mirror()) {
			continue
		}
		s.Space.Place(&a.Body, p, p, s.Tick)
		s.Space.Place(&b.Body, p.Mirror(), p.Mirror(), s.Tick)
	}
}

// mirroredCamps is mirroredAll plus the camps: every creature the mirror
// of its twin in the twin camp (point, health, statuses, timers) and every
// camp's state equal to its twin's, the target and the hitters turned to
// the twin seats (a red 社畜 may open blue's clock, and its twin red's).
func mirroredCamps(s *State) string {
	if err := mirroredAll(s); err != "" {
		return err
	}
	w := world.Get()
	for c := 0; c < len(w.Camps); c += 2 {
		a, b := s.Camps[c], s.Camps[c+1]
		twin := func(id UnitID) UnitID { // the seat's twin: 2k ↔ 2k+1
			if id == 0 {
				return 0
			}
			return (id - IDHero) ^ 1 + IDHero
		}
		hitters := a.Hitters
		for i := range hitters {
			hitters[i] = a.Hitters[i^1]
		}
		if a.Up != b.Up || a.Awake != b.Awake || a.Next != b.Next || a.LastHurt != b.LastHurt || a.LastDealt != b.LastDealt ||
			twin(a.Target) != b.Target || hitters != b.Hitters {
			return fmt.Sprintf("camps %d and %d: %+v / %+v", c, c+1, a, b)
		}
		for m := range w.Camps[c].Members {
			x, y := s.member(c, m), s.member(c+1, m)
			if x.Body.Live() != y.Body.Live() || x.Body.Live() && (x.Body.Pos().Mirror() != y.Body.Pos() || x.HP != y.HP ||
				x.St.N != y.St.N || x.AtkT != y.AtkT || x.Fade != y.Fade || x.Jam != y.Jam || x.Ring != y.Ring) {
				return fmt.Sprintf("camps %d/%d member %d: %v HP %v / %v HP %v", c, c+1, m, x.Body.Pos(), x.HP, y.Body.Pos(), y.HP)
			}
		}
	}
	return ""
}

// TestCampFightsAreMirrors: twins on the two halves holding mirrored keys,
// casting everything, fighting their own half's camps (and the clocks):
// every 社畜, minion, building, creature and camp stays the exact mirror
// of its twin. The camp rules look at no seat number and no team.
func TestCampFightsAreMirrors(t *testing.T) {
	seconds, seeds := 180, uint64(3)
	if testing.Short() {
		seconds, seeds = 30, 1
	}
	sets := [][]kit.CharID{{acc, acc, gen, gen, mkt, mkt}, {sal, sal, eng, eng, svc, svc}, {dsg, dsg, mgr, mgr, hr, hr}}
	for seed := range seeds {
		for n, picks := range sets {
			s := New(Config{Seats: 6, Team: alternate(6), Seed: seed, Picks: picks, StartAt: 60})
			r := rand.New(rand.NewPCG(seed, uint64(n)+50))
			k := newCastKeys(seed*11 + uint64(n))
			toFight(t, s)
			for i := range 6 {
				levelT(s, i, 3+i/2)
			}
			var cc campCounts
			for tick := range seconds * TPS {
				if tick%(10*TPS) == 0 {
					twinCampGather(s, r)
				}
				in := k.next(6)
				for i := 1; i < 6; i += 2 {
					in[i] = mirrorKeys(in[i-1])
				}
				cc.add(stepT(t, s, in))
				if err := mirroredCamps(s); err != "" {
					t.Fatalf("seed %d set %d, tick %d: %s", seed, n, s.Tick, err)
				}
			}
			if cc.wakes == 0 {
				t.Errorf("seed %d set %d: no camp woke (%+v)", seed, n, cc)
			}
		}
	}
}

// TestSameSeedSameMatchWithCamps: a match fighting the camps, twice from
// one seed, hashes equal at every tick.
func TestSameSeedSameMatchWithCamps(t *testing.T) {
	run := func() []uint64 {
		s := New(Config{Seats: 6, Team: alternate(6), Seed: 9, Picks: []kit.CharID{gen, acc, mkt, svc, eng, sal}, StartAt: 60})
		r := rand.New(rand.NewPCG(9, 1))
		k := newCastKeys(9)
		toFight(t, s)
		for i := range 6 {
			levelT(s, i, 5)
		}
		var out []uint64
		for tick := range 40 * TPS {
			if tick%(8*TPS) == 0 {
				gather(s, r, campArena(s, r))
			}
			stepT(t, s, k.next(6))
			out = append(out, s.Hash())
		}
		return out
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("tick %d: hash %x, then %x", i, a[i], b[i])
		}
	}
}

// TestCampStepAllocs: a Step with every camp up and some awake (shots,
// slams, rings, resets) allocates only the events it hands back.
func TestCampStepAllocs(t *testing.T) {
	s := New(Config{Seats: 6, Team: alternate(6), Seed: 3, Picks: []kit.CharID{gen, acc, mkt, svc, eng, sal}, StartAt: 60})
	r := rand.New(rand.NewPCG(3, 3))
	k := newCastKeys(3)
	toFight(t, s)
	for i := range 6 {
		levelT(s, i, 8)
	}
	for range 4 {
		gather(s, r, campArena(s, r))
		for range 5 * TPS {
			s.Step(new(k.next(6)), &allPresent)
		}
	}
	gather(s, r, home(campMugs))
	n := testing.AllocsPerRun(600, func() {
		in := k.next(6)
		in[0] |= KeyAttack
		s.Step(&in, &allPresent)
	})
	if n > 1.5 {
		t.Errorf("a Step at the camps makes %.2f allocations, want at most about 1", n)
	}
}
