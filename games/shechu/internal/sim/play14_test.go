package sim

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Long play and mirrors with all 14 社畜 (architecture 8.2 and 4.15): the
// cast changes with the seed, every ability is pressed, the 社畜 are
// gathered into fights at buildings, walls and the centre, and CheckSolid
// holds after every tick (stepT) for every kind of body, the decoy
// included.

// castOf is six different 社畜 for a seed, every one of the 14 coming up
// over a few seeds.
func castOf(seed uint64) []kit.CharID {
	r := rand.New(rand.NewPCG(seed, 0x6361737473))
	ids := r.Perm(kit.NChars)
	out := make([]kit.CharID, 6)
	for i := range out {
		out[i] = kit.CharID(ids[(i+int(seed)*6)%kit.NChars])
	}
	return out
}

// TestLongPlayAllFourteen: many seeds of six 社畜 out of the 14 at random
// levels 3-8 casting everything (the 限時動態 returns too) with the waves
// on: zero CheckSolid violations, health always sane, and over the seeds
// every one of the 42 abilities cast (not asserted under -short).
func TestLongPlayAllFourteen(t *testing.T) {
	seeds, minutes := 21, 8.0
	if testing.Short() {
		seeds, minutes = 2, 1
	}
	seen := map[int16]int{}
	decoys, returns := 0, 0
	for seed := range uint64(seeds) {
		picks := castOf(seed)
		s := New(Config{Seats: 6, Team: alternate(6), Seed: seed, Picks: picks})
		r := rand.New(rand.NewPCG(seed, 0x67617468))
		k := newCastKeys(seed)
		toFight(t, s)
		for i := range 6 {
			levelT(s, i, 3+r.IntN(6))
		}
		for tick := range int(minutes * 60 * TPS) {
			if s.Phase != PhaseFight {
				break
			}
			if tick%(15*TPS) == 0 {
				gather(s, r, arena(t, s, r))
			}
			evs := stepT(t, s, k.next(6))
			for _, e := range casts(evs) {
				seen[e.N]++
			}
			returns += len(of(evs, EvRecast))
			for i := range s.Decoy {
				if s.Decoy[i].Body.Live() {
					decoys++
				}
			}
			checkUnits(t, s)
		}
	}
	t.Logf("casts by ability: %v; %d returns, %d decoy-ticks", seen, returns, decoys)
	if testing.Short() {
		return
	}
	for c := range kit.CharID(kit.NChars) {
		for slot := range int8(3) {
			if seen[int16(abilityKind(c, slot))] == 0 {
				t.Errorf("%s was never cast", kit.Get(c).Ab[slot].Name)
			}
		}
	}
	if returns == 0 || decoys == 0 {
		t.Errorf("%d returns and %d decoy-ticks", returns, decoys)
	}
}

// TestAllFourteenFightsAreMirrors: twins of the eight 社畜 of M4 on the
// two halves, holding mirrored keys with every ability pressed, among
// mirrored waves: every 社畜, minion, building, zone, decoy and area
// waiting to land stays the exact mirror of its twin.
func TestAllFourteenFightsAreMirrors(t *testing.T) {
	seconds, seeds := 240, uint64(3)
	if testing.Short() {
		seconds, seeds = 30, 1
	}
	sets := [][]kit.CharID{{eng, eng, acc, acc, dsg, dsg}, {hr, hr, pm, pm, sec, sec},
		{lgl, lgl, mkt, mkt, sec, sec}, {mkt, mkt, gen, gen, acc, acc}}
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
				if err := mirroredM4(s); err != "" {
					t.Fatalf("seed %d set %d, tick %d: %s", seed, n, s.Tick, err)
				}
			}
			if casts < 20 {
				t.Errorf("seed %d set %d: only %d casts", seed, n, casts)
			}
		}
	}
}

// mirroredM4 is mirroredAll plus the things of M4: the decoys, the areas
// waiting to land, the effects held back and the 限時動態 markers.
func mirroredM4(s *State) string {
	if err := mirroredAll(s); err != "" {
		return err
	}
	b, r := &s.Decoy[world.TeamBlue], &s.Decoy[world.TeamRed]
	if b.Body.Live() != r.Body.Live() || b.Body.Live() && (b.Body.Pos().Mirror() != r.Body.Pos() || b.HP != r.HP || b.Left != r.Left) {
		return fmt.Sprintf("decoys %v %v HP %v / %v %v HP %v", b.Body.Live(), b.Body.Pos(), b.HP, r.Body.Live(), r.Body.Pos(), r.HP)
	}
	var drops, later [2]int
	for _, d := range s.Drops {
		drops[s.teamOf(d.Owner)]++
	}
	for _, l := range s.Later {
		later[s.teamOf(l.Src)]++
	}
	if drops[0] != drops[1] || later[0] != later[1] {
		return fmt.Sprintf("drops %v, held-back effects %v", drops, later)
	}
	for i := 0; i < s.NHeroes; i += 2 {
		a, c := &s.Heroes[i], &s.Heroes[i+1]
		if a.Recast.Left != c.Recast.Left || a.Recast.Marker.Mirror() != c.Recast.Marker && a.Recast.Left > 0 {
			return fmt.Sprintf("seats %d and %d: markers %v / %v", i, i+1, a.Recast, c.Recast)
		}
	}
	return ""
}

// TestSameSeedSameMatchAllFourteen: a match of six of the 14 casting
// everything, twice from one seed, hashes equal at every tick.
func TestSameSeedSameMatchAllFourteen(t *testing.T) {
	run := func() []uint64 {
		s := New(Config{Seats: 6, Team: alternate(6), Seed: 5, Picks: []kit.CharID{eng, acc, dsg, hr, pm, sec}})
		r := rand.New(rand.NewPCG(5, 1))
		k := newCastKeys(5)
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

// TestAllFourteenStepAllocs: a Step of six of M4's eight casting in a
// fight (drops, held-back effects, chains, the decoy, returns) allocates
// only the events it hands back, once its slices have grown (architecture
// 8.5: Step and Picture together at most 32).
func TestAllFourteenStepAllocs(t *testing.T) {
	for _, picks := range [][]kit.CharID{{eng, acc, dsg, hr, pm, lgl}, {mkt, sec, lgl, dsg, acc, eng}} {
		s := New(Config{Seats: 6, Team: alternate(6), Seed: 2, Picks: picks})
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
			t.Errorf("%v: a casting Step makes %.2f allocations, want at most about 1", picks, n)
		}
	}
}
