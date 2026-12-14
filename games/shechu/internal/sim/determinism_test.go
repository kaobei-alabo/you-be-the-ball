package sim

import (
	"testing"
)

// run plays a 6-seat match of seed with random keys for n fight ticks and
// returns the Hash after every tick.
func run(t *testing.T, seed uint64, n int) []uint64 {
	s := newT(6, seed)
	k := newRandomKeys(seed)
	var out []uint64
	toFight(t, s)
	for range n {
		stepT(t, s, k.next(6))
		out = append(out, s.Hash())
	}
	return out
}

func TestSameSeedSameMatch(t *testing.T) {
	a, b := run(t, 7, 20*TPS), run(t, 7, 20*TPS)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("tick %d: hash %x, then %x", i, a[i], b[i])
		}
	}
	c := run(t, 8, 20*TPS)
	if c[len(c)-1] == a[len(a)-1] {
		t.Error("another seed gave the same match")
	}
}

// TestHashSeesTheState: a change to a position, to the held keys or to a
// meeting changes the Hash, and hashing changes nothing.
func TestHashSeesTheState(t *testing.T) {
	s := newT(2, 1)
	toFight(t, s)
	h0 := s.Hash()
	if s.Hash() != h0 {
		t.Fatal("Hash is not stable")
	}
	for name, change := range map[string]func(*State){
		"walk":  func(c *State) { c.Step(&[6]Keys{KeyRight}, &allPresent) },
		"keys":  func(c *State) { c.Heroes[1].Keys = KeyAb2 },
		"away":  func(c *State) { c.Away(1) },
		"rng":   func(c *State) { c.RNG.Uint64() },
		"clock": func(c *State) { c.Clock++ },
	} {
		c := s.Clone()
		change(c)
		if c.Hash() == h0 {
			t.Errorf("%s: the Hash did not change", name)
		}
		if s.Hash() != h0 {
			t.Errorf("%s: changing a clone changed the original", name)
		}
	}
}

// TestCloneIsDeep: stepping a clone leaves the original as it was, and a
// clone stepped like the original stays equal to it.
func TestCloneIsDeep(t *testing.T) {
	s := newT(4, 2)
	toFight(t, s)
	k := newRandomKeys(2)
	for range 120 {
		stepT(t, s, k.next(4))
	}
	c := s.Clone()
	h := s.Hash()
	for range 120 {
		stepT(t, c, [6]Keys{KeyLeft, KeyDown, KeyRight, KeyUp})
	}
	if s.Hash() != h {
		t.Fatal("stepping the clone changed the original")
	}
	c = s.Clone()
	for range 300 {
		in := k.next(4)
		stepT(t, s, in)
		stepT(t, c, in)
		if s.Hash() != c.Hash() {
			t.Fatalf("tick %d: clone and original differ", s.Tick)
		}
	}
}

// TestStepDoesNotTouchItsInput: Step only reads its arrays, and the events
// it returns are never written again.
func TestStepDoesNotTouchItsInput(t *testing.T) {
	s := newT(2, 1)
	in, present := [6]Keys{KeyUp, KeyDown}, [6]bool{true, true}
	var all [][]Event
	var copies [][]Event
	for range 400 {
		inCopy, prCopy := in, present
		evs := s.Step(&in, &present)
		if in != inCopy || present != prCopy {
			t.Fatal("Step changed its input")
		}
		all = append(all, evs)
		copies = append(copies, append([]Event(nil), evs...))
	}
	s.Away(1)
	s.Back(1)
	s.Step(&in, &present)
	for i := range all {
		for j := range all[i] {
			if all[i][j] != copies[i][j] {
				t.Fatalf("the events of step %d changed", i)
			}
		}
	}
}

func TestStepAllocs(t *testing.T) {
	s := newT(6, 1)
	toFight(t, s)
	k := newRandomKeys(1)
	in := k.next(6)
	if n := testing.AllocsPerRun(500, func() { s.Step(&in, &allPresent) }); n > 0 {
		t.Errorf("a walking Step makes %.1f allocations, want 0", n)
	}
}
