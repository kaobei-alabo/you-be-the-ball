package sim

import (
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Long play with players dropping and coming back at random: the hard
// rule after every tick, nothing touching a 社畜 in its meeting, the same
// match from the same seed, and twins that drop together staying mirrors.

// dropper drops and brings back seats at random: each tick a seat in play
// drops with chance 1 in every, and an away seat comes back with chance 1
// in every/4, so a seat is away about 4 s at a time and sometimes long
// enough for the short-handed bonus or a forfeit.
type dropper struct {
	r     *rand.Rand
	every int
	drops int
	backs int
}

func newDropper(seed uint64, every int) *dropper {
	return &dropper{r: rand.New(rand.NewPCG(seed, 0x64726f70)), every: every}
}

// next drops or brings back seats from..n-1 of s, between Steps, as the
// framework calls Away and Back.
func (d *dropper) next(s *State, from, n int) {
	for i := from; i < n; i++ {
		switch h := &s.Heroes[i]; {
		case !h.Away && d.r.IntN(d.every) == 0:
			s.Away(i)
			d.drops++
		case h.Away && d.r.IntN(d.every/4) == 0:
			s.Back(i)
			d.backs++
		}
	}
}

// checkMeetings fails t if anything reached a 社畜 in its meeting this
// tick (a hit or a heal on it), or it moved off its spot.
func checkMeetings(t *testing.T, s *State, evs []Event, spot *[MaxSeats]world.Pt) {
	t.Helper()
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if !h.Meeting {
			spot[i] = world.Pt{}
			continue
		}
		if spot[i] == (world.Pt{}) {
			spot[i] = h.Body.Pos()
		}
		if h.Body.Pos() != spot[i] {
			t.Fatalf("tick %d: seat %d moved in its meeting, %v → %v", s.Tick, i, spot[i], h.Body.Pos())
		}
		for _, e := range evs {
			if (e.K == EvHit || e.K == EvHeal) && e.B == h.ID {
				t.Fatalf("tick %d: seat %d in its meeting: %+v", s.Tick, i, e)
			}
		}
	}
}

// dropPlay is a 6-seat match of seed with random keys and random drops of
// seats 1-5 (the host never drops) for up to n fight ticks; it returns the
// Hash after every tick and the dropper. A forfeit ends it early.
func dropPlay(t *testing.T, seed uint64, n int) ([]uint64, *dropper) {
	s := newT(6, seed)
	k, d := newRandomKeys(seed), newDropper(seed, 8*TPS)
	toFight(t, s)
	var spot [MaxSeats]world.Pt
	var out []uint64
	for range n {
		if s.Phase != PhaseFight {
			break
		}
		d.next(s, 1, 6)
		evs := stepT(t, s, k.next(6))
		checkUnits(t, s)
		checkMeetings(t, s, evs, &spot)
		out = append(out, s.Hash())
	}
	return out, d
}

// TestLongRandomPlayWithDrops: the soak of TestLongRandomPlay with players
// dropping and coming back at random: zero CheckSolid violations (stepT),
// every unit's health whole, no 社畜 touched or moved in its meeting.
// -short: 1 seed × 90 s; otherwise 6 seeds × 20 min.
func TestLongRandomPlayWithDrops(t *testing.T) {
	seeds, minutes := 6, 20.0
	if testing.Short() {
		seeds, minutes = 1, 1.5
	}
	for seed := range uint64(seeds) {
		h, d := dropPlay(t, 100+seed, int(minutes*60*TPS))
		t.Logf("seed %d: %d ticks, %d drops, %d returns", 100+seed, len(h), d.drops, d.backs)
		if d.drops == 0 || d.backs == 0 {
			t.Errorf("seed %d: %d drops and %d returns", seed, d.drops, d.backs)
		}
	}
}

// TestDropsAreDeterministic: the same seed with the same drops is the
// same match, tick by tick.
func TestDropsAreDeterministic(t *testing.T) {
	a, _ := dropPlay(t, 3, 40*TPS)
	b, _ := dropPlay(t, 3, 40*TPS)
	if len(a) != len(b) {
		t.Fatalf("%d ticks, then %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("tick %d: hash %x, then %x", i, a[i], b[i])
		}
	}
}

// TestDropsKeepTheMirror: twins on the two halves holding mirrored keys,
// whose players drop and come back on the same ticks (so the bonus and
// the meetings come alike), stay exact mirrors.
func TestDropsKeepTheMirror(t *testing.T) {
	seeds, secs := uint64(2), 120
	if testing.Short() {
		seeds, secs = 1, 40
	}
	for seed := range seeds {
		s := New(Config{Seats: 4, Team: alternate(4), Seed: seed,
			Picks: []kit.CharID{kit.CharEngineer, kit.CharEngineer, kit.CharSales, kit.CharSales}})
		k, r := newRandomKeys(seed), rand.New(rand.NewPCG(seed, 9))
		toFight(t, s)
		for i, lane := range []int8{world.LaneMid, world.LaneTop} { // start on the lanes, near the middle
			p := world.Get().Lanes[lane].Offset(world.Get().Lanes[lane].Len/2-120, 0)
			p = s.Space.PlaceNear(world.LayerWalk, world.FootOf(world.KindHero), p, p)
			teleport(s, 2*i, p)
			s.Tick--
			teleport(s, 2*i+1, p.Mirror())
		}
		drops, short := 0, 0
		for range secs * TPS {
			if s.Phase != PhaseFight {
				break
			}
			for _, p := range []int{0, 2} {
				switch h := &s.Heroes[p]; {
				case !h.Away && r.IntN(10*TPS) == 0:
					s.Away(p)
					s.Away(p + 1)
					drops++
				case h.Away && r.IntN(12*TPS) == 0:
					s.Back(p)
					s.Back(p + 1)
				}
			}
			in := k.next(4)
			in[0] |= KeyAttack
			in[1], in[3] = mirrorKeys(in[0]), mirrorKeys(in[2])
			stepT(t, s, in)
			if err := mirrored(s); err != "" {
				t.Fatalf("seed %d tick %d: %s", seed, s.Tick, err)
			}
			if s.Heroes[2].Short > 0 {
				short++
			}
			if a, b := &s.Heroes[0], &s.Heroes[1]; a.Meeting != b.Meeting || a.Short != b.Short || a.MaxHP != b.MaxHP {
				t.Fatalf("seed %d tick %d: meeting %v/%v, short %d/%d", seed, s.Tick, a.Meeting, b.Meeting, a.Short, b.Short)
			}
		}
		t.Logf("seed %d: %d drops, %d ticks short-handed, ended at clock %d (%+v)", seed, drops, short, s.Clock, s.End)
		if drops == 0 {
			t.Errorf("seed %d: no drops", seed)
		}
	}
}
