package lobby

import (
	"fmt"
	"testing"
)

// testCfg has a boss and n selectable characters c0..c(n-1).
func testCfg(n int) Config {
	chars := make([]string, n)
	for i := range chars {
		chars[i] = fmt.Sprintf("c%d", i)
	}
	return Config{Boss: "boss", Chars: chars}
}

// mustNew opens a room or fails the test.
func mustNew(t *testing.T, chars, head int, seed uint64) State {
	t.Helper()
	s, err := New(testCfg(chars), head, seed)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

// mustJoin seats guests or fails the test.
func mustJoin(t *testing.T, s State, guests int) State {
	t.Helper()
	for i := 0; i < guests; i++ {
		var err error
		if s, _, err = Join(s); err != nil {
			t.Fatalf("Join: %v", err)
		}
	}
	return s
}

// checkInvariants fails if two seats share a character, a character is
// unknown, a seat holds the boss, or two seats share a human player.
func checkInvariants(t *testing.T, s State) {
	t.Helper()
	chars := map[string]bool{}
	players := map[PlayerNo]bool{}
	for i, sl := range s.Slots {
		if chars[sl.Char] {
			t.Errorf("seat %d: duplicate char %q", i, sl.Char)
		}
		chars[sl.Char] = true
		if indexOf(s.Cfg.Chars, sl.Char) < 0 {
			t.Errorf("seat %d: unknown char %q", i, sl.Char)
		}
		if sl.Human() && players[sl.Player] {
			t.Errorf("seat %d: duplicate player %d", i, sl.Player)
		}
		players[sl.Player] = true
	}
	if len(s.Slots) == 0 || s.Slots[0].Player != Host {
		t.Errorf("seat 0 is not the host: %+v", s.Slots)
	}
}

func seatOf(t *testing.T, s State, p PlayerNo) Slot {
	t.Helper()
	for _, sl := range s.Slots {
		if sl.Player == p {
			return sl
		}
	}
	t.Fatalf("player %d not seated", p)
	return Slot{}
}

func cloneSlots(s []Slot) []Slot { return append([]Slot(nil), s...) }
