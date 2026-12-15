package sim

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Long play with every ability of the six melee 社畜 (architecture 8.2):
// random walks, Attack, and presses of every ability key, with the 社畜
// gathered every 15 s into a fight somewhere on the map, often against a
// building or a wall, so that dashes, charges, knockbacks, pulls, swaps,
// blinks and warps all meet solids. stepT runs CheckSolid after every
// tick.

// meleeSix is the six melee 社畜, by seat.
var meleeSix = []kit.CharID{mgr, svc, sal, gen, itn, aud}

// castKeys is a seeded key holder biased to casting: a direction held
// 20-120 ticks (or none), Attack held two times in three, and each
// ability key pressed for one tick at a time, about once a second.
type castKeys struct {
	r    *rand.Rand
	dir  [6]Keys
	atk  [6]bool
	left [6]int
}

func newCastKeys(seed uint64) *castKeys { return &castKeys{r: rand.New(rand.NewPCG(seed, 0x63617374))} }

func (k *castKeys) next(n int) [6]Keys {
	var out [6]Keys
	for i := range n {
		if k.left[i] <= 0 {
			k.dir[i], k.atk[i], k.left[i] = keysOf(int8(k.r.IntN(9)-1)), k.r.IntN(3) > 0, 20+k.r.IntN(100)
		}
		k.left[i]--
		out[i] = k.dir[i]
		if k.atk[i] {
			out[i] |= KeyAttack
		}
		for _, ab := range abKeys {
			if k.r.IntN(60) == 0 {
				out[i] |= ab
			}
		}
	}
	return out
}

// arena is a place for a gathering: the centre, in front of a building,
// or a spot on a lane (often at a curb).
func arena(t testing.TB, s *State, r *rand.Rand) world.Pt {
	w := world.Get()
	switch r.IntN(4) {
	case 0:
		return centre
	case 1, 2: // in front of a building
		i := r.IntN(len(w.Buildings))
		return beside(t, s, i, float64(4+r.IntN(40)))
	}
	l := &w.Lanes[r.IntN(3)] // somewhere on a lane, often at a curb
	p := l.Offset(r.Float64()*l.Len, float64(r.IntN(161)-80))
	return s.Space.PlaceNear(world.LayerWalk, heroFoot, p, p)
}

// gather puts every living 社畜 within 90 px of a, through phys.
func gather(s *State, r *rand.Rand, a world.Pt) {
	s.Tick++
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if !h.inPlay() || h.Forced.Left > 0 {
			continue
		}
		p := px(a, float64(r.IntN(181)-90), float64(r.IntN(181)-90))
		s.Space.Place(&h.Body, p, a, s.Tick)
	}
}

// TestLongMeleePlay: the six melee 社畜 at random levels 3-8 casting
// everything for minutes, many seeds, with the waves on: zero CheckSolid
// violations, health always sane, and every one of the 18 abilities cast.
func TestLongMeleePlay(t *testing.T) {
	seeds, minutes := 20, 20.0
	if testing.Short() {
		seeds, minutes = 1, 1
	}
	seen := map[int16]int{}
	for seed := range uint64(seeds) {
		s := New(Config{Seats: 6, Team: alternate(6), Seed: seed, Picks: meleeSix})
		r := rand.New(rand.NewPCG(seed, 0x67617468))
		k := newCastKeys(seed)
		toFight(t, s)
		for i := range 6 {
			levelT(s, i, 3+r.IntN(6))
		}
		forced := 0
		for tick := range int(minutes * 60 * TPS) {
			if s.Phase != PhaseFight {
				break
			}
			if tick%(15*TPS) == 0 {
				gather(s, r, arena(t, s, r))
			}
			for _, e := range casts(stepT(t, s, k.next(6))) {
				seen[e.N]++
			}
			for i := range 6 {
				if s.Heroes[i].Forced.Left > 0 {
					forced++
				}
			}
			checkUnits(t, s)
		}
		t.Logf("seed %d: %d ticks of forced moves, kills %v, %d minions", seed, forced, s.Kills, len(s.Minions))
	}
	for _, c := range meleeSix {
		for slot := range int8(3) {
			if seen[int16(abilityKind(c, slot))] == 0 {
				t.Errorf("%s was never cast", kit.Get(c).Ab[slot].Name)
			}
		}
	}
	t.Logf("casts by ability: %v", seen)
}

// TestAbilityFightsAreMirrors: twins on the two halves, the same 社畜 at
// the same level, holding mirrored keys with every ability pressed, among
// mirrored waves, gathered into mirrored fights: every 社畜, minion,
// building and zone stays the exact mirror of its twin.
func TestAbilityFightsAreMirrors(t *testing.T) {
	seconds, seeds := 300, uint64(3)
	if testing.Short() {
		seconds, seeds = 40, 1
	}
	sets := [][]kit.CharID{{mgr, mgr, gen, gen, itn, itn}, {svc, svc, sal, sal, aud, aud},
		{mgr, mgr, svc, svc, gen, gen}, {sal, sal, itn, itn, aud, aud}}
	for seed := range seeds {
		for n, picks := range sets {
			s := New(Config{Seats: 6, Team: alternate(6), Seed: seed, Picks: picks})
			r := rand.New(rand.NewPCG(seed, uint64(n)))
			k := newCastKeys(seed*7 + uint64(n))
			toFight(t, s)
			for i := range 6 {
				levelT(s, i, 3+i/2)
			}
			casts := 0
			for tick := range seconds * TPS {
				if tick%(10*TPS) == 0 {
					twinGather(s, r)
				}
				in := k.next(6)
				for i := 1; i < 6; i += 2 {
					in[i] = mirrorKeys(in[i-1])
				}
				casts += len(of(stepT(t, s, in), EvCast))
				if err := mirroredAll(s); err != "" {
					t.Fatalf("seed %d cast %d, tick %d: %s", seed, n, s.Tick, err)
				}
			}
			if casts < 20 {
				t.Errorf("seed %d cast %d: only %d casts", seed, n, casts)
			}
		}
	}
}

// twinGather puts each blue 社畜 near the centre and its red twin on the
// mirror point.
func twinGather(s *State, r *rand.Rand) {
	s.Tick++
	for i := 0; i < s.NHeroes; i += 2 {
		a, b := &s.Heroes[i], &s.Heroes[i+1]
		if !a.inPlay() || !b.inPlay() || a.Forced.Left > 0 || b.Forced.Left > 0 {
			continue
		}
		p := s.Space.PlaceNear(world.LayerWalk, heroFoot, at(float64(-40-r.IntN(120)), float64(r.IntN(161)-80)), centre)
		s.Space.Place(&a.Body, p, p, s.Tick)
		s.Space.Place(&b.Body, p.Mirror(), p.Mirror(), s.Tick)
	}
}

// mirroredAll is what breaks the mirror between every pair of twins in
// s, or "".
func mirroredAll(s *State) string {
	for i := 0; i < s.NHeroes; i += 2 {
		a, b := &s.Heroes[i], &s.Heroes[i+1]
		if a.Body.Pos().Mirror() != b.Body.Pos() || a.HP != b.HP || a.Level != b.Level || a.XP != b.XP ||
			a.Dead != b.Dead || a.CD != b.CD || a.St.N != b.St.N || a.Forced.Left != b.Forced.Left || a.St.shield() != b.St.shield() {
			return fmt.Sprintf("seats %d and %d: %v HP %v cd %v st %d / %v HP %v cd %v st %d", i, i+1,
				a.Body.Pos(), a.HP, a.CD, a.St.N, b.Body.Pos(), b.HP, b.CD, b.St.N)
		}
	}
	if err := mirrored(s); err != "" {
		return err
	}
	var zones [2]int
	for _, z := range s.Zones {
		zones[z.Team]++
	}
	if zones[0] != zones[1] {
		return fmt.Sprintf("zones %v", zones)
	}
	return ""
}

// TestSameSeedSameMeleeMatch: the melee play twice from one seed hashes
// equal at every tick (casts, forced moves, zones, statuses and all).
func TestSameSeedSameMeleeMatch(t *testing.T) {
	run := func() []uint64 {
		s := New(Config{Seats: 6, Team: alternate(6), Seed: 3, Picks: meleeSix})
		r := rand.New(rand.NewPCG(3, 1))
		k := newCastKeys(3)
		toFight(t, s)
		for i := range 6 {
			levelT(s, i, 5)
		}
		var out []uint64
		for tick := range 40 * TPS {
			if tick%(10*TPS) == 0 {
				gather(s, r, centre)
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

// TestCastingStepAllocs: a Step of six melee 社畜 casting in a fight
// (zones, forced moves, statuses, pans) allocates only the events it
// hands back, once its slices have grown (architecture 8.5: Step and
// Picture together at most 32).
func TestCastingStepAllocs(t *testing.T) {
	s := New(Config{Seats: 6, Team: alternate(6), Seed: 2, Picks: meleeSix})
	r := rand.New(rand.NewPCG(2, 2))
	k := newCastKeys(2)
	toFight(t, s)
	for i := range 6 {
		levelT(s, i, 8)
	}
	gather(s, r, centre)
	for range 20 * TPS {
		s.Step(new(k.next(6)), &allPresent)
	}
	gather(s, r, centre)
	n := testing.AllocsPerRun(600, func() {
		in := k.next(6)
		s.Step(&in, &allPresent)
	})
	if n > 1.5 {
		t.Errorf("a casting Step makes %.2f allocations, want at most about 1", n)
	}
}
