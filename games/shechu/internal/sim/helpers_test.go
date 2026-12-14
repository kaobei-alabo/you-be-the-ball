package sim

import (
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// alternate is the 輪流 teams of n seats: even seats blue, odd red.
func alternate(n int) []world.Team {
	t := make([]world.Team, n)
	for i := range t {
		t[i] = world.Team(i % 2)
	}
	return t
}

// newT is a match of n seats under 輪流.
func newT(n int, seed uint64) *State {
	return New(Config{Seats: n, Team: alternate(n), Seed: seed})
}

// allPresent is every seat sending keys.
var allPresent = [6]bool{true, true, true, true, true, true}

// stepT steps s once with in and fails t at once if any body breaks the
// hard rule or leaves the map (architecture 3.7 layer 3: every sim test
// checks after every Step).
func stepT(t testing.TB, s *State, in [6]Keys) []Event {
	t.Helper()
	evs := s.Step(&in, &allPresent)
	if err := s.CheckSolid(); err != nil {
		t.Fatal(err)
	}
	for i := range s.NHeroes {
		if b := &s.Heroes[i].Body; b.Live() && !onMap(b.Pos()) {
			t.Fatalf("tick %d: seat %d left the map at %v", s.Tick, i, b.Pos())
		}
	}
	return evs
}

// onMap is whether p is inside the solid border.
func onMap(p world.Pt) bool {
	lo, hx, hy := int32(world.Border*world.Sub), int32((world.WorldW-world.Border)*world.Sub), int32((world.WorldH-world.Border)*world.Sub)
	return p.X > lo && p.X < hx && p.Y > lo && p.Y < hy
}

// toFight steps s with no keys until the fight has started.
func toFight(t testing.TB, s *State) {
	t.Helper()
	for s.Phase != PhaseFight {
		if s.Tick > 100000 {
			t.Fatal("the fight never started")
		}
		stepT(t, s, [6]Keys{})
	}
}

// keysOf is the arrow keys for direction d (DirNone: none).
func keysOf(d int8) Keys {
	if d < 0 {
		return 0
	}
	return [8]Keys{
		KeyRight, KeyUp | KeyRight, KeyUp, KeyUp | KeyLeft,
		KeyLeft, KeyDown | KeyLeft, KeyDown, KeyDown | KeyRight,
	}[d]
}

// mirrorKeys is k as the twin on the other half holds it: the half-turn
// swaps up with down and left with right.
func mirrorKeys(k Keys) Keys {
	out := k &^ (KeyUp | KeyDown | KeyLeft | KeyRight)
	for _, p := range [][2]Keys{{KeyUp, KeyDown}, {KeyDown, KeyUp}, {KeyLeft, KeyRight}, {KeyRight, KeyLeft}} {
		if k&p[0] != 0 {
			out |= p[1]
		}
	}
	return out
}

// randomKeys is the sim tests' own seeded key holder (architecture 0,
// item 17): each seat holds a random set of keys for a random stretch,
// biased to long walks (so 社畜 get far from their base and into walls)
// and to direction changes, with every ability key pressed now and then.
type randomKeys struct {
	r    *rand.Rand
	held [6]Keys
	left [6]int
}

func newRandomKeys(seed uint64) *randomKeys {
	return &randomKeys{r: rand.New(rand.NewPCG(seed, 0x6b657973))}
}

func (k *randomKeys) next(n int) [6]Keys {
	for i := range n {
		if k.left[i] > 0 {
			k.left[i]--
			continue
		}
		k.held[i] = Keys(k.r.UintN(256))
		if k.r.IntN(4) > 0 { // mostly one clean direction
			k.held[i] = k.held[i]&^(KeyUp|KeyDown|KeyLeft|KeyRight) | keysOf(int8(k.r.IntN(8)))
		}
		k.left[i] = 3 + k.r.IntN(240)
	}
	return k.held
}

// teleport puts seat's 社畜 at p (or the nearest free point) as a test
// set-up, through phys like every move. It opens a tick of its own so the
// Place never collides with the last Step's move.
func teleport(s *State, seat int, p world.Pt) world.Pt {
	s.Tick++
	return s.Space.Place(&s.Heroes[seat].Body, p, p, s.Tick)
}
