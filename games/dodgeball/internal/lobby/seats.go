package lobby

import (
	"errors"
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// validate rejects a Config the lobby cannot seat.
func (c Config) validate() error {
	if c.Boss == "" {
		return errors.New("lobby: config has no boss")
	}
	if len(c.Chars) == 0 {
		return errors.New("lobby: config has no characters")
	}
	seen := make(map[string]bool, len(c.Chars))
	for _, id := range c.Chars {
		switch {
		case id == "":
			return errors.New("lobby: empty character id")
		case id == c.Boss:
			return fmt.Errorf("lobby: boss %q is also a selectable character", id)
		case seen[id]:
			return fmt.Errorf("lobby: duplicate character %q", id)
		}
		seen[id] = true
	}
	return nil
}

func indexOf(xs []string, x string) int {
	for i, y := range xs {
		if y == x {
			return i
		}
	}
	return -1
}

// seatOf returns the index of p's seat, or -1. NPCs (p == 0) have no seat.
func (s State) seatOf(p PlayerNo) int {
	if p == 0 {
		return -1
	}
	for i, sl := range s.Slots {
		if sl.Player == p {
			return i
		}
	}
	return -1
}

// holder returns the index of the seat holding char c, or -1.
func (s State) holder(c string) int {
	for i, sl := range s.Slots {
		if sl.Char == c {
			return i
		}
	}
	return -1
}

// humans counts the seats people sit in.
func (s State) humans() int {
	n := 0
	for _, sl := range s.Slots {
		if sl.Human() {
			n++
		}
	}
	return n
}

// unused lists, in roster order, the characters no seat holds.
func (s State) unused() []string {
	var out []string
	for _, c := range s.Cfg.Chars {
		if s.holder(c) < 0 {
			out = append(out, c)
		}
	}
	return out
}

// randomUnused draws a character nobody holds from rng. The caller must
// ensure one exists (head count never exceeds the roster).
func (s State) randomUnused(rng *sim.RNG) string {
	free := s.unused()
	return free[rng.IntN(len(free))]
}

// withSlots returns s with its own copy of the seats, so writes to the
// result never reach the caller's backing array.
func (s State) withSlots() State {
	s.Slots = append([]Slot(nil), s.Slots...)
	return s
}

// appendNPC adds an NPC seat with a random unused character.
func (s State) appendNPC() State {
	c := s.randomUnused(&s.RNG)
	s.Slots = append(s.Slots, Slot{Char: c})
	return s
}

// dropLastNPC removes the NPC seat nearest the end. The caller ensures one exists.
func (s State) dropLastNPC() State {
	for i := len(s.Slots) - 1; i >= 0; i-- {
		if !s.Slots[i].Human() {
			s.Slots = append(s.Slots[:i:i], s.Slots[i+1:]...)
			return s
		}
	}
	return s
}

// headRange is the allowed head-count range [lo, hi] for s.
func (s State) headRange() (lo, hi int) {
	return max(MinPlayers, s.humans()), len(s.Cfg.Chars)
}
