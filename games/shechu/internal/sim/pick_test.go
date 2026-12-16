package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The Pick phase (design.md "Flow", architecture 4.2).

// pickT is a match of n seats under 輪流 in the Pick phase, its timer
// secs long.
func pickT(t *testing.T, n int, seed uint64, secs kit.Sec) *State {
	t.Helper()
	s := New(Config{Seats: n, Team: alternate(n), Seed: seed, PickTicks: Ticks(secs)})
	for s.Phase == PhaseGather {
		stepT(t, s, [6]Keys{})
	}
	if s.Phase != PhasePick {
		t.Fatalf("phase %d after Gather", s.Phase)
	}
	return s
}

// tap presses keys on the seats (a tick with them held, a tick with
// nothing) and returns the events.
func tap(t *testing.T, s *State, in [6]Keys) []Event {
	t.Helper()
	evs := stepT(t, s, in)
	return append(evs, stepT(t, s, [6]Keys{})...)
}

// moveTo walks seat's cursor to card c by presses (the cursor must be
// showing).
func moveTo(t *testing.T, s *State, seat int, c int8) {
	t.Helper()
	for range 20 {
		at := s.Pick[seat].Cursor
		if at == c {
			return
		}
		var in [6]Keys
		switch {
		case at/PickCols != c/PickCols:
			in[seat] = KeyDown
		case at%PickCols < c%PickCols:
			in[seat] = KeyRight
		default:
			in[seat] = KeyLeft
		}
		tap(t, s, in)
	}
	t.Fatalf("seat %d: cursor %d never reached %d", seat, s.Pick[seat].Cursor, c)
}

// show makes seat's cursor appear with a first press.
func show(t *testing.T, s *State, seat int) {
	t.Helper()
	var in [6]Keys
	in[seat] = KeyRight
	tap(t, s, in)
}

// TestPickByHand: the first press only shows the cursor (on the first free
// card), arrows move it (wrapping round the 7x2 grid), Attack locks; the
// phase ends on the tick the last seat locks, with EvPickMove and
// EvPickLock on the way, and every seat plays the 社畜 it locked. 主管 may
// be locked by hand even in 1v1.
func TestPickByHand(t *testing.T) {
	s := pickT(t, 2, 1, 30)
	evs := tap(t, s, [6]Keys{KeyAttack, KeyLeft})
	if s.Pick[0].Cursor != 0 || s.Pick[1].Cursor != 0 || s.Pick[0].Locked || len(of(evs, EvPickMove)) != 2 {
		t.Fatalf("first presses: %+v, events %v", s.Pick[:2], kinds(evs))
	}
	tap(t, s, [6]Keys{KeyLeft, KeyUp})
	if s.Pick[0].Cursor != 6 || s.Pick[1].Cursor != 7 {
		t.Errorf("wrap: cursors %d and %d, want 6 and 7", s.Pick[0].Cursor, s.Pick[1].Cursor)
	}
	tap(t, s, [6]Keys{KeyRight, KeyDown | KeyLeft})
	if s.Pick[0].Cursor != 0 || s.Pick[1].Cursor != 6 {
		t.Errorf("cursors %d and %d, want 0 and 6", s.Pick[0].Cursor, s.Pick[1].Cursor)
	}
	evs = tap(t, s, [6]Keys{KeyAttack})
	if l := of(evs, EvPickLock); !s.Pick[0].Locked || s.Pick[0].Char != kit.CharManager || len(l) != 1 || l[0].A != HeroID(0) || l[0].T != 0 {
		t.Fatalf("seat 0 locked %+v, events %v", s.Pick[0], l)
	}
	tap(t, s, [6]Keys{KeyRight}) // a lock is final
	if s.Pick[0].Cursor != 0 || s.Phase != PhasePick {
		t.Errorf("after the lock: %+v, phase %d", s.Pick[0], s.Phase)
	}
	left := s.PhaseT
	stepT(t, s, [6]Keys{0, KeyAttack})
	if s.Phase != PhaseLineup || left < Ticks(20) {
		t.Fatalf("all locked: phase %d with %d ticks of the timer left", s.Phase, left)
	}
	if s.Heroes[0].Char != kit.CharManager || s.Heroes[1].Char != kit.CharAccount || s.Heroes[1].HP != kit.Get(kit.CharAccount).HP {
		t.Errorf("playing %d and %d", s.Heroes[0].Char, s.Heroes[1].Char)
	}
}

// TestPickClash: two seats locking one 社畜 on the same tick: the lower
// seat gets it; the other stays unlocked on that card. One that locks a
// tick later than another is refused too: the first lock received wins.
func TestPickClash(t *testing.T) {
	s := pickT(t, 4, 1, 30)
	show(t, s, 0)
	show(t, s, 1)
	show(t, s, 2)
	moveTo(t, s, 0, 5)
	moveTo(t, s, 1, 5)
	moveTo(t, s, 2, 5)
	evs := tap(t, s, [6]Keys{0, KeyAttack, KeyAttack, 0})
	if !s.Pick[1].Locked || s.Pick[2].Locked || s.Pick[1].Char != 5 || len(of(evs, EvPickLock)) != 1 {
		t.Fatalf("same tick: %+v", s.Pick[:3])
	}
	tap(t, s, [6]Keys{KeyAttack})
	if s.Pick[0].Locked || s.Pick[2].Cursor != 5 {
		t.Errorf("a tick later: %+v", s.Pick[:3])
	}
	show(t, s, 3)
	if s.Pick[3].Cursor != 0 {
		t.Errorf("seat 3's cursor shows on %d", s.Pick[3].Cursor)
	}
}

// TestPickTimeout: when the timer runs out, every seat still unlocked, in
// seat order, gets the 社畜 it hovers if free and allowed, else a seeded
// random free allowed one; one that never pressed gets a random one.
func TestPickTimeout(t *testing.T) {
	for _, tc := range []struct {
		name  string
		seats int
		lock  map[int]kit.CharID // locked by hand first
		hover map[int]kit.CharID // hovered at the end
		want  map[int]kit.CharID // the 社畜 they must end up with
		check func(*State) string
	}{
		{name: "hovered and free", seats: 2, hover: map[int]kit.CharID{0: kit.CharAccount, 1: kit.CharEngineer},
			want: map[int]kit.CharID{0: kit.CharAccount, 1: kit.CharEngineer}},
		{name: "hovered but taken", seats: 2, lock: map[int]kit.CharID{1: kit.CharAccount}, hover: map[int]kit.CharID{0: kit.CharAccount},
			want: map[int]kit.CharID{1: kit.CharAccount}, check: notChar(0, kit.CharAccount)},
		{name: "1v1 hovering 主管", seats: 2, hover: map[int]kit.CharID{0: kit.CharManager, 1: kit.CharSecretary},
			check: noTeammateNeeded},
		{name: "2v2 hovering a second support", seats: 4, lock: map[int]kit.CharID{0: kit.CharHR},
			hover: map[int]kit.CharID{2: kit.CharPM, 1: kit.CharSecretary}, want: map[int]kit.CharID{0: kit.CharHR, 1: kit.CharSecretary},
			check: oneSupportEach},
		{name: "3v3 hovering a third support", seats: 6, // seats 1 and 3 lock too: seat order would let them take it first
			lock:  map[int]kit.CharID{0: kit.CharHR, 2: kit.CharPM, 1: kit.CharEngineer, 3: kit.CharAccount},
			hover: map[int]kit.CharID{4: kit.CharSecretary}, want: map[int]kit.CharID{4: kit.CharSecretary}},
		{name: "nobody pressed", seats: 6, check: allDifferent},
	} {
		for seed := range uint64(20) {
			s := pickT(t, tc.seats, seed, 30)
			for seat, c := range tc.lock {
				show(t, s, seat)
				moveTo(t, s, seat, int8(c))
				var in [6]Keys
				in[seat] = KeyAttack
				tap(t, s, in)
			}
			for seat, c := range tc.hover {
				show(t, s, seat)
				moveTo(t, s, seat, int8(c))
			}
			var evs []Event
			for s.Phase == PhasePick {
				evs = append(evs, stepT(t, s, [6]Keys{})...)
			}
			if s.Tick != uint32(1+Ticks(30)) {
				t.Errorf("%s: the Pick ended at tick %d, want %d", tc.name, s.Tick, 1+Ticks(30))
			}
			if n := len(of(evs, EvPickLock)); n != tc.seats-len(tc.lock) {
				t.Errorf("%s: %d timeout locks", tc.name, n)
			}
			for seat, c := range tc.want {
				if s.Heroes[seat].Char != c {
					t.Errorf("%s, seed %d: seat %d plays %d, want %d", tc.name, seed, seat, s.Heroes[seat].Char, c)
				}
			}
			if msg := allDifferent(s); msg != "" {
				t.Errorf("%s, seed %d: %s", tc.name, seed, msg)
			}
			if tc.check != nil {
				if msg := tc.check(s); msg != "" {
					t.Errorf("%s, seed %d: %s", tc.name, seed, msg)
				}
			}
		}
	}
}

// notChar is a check that seat does not play c.
func notChar(seat int, c kit.CharID) func(*State) string {
	return func(s *State) string {
		if s.Heroes[seat].Char == c {
			return "got the taken 社畜"
		}
		return ""
	}
}

// noTeammateNeeded: in 1v1 the timer never gives a 需要隊友 社畜.
func noTeammateNeeded(s *State) string {
	for i := range s.NHeroes {
		if kit.Get(s.Heroes[i].Char).NeedsTeammate {
			return "the timer gave " + kit.Get(s.Heroes[i].Char).Name
		}
	}
	return ""
}

// oneSupportEach: in 2v2 no team gets a second support from the timer.
func oneSupportEach(s *State) string {
	var n [2]int
	for i := range s.NHeroes {
		if kit.Get(s.Heroes[i].Char).Support {
			n[s.Heroes[i].Team]++
		}
	}
	if n[world.TeamBlue] > 1 || n[world.TeamRed] > 1 {
		return "two supports on a team"
	}
	return ""
}

// allDifferent: each 社畜 at most once in the match.
func allDifferent(s *State) string {
	var seen [kit.NChars]bool
	for i := range s.NHeroes {
		if c := s.Heroes[i].Char; seen[c] {
			return kit.Get(c).Name + " twice"
		} else {
			seen[c] = true
		}
	}
	return ""
}

// TestPickRandomIsAllowed: over many seeds, timeout picks for seats that
// never pressed keep the 1v1 and 2v2 exclusions and never repeat.
func TestPickRandomIsAllowed(t *testing.T) {
	for _, seats := range []int{2, 4} {
		for seed := range uint64(200) {
			s := pickT(t, seats, seed, 0)
			stepT(t, s, [6]Keys{})
			check := noTeammateNeeded
			if seats == 4 {
				check = oneSupportEach
			}
			if msg := check(s) + allDifferent(s); msg != "" || s.Phase != PhaseLineup {
				t.Fatalf("%d seats, seed %d: %s (phase %d)", seats, seed, msg, s.Phase)
			}
		}
	}
}

// TestPickAwayAndBack: a seat away during the Pick holds nothing (its
// cursor does not move) and gets a timeout pick; coming back with keys
// held presses nothing.
func TestPickAwayAndBack(t *testing.T) {
	s := pickT(t, 2, 1, 5)
	show(t, s, 1)
	s.Away(1)
	tap(t, s, [6]Keys{0, KeyRight})
	if s.Pick[1].Cursor != 0 {
		t.Errorf("an away seat moved its cursor to %d", s.Pick[1].Cursor)
	}
	in := [6]Keys{0, KeyAttack}
	stepT(t, s, in)
	s.Back(1)
	stepT(t, s, in)
	if s.Pick[1].Locked {
		t.Error("keys held on coming back locked a card")
	}
	stepT(t, s, [6]Keys{})
	tap(t, s, in)
	if !s.Pick[1].Locked || s.Pick[1].Char != 0 {
		t.Errorf("a fresh press after Back did not lock: %+v", s.Pick[1])
	}
	s.Away(0)
	for s.Phase == PhasePick {
		stepT(t, s, [6]Keys{})
	}
	if !s.Pick[0].Locked || s.Heroes[0].Char == s.Heroes[1].Char {
		t.Errorf("the away seat got %+v", s.Pick[0])
	}
}
