package bot

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The longest a computer seat may stand still outside a fight or a heal:
// the first wave leaves at 0:10, and a seat waits for it at its gate.
const maxIdle = 12 * sim.TPS

// TestBotsOnlyMatches plays whole matches of computer players only, 1v1,
// 2v2 and 3v3 on several seeds, through the proof harness (the hard rule
// checked on every step, as a guest draws it too). Each reaches a result
// by 20:00; the seats gain levels, use abilities of several kinds and
// take buildings, and none stands still long outside a fight or a heal.
func TestBotsOnlyMatches(t *testing.T) {
	t.Parallel() // no traceHook: runs beside the other whole matches
	type c struct {
		seats    int
		seed     uint64
		strength int
		start    time.Duration
	}
	// -short (CI under -race): one 2v2 from 14:00, still to its result
	// (a late start at level 1 against late minions takes no building).
	cases := []c{{4, 1, StrengthNormal, 14 * time.Minute}}
	if !testing.Short() {
		cases = []c{{6, 1, StrengthNormal, 0}, {2, 1, StrengthNormal, 0}, {2, 2, StrengthNormal, 0}, {2, 3, StrengthNormal, 0},
			{4, 1, StrengthNormal, 0}, {4, 2, StrengthNormal, 0}, {4, 3, StrengthNormal, 0},
			{6, 2, StrengthNormal, 0}, {6, 3, StrengthNormal, 0}, {6, 4, StrengthEasy, 0}, {4, 5, StrengthEasy, 0}}
	}
	kinds := map[use]bool{}
	for _, k := range cases {
		t.Run(fmt.Sprintf("%dseats/seed%d/strength%d", k.seats, k.seed, k.strength), func(t *testing.T) {
			rep, _, w := play(t, match0{seats: k.seats, seed: k.seed, strength: k.strength, start: k.start})
			r := result(t, rep)
			if r.Seconds > int(sim.LightsOut) {
				t.Errorf("ended at %d s", r.Seconds)
			}
			for i := range k.seats {
				if w.topLvl[i] < 4 && k.start == 0 || w.topLvl[i] < 3 {
					t.Errorf("seat %d only reached level %d", i, w.topLvl[i])
				}
				if w.longest[i] > maxIdle {
					t.Errorf("seat %d stood still %.1f s outside a fight or a heal", i, float64(w.longest[i])/sim.TPS)
				}
			}
			if len(w.casts) < k.seats {
				t.Errorf("only %d different abilities used", len(w.casts))
			}
			if k.strength == StrengthNormal && k.start == 0 && w.fallen[0]+w.fallen[1] == 0 {
				t.Error("no building fell")
			}
			for u, n := range w.uses {
				if n > 0 {
					kinds[use(u)] = true
				}
			}
			t.Logf("%s in %d s; levels %v; buildings lost %v; %d abilities (%d casts); longest idle %v ticks",
				r.Reason, r.Seconds, w.topLvl[:k.seats], w.fallen, len(w.casts), rep.Casts, w.longest[:k.seats])
		})
	}
	if !testing.Short() && len(kinds) < 8 {
		t.Errorf("only %d kinds of use over all the matches: %v", len(kinds), kinds)
	}
}

// TestAStandingPersonLoses: a person who stands still from the start
// loses a 1v1 to a computer player, at either strength.
func TestAStandingPersonLoses(t *testing.T) {
	if testing.Short() {
		t.Skip("whole matches")
	}
	for _, seed := range []uint64{1, 2, 3} {
		for _, str := range []int{StrengthEasy, StrengthNormal} {
			rep, _, w := play(t, match0{seats: 2, seed: seed, strength: str,
				people: map[game.SeatID]devdrive.Driver{0: devdrive.Stand()}})
			r := result(t, rep)
			if r.Winner != "red" {
				t.Errorf("seed %d strength %d: the standing person's team %q won (%s)", seed, str, r.Winner, r.Reason)
			}
			t.Logf("seed %d strength %d: %s won by %s at %d s, the person lost %d buildings", seed, str, r.Winner, r.Reason, r.Seconds, w.fallen[world.TeamBlue])
		}
	}
}

// TestLanesLeftToThePerson: in a practice 3v3, the two computer teammates
// of a person walking a lane take the other two, and every computer seat
// walks out with its wave.
func TestLanesLeftToThePerson(t *testing.T) {
	t.Parallel() // no traceHook: runs beside the other whole matches
	for _, lane := range []int{0, 1, 2} {
		_, c, _ := play(t, match0{seats: 6, seed: uint64(lane), strength: StrengthNormal, ticks: 75 * sim.TPS,
			people: map[game.SeatID]devdrive.Driver{0: devdrive.Lane(lane)}})
		var got []int
		for _, b := range c.seats {
			if b.team == world.TeamBlue {
				got = append(got, b.want())
			}
		}
		slices.Sort(got)
		var want []int
		for l := range 3 {
			if l != lane {
				want = append(want, l)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("the person on lane %d: its teammates took lanes %v", lane, got)
		}
		reds := map[int]bool{}
		for _, b := range c.seats {
			if b.team == world.TeamRed {
				reds[b.want()] = true
			}
		}
		if len(reds) != 3 {
			t.Errorf("the three red computer seats share lanes: %v", reds)
		}
	}
}

// TestWalkOutWithTheWave: at 0:25, before the waves meet, every computer
// seat of a bots-only 3v3 is on its lane near its own wave's front: not
// far ahead of it, nor left in its base.
func TestWalkOutWithTheWave(t *testing.T) {
	for _, seed := range []uint64{9, 10} {
		checked := false
		traceHook = func(c *Crew) {
			s := &c.sight
			if checked || s.phase != 4 || s.clock < 250 {
				return
			}
			checked = true
			for _, b := range c.seats {
				me := &s.heroes[b.id]
				f, ok := s.front(b.team, b.lane)
				if !me.in || !ok {
					t.Errorf("seed %d seat %d: in play %v, a wave on its lane %v", seed, b.id, me.in, ok)
					continue
				}
				if p := b.progress(me); p > f+60 || p < f-200 || int(me.lane) != b.lane {
					t.Errorf("seed %d seat %d on lane %d (it walks %d) at %.0f, its wave's front at %.0f", seed, b.id, me.lane, b.lane, p, f)
				}
			}
		}
		play(t, match0{seats: 6, seed: seed, strength: StrengthNormal, ticks: 60 * sim.TPS})
		traceHook = nil
		if !checked {
			t.Errorf("seed %d: the fight did not reach 0:25", seed)
		}
	}
}

// TestSameSeedSameMatch: computer players are deterministic: the same
// seed gives the same match, step for step; another seed another.
func TestSameSeedSameMatch(t *testing.T) {
	t.Parallel() // no traceHook: runs beside the other whole matches
	m := match0{seats: 4, seed: 21, strength: StrengthNormal, ticks: 4 * 60 * sim.TPS}
	if testing.Short() {
		m.ticks = 60 * sim.TPS
	}
	a, _, _ := play(t, m)
	b, _, _ := play(t, m)
	if !slices.Equal(a.Hashes, b.Hashes) {
		t.Fatal("seed 21 played two different matches")
	}
	m.seed = 22
	if c, _, _ := play(t, m); slices.Equal(a.Hashes, c.Hashes) {
		t.Error("seeds 21 and 22 played the same match")
	}
}

// TestNormalBeatsEasy: a team at 普通 against one at 簡單, on three seeds
// with the sides swapped (the seed decides the picks, which weigh a lot:
// swapping keeps them): 普通 uses its abilities well over half as often
// again, and wins at least four of the six.
func TestNormalBeatsEasy(t *testing.T) {
	if testing.Short() {
		t.Skip("whole matches")
	}
	wins, n := 0, 0
	var casts [2]int // 簡單's, 普通's
	for _, seed := range []uint64{1, 2, 3} {
		for _, normalRed := range []bool{false, true} {
			m := match0{seats: 6, seed: seed, strength: StrengthNormal, redStrength: StrengthEasy + 1}
			want := "blue"
			if normalRed {
				m.strength, m.redStrength, want = StrengthEasy, StrengthNormal+1, "red"
			}
			rep, _, w := play(t, m)
			r := result(t, rep)
			n++
			if normalRed {
				casts[0], casts[1] = casts[0]+w.teamCast[world.TeamBlue], casts[1]+w.teamCast[world.TeamRed]
			} else {
				casts[0], casts[1] = casts[0]+w.teamCast[world.TeamRed], casts[1]+w.teamCast[world.TeamBlue]
			}
			if r.Winner == want {
				wins++
			}
			t.Logf("seed %d, 普通 %s: %q won by %s at %d s; buildings lost %v", seed, want, r.Winner, r.Reason, r.Seconds, w.fallen)
		}
	}
	if wins*3 < n*2 {
		t.Errorf("普通 won %d of %d matches against 簡單", wins, n)
	}
	if casts[1]*2 < casts[0]*3 {
		t.Errorf("普通 cast %d abilities, 簡單 %d", casts[1], casts[0])
	}
	t.Logf("普通 won %d of %d; abilities cast: 普通 %d, 簡單 %d", wins, n, casts[1], casts[0])
}
