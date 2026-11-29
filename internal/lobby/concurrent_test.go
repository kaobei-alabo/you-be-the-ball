package lobby

import (
	"errors"
	"testing"
)

// On a LAN, picks made "at the same time" reach the host in some order and
// are applied one after another to the one authoritative lobby [spec 18.5].
// These tests pin down why that can never seat two humans on one character.

// Two guests press → at the same instant: whichever is applied second skips
// the character the first just took, so they end up on different ones.
func TestSimultaneousCyclesNeverCollide(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		s := mustJoin(t, mustNew(t, 13, 6, seed), 3) // P1 + P2..P4
		for _, order := range [][]PlayerNo{{2, 3, 4}, {4, 3, 2}, {3, 2, 4}} {
			got := s
			for round := 0; round < 13; round++ { // everyone mashes → together
				for _, p := range order {
					var err error
					if got, err = Cycle(got, p, 1); err != nil {
						t.Fatalf("seed %d: cycle P%d: %v", seed, p, err)
					}
				}
				checkInvariants(t, got) // includes: no two seats share a character
			}
		}
	}
}

// Two guests ask for the same character by name: the first applied wins,
// the second is refused with ErrTaken and keeps its old character, so its
// screen simply shows the lobby the host sends back.
func TestSimultaneousPicksFirstWins(t *testing.T) {
	s := mustJoin(t, mustNew(t, 13, 5, 3), 2)
	want := ""
	for _, c := range s.Cfg.Chars { // a character no human holds yet
		human := false
		for _, sl := range s.Slots {
			human = human || (sl.Human() && sl.Char == c)
		}
		if !human {
			want = c
			break
		}
	}
	old3 := seatOf(t, s, 3).Char
	s, err := Pick(s, 2, want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Pick(s, 3, want)
	if !errors.Is(err, ErrTaken) {
		t.Fatalf("second pick: err = %v, want ErrTaken", err)
	}
	if seatOf(t, got, 2).Char != want || seatOf(t, got, 3).Char != old3 {
		t.Errorf("after the race: P2 %s P3 %s; want P2 %s, P3 unchanged %s",
			seatOf(t, got, 2).Char, seatOf(t, got, 3).Char, want, old3)
	}
}
