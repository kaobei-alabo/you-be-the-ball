package sim

import (
	"fmt"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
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

// TestSameSeedSameMatch: two runs of one seed hash equal at every tick,
// through seeded picks, the first two waves and their first contact (45 s
// of the fight); another seed differs.
func TestSameSeedSameMatch(t *testing.T) {
	a, b := run(t, 7, 45*TPS), run(t, 7, 45*TPS)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("tick %d: hash %x, then %x", i, a[i], b[i])
		}
	}
	c := run(t, 8, 45*TPS)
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
		"walk":     func(c *State) { c.Step(&[6]Keys{KeyRight}, &allPresent) },
		"keys":     func(c *State) { c.Heroes[1].Keys = KeyAb2 },
		"away":     func(c *State) { c.Away(1) },
		"rng":      func(c *State) { c.RNG.Uint64() },
		"clock":    func(c *State) { c.Clock++ },
		"building": func(c *State) { c.Bldg[3].HP-- },
		"xp":       func(c *State) { c.Heroes[0].XP += 0.5 },
		"kills":    func(c *State) { c.Kills[1]++ },
		"regen":    func(c *State) { c.Heroes[0].Regen++ },
		"stats":    func(c *State) { c.Heroes[1].Stats.Damage++ },
		"status":   func(c *State) { c.Heroes[1].St.add(Status{Kind: SKSlow, Left: 9, Mag: 0.2}) },
		"minion":   func(c *State) { c.AddMinion(world.TeamBlue, 1, world.KindTemp, centre) },
		"pick":     func(c *State) { c.Pick[1].Cursor = 4 },
		"locked":   func(c *State) { c.Pick[0].Locked = !c.Pick[0].Locked },
		"missile":  func(c *State) { c.Missiles = append(c.Missiles, Missile{From: 1, To: 2, Speed: 300}) },
		"camp":     func(c *State) { c.Camps[3].Next++ },
		"awake":    func(c *State) { c.Camps[5].Awake = true },
		"creature": func(c *State) { c.Creatures[7].Jam++ },
		"hitters":  func(c *State) { c.Camps[0].Hitters[2] = 9 },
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

// TestFightStepAllocs: a Step of a fight (attacks, shots, buildings
// firing, minions trading) allocates only the slice of events it hands
// back (architecture 8.5: Step and Picture together at most 32).
func TestFightStepAllocs(t *testing.T) {
	s := New(Config{Seats: 6, Team: alternate(6), Seed: 1})
	toFight(t, s)
	for range 3 * TPS {
		s.Step(&[6]Keys{KeyAttack, KeyAttack, KeyAttack, KeyAttack, KeyAttack, KeyAttack}, &allPresent)
	}
	s.Clock = Ticks(FirstWave) - 1
	stepT(t, s, [6]Keys{})
	for range 2 * TPS {
		s.Step(&[6]Keys{}, &allPresent)
	}
	in := [6]Keys{KeyAttack, KeyAttack, KeyAttack, KeyAttack, KeyAttack, KeyAttack}
	if n := testing.AllocsPerRun(300, func() { s.Step(&in, &allPresent) }); n > 1 {
		t.Errorf("a fighting Step makes %.1f allocations, want at most 1", n)
	}
	if len(s.Minions) == 0 {
		t.Error("no minions in the fight")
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

// TestFightsAreMirrors: twins on the two halves holding mirrored keys
// (Attack included) with mirror pairs of standing waves stay exact
// mirrors while they fight minions, buildings and each other: positions,
// health, levels and kills of every 社畜, minion and building. Hits are
// simultaneous and every tie-break ignores the team, so no order of
// processing can favour a side.
func TestFightsAreMirrors(t *testing.T) {
	for seed := range uint64(3) {
		s := New(Config{Seats: 4, Team: alternate(4), Seed: seed,
			Picks: []kit.CharID{kit.CharEngineer, kit.CharEngineer, kit.CharSales, kit.CharSales}})
		k := newRandomKeys(seed)
		toFight(t, s)
		for i, lane := range []int8{world.LaneMid, world.LaneTop} { // start on the lanes, near the middle
			p := world.Get().Lanes[lane].Offset(world.Get().Lanes[lane].Len/2-120, 0)
			p = s.Space.PlaceNear(world.LayerWalk, world.FootOf(world.KindHero), p, p)
			teleport(s, 2*i, p)
			s.Tick--
			teleport(s, 2*i+1, p.Mirror())
		}
		hits := 0
		for range 3 * 60 * TPS {
			in := k.next(4)
			in[0] |= KeyAttack
			in[1], in[3] = mirrorKeys(in[0]), mirrorKeys(in[2])
			hits += len(of(stepT(t, s, in), EvHit))
			if err := mirrored(s); err != "" {
				t.Fatalf("seed %d tick %d: %s", seed, s.Tick, err)
			}
		}
		t.Logf("seed %d: %d hits, kills %v, %d minions", seed, hits, s.Kills, len(s.Minions))
		if hits == 0 {
			t.Errorf("seed %d: no fighting", seed)
		}
	}
}

// mirrored is what breaks the mirror in s, or "".
func mirrored(s *State) string {
	for _, p := range [][2]int{{0, 1}, {2, 3}} {
		a, b := &s.Heroes[p[0]], &s.Heroes[p[1]]
		if a.Body.Pos().Mirror() != b.Body.Pos() || a.HP != b.HP || a.Level != b.Level || a.XP != b.XP || a.Dead != b.Dead {
			return fmt.Sprintf("seats %d and %d: %v HP %v lvl %d / %v HP %v lvl %d", p[0], p[1], a.Body.Pos(), a.HP, a.Level, b.Body.Pos(), b.HP, b.Level)
		}
	}
	if s.Kills[0] != s.Kills[1] || len(s.Minions)%2 != 0 {
		return fmt.Sprintf("kills %v, %d minions", s.Kills, len(s.Minions))
	}
	for i := 0; i < len(s.Minions); i += 2 {
		a, b := &s.Minions[i], &s.Minions[i+1]
		if a.ID^1 != b.ID || a.Body.Pos().Mirror() != b.Body.Pos() || a.HP != b.HP {
			return fmt.Sprintf("minions %d and %d: %v HP %v / %v HP %v", a.ID, b.ID, a.Body.Pos(), a.HP, b.Body.Pos(), b.HP)
		}
	}
	for i := range world.NBuildings {
		if a, b := &s.Bldg[i], &s.Bldg[i+world.NBuildings]; a.HP != b.HP || a.Locked != b.Locked {
			return fmt.Sprintf("buildings %d and %d: HP %v / %v", i, i+world.NBuildings, a.HP, b.HP)
		}
	}
	return ""
}
